package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

// Stress run: rules check, the local search demo, compute checks (local, or on
// live compute-only Boats with --live), one command that fails on purpose, and
// bad evidence fed to the promotion gate. Nothing here needs Python.

type computeJob struct {
	Cmd      string
	Expected string
}

func stressJobs() []computeJob {
	sum := sha256.Sum256([]byte("boat-factory"))
	return []computeJob{
		{`awk 'BEGIN{print 6 * 7}'`, "42"},
		{`awk 'BEGIN{s=0; for(i=0;i<10;i++) s+=i*i; print s}'`, "285"},
		{`printf boat-factory | sha256sum | cut -d' ' -f1`, hex.EncodeToString(sum[:])},
		{`awk 'BEGIN{print 2 ^ 10}'`, "1024"},
		{`awk 'BEGIN{print length("crystal") * 3}'`, "21"},
	}
}

var failingJob = computeJob{`sh -c 'echo boom; exit 3'`, "never-printed"}

type StressStep struct {
	Label         string `json:"label"`
	Runner        string `json:"runner"`
	SandboxID     string `json:"sandbox_id,omitempty"`
	Command       string `json:"cmd,omitempty"`
	ExitCode      int    `json:"exit_code"`
	Output        string `json:"output"`
	Expected      string `json:"expected,omitempty"`
	NoCredentials *bool  `json:"no_credentials,omitempty"`
	ComputeOK     bool   `json:"compute_ok"`
	OK            bool   `json:"ok"`
	Detail        string `json:"detail,omitempty"`
	Cleanup       string `json:"cleanup,omitempty"`
}

type StressGateCase struct {
	Case            string       `json:"case"`
	Decision        GateDecision `json:"decision"`
	ExpectedAllowed bool         `json:"expected_allowed"`
	OK              bool         `json:"ok"`
}

type StressRecord struct {
	Command          string           `json:"command"`
	Mode             string           `json:"mode"`
	StartedAt        string           `json:"started_at"`
	WrittenAt        string           `json:"written_at"`
	FactoryCommit    string           `json:"factory_commit"`
	WorkingTreeClean bool             `json:"working_tree_clean"`
	EngineCommit     string           `json:"engine_commit"`
	Steps            []StressStep     `json:"steps"`
	GateCases        []StressGateCase `json:"gate_cases"`
	Created          []string         `json:"sandboxes_created"`
	Stopped          []string         `json:"sandboxes_stopped"`
	NotStopped       []string         `json:"sandboxes_not_stopped"`
	Passed           bool             `json:"passed"`
}

