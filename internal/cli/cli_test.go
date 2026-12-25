package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandCenterAndHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"center"}, {"help"}, {"--help"}} {
		var out, errBuf bytes.Buffer
		code := Run(args, &out, &errBuf)
		if code != 0 {
			t.Fatalf("args=%v: got exit %d, stderr=%s", args, code, errBuf.String())
		}
		text := out.String()
		for _, want := range []string{
			"BLOOD // BOAT FACTORY",
			"COMMAND CENTER",
			"Boat factory is your low-maintenance, affordable BFF",
			"compute-only",
			"compute+inference",
			"gpt-6.3-astra",
			"opus-5-6",
			"zozo123/crystalfab",
			"ce48e61502e5",
			"rules -> split -> build -> review -> ship",
			"blood anneal",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("command center missing %q", want)
			}
		}
		if strings.Contains(strings.ToLower(text), "is"+"lo") {
			t.Errorf("command center output must not mention forbidden term")
		}
	}
}

func TestInsights(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"insights"}, &out, &errBuf); code != 0 {
		t.Fatalf("insights exit %d: %s", code, errBuf.String())
	}
	text := out.String()
	for _, repo := range []string{
		"openai/openai-cookbook",
		"openai/plugins",
		"openai/symphony",
		"openai/openai-agents-python",
		"openai/openai-agents-js",
		"openai/codex",
		"openai/codex-universal",
		"openai/codex-security",
		"openai/openai-cua-sample-app",
		"openai/codex-action",
	} {
		if !strings.Contains(text, repo) {
			t.Errorf("insights missing %s", repo)
		}
	}
}

func TestTheory(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"theory"}, &out, &errBuf); code != 0 {
		t.Fatalf("theory exit %d: %s", code, errBuf.String())
	}
	text := out.String()
	for _, want := range []string{"10,000 grids", "Genomics", "Liquid", "Protein folding", "Annealing"} {
		if !strings.Contains(text, want) {
			t.Errorf("theory missing %q", want)
		}
	}
}

func TestCheckPasses(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"check", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("check failed: code=%d stdout=%s stderr=%s", code, out.String(), errBuf.String())
	}
	var report CheckReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid check json: %v", err)
	}
	if !report.Passed || len(report.Checks) != 5 {
		t.Fatalf("unexpected check report: %+v", report)
	}
}

func TestAnnealDemoOffline(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"anneal", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("anneal failed: code=%d stderr=%s", code, errBuf.String())
	}
	var report AnnealReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid anneal json: %v", err)
	}
	if report.Mode != "local-compute" {
		t.Fatalf("expected local-compute mode, got %s", report.Mode)
	}
	if len(report.Round1) != 4 || len(report.Round2) != 2 {
		t.Fatalf("unexpected round counts: r1=%d r2=%d", len(report.Round1), len(report.Round2))
	}
	if report.Winner != "formula_exact" {
		t.Fatalf("expected winner formula_exact, got %q", report.Winner)
	}
	if report.WinnerGate.Allowed {
		t.Fatalf("winner must be held without human OK")
	}
	if len(report.WinnerGate.Reasons) != 1 || report.WinnerGate.Reasons[0] != "missing human OK" {
		t.Fatalf("unexpected winner gate reasons: %v", report.WinnerGate.Reasons)
	}
	if report.RejectedGate.Allowed {
		t.Fatalf("rejected candidate must not be allowed")
	}
}

func TestSourcesAndProof(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"sources"}, &out, &errBuf); code != 0 {
		t.Fatalf("sources exit %d", code)
	}
	if got := len(strings.Split(strings.TrimSpace(out.String()), "\n")); got != 20 {
		t.Fatalf("expected 20 sources, got %d", got)
	}

	out.Reset()
	if code := Run([]string{"proof"}, &out, &errBuf); code != 0 {
		t.Fatalf("proof exit %d: %s", code, errBuf.String())
	}
	if strings.TrimSpace(out.String()) == "" {
		t.Fatalf("expected non-empty proof output")
	}
}

func TestCrystalFabAndPlanAndPromote(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"crystalfab"}, &out, &errBuf); code != 0 {
		t.Fatalf("crystalfab exit %d", code)
	}
	if !strings.Contains(out.String(), "ce48e61502e5e88cb57483df5eacae41c02d31fb") {
		t.Fatalf("crystalfab missing pinned commit")
	}

	out.Reset()
	if code := Run([]string{"plan", "--grids", "10000", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("plan exit %d", code)
	}
	var p GridPlan
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatalf("invalid plan json: %v", err)
	}
	if p.TotalBoats != 60000 || p.Mode != "plan_only_no_live_boats" {
		t.Fatalf("unexpected plan: %+v", p)
	}

	tmp := filepath.Join(t.TempDir(), "res.json")
	if err := os.WriteFile(tmp, []byte(`{"tests_passed":true,"exit_code":0,"output":"ok"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := Run([]string{"promote", "--compute-ok", "--proof-present", "--human-ok", "--test-result-file", tmp}, &out, &errBuf); code != 0 {
		t.Fatalf("promote failed: code=%d stderr=%s", code, errBuf.String())
	}
}

func TestModelsAndRunRequiresAPIKey(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"models"}, &out, &errBuf); code != 0 {
		t.Fatalf("models exit %d", code)
	}
	if !strings.Contains(out.String(), "gpt-6.3-astra") || !strings.Contains(out.String(), "opus-5-6") {
		t.Fatalf("models missing defaults")
	}

	t.Setenv("BOAT_API_KEY", "")
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"run", "--mode", "compute"}, &out, &errBuf); code == 0 {
		t.Fatalf("expected non-zero exit when BOAT_API_KEY is unset")
	}
}
