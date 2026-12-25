package cli

// Closed loop, grid, stress, and demo, all in Go.
//
// The closed loop: a compute+inference Boat (a Boat that may run a model) writes
// a small program, a separate compute-only Boat (noEnv=true, no model
// credentials) runs it and checks the output, and the promotion gate holds the
// result until a person says OK. Model-written code never runs on this machine.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const fence = "```"

const credCheck = `test ! -e /home/user/.codex/auth.json && test ! -e /home/user/.claude/.credentials.json && test -z "$OPENAI_API_KEY$ANTHROPIC_API_KEY$BOAT_API_KEY" && echo no-credentials`

type loopTask struct {
	Task   string
	Answer string
}

var loopTasks = []loopTask{
	{"sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)", "385"},
	{"number of prime numbers below 100", "25"},
}

func taskPrompt(task string) string {
	return "Write a small Python 3 program that prints only this value: the " + task + ". " +
		"Use only the Python standard library. Do not read or write files. " +
		"Reply with only the program inside one fenced block that starts with " + fence + "python " +
		"and ends with " + fence + ". Do not add any other text."
}

var fenceRE = regexp.MustCompile("(?s)```(?:python|py)?[ \\t]*\\n(.*?)\\n?```")

// extractProgram pulls the program out of a model reply. It only inspects text; it never runs it.
// Go has no Python parser, so instead of a syntax check it rejects text that cannot be a
// program: empty text, or text that still holds a code fence.
func extractProgram(reply string) string {
	if strings.TrimSpace(reply) == "" {
		return ""
	}
	text := reply
	if m := fenceRE.FindStringSubmatch(reply); m != nil {
		text = m[1]
	}
	text = strings.TrimSpace(text)
	if text == "" || strings.Contains(text, fence) {
		return ""
	}
	return text
}

func checkCommand(program string) string {
	blob := base64.StdEncoding.EncodeToString([]byte(program))
	return "echo " + blob + " | base64 -d > /tmp/model_program.py && python3 /tmp/model_program.py"
}

func jsonInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	}
	return -1
}