func runStress(live bool, ttl int) (StressRecord, error) {
	commit, clean := gitState()
	rec := StressRecord{
		Command: "blood stress", Mode: "local-compute", StartedAt: nowUTC(), FactoryCommit: commit,
		WorkingTreeClean: clean, EngineCommit: engineCommit(), Steps: []StressStep{},
		Created: []string{}, Stopped: []string{},
	}

	root, _ := findRepoRoot()
	check := runRulesAndReviewChecks(root)
	rec.Steps = append(rec.Steps, StressStep{Label: "pre-run rules and security check", Runner: "blood check", OK: check.Passed, ComputeOK: check.Passed,
		Detail: fmt.Sprintf("%d checks, passed=%t", len(check.Checks), check.Passed)})

	anneal := runAnnealSearch("local-compute", localComputeRunner)
	annealOK := anneal.Winner != "" && !anneal.WinnerGate.Allowed && contains(anneal.WinnerGate.Reasons, "missing human OK")
	rec.Steps = append(rec.Steps, StressStep{Label: "search demo (blood anneal)", Runner: "local-compute", OK: annealOK, ComputeOK: anneal.Winner != "",
		Detail: fmt.Sprintf("winner %s, gate allowed=%t, reasons=%s", anneal.Winner, anneal.WinnerGate.Allowed, reasonsText(anneal.WinnerGate))})

	var tracker *boatTracker
	if live {
		client, err := newBoatClientFromEnv()
		if err != nil {
			return rec, err
		}
		tracker = &boatTracker{client: client, ttl: ttl}
		rec.Mode = "live-boat-compute"
		defer tracker.stopLeftovers()
	}

	runJob := func(label string, job computeJob, shouldPass bool) StressStep {
		st := StressStep{Label: label, Command: job.Cmd, Expected: job.Expected, Runner: "local-compute"}
		var out string
		var ec int
		if tracker == nil {
			out, ec, _ = localComputeRunner(job.Cmd)
		} else {
			st.Runner = "live-boat-compute"
			id, err := tracker.create(true)
			st.SandboxID = id
			if err != nil {
				st.Detail = err.Error()
				return st
			}
			res, err := tracker.client.RunCommand(id, job.Cmd, 40)
			if err != nil {
				st.Detail = err.Error()
			} else {
				out = strings.TrimSpace(jsonStr(res["stdout"]))
				ec = jsonInt(res["exitCode"])
			}
			creds, credErr := tracker.client.RunCommand(id, credCheck, 40)
			nc := credErr == nil && strings.TrimSpace(jsonStr(creds["stdout"])) == "no-credentials"
			st.NoCredentials = &nc
			st.Cleanup = tracker.stop(id)
		}
		st.Output = clip(out, 400)
		st.ExitCode = ec
		st.ComputeOK = ec == 0 && st.Output == job.Expected && (st.NoCredentials == nil || *st.NoCredentials)
		if shouldPass {
			st.OK = st.ComputeOK
		} else {
			st.OK = ec == 3 && !st.ComputeOK
		}
		return st
	}

	var computeSteps []StressStep
	for i, job := range stressJobs() {
		st := runJob(fmt.Sprintf("compute check %d", i+1), job, true)
		computeSteps = append(computeSteps, st)
		rec.Steps = append(rec.Steps, st)
	}
	failing := runJob("compute check with a command that exits 3", failingJob, false)
	rec.Steps = append(rec.Steps, failing)
	if tracker != nil {
		tracker.stopLeftovers()
		rec.Created = append([]string{}, tracker.created...)
		rec.Stopped = append([]string{}, tracker.stopped...)
		rec.NotStopped = tracker.notStopped()
	}
	if rec.NotStopped == nil {
		rec.NotStopped = []string{}
	}

	good := len(computeSteps) > 0 && computeSteps[0].ComputeOK
	var realPass any
	if len(computeSteps) > 0 {
		realPass = map[string]any{"tests_passed": computeSteps[0].ComputeOK, "exit_code": computeSteps[0].ExitCode, "output": computeSteps[0].Output}
	}
	failResult := map[string]any{"tests_passed": false, "exit_code": failing.ExitCode, "output": failing.Output}
	type gc struct {
		name                  string
		compute, proof, human bool
		result                any
		expect                bool
	}
	cases := []gc{
		{"all gates satisfied", good, true, true, realPass, true},
		{"missing proof", good, false, true, realPass, false},
		{"failed compute check (command that exited 3)", failing.ComputeOK, true, true, failResult, false},
		{"missing human OK", good, true, false, realPass, false},
		{"empty test result {}", good, true, true, map[string]any{}, false},
		{"empty test result (blank text)", good, true, true, "", false},
		{"forged test result (claims passed with exit code 1)", good, true, true, map[string]any{"tests_passed": true, "exit_code": 1, "output": "ok"}, false},
		{"forged test result (claims passed with no output)", good, true, true, map[string]any{"tests_passed": true, "exit_code": 0, "output": ""}, false},
	}
	rec.Passed = len(rec.NotStopped) == 0
	for _, c := range cases {
		d := DecidePromotion(c.compute, c.proof, c.human, c.result)
		ok := d.Allowed == c.expect
		rec.GateCases = append(rec.GateCases, StressGateCase{Case: c.name, Decision: d, ExpectedAllowed: c.expect, OK: ok})
		if !ok {
			rec.Passed = false
		}
	}
	for _, s := range rec.Steps {
		if !s.OK {
			rec.Passed = false
		}
	}
	rec.WrittenAt = nowUTC()
	return rec, nil
}

func formatStressMarkdown(r StressRecord) string {
	var b strings.Builder
	b.WriteString("# Stress proof\n\n")
	fmt.Fprintf(&b, "- Command: `%s` (Go, no Python on this machine)\n- Mode: `%s`\n- Started at: %s\n- Written at: %s\n- Factory commit: %s\n- Working tree clean at run: %t\n- CrystalFab pin: `%s`\n- Passed: %t\n\n",
		r.Command, r.Mode, r.StartedAt, r.WrittenAt, r.FactoryCommit, r.WorkingTreeClean, r.EngineCommit, r.Passed)
	b.WriteString("## Steps\n\n| Step | Runner | Boat | Exit | Output | As expected |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, s := range r.Steps {
		out := s.Output
		if s.Detail != "" {
			out = s.Detail
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | `%s` | %s |\n", s.Label, s.Runner, s.SandboxID, s.ExitCode, strings.ReplaceAll(out, "|", "\\|"), yesNo(s.OK))
	}
	b.WriteString("\n## Promotion gate cases\n\n| Case | Allowed | Reasons | As expected |\n| --- | --- | --- | --- |\n")
	for _, g := range r.GateCases {
		fmt.Fprintf(&b, "| %s | %t | %s | %s |\n", g.Case, g.Decision.Allowed, reasonsText(g.Decision), yesNo(g.OK))
	}
	fmt.Fprintf(&b, "\n## Boats\n\n- Created: %s\n- Stopped: %s\n- Created but not stopped: %s\n", listOrNone(r.Created), listOrNone(r.Stopped), listOrNone(r.NotStopped))
	return b.String()
}

func printStress(w io.Writer, r StressRecord) {
	fmt.Fprintf(w, "Stress run (blood stress), mode %s\n\n", r.Mode)
	for _, s := range r.Steps {
		mark := "PASS"
		if !s.OK {
			mark = "FAIL"
		}
		detail := s.Output
		if s.Detail != "" {
			detail = s.Detail
		}
		fmt.Fprintf(w, "  [%s] %-44s %s %s\n", mark, s.Label, s.SandboxID, detail)
	}
	fmt.Fprintln(w, "\nPromotion gate cases:")
	for _, g := range r.GateCases {
		mark := "PASS"
		if !g.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "  [%s] %-52s allowed=%t  %s\n", mark, g.Case, g.Decision.Allowed, reasonsText(g.Decision))
	}
	fmt.Fprintf(w, "\nBoats created: %d, stopped: %d, not stopped: %d\n", len(r.Created), len(r.Stopped), len(r.NotStopped))
	if r.Passed {
		fmt.Fprintln(w, "Result: all stress checks behaved as expected")
	} else {
		fmt.Fprintln(w, "Result: NOT all stress checks behaved as expected")
	}
}

