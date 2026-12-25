package cli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// fakeBoat is a stand-in for the Boat API. Compute commands run in the local shell,
// so the test exercises the real check logic without starting a Boat.
type fakeBoat struct {
	mu       sync.Mutex
	n        int
	noEnv    map[string]bool
	stopped  map[string]bool
	reply    map[string]string
	programs map[string]string
	shell    sync.Mutex
}

func newFakeBoat() *fakeBoat {
	return &fakeBoat{noEnv: map[string]bool{}, stopped: map[string]bool{}, reply: map[string]string{}, programs: map[string]string{
		"squares": fence + "python\nprint(sum(i * i for i in range(1, 11)))\n" + fence,
		"primes":  fence + "python\nprint(sum(all(n % d for d in range(2, n)) for n in range(2, 100)))\n" + fence,
	}}
}

func (f *fakeBoat) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/sandboxes", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.n++
		id := fmt.Sprintf("bx_fake%d", f.n)
		f.noEnv[id], _ = body["noEnv"].(bool)
		f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"sandbox": map[string]any{"id": id, "state": "ready"}})
	})
	mux.HandleFunc("/sandboxes/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/sandboxes/"), "/")
		id := parts[0]
		switch {
		case len(parts) == 1:
			_ = json.NewEncoder(w).Encode(map[string]any{"state": "ready"})
		case parts[1] == "prompt":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			p, _ := body["prompt"].(string)
			f.mu.Lock()
			if strings.Contains(p, "prime") {
				f.reply[id] = f.programs["primes"]
			} else {
				f.reply[id] = f.programs["squares"]
			}
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"promptId": "p-" + id})
		case parts[1] == "prompts":
			_ = json.NewEncoder(w).Encode(map[string]any{"promptRun": map[string]any{"status": "finished", "done": true, "model": "gpt-6.3-astra"}})
		case parts[1] == "events":
			f.mu.Lock()
			reply := f.reply[id]
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"events": []any{
				map[string]any{"type": "prompt", "timestamp": 1, "data": map[string]any{"prompt": "x"}},
				map[string]any{"type": "response", "timestamp": 2, "data": map[string]any{"content": reply, "is_reverted": false}},
			}, "pageInfo": map[string]any{"hasMore": false}})
		case parts[1] == "commands":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			cmd, _ := body["command"].(string)
			f.mu.Lock()
			noEnv := f.noEnv[id]
			f.mu.Unlock()
			if !noEnv {
				http.Error(w, "model-written code must not run on the inference Boat", 500)
				return
			}
			if cmd == credCheck {
				_ = json.NewEncoder(w).Encode(map[string]any{"stdout": "no-credentials\n", "exitCode": 0})
				return
			}
			f.shell.Lock() // the fake shares one /tmp, unlike separate real Boats
			out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
			f.shell.Unlock()
			code := 0
			if err != nil {
				code = 1
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"stdout": string(out), "exitCode": code})
		case parts[1] == "stop":
			f.mu.Lock()
			f.stopped[id] = true
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		}
	})
	return mux
}

func (f *fakeBoat) allStopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id := range f.noEnv {
		if !f.stopped[id] {
			return false
		}
	}
	return true
}

func startFake(t *testing.T) *fakeBoat {
	f := newFakeBoat()
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	t.Setenv("BOAT_BASE_URL", srv.URL)
	t.Setenv("BOAT_API_KEY", "test-key")
	return f
}

func TestExtractProgram(t *testing.T) {
	reply := "here\n" + fence + "python\nprint(1)\n" + fence + "\n"
	if got := extractProgram(reply); got != "print(1)" {
		t.Fatalf("got %q", got)
	}
	if got := extractProgram(""); got != "" {
		t.Fatalf("empty reply gave %q", got)
	}
	if got := extractProgram("print(2)"); got != "print(2)" {
		t.Fatalf("bare reply gave %q", got)
	}
	cmd := checkCommand("print(1)")
	if !strings.Contains(cmd, base64.StdEncoding.EncodeToString([]byte("print(1)"))) {
		t.Fatalf("program not base64 encoded: %s", cmd)
	}
}

func TestFinalClosedLoopWithFakeBoat(t *testing.T) {
	f := startFake(t)
	var out, errBuf bytes.Buffer
	if code := Run([]string{"final", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("final exit %d: %s\n%s", code, errBuf.String(), out.String())
	}
	var rec FinalRecord
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.Cases) != 3 || !rec.Passed {
		t.Fatalf("unexpected final record: %+v", rec)
	}
	if rec.Cases[0].Compute.Stdout != "385" || rec.Cases[1].Compute.Stdout != "25" {
		t.Fatalf("unexpected outputs: %q %q", rec.Cases[0].Compute.Stdout, rec.Cases[1].Compute.Stdout)
	}
	if rec.Cases[0].Decision != "held" || rec.Cases[2].Decision != "rejected" {
		t.Fatalf("gate decisions: %s %s", rec.Cases[0].Decision, rec.Cases[2].Decision)
	}
	if len(rec.Created) != 5 || len(rec.NotStopped) != 0 || !f.allStopped() {
		t.Fatalf("boats created=%v not stopped=%v", rec.Created, rec.NotStopped)
	}
	for _, c := range rec.Cases {
		if c.Compute.SandboxID != "" && !c.Compute.NoEnv {
			t.Fatalf("compute Boat was not noEnv")
		}
	}
}

func TestGridWithFakeBoat(t *testing.T) {
	f := startFake(t)
	var out, errBuf bytes.Buffer
	if code := Run([]string{"grid", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("grid exit %d: %s\n%s", code, errBuf.String(), out.String())
	}
	var rec GridRecord
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.Nodes) != 6 || !rec.Passed {
		t.Fatalf("unexpected grid: %+v", rec)
	}
	want := map[string]string{"A1": "wrote the program", "A2": "held", "A3": "held", "B1": "wrote the program", "B2": "held", "B3": "rejected"}
	for _, n := range rec.Nodes {
		if want[n.Node] != n.Decision {
			t.Errorf("%s: got %s want %s", n.Node, n.Decision, want[n.Node])
		}
	}
	if len(rec.Created) != 6 || !f.allStopped() {
		t.Fatalf("grid boats created=%v stopped=%v", rec.Created, rec.Stopped)
	}
}

func TestStressDemoAndNoPythonFallback(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"stress"}, &out, &errBuf); code != 0 {
		t.Fatalf("stress exit %d: %s", code, out.String())
	}
	out.Reset()
	if code := Run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo exit %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), Tagline) {
		t.Fatalf("demo missing tagline")
	}
	out.Reset()
	if code := Run(nil, &out, &errBuf); code != 0 {
		t.Fatal("center failed")
	}
	if strings.Contains(strings.ToLower(out.String()), "python3") || strings.Contains(out.String(), "factory/") {
		t.Fatalf("command center still mentions Python")
	}
	t.Setenv("BOAT_API_KEY", "")
	for _, cmd := range []string{"final", "grid"} {
		out.Reset()
		if code := Run([]string{cmd}, &out, &errBuf); code == 0 {
			t.Fatalf("%s should fail without BOAT_API_KEY", cmd)
		}
	}
}
