package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	boatfactory "github.com/zozo123/boat-factory"
)

const tagline = "Boat factory is your low-maintenance, affordable BFF"

const asciiLogo = `                    \   |   /
                     .-'-.
                 ---(  *  )---        good morning from the
                     '-.-'            boat factory
                    /   |   \
            |
            |\
            | \
            |  \
            |   \
     _______|____\___
     \   boat factory  /
      \_______________/
   ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~
  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~`

type SourceRepo struct {
	N           int    `json:"n"`
	Stage       string `json:"stage"`
	FullName    string `json:"full_name"`
	HTMLURL     string `json:"html_url"`
	Commit      string `json:"commit"`
	LicenseSPDX string `json:"license_spdx"`
	Role        string `json:"role"`
}

type SourcesLock struct {
	Repos []SourceRepo `json:"repos"`
}

type EngineLock struct {
	Name        string `json:"name"`
	FullName    string `json:"full_name"`
	HTMLURL     string `json:"html_url"`
	Commit      string `json:"commit"`
	CommitDate  string `json:"commit_date"`
	LicenseSPDX string `json:"license_spdx"`
	Role        string `json:"role"`
	BoatAdapter string `json:"boat_adapter"`
	DemoCommand string `json:"demo_command"`
}

func loadSourcesLock() (SourcesLock, error) {
	var lock SourcesLock
	err := json.Unmarshal(boatfactory.SourcesLockJSON, &lock)
	return lock, err
}

