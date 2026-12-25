package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"sync"
)

// Grid of Boat ensembles. An ensemble is a small group of Boats working on one task.
// A grid is several ensembles laid out in rows and columns: 2 rows by 3 columns.
// Column 1 is compute+inference and writes the program. Columns 2 and 3 are
// compute-only (noEnv=true) and check it.

type gridEnsemble struct {
	Name   string
	Row    int
	Task   loopTask
	Checks []string
}

var gridEnsembles = []gridEnsemble{
	{"A", 1, loopTasks[0], []string{"385", "385"}},
	{"B", 2, loopTasks[1], []string{"25", "999"}},
}

type GridNode struct {
	Node          string           `json:"node"`
	Ensemble      string           `json:"ensemble"`
	Row           int              `json:"row"`
	Col           int              `json:"col"`
	Kind          string           `json:"kind"`
	NoEnv         bool             `json:"noEnv"`
	Task          string           `json:"task"`
	Expected      string           `json:"expected"`
	WrongExpected bool             `json:"wrong_expected"`
	Inference     *InferenceRecord `json:"inference,omitempty"`
	Compute       *ComputeRecord   `json:"compute,omitempty"`
	Program       string           `json:"program,omitempty"`
	Gate          *GateDecision    `json:"gate"`
	Decision      string           `json:"decision"`
	OK            bool             `json:"ok"`
}

type GridRecord struct {
	Command          string     `json:"command"`
	Mode             string     `json:"mode"`
	StartedAt        string     `json:"started_at"`
	WrittenAt        string     `json:"written_at"`
	FactoryCommit    string     `json:"factory_commit"`
	WorkingTreeClean bool       `json:"working_tree_clean"`
	EngineCommit     string     `json:"engine_commit"`
	Layout           string     `json:"layout"`
	HumanOK          bool       `json:"human_ok"`
	ProofPresent     bool       `json:"proof_present"`
	Nodes            []GridNode `json:"nodes"`
	Created          []string   `json:"sandboxes_created"`
	Stopped          []string   `json:"sandboxes_stopped"`
	NotStopped       []string   `json:"sandboxes_not_stopped"`
	NotExecuted      []string   `json:"not_executed"`
	Passed           bool       `json:"passed"`
}

