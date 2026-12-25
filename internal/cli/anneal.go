package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type CandidateSpec struct {
	Name       string `json:"name"`
	Flow       string `json:"flow"`
	Command    string `json:"command"`
	Complexity int    `json:"complexity"`
}

type CandidateResult struct {
	Name       string `json:"name"`
	Round      int    `json:"round"`
	Flow       string `json:"flow"`
	Command    string `json:"command"`
	Runner     string `json:"runner"`
	Output     string `json:"output"`
	Expected   string `json:"expected"`
	ExitCode   int    `json:"exit_code"`
	ValidShape bool   `json:"valid_shape"`
	Kept       bool   `json:"kept"`
	DurationMs int64  `json:"duration_ms"`
}

type AnnealReport struct {
	Mode              string            `json:"mode"`
	Task              string            `json:"task"`
	Expected          string            `json:"expected"`
	TimestampUTC      string            `json:"timestamp_utc"`
	SandboxID         string            `json:"sandbox_id,omitempty"`
	Cleanup           string            `json:"cleanup,omitempty"`
	Round1            []CandidateResult `json:"round1_genomics_fold"`
	Round2            []CandidateResult `json:"round2_anneal_consensus"`
	Winner            string            `json:"winner"`
	WinnerGate        GateDecision      `json:"winner_gate"`
	RejectedCandidate string            `json:"rejected_candidate"`
	RejectedGate      GateDecision      `json:"rejected_gate"`
}

type computeRunner func(cmd string) (stdout string, exitCode int, err error)

func localComputeRunner(cmd string) (string, int, error) {
	c := exec.Command("sh", "-c", cmd)
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	err := c.Run()
	exitCode := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			return "", 1, err
		}
	}
	return strings.TrimSpace(out.String()), exitCode, nil
}

func runAnnealSearch(mode string, runner computeRunner) AnnealReport {
	const task = "sum of squares 1..10"
	const expected = "385"

	// Round 1 (Genomics + Liquid + Protein folding):
	// Four small candidate pieces; Liquid picks fast check for simple expressions
	// and escalates for multi-step loops; Protein folding keeps only valid shapes (output == 385, exit == 0).
	candidates := []CandidateSpec{
		{
			Name:       "formula_exact",
			Flow:       "liquid:fast-small",
			Command:    "awk 'BEGIN{n=10; print n*(n+1)*(2*n+1)/6}'",
			Complexity: 1,
		},
		{
			Name:       "loop_exact",
			Flow:       "liquid:escalated-loop",
			Command:    "awk 'BEGIN{s=0; for(i=1;i<=10;i++) s+=i*i; print s}'",
			Complexity: 2,
		},
		{
			Name:       "off_by_one",
			Flow:       "liquid:fast-small",
			Command:    "awk 'BEGIN{s=0; for(i=1;i<10;i++) s+=i*i; print s}'",
			Complexity: 2,
		},
		{
			Name:       "linear_sum_bug",
			Flow:       "liquid:fast-small",
			Command:    "awk 'BEGIN{s=0; for(i=1;i<=10;i++) s+=i; print s}'",
			Complexity: 1,
		},
	}

	round1 := make([]CandidateResult, 0, len(candidates))
	survivors := make([]CandidateSpec, 0, len(candidates))
	rejectedName := ""
	var rejectedRes CandidateResult

	for _, c := range candidates {
		t0 := time.Now()
		out, ec, _ := runner(c.Command)
		valid := ec == 0 && out == expected
		res := CandidateResult{
			Name:       c.Name,
			Round:      1,
			Flow:       c.Flow,
			Command:    c.Command,
			Runner:     mode,
			Output:     out,
			Expected:   expected,
			ExitCode:   ec,
			ValidShape: valid,
			Kept:       valid,
			DurationMs: time.Since(t0).Milliseconds(),
		}
		round1 = append(round1, res)
		if valid {
			survivors = append(survivors, c)
		} else if rejectedName == "" {
			rejectedName = c.Name
			rejectedRes = res
		}
	}

	// Round 2 (Annealing + Genomics consensus):
	// Narrow to the simplest survivor (lowest complexity), run an independent second read,
	// and keep only if both reads match exactly.
	round2 := make([]CandidateResult, 0, 2)
	winner := ""
	var winnerRes CandidateResult

	if len(survivors) > 0 {
		best := survivors[0]
		for _, s := range survivors[1:] {
			if s.Complexity < best.Complexity {
				best = s
			}
		}
		// Two independent reads on compute to verify exact consensus
		outputs := make([]string, 0, 2)
		for readIdx := 1; readIdx <= 2; readIdx++ {
			t0 := time.Now()
			out, ec, _ := runner(best.Command)
			valid := ec == 0 && out == expected
			res := CandidateResult{
				Name:       fmt.Sprintf("%s#read%d", best.Name, readIdx),
				Round:      2,
				Flow:       "anneal:narrow-consensus",
				Command:    best.Command,
				Runner:     mode,
				Output:     out,
				Expected:   expected,
				ExitCode:   ec,
				ValidShape: valid,
				Kept:       valid,
				DurationMs: time.Since(t0).Milliseconds(),
			}
			round2 = append(round2, res)
			outputs = append(outputs, out)
		}
		if len(outputs) == 2 && outputs[0] == expected && outputs[1] == expected {
			winner = best.Name
			winnerRes = round2[1]
		}
	}

	winnerGate := DecidePromotion(
		winner != "",
		true,
		false, // Human OK is always required; never forged
		map[string]any{
			"tests_passed": winner != "",
			"exit_code":    winnerRes.ExitCode,
			"output":       winnerRes.Output,
		},
	)

	rejectedGate := DecidePromotion(
		false,
		true,
		false,
		map[string]any{
			"tests_passed": false,
			"exit_code":    rejectedRes.ExitCode,
			"output":       rejectedRes.Output,
		},
	)

	return AnnealReport{
		Mode:              mode,
		Task:              task,
		Expected:          expected,
		TimestampUTC:      time.Now().UTC().Format(time.RFC3339),
		Round1:            round1,
		Round2:            round2,
		Winner:            winner,
		WinnerGate:        winnerGate,
		RejectedCandidate: rejectedName,
		RejectedGate:      rejectedGate,
	}
}