func loadEngineLock() (EngineLock, error) {
	var pin EngineLock
	err := json.Unmarshal(boatfactory.EngineLockJSON, &pin)
	return pin, err
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "theory":
		fmt.Fprint(stdout, boatfactory.TheoryMD)
		return 0
	case "sources":
		return cmdSources(rest, stdout, stderr)
	case "crystalfab", "engine":
		return cmdCrystalFab(rest, stdout, stderr)
	case "promote":
		return cmdPromote(rest, stdout, stderr)
	case "plan":
		return cmdPlan(rest, stdout, stderr)
	case "models":
		return cmdModels(rest, stdout, stderr)
	case "run":
		return cmdRun(rest, stdout, stderr)
	case "demo", "proof", "stress", "final", "grid":
		return cmdPythonFactory(cmd, rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	pin, _ := loadEngineLock()
	shortPin := pin.Commit
	if len(shortPin) > 12 {
		shortPin = shortPin[:12]
	}
	fmt.Fprintf(w, "%s\n\n", asciiLogo)
	fmt.Fprintf(w, "boat-factory — %s\n\n", tagline)
	fmt.Fprintln(w, "What it offers:")
	fmt.Fprintln(w, "  A self-contained software factory built on Boat cloud Linux VMs (boat.dev).")
	fmt.Fprintln(w, "  One Boat writes a program, separate compute Boats check it, and a person")
	fmt.Fprintln(w, "  decides whether it moves forward. Affordable for indie developers and companies.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Two Boat node kinds:")
	fmt.Fprintln(w, "  compute-only       noEnv=true, no model credentials; runs code and checks output")
	fmt.Fprintln(w, "  compute+inference  noEnv=false, runs models through Boat's prompt API")
	fmt.Fprintf(w, "                     defaults: latest Codex (%s) and Opus 5.6 (%s)\n\n", defaultCodexModel, defaultOpusModel)
	fmt.Fprintf(w, "Default engine:\n  CrystalFab (%s @ %s, %s)\n\n", pin.FullName, shortPin, pin.LicenseSPDX)
	fmt.Fprintln(w, "Built-in commands (standalone binary, no Python needed):")
	fmt.Fprintln(w, "  help          Show this overview and command list")
	fmt.Fprintln(w, "  theory        Print the short theory and scaling model")
	fmt.Fprintln(w, "  sources       List the 20 pinned source repos (--stage, --json)")
	fmt.Fprintln(w, "  crystalfab    Show the pinned CrystalFab repo, or 'crystalfab install' to clone it")
	fmt.Fprintln(w, "  models        Show default inference models (--live checks Boat's live catalog)")
	fmt.Fprintln(w, "  plan          Show an ensemble grid plan (--grids, --rows, --cols, --json)")
	fmt.Fprintln(w, "  promote       Run the promotion gate (exits 0 if allowed, 1 if rejected)")
	fmt.Fprintln(w, "  run           Run one live Boat node (--mode compute|inference, needs BOAT_API_KEY)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Wrapped Python factory commands (requires python3 and repo factory/):")
	fmt.Fprintln(w, "  demo          Run CrystalFab replay and Boat modes (--mode auto|local|boat-only|inference|all)")
	fmt.Fprintln(w, "  final         Closed loop: inference Boat writes, compute Boat checks, gate decides")
	fmt.Fprintln(w, "  grid          Live 2x3 grid of Boat ensembles")
	fmt.Fprintln(w, "  stress        Repeat modes, run compute Boats, and verify rejection cases")
	fmt.Fprintln(w, "  proof         Print the last recorded demo proof")
}

func cmdSources(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sources", flag.ContinueOnError)
	fs.SetOutput(stderr)
	stage := fs.String("stage", "", "filter by stage (rules, split, build, isolated_test, review, ship)")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	lock, err := loadSourcesLock()
	if err != nil {
		fmt.Fprintf(stderr, "failed to load sources lock: %v\n", err)
		return 1
	}
	filtered := make([]SourceRepo, 0, len(lock.Repos))
	for _, r := range lock.Repos {
		if *stage != "" && !strings.EqualFold(r.Stage, *stage) {
			continue
		}
		filtered = append(filtered, r)
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(filtered)
		return 0
	}
	for _, r := range filtered {
		short := r.Commit
		if len(short) > 12 {
			short = short[:12]
		}
		fmt.Fprintf(stdout, "%02d  %-14s  %-32s  %s  %s\n", r.N, r.Stage, r.FullName, short, r.LicenseSPDX)
	}
	return 0
}

func cmdCrystalFab(args []string, stdout, stderr io.Writer) int {
	pin, err := loadEngineLock()
	if err != nil {
		fmt.Fprintf(stderr, "failed to load engine lock: %v\n", err)
		return 1
	}
	action := "info"
	asJSON := false
	dir := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "info":
			action = "info"
		case "install":
			action = "install"
		case "--json":
			asJSON = true
		case "--dir":
			if i+1 < len(args) {
				i++
				dir = args[i]
			}
		default:
			fmt.Fprintf(stderr, "unknown crystalfab option %q (use: info, install, --json, --dir <path>)\n", args[i])
			return 2
		}
	}
	if action == "info" {
		if asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(pin)
			return 0
		}
		fmt.Fprintf(stdout, "CrystalFab (default engine)\n")
		fmt.Fprintf(stdout, "  repo:         %s (%s)\n", pin.FullName, pin.HTMLURL)
		fmt.Fprintf(stdout, "  pinned:       %s (%s)\n", pin.Commit, pin.CommitDate)
		fmt.Fprintf(stdout, "  license:      %s\n", pin.LicenseSPDX)
		fmt.Fprintf(stdout, "  boat adapter: %s\n", pin.BoatAdapter)
		fmt.Fprintf(stdout, "  demo command: %s\n", pin.DemoCommand)
		fmt.Fprintf(stdout, "  role:         %s\n", pin.Role)
		fmt.Fprintf(stdout, "\nRun 'boat-factory crystalfab install' to clone this exact commit locally.\n")
		return 0
	}

	if dir == "" {
		dir = filepath.Join(".cache", "crystalfab")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			fmt.Fprintf(stderr, "mkdir failed: %v\n", err)
			return 1
		}
		if err := runCmd(stdout, stderr, "", "git", "clone", pin.HTMLURL+".git", dir); err != nil {
			fmt.Fprintf(stderr, "git clone failed: %v\n", err)
			return 1
		}
	}
	if err := runCmd(stdout, stderr, dir, "git", "checkout", "--quiet", pin.Commit); err != nil {
		if err := runCmd(stdout, stderr, dir, "git", "fetch", "--quiet", "origin"); err != nil {
			fmt.Fprintf(stderr, "git fetch failed: %v\n", err)
			return 1
		}
		if err := runCmd(stdout, stderr, dir, "git", "checkout", "--quiet", pin.Commit); err != nil {
			fmt.Fprintf(stderr, "git checkout %s failed: %v\n", pin.Commit, err)
			return 1
		}
	}
	fmt.Fprintf(stdout, "crystalfab %s ready at %s\n", pin.Commit, dir)
	return 0
}

