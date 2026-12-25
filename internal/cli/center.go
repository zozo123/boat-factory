package cli

import (
	"fmt"
	"io"
)

const Tagline = "Boat factory is your low-maintenance, affordable BFF"

const AsciiArt = `                      \   |   /
                       .-'-.
                   ---(  *  )---        BLOOD // BOAT FACTORY
                       '-.-'            COMMAND CENTER
                      /   |   \
              |
              |\
              | \
              |  \      .------------------.
              |   \     |  write -> check  |
       _______|____\___ |  -> human gate   |
       \  blood // boat /'------------------'
        \______________/
     ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~
    ~  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~`

func PrintCommandCenter(w io.Writer) {
	pin, _ := loadEngineLock()
	shortPin := pin.Commit
	if len(shortPin) > 12 {
		shortPin = shortPin[:12]
	}

	const width = 79
	border := "+-------------------------------------------------------------------------------+"
	row := func(label, text string) {
		line := fmt.Sprintf("%-11s %s", label, text)
		fmt.Fprintf(w, "| %-*s |\n", width-2, line)
	}

	fmt.Fprintf(w, "%s\n\n", AsciiArt)
	fmt.Fprintf(w, "  %s\n", Tagline)
	fmt.Fprintln(w, "  One standalone binary. One Boat writes, compute Boats check, you decide.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, border)
	row("NODES", "compute-only       noEnv=true, no model creds; runs & checks")
	row("", fmt.Sprintf("compute+inference  Codex (%s) + Opus 5.6 (%s)", defaultCodexModel, defaultOpusModel))
	row("ENGINE", fmt.Sprintf("CrystalFab         %s @ %s (%s)", pin.FullName, shortPin, pin.LicenseSPDX))
	row("STAGES", "rules -> split -> build -> review -> ship  (10 OpenAI repos)")
	row("SEARCH", "genomics + Liquid + protein folding + annealing (blood anneal)")
	fmt.Fprintln(w, border)
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands (one Go binary, no Python):")
	fmt.Fprintln(w, "  blood center      Show this command center (default when run with no args)")
	fmt.Fprintln(w, "  blood anneal      Run the genomics/Liquid/folding/annealing demo (--live for Boat)")
	fmt.Fprintln(w, "  blood check       Run pre-run OpenAI-derived rules & security review check")
	fmt.Fprintln(w, "  blood insights    Print the 10 pinned OpenAI repo insights used by the factory")
	fmt.Fprintln(w, "  blood theory      Print the short theory, search model, and 10k grid scaling plan")
	fmt.Fprintln(w, "  blood sources     List the 20 pinned source repos (--stage, --json)")
	fmt.Fprintln(w, "  blood crystalfab  Show the pinned CrystalFab engine (or 'crystalfab install')")
	fmt.Fprintln(w, "  blood models      Show default Codex / Opus 5.6 models (--live checks Boat catalog)")
	fmt.Fprintln(w, "  blood plan        Plan an ensemble grid (--grids 10000 --rows 2 --cols 3)")
	fmt.Fprintln(w, "  blood promote     Run the promotion gate (exits 0 if allowed, 1 if held/rejected)")
	fmt.Fprintln(w, "  blood proof       Show recorded proof (--kind demo|final|grid|stress|anneal)")
	fmt.Fprintln(w, "  blood run         Run one live Boat node (--mode compute|inference, needs BOAT_API_KEY)")
	fmt.Fprintln(w, "  blood demo        Short tour: checks, pinned engine, search demo, promotion gate")
	fmt.Fprintln(w, "  blood final       Closed loop on live Boats: write, check, gate (--model opus)")
	fmt.Fprintln(w, "  blood grid        2x3 grid of Boat ensembles on live Boats (--model opus)")
	fmt.Fprintln(w, "  blood stress      Stress checks and gate rejection cases (--live for Boats)")
	fmt.Fprintln(w, "  blood version     Print the blood version")
}