func formatAnnealMarkdown(r AnnealReport) string {
	var b strings.Builder
	b.WriteString("# Blood Search Demo Proof (Genomics, Liquid, Protein Folding, Annealing)\n\n")
	b.WriteString(fmt.Sprintf("- **Mode:** `%s`\n", r.Mode))
	b.WriteString(fmt.Sprintf("- **Task:** %s (expected `%s`)\n", r.Task, r.Expected))
	b.WriteString(fmt.Sprintf("- **Recorded (UTC):** %s\n", r.TimestampUTC))
	if r.SandboxID != "" {
		b.WriteString(fmt.Sprintf("- **Boat compute sandbox:** `%s` (noEnv=true, cleanup: `%s`)\n", r.SandboxID, r.Cleanup))
	} else {
		b.WriteString("- **Live Boats created:** 0 (local compute check)\n")
	}
	b.WriteString("\n## Round 1 — Genomics + Liquid + Protein Folding\n\n")
	b.WriteString("| Candidate | Flow | Output | Valid shape | Kept |\n| --- | --- | --- | --- | --- |\n")
	for _, c := range r.Round1 {
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %t | %t |\n", c.Name, c.Flow, c.Output, c.ValidShape, c.Kept))
	}
	b.WriteString("\n## Round 2 — Annealing + Consensus\n\n")
	b.WriteString("| Read | Flow | Output | Valid shape | Kept |\n| --- | --- | --- | --- | --- |\n")
	for _, c := range r.Round2 {
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %t | %t |\n", c.Name, c.Flow, c.Output, c.ValidShape, c.Kept))
	}
	b.WriteString("\n## Promotion Gate\n\n")
	b.WriteString(fmt.Sprintf("- **Winner (`%s`):** allowed=`%t`, reasons=`%s`\n", r.Winner, r.WinnerGate.Allowed, strings.Join(r.WinnerGate.Reasons, ", ")))
	b.WriteString(fmt.Sprintf("- **Rejected (`%s`):** allowed=`%t`, reasons=`%s`\n", r.RejectedCandidate, r.RejectedGate.Allowed, strings.Join(r.RejectedGate.Reasons, ", ")))
	return b.String()
}
func cmdAnneal(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("anneal", flag.ContinueOnError)
	fs.SetOutput(stderr)
	live := fs.Bool("live", false, "run compute checks on a live Boat compute-only VM (noEnv=true, needs BOAT_API_KEY)")
	asJSON := fs.Bool("json", false, "output JSON")
	writeProof := fs.Bool("write-proof", false, "write proof/ANNEAL.md and proof/ANNEAL.json in the repo")
	ttl := fs.Int("ttl", 300, "sandbox TTL in seconds when --live is set")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	mode := "local-compute"
	runner := localComputeRunner
	var sandboxID, cleanup string

	if *live {
		client, err := newBoatClientFromEnv()
		if err != nil {
			fmt.Fprintf(stderr, "anneal --live failed: %v\n", err)
			return 1
		}
		sid, err := client.CreateSandbox(true, *ttl)
		if err != nil {
			fmt.Fprintf(stderr, "create compute Boat failed: %v\n", err)
			return 1
		}
		stopped := false
		defer func() {
			if !stopped {
				_ = client.Stop(sid)
			}
		}()
		if err := client.WaitReady(sid, 180*time.Second); err != nil {
			fmt.Fprintf(stderr, "compute Boat not ready: %v\n", err)
			return 1
		}
		mode = "live-boat-compute"
		sandboxID = sid
		runner = func(cmd string) (string, int, error) {
			res, err := client.RunCommand(sid, cmd, 30)
			if err != nil {
				return "", 1, err
			}
			ec := 0
			switch v := res["exitCode"].(type) {
			case float64:
				ec = int(v)
			case int:
				ec = v
			}
			return strings.TrimSpace(fmt.Sprint(res["stdout"])), ec, nil
		}
		report := runAnnealSearch(mode, runner)
		stopErr := client.Stop(sid)
		stopped = true
		cleanup = cleanupStatus(stopErr)
		report.SandboxID = sandboxID
		report.Cleanup = cleanup
		return emitAnneal(report, *asJSON, *writeProof, stdout, stderr)
	}

	report := runAnnealSearch(mode, runner)
	return emitAnneal(report, *asJSON, *writeProof, stdout, stderr)
}