func cmdStress(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stress", flag.ContinueOnError)
	fs.SetOutput(stderr)
	live := fs.Bool("live", false, "run the compute checks on live compute-only Boats (noEnv=true, needs BOAT_API_KEY)")
	write := fs.Bool("write-proof", false, "write proof/STRESS.md and proof/STRESS.json")
	asJSON := fs.Bool("json", false, "output JSON")
	ttl := fs.Int("ttl", 600, "Boat TTL in seconds")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rec, err := runStress(*live, *ttl)
	if err != nil {
		fmt.Fprintf(stderr, "blood stress --live failed: %v\n", err)
		return 1
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rec)
	} else {
		printStress(stdout, rec)
	}
	if code := writeProofFiles(*write, "STRESS", formatStressMarkdown(rec), rec, stdout, stderr); code != 0 {
		return code
	}
	if rec.Passed {
		return 0
	}
	return 1
}

// ---------------- demo: blood demo ----------------

// cmdDemo is the short tour: the pre-run check, the pinned CrystalFab engine and
// OpenAI sources, the local search demo, and the promotion gate. It starts no Boats.
func cmdDemo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fmt.Fprintln(stdout, AsciiArt)
	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "  "+Tagline)
	fmt.Fprintln(stdout, "")
	root, _ := findRepoRoot()
	check := runRulesAndReviewChecks(root)
	fmt.Fprintln(stdout, "1. Pre-run rules and security check")
	for _, c := range check.Checks {
		mark := "PASS"
		if !c.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(stdout, "   [%s] %-26s %s\n", mark, c.Name, c.Detail)
	}
	pin, _ := loadEngineLock()
	fmt.Fprintf(stdout, "\n2. Engine: CrystalFab %s @ %s (%s), pinned, not vendored\n", pin.FullName, pin.Commit, pin.LicenseSPDX)
	lock, _ := loadSourcesLock()
	openai := 0
	for _, r := range lock.Repos {
		if strings.HasPrefix(r.FullName, "openai/") {
			openai++
		}
	}
	fmt.Fprintf(stdout, "   Sources: %d pinned repos, %d of them openai/*. blood insights prints their takeaways.\n", len(lock.Repos), openai)

	anneal := runAnnealSearch("local-compute", localComputeRunner)
	fmt.Fprintln(stdout, "\n3. Search demo (blood anneal, local compute check)")
	for _, c := range anneal.Round1 {
		mark := "DROP"
		if c.Kept {
			mark = "KEEP"
		}
		fmt.Fprintf(stdout, "   [%s] %-16s out=%s\n", mark, c.Name, c.Output)
	}
	fmt.Fprintf(stdout, "   winner %s -> gate allowed=%t (%s)\n", anneal.Winner, anneal.WinnerGate.Allowed, reasonsText(anneal.WinnerGate))

	fmt.Fprintln(stdout, "\n4. Promotion gate")
	pass := map[string]any{"tests_passed": true, "exit_code": 0, "output": "ok"}
	for _, g := range []struct {
		name                  string
		compute, proof, human bool
	}{
		{"compute ok, proof, human OK", true, true, true},
		{"compute ok, proof, no human OK", true, true, false},
		{"compute ok, no proof, human OK", true, false, true},
	} {
		d := DecidePromotion(g.compute, g.proof, g.human, pass)
		fmt.Fprintf(stdout, "   %-34s allowed=%t  %s\n", g.name, d.Allowed, reasonsText(d))
	}
	fmt.Fprintln(stdout, "\nNext: blood final (closed loop on live Boats), blood grid (2x3 grid of ensembles), blood stress.")
	fmt.Fprintln(stdout, "Recorded runs: blood proof --kind final | grid | stress | anneal")
	if !check.Passed || anneal.Winner == "" {
		return 1
	}
	return 0
}