func runGrid(client *BoatClient, provider, model string, ttl int) GridRecord {
	commit, clean := gitState()
	rec := GridRecord{
		Command: "blood grid", Mode: "live", StartedAt: nowUTC(), FactoryCommit: commit,
		WorkingTreeClean: clean, EngineCommit: engineCommit(),
		Layout:      "2 rows by 3 columns; each row is one ensemble; column 1 compute+inference, columns 2 and 3 compute",
		NotExecuted: []string{},
	}
	t := &boatTracker{client: client, ttl: ttl}
	defer t.stopLeftovers()

	rows := make([][]GridNode, len(gridEnsembles))
	var wg sync.WaitGroup
	for i, ens := range gridEnsembles {
		wg.Add(1)
		go func(i int, ens gridEnsemble) {
			defer wg.Done()
			inf := askModel(t, ens.Task.Task, provider, model)
			nodes := []GridNode{{
				Node: fmt.Sprintf("%s1", ens.Name), Ensemble: ens.Name, Row: ens.Row, Col: 1,
				Kind: "compute+inference", NoEnv: false, Task: ens.Task.Task, Expected: ens.Task.Answer,
				Inference: &inf, Program: inf.Program,
			}}
			checks := make([]ComputeRecord, len(ens.Checks))
			var cw sync.WaitGroup
			for j, expected := range ens.Checks {
				cw.Add(1)
				go func(j int, expected string) {
					defer cw.Done()
					checks[j] = checkOnCompute(t, inf.Program, expected)
				}(j, expected)
			}
			cw.Wait()
			for j, expected := range ens.Checks {
				c := checks[j]
				nodes = append(nodes, GridNode{
					Node: fmt.Sprintf("%s%d", ens.Name, j+2), Ensemble: ens.Name, Row: ens.Row, Col: j + 2,
					Kind: "compute", NoEnv: true, Task: ens.Task.Task, Expected: expected,
					WrongExpected: expected != ens.Task.Answer, Compute: &c, Program: inf.Program,
				})
			}
			rows[i] = nodes
		}(i, ens)
	}
	wg.Wait()
	t.stopLeftovers()

	proof := true
	for _, row := range rows {
		for _, n := range row {
			rec.Nodes = append(rec.Nodes, n)
			if n.Kind == "compute" && (n.Compute == nil || !n.Compute.Executed) {
				proof = false
			}
		}
	}
	rec.ProofPresent = proof
	rec.Passed = true
	for i := range rec.Nodes {
		n := &rec.Nodes[i]
		if n.Kind != "compute" {
			if n.Program != "" {
				n.Decision = "wrote the program"
				n.OK = true
			} else {
				n.Decision = "no program"
			}
		} else {
			g := DecidePromotion(n.Compute.ComputeOK, proof, false, n.Compute.TestResult)
			n.Gate = &g
			switch {
			case g.Allowed:
				n.Decision = "promoted"
			case n.WrongExpected:
				n.Decision = "rejected"
			default:
				n.Decision = "held"
			}
			if n.WrongExpected {
				n.OK = n.Compute.Executed && !n.Compute.ComputeOK && !g.Allowed && contains(g.Reasons, "failed compute check")
			} else {
				n.OK = n.Compute.ComputeOK && !g.Allowed && contains(g.Reasons, "missing human OK") && !contains(g.Reasons, "failed compute check")
			}
		}
		if !n.OK {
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

func formatGridMarkdown(r GridRecord) string {
	var b strings.Builder
	b.WriteString("# Grid of Boat ensembles proof\n\n")
	fmt.Fprintf(&b, "- Command: `%s` (Go, no Python on this machine)\n- Layout: %s\n- Started at: %s\n- Written at: %s\n- Factory commit: %s\n- Working tree clean at run: %t\n- CrystalFab pin: `%s`\n- Human OK: %t\n- Proof present: %t\n- Passed: %t\n\n",
		r.Command, r.Layout, r.StartedAt, r.WrittenAt, r.FactoryCommit, r.WorkingTreeClean, r.EngineCommit, r.HumanOK, r.ProofPresent, r.Passed)
	b.WriteString("| Node | Kind | Boat | Output | Expected | Gate |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, n := range r.Nodes {
		id, out := "", ""
		if n.Inference != nil {
			id = n.Inference.SandboxID
			out = "wrote `" + strings.ReplaceAll(n.Program, "\n", " ") + "`"
			if n.Program == "" {
				out = "no program"
			}
		}
		if n.Compute != nil {
			id = n.Compute.SandboxID
			out = "`" + n.Compute.Stdout + "`"
		}
		gate := n.Decision
		if n.Gate != nil {
			gate += ": " + reasonsText(*n.Gate)
		}
		fmt.Fprintf(&b, "| %s, ensemble %s | %s | `%s` | %s | %s | %s |\n", n.Node, n.Ensemble, n.Kind, id, out, n.Expected, gate)
	}
	fmt.Fprintf(&b, "\n## Boats\n\nOnly Boats created by this run were stopped.\n\n- Created: %s\n- Stopped: %s\n- Created but not stopped: %s\n", listOrNone(r.Created), listOrNone(r.Stopped), listOrNone(r.NotStopped))
	return b.String()
}

func printGrid(w io.Writer, r GridRecord) {
	fmt.Fprintln(w, "Grid of Boat ensembles (blood grid): 2 rows by 3 columns, each row is one ensemble")
	fmt.Fprintln(w, "")
	for _, n := range r.Nodes {
		if n.Kind == "compute+inference" {
			id := ""
			if n.Inference != nil {
				id = n.Inference.SandboxID
			}
			fmt.Fprintf(w, "%s  compute+inference  %s  %s: %s\n", n.Node, id, n.Decision, strings.ReplaceAll(n.Program, "\n", " "))
			continue
		}
		gate := ""
		if n.Gate != nil {
			gate = reasonsText(*n.Gate)
		}
		fmt.Fprintf(w, "%s  compute            %s  output %s  expected %s  -> %s (%s)\n", n.Node, n.Compute.SandboxID, n.Compute.Stdout, n.Expected, n.Decision, gate)
	}
	fmt.Fprintf(w, "\nBoats created: %d, stopped: %d, not stopped: %d\n", len(r.Created), len(r.Stopped), len(r.NotStopped))
	fmt.Fprintf(w, "Result: %s\n", passWord(r.Passed))
}

func cmdGrid(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("grid", flag.ContinueOnError)
	fs.SetOutput(stderr)
	model := fs.String("model", "codex", "writer model: codex (gpt-6.3-astra) or opus (opus-5-6)")
	write := fs.Bool("write-proof", false, "write proof/GRID.md and proof/GRID.json")
	asJSON := fs.Bool("json", false, "output JSON")
	ttl := fs.Int("ttl", 900, "Boat TTL in seconds")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	client, err := newBoatClientFromEnv()
	if err != nil {
		fmt.Fprintf(stderr, "blood grid needs live Boats: %v\n", err)
		return 1
	}
	provider, m := resolveModelPreset(*model)
	rec := runGrid(client, provider, m, *ttl)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rec)
	} else {
		printGrid(stdout, rec)
	}
	if code := writeProofFiles(*write, "GRID", formatGridMarkdown(rec), rec, stdout, stderr); code != 0 {
		return code
	}
	if rec.Passed {
		return 0
	}
	return 1
}
