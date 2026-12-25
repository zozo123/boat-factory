package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpAndNoArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}} {
		var out, errBuf bytes.Buffer
		code := runCLI(args, &out, &errBuf)
		if code != 0 {
			t.Fatalf("args=%v: got exit %d, stderr=%s", args, code, errBuf.String())
		}
		text := out.String()
		for _, want := range []string{
			"Boat factory is your low-maintenance, affordable BFF",
			"compute-only",
			"compute+inference",
			"gpt-6.3-astra",
			"opus-5-6",
			"zozo123/crystalfab",
			"ce48e61502e5",
			"boat factory",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("help output missing %q", want)
			}
		}
		if strings.Contains(strings.ToLower(text), "is"+"lo") {
			t.Errorf("help output must not mention forbidden term")
		}
	}
}

func TestTheory(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"theory"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("theory exit %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "10,000 grids") {
		t.Errorf("theory output missing scaling note")
	}
}

func TestSources(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"sources"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("sources exit %d: %s", code, errBuf.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 20 {
		t.Fatalf("expected 20 pinned sources, got %d", len(lines))
	}

	out.Reset()
	code = runCLI([]string{"sources", "--stage", "review", "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("sources --stage review exit %d", code)
	}
	var repos []SourceRepo
	if err := json.Unmarshal(out.Bytes(), &repos); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(repos) == 0 {
		t.Fatalf("expected review repos")
	}
	for _, r := range repos {
		if r.Stage != "review" {
			t.Errorf("unexpected stage %q", r.Stage)
		}
	}
}

func TestCrystalFabInfo(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"crystalfab"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("crystalfab exit %d: %s", code, errBuf.String())
	}
	text := out.String()
	for _, want := range []string{
		"zozo123/crystalfab",
		"ce48e61502e5e88cb57483df5eacae41c02d31fb",
		"Apache-2.0",
		"src/swfactory/boat.py",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("crystalfab output missing %q", want)
		}
	}
}

func TestPromoteGate(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		wantCode   int
		wantAllow  bool
		wantStatus string
		wantReason string
	}{
		{
			name:       "all pass",
			args:       []string{"promote", "--compute-ok", "--proof-present", "--human-ok", "--test-result", `{"tests_passed":true,"exit_code":0,"output":"385"}`},
			wantCode:   0,
			wantAllow:  true,
			wantStatus: "pass",
		},
		{
			name:       "held missing human OK",
			args:       []string{"promote", "--compute-ok", "--proof-present", "--test-result", `{"tests_passed":true,"exit_code":0,"output":"385"}`},
			wantCode:   1,
			wantAllow:  false,
			wantStatus: "pass",
			wantReason: "missing human OK",
		},
		{
			name:       "forged nonzero exit",
			args:       []string{"promote", "--compute-ok", "--proof-present", "--human-ok", "--test-result", `{"tests_passed":true,"exit_code":1,"output":"ok"}`},
			wantCode:   1,
			wantAllow:  false,
			wantStatus: "forged",
			wantReason: "forged test result",
		},
		{
			name:       "forged blank output",
			args:       []string{"promote", "--compute-ok", "--proof-present", "--human-ok", "--test-result", `{"tests_passed":true,"exit_code":0,"output":"   "}`},
			wantCode:   1,
			wantAllow:  false,
			wantStatus: "forged",
			wantReason: "forged test result",
		},
		{
			name:       "empty test result",
			args:       []string{"promote", "--compute-ok", "--proof-present", "--human-ok"},
			wantCode:   1,
			wantAllow:  false,
			wantStatus: "empty",
			wantReason: "empty test result",
		},
		{
			name:       "failed test result",
			args:       []string{"promote", "--proof-present", "--test-result", `{"tests_passed":false,"exit_code":1,"output":"wrong"}`},
			wantCode:   1,
			wantAllow:  false,
			wantStatus: "fail",
			wantReason: "failed test result",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := runCLI(tc.args, &out, &errBuf)
			if code != tc.wantCode {
				t.Fatalf("got exit %d, want %d (stderr=%s)", code, tc.wantCode, errBuf.String())
			}
			var dec GateDecision
			if err := json.Unmarshal(out.Bytes(), &dec); err != nil {
				t.Fatalf("invalid json %q: %v", out.String(), err)
			}
			if dec.Allowed != tc.wantAllow || dec.TestResult != tc.wantStatus {
				t.Fatalf("got %+v, want allowed=%v status=%s", dec, tc.wantAllow, tc.wantStatus)
			}
			if tc.wantReason != "" {
				found := false
				for _, r := range dec.Reasons {
					if r == tc.wantReason {
						found = true
					}
				}
				if !found {
					t.Errorf("reasons %v missing %q", dec.Reasons, tc.wantReason)
				}
			}
		})
	}

	// Also verify --test-result-file.
	tmp := filepath.Join(t.TempDir(), "res.json")
	if err := os.WriteFile(tmp, []byte(`{"tests_passed":true,"exit_code":0,"output":"ok"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := runCLI([]string{"promote", "--compute-ok", "--proof-present", "--human-ok", "--test-result-file", tmp}, &out, &errBuf); code != 0 {
		t.Fatalf("--test-result-file failed: code=%d stderr=%s", code, errBuf.String())
	}
}

func TestPlan(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"plan", "--grids", "10000", "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("plan exit %d: %s", code, errBuf.String())
	}
	var p GridPlan
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if p.TotalBoats != 60000 || p.TotalWriters != 20000 || p.TotalCheckers != 40000 {
		t.Fatalf("unexpected 10k grid counts: %+v", p)
	}
	if p.Mode != "plan_only_no_live_boats" || !p.HumanGateRequired {
		t.Fatalf("unexpected plan metadata: %+v", p)
	}
}

func TestModelsOfflineAndPresets(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"models"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("models exit %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "gpt-6.3-astra") || !strings.Contains(out.String(), "opus-5-6") {
		t.Errorf("models output missing defaults: %s", out.String())
	}

	p1, m1 := resolveModelPreset("codex")
	if p1 != "codex" || m1 != "gpt-6.3-astra" {
		t.Errorf("codex preset got %s/%s", p1, m1)
	}
	p2, m2 := resolveModelPreset("opus")
	if p2 != "claude-code" || m2 != "opus-5-6" {
		t.Errorf("opus preset got %s/%s", p2, m2)
	}
}

func TestRunRequiresAPIKey(t *testing.T) {
	t.Setenv("BOAT_API_KEY", "")
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"run", "--mode", "compute"}, &out, &errBuf)
	if code == 0 {
		t.Fatalf("expected non-zero exit when BOAT_API_KEY is unset")
	}
	if !strings.Contains(errBuf.String(), "BOAT_API_KEY") {
		t.Errorf("expected BOAT_API_KEY error, got %q", errBuf.String())
	}
}
