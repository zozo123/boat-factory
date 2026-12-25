package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

type FinalCase struct {
	Label         string           `json:"label"`
	Kind          string           `json:"kind"`
	Task          string           `json:"task"`
	Expected      string           `json:"expected"`
	ProgramSource string           `json:"program_source,omitempty"`
	Program       string           `json:"program,omitempty"`
	Inference     *InferenceRecord `json:"inference,omitempty"`
	Compute       ComputeRecord    `json:"compute"`
	Gate          GateDecision     `json:"gate"`
	Decision      string           `json:"decision"`
	OK            bool             `json:"ok"`
}

type FinalRecord struct {
	Command          string      `json:"command"`
	Mode             string      `json:"mode"`
	StartedAt        string      `json:"started_at"`
	WrittenAt        string      `json:"written_at"`
	FactoryCommit    string      `json:"factory_commit"`
	WorkingTreeClean bool        `json:"working_tree_clean"`
	EngineCommit     string      `json:"engine_commit"`
	HumanOK          bool        `json:"human_ok"`
	ProofPresent     bool        `json:"proof_present"`
	Cases            []FinalCase `json:"cases"`
	Created          []string    `json:"sandboxes_created"`
	Stopped          []string    `json:"sandboxes_stopped"`
	NotStopped       []string    `json:"sandboxes_not_stopped"`
	NotExecuted      []string    `json:"not_executed"`
	Passed           bool        `json:"passed"`
}

func runClosedLoop(client *BoatClient, provider, model string, ttl int) FinalRecord {
	commit, clean := gitState()
	rec := FinalRecord{
		Command: "blood final", Mode: "live", StartedAt: nowUTC(), FactoryCommit: commit,
		WorkingTreeClean: clean, EngineCommit: engineCommit(), NotExecuted: []string{}, Cases: []FinalCase{},
	}
	t := &boatTracker{client: client, ttl: ttl}
	defer t.stopLeftovers()

	for i := 0; i < 2; i++ {
		task := loopTasks[i%len(loopTasks)]
		inf := askModel(t, task.Task, provider, model)
		comp := checkOnCompute(t, inf.Program, task.Answer)
		rec.Cases = append(rec.Cases, FinalCase{
			Label: fmt.Sprintf("good path, repeat %d", i+1), Kind: "good", Task: task.Task,
			Expected: task.Answer, Program: inf.Program, Inference: &inf, Compute: comp,
		})
	}
	first := rec.Cases[0]
	bad := checkOnCompute(t, first.Program, "999")
	rec.Cases = append(rec.Cases, FinalCase{
		Label: "rejection case, wrong expected output", Kind: "reject", Task: first.Task,
		Expected: "999", ProgramSource: "the program from good path, repeat 1", Program: first.Program, Compute: bad,
	})
	t.stopLeftovers()

	proof := true
	for _, c := range rec.Cases {
		if !c.Compute.Executed {
			proof = false
		}
	}
	rec.ProofPresent = proof
	rec.Passed = true
	for i := range rec.Cases {
		c := &rec.Cases[i]
		c.Gate = DecidePromotion(c.Compute.ComputeOK, proof, false, c.Compute.TestResult)
		if c.Gate.Allowed {
			c.Decision = "promoted"
		} else {
			c.Decision = "held"
		}
		if c.Kind == "good" {
			c.OK = c.Compute.ComputeOK && !c.Gate.Allowed && contains(c.Gate.Reasons, "missing human OK") && !contains(c.Gate.Reasons, "failed compute check")
		} else {
			c.OK = c.Compute.Executed && !c.Compute.ComputeOK && !c.Gate.Allowed && contains(c.Gate.Reasons, "failed compute check")
			if !c.Gate.Allowed {
				c.Decision = "rejected"
			}
		}
		if !c.OK {
			rec.Passed = false
		}
	}
	rec.Created = append([]string{}, t.created...)
	rec.Stopped = append([]string{}, t.stopped...)
	rec.NotStopped = t.notStopped()
	if len(rec.NotStopped) > 0 {
		rec.Passed = false
	}
	rec.WrittenAt = nowUTC()
	return rec
}