func cmdPromote(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("promote", flag.ContinueOnError)
	fs.SetOutput(stderr)
	computeOK := fs.Bool("compute-ok", false, "the compute check passed")
	proofPresent := fs.Bool("proof-present", false, "a proof is present")
	humanOK := fs.Bool("human-ok", false, "a human approved")
	testResultStr := fs.String("test-result", "", "test result as JSON")
	testResultFile := fs.String("test-result-file", "", "path to JSON file holding the test result")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var testResult any
	rawText := *testResultStr
	if *testResultFile != "" {
		b, err := os.ReadFile(*testResultFile)
		if err != nil {
			fmt.Fprintf(stderr, "failed to read test-result-file: %v\n", err)
			return 1
		}
		rawText = string(b)
	}
	if rawText != "" {
		var parsed any
		if err := json.Unmarshal([]byte(rawText), &parsed); err != nil {
			testResult = rawText
		} else {
			testResult = parsed
		}
	}

	decision := decidePromotion(*computeOK, *proofPresent, *humanOK, testResult)
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(decision)
	if decision.Allowed {
		return 0
	}
	return 1
}

type GridPlan struct {
	Mode              string   `json:"mode"`
	Grids             int      `json:"grids"`
	RowsPerGrid       int      `json:"rows_per_grid"`
	ColsPerGrid       int      `json:"cols_per_grid"`
	WritersPerGrid    int      `json:"writers_per_grid"`
	CheckersPerGrid   int      `json:"checkers_per_grid"`
	BoatsPerGrid      int      `json:"boats_per_grid"`
	TotalWriters      int      `json:"total_writers"`
	TotalCheckers     int      `json:"total_checkers"`
	TotalBoats        int      `json:"total_boats"`
	WriterModels      []string `json:"writer_models"`
	HumanGateRequired bool     `json:"human_gate_required"`
}

func cmdPlan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	grids := fs.Int("grids", 1, "number of grids to plan (e.g. 1 or 10000)")
	rows := fs.Int("rows", 2, "ensembles (rows) per grid")
	cols := fs.Int("cols", 3, "nodes (columns) per ensemble: 1 compute+inference writer + (cols-1) compute checkers")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *grids < 1 || *rows < 1 || *cols < 2 {
		fmt.Fprintln(stderr, "invalid plan: grids >= 1, rows >= 1, and cols >= 2 are required")
		return 2
	}

	writersPerGrid := *rows
	checkersPerGrid := *rows * (*cols - 1)
	boatsPerGrid := *rows * *cols
	plan := GridPlan{
		Mode:              "plan_only_no_live_boats",
		Grids:             *grids,
		RowsPerGrid:       *rows,
		ColsPerGrid:       *cols,
		WritersPerGrid:    writersPerGrid,
		CheckersPerGrid:   checkersPerGrid,
		BoatsPerGrid:      boatsPerGrid,
		TotalWriters:      *grids * writersPerGrid,
		TotalCheckers:     *grids * checkersPerGrid,
		TotalBoats:        *grids * boatsPerGrid,
		WriterModels:      []string{defaultCodexProvider + "/" + defaultCodexModel, defaultOpusProvider + "/" + defaultOpusModel},
		HumanGateRequired: true,
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(plan)
		return 0
	}

	fmt.Fprintf(stdout, "Boat factory grid plan (plan only — no live Boats started)\n")
	fmt.Fprintf(stdout, "  grids:        %d\n", plan.Grids)
	fmt.Fprintf(stdout, "  grid shape:   %d rows x %d cols (%d Boats per grid)\n", plan.RowsPerGrid, plan.ColsPerGrid, plan.BoatsPerGrid)
	fmt.Fprintf(stdout, "  per ensemble: 1 compute+inference writer + %d compute-only checkers\n", plan.ColsPerGrid-1)
	fmt.Fprintf(stdout, "  total Boats:  %d (%d compute+inference, %d compute-only)\n", plan.TotalBoats, plan.TotalWriters, plan.TotalCheckers)
	fmt.Fprintf(stdout, "  models:       %s\n", strings.Join(plan.WriterModels, ", "))
	fmt.Fprintf(stdout, "  gate:         every ensemble still requires compute check, proof, tests, and human OK\n")
	return 0
}