func emitAnneal(report AnnealReport, asJSON, writeProof bool, stdout, stderr io.Writer) int {
	if writeProof {
		root := "."
		if found, err := findRepoRoot(); err == nil {
			root = found
		}
		proofDir := filepath.Join(root, "proof")
		if err := os.MkdirAll(proofDir, 0o755); err != nil {
			fmt.Fprintf(stderr, "failed to create proof dir: %v\n", err)
			return 1
		}
		jb, _ := json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(filepath.Join(proofDir, "ANNEAL.json"), append(jb, '\n'), 0o644); err != nil {
			fmt.Fprintf(stderr, "failed to write ANNEAL.json: %v\n", err)
			return 1
		}
		if err := os.WriteFile(filepath.Join(proofDir, "ANNEAL.md"), []byte(formatAnnealMarkdown(report)), 0o644); err != nil {
			fmt.Fprintf(stderr, "failed to write ANNEAL.md: %v\n", err)
			return 1
		}
	}

	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return 0
	}

	fmt.Fprintf(stdout, "Blood Search Demo — genomics + Liquid + protein folding + annealing (%s)\n", report.Mode)
	fmt.Fprintf(stdout, "Task: %s (expected %s)\n", report.Task, report.Expected)
	if report.SandboxID != "" {
		fmt.Fprintf(stdout, "Boat compute VM: %s (noEnv=true, cleanup=%s)\n", report.SandboxID, report.Cleanup)
	}
	fmt.Fprintln(stdout, "\nRound 1 (genomics pieces -> Liquid flow -> protein-folding compute check):")
	for _, c := range report.Round1 {
		status := "DROP"
		if c.Kept {
			status = "KEEP"
		}
		fmt.Fprintf(stdout, "  [%s] %-16s  %-22s  out=%-4s  valid=%t\n", status, c.Name, c.Flow, c.Output, c.ValidShape)
	}
	fmt.Fprintln(stdout, "\nRound 2 (annealing -> narrow to simplest survivor -> consensus reads):")
	for _, c := range report.Round2 {
		fmt.Fprintf(stdout, "  [KEEP] %-20s  out=%-4s  valid=%t\n", c.Name, c.Output, c.ValidShape)
	}
	fmt.Fprintln(stdout, "\nPromotion gate:")
	fmt.Fprintf(stdout, "  winner   %-16s -> allowed=%t  reasons=%s\n", report.Winner, report.WinnerGate.Allowed, strings.Join(report.WinnerGate.Reasons, ", "))
	fmt.Fprintf(stdout, "  rejected %-16s -> allowed=%t  reasons=%s\n", report.RejectedCandidate, report.RejectedGate.Allowed, strings.Join(report.RejectedGate.Reasons, ", "))
	return 0
}