func jsonStr(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

// boatTracker records every Boat a run creates and stops them.
type boatTracker struct {
	mu      sync.Mutex
	client  *BoatClient
	created []string
	stopped []string
	ttl     int
}

func (t *boatTracker) create(noEnv bool) (string, error) {
	id, err := t.client.CreateSandbox(noEnv, t.ttl)
	if err != nil {
		return "", err
	}
	t.mu.Lock()
	t.created = append(t.created, id)
	t.mu.Unlock()
	if err := t.client.WaitReady(id, 180*time.Second); err != nil {
		t.stop(id)
		return id, err
	}
	return id, nil
}

func (t *boatTracker) stop(id string) string {
	if id == "" {
		return ""
	}
	err := t.client.Stop(id)
	if err == nil {
		t.mu.Lock()
		seen := false
		for _, s := range t.stopped {
			if s == id {
				seen = true
			}
		}
		if !seen {
			t.stopped = append(t.stopped, id)
		}
		t.mu.Unlock()
	}
	return cleanupStatus(err)
}

// stopLeftovers stops any Boat this run created that is not stopped yet.
func (t *boatTracker) stopLeftovers() {
	t.mu.Lock()
	created := append([]string(nil), t.created...)
	stopped := append([]string(nil), t.stopped...)
	t.mu.Unlock()
	for _, id := range created {
		done := false
		for _, s := range stopped {
			if s == id {
				done = true
			}
		}
		if !done {
			t.stop(id)
		}
	}
}

func (t *boatTracker) notStopped() []string {
	out := []string{}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, id := range t.created {
		done := false
		for _, s := range t.stopped {
			if s == id {
				done = true
			}
		}
		if !done {
			out = append(out, id)
		}
	}
	return out
}

type InferenceRecord struct {
	Prompt    string `json:"prompt"`
	SandboxID string `json:"sandbox_id,omitempty"`
	NoEnv     bool   `json:"noEnv"`
	Provider  string `json:"provider"`
	Model     string `json:"requested_model"`
	Actual    string `json:"actual_model,omitempty"`
	PromptID  string `json:"prompt_id,omitempty"`
	Status    string `json:"status,omitempty"`
	Reply     string `json:"reply,omitempty"`
	Program   string `json:"program,omitempty"`
	Error     string `json:"error,omitempty"`
	Cleanup   string `json:"cleanup,omitempty"`
}

type ComputeRecord struct {
	SandboxID     string         `json:"sandbox_id,omitempty"`
	NoEnv         bool           `json:"noEnv"`
	Command       string         `json:"cmd,omitempty"`
	ExitCode      int            `json:"exit_code"`
	Stdout        string         `json:"stdout"`
	Stderr        string         `json:"stderr,omitempty"`
	Expected      string         `json:"expected"`
	NoCredentials bool           `json:"no_credentials"`
	Matches       bool           `json:"output_matches_expected"`
	ComputeOK     bool           `json:"compute_ok"`
	Executed      bool           `json:"executed"`
	TestResult    map[string]any `json:"test_result"`
	Skipped       string         `json:"skipped,omitempty"`
	Error         string         `json:"error,omitempty"`
	Cleanup       string         `json:"cleanup,omitempty"`
}

// askModel creates a compute+inference Boat, asks the model for a program, and reads the reply
// from the Boat events API (the same record `boat events` shows). The Boat is stopped before returning.
func askModel(t *boatTracker, task, provider, model string) InferenceRecord {
	rec := InferenceRecord{Prompt: taskPrompt(task), Provider: provider, Model: model}
	id, err := t.create(false)
	rec.SandboxID = id
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	defer func() { rec.Cleanup = t.stop(id) }()
	queued, err := t.client.Prompt(id, provider, model, rec.Prompt)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	pid, _ := queued["promptId"].(string)
	if pr, ok := queued["promptRun"].(map[string]any); ok && pid == "" {
		pid, _ = pr["id"].(string)
	}
	rec.PromptID = pid
	done, err := t.client.WaitPrompt(id, pid, 300*time.Second)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	rec.Status = jsonStr(done["status"])
	rec.Actual = jsonStr(done["model"])
	reply, err := t.client.LatestReply(id)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	rec.Reply = reply
	rec.Program = extractProgram(reply)
	return rec
}

// checkOnCompute runs a program on a fresh compute-only Boat (noEnv=true) and compares output.
func checkOnCompute(t *boatTracker, program, expected string) ComputeRecord {
	rec := ComputeRecord{Expected: expected, NoEnv: true, ExitCode: -1}
	if program == "" {
		rec.Skipped = "no program was extracted from the model reply"
		return rec
	}
	id, err := t.create(true)
	rec.SandboxID = id
	if err != nil {
		rec.Error = err.Error()
		rec.Executed = id != ""
		return rec
	}
	defer func() { rec.Cleanup = t.stop(id) }()
	cmd := checkCommand(program)
	rec.Command = cmd
	res, err := t.client.RunCommand(id, cmd, 40)
	rec.Executed = true
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	creds, credErr := t.client.RunCommand(id, credCheck, 40)
	rec.ExitCode = jsonInt(res["exitCode"])
	rec.Stdout = clip(jsonStr(res["stdout"]), 800)
	rec.Stderr = clip(jsonStr(res["stderr"]), 400)
	rec.NoCredentials = credErr == nil && strings.TrimSpace(jsonStr(creds["stdout"])) == "no-credentials"
	rec.Matches = rec.ExitCode == 0 && rec.Stdout == expected
	rec.ComputeOK = rec.Matches && rec.NoCredentials
	rec.TestResult = map[string]any{"tests_passed": rec.ComputeOK, "exit_code": rec.ExitCode, "output": rec.Stdout}
	return rec
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func gitState() (string, bool) {
	commit := "unknown"
	if out, err := exec.Command("git", "rev-parse", "HEAD").Output(); err == nil {
		commit = strings.TrimSpace(string(out))
	}
	clean := true
	if out, err := exec.Command("git", "status", "--porcelain").Output(); err == nil {
		clean = strings.TrimSpace(string(out)) == ""
	}
	return commit, clean
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

func engineCommit() string {
	pin, _ := loadEngineLock()
	return pin.Commit
}

// writeProofFiles writes proof/<name>.md and proof/<name>.json in the repo when asked.
func writeProofFiles(write bool, name, md string, record any, stdout, stderr io.Writer) int {
	if !write {
		return 0
	}
	root, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(stderr, "cannot write proof: %v\n", err)
		return 1
	}
	dir := filepath.Join(root, "proof")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(stderr, "cannot write proof: %v\n", err)
		return 1
	}
	b, _ := json.MarshalIndent(record, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, name+".json"), append(b, '\n'), 0o644); err != nil {
		fmt.Fprintf(stderr, "cannot write proof: %v\n", err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(md), 0o644); err != nil {
		fmt.Fprintf(stderr, "cannot write proof: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "\nWrote proof/%s.md and proof/%s.json\n", name, name)
	return 0
}

func listOrNone(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}

func reasonsText(g GateDecision) string {
	if len(g.Reasons) == 0 {
		return "none"
	}
	return strings.Join(g.Reasons, ", ")
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "NO"
}

func passWord(ok bool) string {
	if ok {
		return "as expected (correct results held for human OK, wrong results rejected)"
	}
	return "NOT as expected, see the record"
}