func cmdModels(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("models", flag.ContinueOnError)
	fs.SetOutput(stderr)
	live := fs.Bool("live", false, "query Boat's live provider-models catalog")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fmt.Fprintln(stdout, "Configured Boat inference models:")
	fmt.Fprintf(stdout, "  codex       provider=%-11s  model=%s  (latest Codex)\n", defaultCodexProvider, defaultCodexModel)
	fmt.Fprintf(stdout, "  opus        provider=%-11s  model=%s       (Opus 5.6)\n", defaultOpusProvider, defaultOpusModel)
	if !*live {
		fmt.Fprintln(stdout, "\nPass --live to check Boat's live catalog.")
		return 0
	}
	cat, err := fetchLiveCatalog("")
	if err != nil {
		fmt.Fprintf(stderr, "live catalog check failed: %v\n", err)
		return 1
	}
	check := func(provider, modelID string) string {
		for _, m := range cat[provider] {
			if m.ID == modelID {
				return fmt.Sprintf("available (%s)", m.Label)
			}
		}
		return "not listed"
	}
	fmt.Fprintln(stdout, "\nLive Boat catalog check:")
	fmt.Fprintf(stdout, "  %s / %s -> %s\n", defaultCodexProvider, defaultCodexModel, check(defaultCodexProvider, defaultCodexModel))
	fmt.Fprintf(stdout, "  %s / %s -> %s\n", defaultOpusProvider, defaultOpusModel, check(defaultOpusProvider, defaultOpusModel))
	return 0
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mode := fs.String("mode", "compute", "Boat node mode: compute or inference")
	modelPreset := fs.String("model", "codex", "for inference mode: codex, opus, or provider/model")
	cmdStr := fs.String("cmd", "python3 -c 'print(sum(i*i for i in range(1,11)))'", "for compute mode: shell command to run")
	promptText := fs.String("prompt", "Reply with just the number 385.", "for inference mode: prompt to send")
	ttl := fs.Int("ttl", 600, "sandbox TTL in seconds")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *mode != "compute" && *mode != "inference" {
		fmt.Fprintf(stderr, "invalid --mode %q: use compute or inference\n", *mode)
		return 2
	}

	client, err := newBoatClientFromEnv()
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}

	noEnv := *mode == "compute"
	sid, err := client.CreateSandbox(noEnv, *ttl)
	if err != nil {
		fmt.Fprintf(stderr, "create sandbox failed: %v\n", err)
		return 1
	}
	stopped := false
	defer func() {
		if !stopped {
			_ = client.Stop(sid)
		}
	}()

	if err := client.WaitReady(sid, 180*time.Second); err != nil {
		fmt.Fprintf(stderr, "sandbox not ready: %v\n", err)
		return 1
	}

	if *mode == "compute" {
		res, err := client.RunCommand(sid, *cmdStr, 60)
		stopErr := client.Stop(sid)
		stopped = true
		if err != nil {
			fmt.Fprintf(stderr, "compute command failed: %v\n", err)
			return 1
		}
		out := map[string]any{
			"mode":       "compute-only",
			"noEnv":      true,
			"sandbox_id": sid,
			"command":    *cmdStr,
			"stdout":     strings.TrimSpace(fmt.Sprint(res["stdout"])),
			"stderr":     strings.TrimSpace(fmt.Sprint(res["stderr"])),
			"exit_code":  res["exitCode"],
			"cleanup":    cleanupStatus(stopErr),
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return 0
	}

	provider, model := resolveModelPreset(*modelPreset)
	queued, err := client.Prompt(sid, provider, model, *promptText)
	if err != nil {
		_ = client.Stop(sid)
		stopped = true
		fmt.Fprintf(stderr, "prompt failed: %v\n", err)
		return 1
	}
	pid, _ := queued["promptId"].(string)
	if pid == "" {
		if pr, ok := queued["promptRun"].(map[string]any); ok {
			pid, _ = pr["id"].(string)
		}
	}
	doneRun, err := client.WaitPrompt(sid, pid, 240*time.Second)
	stopErr := client.Stop(sid)
	stopped = true
	if err != nil {
		fmt.Fprintf(stderr, "prompt wait failed: %v\n", err)
		return 1
	}
	actualModel, _ := doneRun["model"].(string)
	if actualModel == "" {
		actualModel, _ = queued["model"].(string)
	}
	out := map[string]any{
		"mode":               "compute+inference",
		"noEnv":              false,
		"sandbox_id":         sid,
		"requested_provider": provider,
		"requested_model":    model,
		"actual_model":       actualModel,
		"prompt_id":          pid,
		"status":             doneRun["status"],
		"cleanup":            cleanupStatus(stopErr),
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
	if status, _ := doneRun["status"].(string); status != "finished" && status != "completed" {
		return 1
	}
	return 0
}

func cleanupStatus(err error) string {
	if err != nil {
		return "stop_failed: " + err.Error()
	}
	return "stopped"
}

func findRepoRoot() (string, error) {
	if env := strings.TrimSpace(os.Getenv("BOAT_FACTORY_HOME")); env != "" {
		if _, err := os.Stat(filepath.Join(env, "factory", "cli.py")); err == nil {
			return env, nil
		}
	}
	candidates := make([]string, 0, 6)
	if wd, err := os.Getwd(); err == nil {
		for d := wd; ; d = filepath.Dir(d) {
			candidates = append(candidates, d)
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates, exeDir, filepath.Dir(exeDir))
	}
	for _, dir := range candidates {
		if _, err := os.Stat(filepath.Join(dir, "factory", "cli.py")); err == nil {
			return dir, nil
		}
	}
	return "", errors.New("could not find the repository's factory/ package; run from the boat-factory repo or set BOAT_FACTORY_HOME")
}

func cmdPythonFactory(cmd string, args []string, stdout, stderr io.Writer) int {
	py, err := exec.LookPath("python3")
	if err != nil {
		fmt.Fprintf(stderr, "command %q requires python3 on PATH\n", cmd)
		return 1
	}
	root, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(stderr, "command %q requires the Python factory: %v\n", cmd, err)
		return 1
	}
	fullArgs := append([]string{"-m", "factory", cmd}, args...)
	c := exec.Command(py, fullArgs...)
	c.Dir = root
	c.Stdout = stdout
	c.Stderr = stderr
	c.Stdin = os.Stdin
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		fmt.Fprintf(stderr, "failed to run python3 -m factory %s: %v\n", cmd, err)
		return 1
	}
	return 0
}

func runCmd(stdout, stderr io.Writer, dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = stdout
	c.Stderr = stderr
	return c.Run()
}