func formatFinalMarkdown(r FinalRecord) string {
	var b strings.Builder
	b.WriteString("# Closed loop proof\n\n")
	b.WriteString("A compute+inference Boat writes a small program, a compute-only Boat (noEnv=true) runs it and checks the output, and the promotion gate holds the result until a person says OK.\n\n")
	fmt.Fprintf(&b, "- Command: `%s` (Go, no Python on this machine)\n- Started at: %s\n- Written at: %s\n- Factory commit: %s\n- Working tree clean at run: %t\n- CrystalFab pin: `%s`\n- Human OK: %t\n- Proof present: %t\n- Passed: %t\n\n",
		r.Command, r.StartedAt, r.WrittenAt, r.FactoryCommit, r.WorkingTreeClean, r.EngineCommit, r.HumanOK, r.ProofPresent, r.Passed)
	for _, c := range r.Cases {
		fmt.Fprintf(&b, "## %s\n\n- Task: %s\n", c.Label, c.Task)
		if c.Inference != nil {
			fmt.Fprintf(&b, "- Inference Boat: `%s` (noEnv=false, model %s, status %s, cleanup %s)\n", c.Inference.SandboxID, c.Inference.Actual, c.Inference.Status, c.Inference.Cleanup)
			if c.Inference.Error != "" {
				fmt.Fprintf(&b, "- Inference error: %s\n", c.Inference.Error)
			}
		}
		if c.ProgramSource != "" {
			fmt.Fprintf(&b, "- Program: %s\n", c.ProgramSource)
		}
		fmt.Fprintf(&b, "\n%s\n%s\n%s\n\n", fence+"python", c.Program, fence)
		fmt.Fprintf(&b, "- Compute Boat: `%s` (noEnv=%t)\n- Exit code: %d\n- Output: `%s`\n- Expected: `%s`\n- No model credentials on the compute Boat: %t\n- Compute OK: %t\n- Compute cleanup: %s\n",
			c.Compute.SandboxID, c.Compute.NoEnv, c.Compute.ExitCode, c.Compute.Stdout, c.Expected, c.Compute.NoCredentials, c.Compute.ComputeOK, c.Compute.Cleanup)
		if c.Compute.Skipped != "" {
			fmt.Fprintf(&b, "- Skipped: %s\n", c.Compute.Skipped)
		}
		if c.Compute.Error != "" {
			fmt.Fprintf(&b, "- Compute error: %s\n", c.Compute.Error)
		}
		fmt.Fprintf(&b, "- Gate decision: %s (allowed=%t), reasons: %s\n- As expected: %s\n\n", c.Decision, c.Gate.Allowed, reasonsText(c.Gate), yesNo(c.OK))
	}
	fmt.Fprintf(&b, "## Boats\n\nOnly Boats created by this run were stopped.\n\n- Created: %s\n- Stopped: %s\n- Created but not stopped: %s\n\n## Not executed\n\n", listOrNone(r.Created), listOrNone(r.Stopped), listOrNone(r.NotStopped))
	if len(r.NotExecuted) == 0 {
		b.WriteString("- None.\n")
	}
	for _, x := range r.NotExecuted {
		fmt.Fprintf(&b, "- %s\n", x)
	}
	return b.String()
}

func printFinal(w io.Writer, r FinalRecord) {
	fmt.Fprintln(w, "Closed loop (blood final): an inference Boat writes, a compute Boat checks, the gate decides")
	fmt.Fprintln(w, "")
	for _, c := range r.Cases {
		fmt.Fprintf(w, "%s\n", c.Label)
		if c.Inference != nil {
			fmt.Fprintf(w, "  inference Boat %s  model %s\n", c.Inference.SandboxID, c.Inference.Actual)
		}
		if c.Program != "" {
			fmt.Fprintf(w, "  program: %s\n", strings.ReplaceAll(c.Program, "\n", " "))
		}
		fmt.Fprintf(w, "  compute Boat %s  output %s  expected %s  -> %s (%s)\n", c.Compute.SandboxID, c.Compute.Stdout, c.Expected, c.Decision, reasonsText(c.Gate))
	}
	fmt.Fprintf(w, "\nBoats created: %d, stopped: %d, not stopped: %d\n", len(r.Created), len(r.Stopped), len(r.NotStopped))
	fmt.Fprintf(w, "Result: %s\n", passWord(r.Passed))
}

func cmdFinal(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("final", flag.ContinueOnError)
	fs.SetOutput(stderr)
	model := fs.String("model", "codex", "writer model: codex (gpt-6.3-astra) or opus (opus-5-6)")
	write := fs.Bool("write-proof", false, "write proof/FINAL.md and proof/FINAL.json")
	asJSON := fs.Bool("json", false, "output JSON")
	ttl := fs.Int("ttl", 900, "Boat TTL in seconds")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	client, err := newBoatClientFromEnv()
	if err != nil {
		fmt.Fprintf(stderr, "blood final needs a live Boat: %v\n", err)
		return 1
	}
	provider, m := resolveModelPreset(*model)
	rec := runClosedLoop(client, provider, m, *ttl)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rec)
	} else {
		printFinal(stdout, rec)
	}
	if code := writeProofFiles(*write, "FINAL", formatFinalMarkdown(rec), rec, stdout, stderr); code != 0 {
		return code
	}
	if rec.Passed {
		return 0
	}
	return 1
}
