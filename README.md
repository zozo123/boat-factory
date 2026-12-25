<p align="center">
  <img src="assets/logo.jpg" alt="Warm sailboat logo for the Boat factory" width="280">
</p>

<p align="center">
  <img src="assets/banner.jpg" alt="A warm sunrise boat workshop, with one boat on the dock and another checking it" width="900">
</p>

```text
                    \   |   /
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
  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~
```

# Boat factory

Boat factory is your low-maintenance, affordable BFF

This repository is a software factory for Yossi Eliaz.
It takes in 20 public GitHub repositories from [this X post](https://x.com/0xMovez/status/2136121766472827077) and runs work through [CrystalFab](https://github.com/zozo123/crystalfab), Yossi's evidence-gated factory.

A **software factory** here means a fixed path from a work order to a reviewed change: agents may propose and test, and a person still decides whether to merge.

**CrystalFab** turns a GitHub issue into a reviewed pull request. Agents work in sandboxes. A human approves the plan, inspects the tests, and decides whether to merge. This repository pins CrystalFab at commit `ce48e61502e5e88cb57483df5eacae41c02d31fb` and uses that lifecycle as the default engine. It does not add a second scheduler.

A **Boat** is a cloud Linux virtual machine from [boat.dev](https://boat.dev). CrystalFab already has a Boat adapter (`src/swfactory/boat.py` on the pinned commit). That adapter creates a credential-free VM: compute and tests, no model login inside the VM.

## How the pieces fit

1. **Rules.** Every agent reads setup, test, and pull-request rules first. The 20 source repos are pinned in `sources.lock.json` with commit and license.
2. **Split.** CrystalFab turns one issue into intent, spec, and plan, then one workspace for the build.
3. **Build and isolated test.** CrystalFab runs the build. Tests run in a sandbox. Two Boat modes exist:
   - **Boat-only:** compute with no model inference. This is CrystalFab's Boat adapter (`--sandbox boat`).
   - **Boat with inference:** a separate Boat that can run a model through Boat's prompt API. CrystalFab's pinned adapter still refuses to put a Claude login inside a Boat cell, so inference stays on its own VM. The compute Boat still checks the result.
4. **Review.** CrystalFab reviews the diff against the plan and tests.
5. **Ship gate.** CrystalFab writes a pull request and evidence. GitHub is where the work lands. Yossi remains the person who promotes or merges.

The local demo is a scripted CrystalFab replay. It uses fixtures, not a live model. Demo approvals are replay approvals, not Yossi's.

The short theory is in [THEORY.md](THEORY.md): what we offer, the simplest unit, and how it scales to many grids.

## Standalone CLI (`blood`)

`blood` is one standalone Go binary (also built as `boat-factory`) that packs the Boat factory command center, warm ASCII art, theory, OpenAI repo insights ([INSIGHTS.md](INSIGHTS.md)), CrystalFab pin, pre-run rules/security check, genomics/Liquid/protein-folding/annealing search demo, promotion gate, grid planner, and live Boat runner behind one command line.

Build it from the repository root (requires Go 1.22+):

```bash
CGO_ENABLED=0 go build -o bin/blood ./cmd/blood
./bin/blood
```

Running `blood` with no arguments (or `blood center`) opens the Blood Command Center: ASCII Boat art, tagline, both Boat node kinds, pinned CrystalFab engine, the 5 OpenAI-derived stages, the search demo, and all commands.

### Commands

Built into the binary (pure Go, no Python needed):

| Command | What it does |
| --- | --- |
| `blood` / `blood center` | Print the Blood Command Center (ASCII art, tagline, nodes, CrystalFab, stages, commands). |
| `blood anneal` | Run the genomics + Liquid + protein-folding + annealing search demo. Checks candidates locally by default, or on a live `noEnv=true` Boat compute VM with `--live`. Always holds passing winners until human OK. |
| `blood check` | Run the pre-run OpenAI-derived rules and security review check (pinned engine, 20 pinned sources, secret/term scan). |
| `blood insights` | Print the embedded [INSIGHTS.md](INSIGHTS.md) with one-line takeaways from all 10 pinned OpenAI repos. |
| `blood theory` | Print the embedded [THEORY.md](THEORY.md) (simplest unit, search model, ensembles, grids, 10k scale plan). |
| `blood sources` | List the 20 pinned repos from the embedded `sources.lock.json` (`--stage`, `--json`). |
| `blood crystalfab` | Show the pinned CrystalFab repo (`zozo123/crystalfab` @ `ce48e61502e5`, Apache-2.0). Run `blood crystalfab install` to clone that exact commit into `.cache/crystalfab`. |
| `blood models` | Show default inference models: latest Codex (`codex` / `gpt-6.3-astra`) and Opus 5.6 (`claude-code` / `opus-5-6`). Pass `--live` to check Boat's live catalog. |
| `blood plan` | Plan an ensemble grid layout without starting live Boats (for example `blood plan --grids 10000`). |
| `blood promote` | Run the promotion gate (`--compute-ok`, `--proof-present`, `--human-ok`, `--test-result`, `--test-result-file`). Exits 0 if allowed, 1 if held/rejected. |
| `blood proof` | Print recorded proof (`--kind demo|final|grid|stress|anneal`, falls back to embedded demo proof). |
| `blood run` | Run one live Boat node (`--mode compute` for `noEnv=true` compute-only, or `--mode inference --model codex|opus` for compute+inference; needs `BOAT_API_KEY`). Always stops the Boat it creates. |

Optional Python-wrapped legacy replays (requires `python3` and this repository's `factory/` package):

`blood demo`, `blood final`, `blood grid`, `blood stress`.

CrystalFab is packed as a pinned reference (`engine.lock.json` embedded in the binary) plus `blood crystalfab install` rather than vendoring the full upstream tree.

## Demo

The main demo is one command, the closed loop:

```bash
python -m factory final
```

It needs `BOAT_API_KEY`. It prints the ASCII logo above, then does this:

<p align="center">
  <img src="assets/loop.png" alt="Closed loop: an inference Boat writes a program, a compute Boat checks it, and the promotion gate holds it until a person says OK" width="900">
</p>


```text
   +------------------+      +------------------+      +------------------+
   | inference Boat   |      | compute Boat     |      | promotion gate   |
   | writes a small   | ---> | noEnv: runs the  | ---> | held until a     |
   | Python program   |      | program, checks  |      | person says OK   |
   +------------------+      | the answer       |      +------------------+
                             +------------------+
```

1. A **Boat with inference** (a cloud Linux machine that may run a model) is asked to write a small Python program for a task with a known answer. It is asked to reply with only the program in a marked block.
2. The program is taken out of the reply. It is never run on your machine.
3. A separate **compute Boat**, created with `noEnv` (no model credentials), runs the program and compares its output with the known answer.
4. The result goes through the **promotion gate**, the rule that decides whether a change may move forward. No person has approved this change, so human OK is false and even a correct result is held, not promoted.

The good path runs twice, with two different tasks. One more case checks the program against a wrong expected answer and must be rejected. Every Boat the run creates is stopped at the end. The record is in [`proof/FINAL.md`](proof/FINAL.md).

### Results from the closed loop

The run started from commit `9f35fcb` with a clean working tree.

| Case | Inference Boat | Model wrote | Compute Boat | Output | Expected | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| Good path, repeat 1: sum of squares from 1 to 10 | `bx_5vrawc48` | `print(sum(i * i for i in range(1, 11)))` | `bx_wpgzxhhn` | 385 | 385 | held: missing human OK |
| Good path, repeat 2: primes below 100 | `bx_zt3nvp4h` | `print(sum(all(n % d for d in range(2, n)) for n in range(2, 100)))` | `bx_2nh4wym8` | 25 | 25 | held: missing human OK |
| Rejection: wrong expected answer | reused the program from repeat 1 | same | `bx_t64ps6d6` | 385 | 999 | rejected: failed compute check, missing human OK, failed test result |

Both compute Boats on the good path, and the rejection Boat, had no model credentials. The run created 5 Boats and stopped all 5. Nothing was left unexecuted.

### Grid of Boat ensembles

<p align="center">
  <img src="assets/grid.png" alt="Grid of Boat ensembles: 2 rows by 3 columns. Column 1 is compute plus inference and writes the program. Columns 2 and 3 are compute and check it. B3 checks a wrong answer and is not allowed." width="900">
</p>

An **ensemble** is a small group of Boats working on one task. A **grid** is several ensembles laid out in rows and columns.

```bash
python -m factory grid
```

The grid is 2 rows by 3 columns, 6 nodes. Each row is one ensemble.

- **Compute + inference node** (column 1): a Boat created with `noEnv` false. It asks a model to write a small Python program, and it can also run commands.
- **Compute node** (columns 2 and 3): a credential-free Boat created with `noEnv` true. It runs the program and checks the output. No model.

The program is never run on your machine. Each compute result goes through the promotion gate. No person has approved these results, so a correct result is held for missing human OK.

The run started from commit `7bf0f2f` with a clean working tree. Full record: [`proof/GRID.md`](proof/GRID.md).

| Node | Kind | Sandbox | Output | Expected | Gate |
| --- | --- | --- | --- | --- | --- |
| A1, ensemble A | compute + inference | `bx_3bp5fr9c` | wrote `print(sum(i * i for i in range(1, 11)))` | writes the program | wrote the program |
| A2, ensemble A | compute | `bx_4cr9sb2g` | 385 | 385 | held: missing human OK |
| A3, ensemble A | compute | `bx_nemnubru` | 385 | 385 | held: missing human OK |
| B1, ensemble B | compute + inference | `bx_72e2jhp5` | wrote a program that counts primes below 100 | writes the program | wrote the program |
| B2, ensemble B | compute | `bx_37xfyvxd` | 25 | 25 | held: missing human OK |
| B3, ensemble B | compute | `bx_p9g8dqjc` | 25 | 999, wrong on purpose | rejected: failed compute check, missing human OK, failed test result |

All four compute nodes had no model credentials. The run created 6 Boats and stopped all 6. Nothing was left unexecuted.

### Earlier demos

Run these from the repository root. The stress run and the closed loop need `BOAT_API_KEY`.

| Command | What it shows |
| --- | --- |
| `python -m unittest discover -s tests -v` | Unit and property checks. The property checks send generated inputs through the factory's own promotion gate and Boat mode code. |
| `python -m factory promote --compute-ok --proof-present --human-ok --test-result '{"tests_passed": true, "exit_code": 0, "output": "ok"}'` | The promotion gate allows a change only when the compute check passed, a proof is present, a human said OK, and the test result is a real pass. Exit code 0 means allowed, 1 means rejected. |
| `python -m factory promote --compute-ok --human-ok --test-result '{"tests_passed": true, "exit_code": 0, "output": "ok"}'` | Same, but with no proof. It is rejected with exit code 1. |
| `python -m factory stress` | Repeats each mode, runs several compute Boats, and checks the rejection cases. Writes `proof/STRESS.md`. |
| `python -m factory proof` | Prints `proof/PROOF.md`, the record of the last `demo` run. |

A **promotion gate** is the rule that decides whether a change may move forward. A **property check** generates many inputs and checks that a rule holds for all of them, instead of testing one fixed example.

### Results from the stress run

The stress run started from commit `2eab610` with a clean working tree. Full record: [`proof/STRESS.md`](proof/STRESS.md).

| Step | Runs | Result |
| --- | --- | --- |
| Unit and property checks | 1 | 13 tests passed |
| Local CrystalFab demo | 2 | both passed (runs `1125a686`, `91c0e8c7`) |
| Boat-only CrystalFab demo | 2 | both passed (runs `1aeeb8df`, `d48a65a2`) |
| Boat with inference, prompt "reply pong" | 2 | both replied `pong` |
| Compute Boats | 5 | all 5 printed the expected answer: 42, 285, a SHA-256 hash, 1024, 21. None had model credentials. |
| Compute Boat with a command that exits 3 | 1 | failed as expected, exit code 3 |

Promotion gate cases in the same run:

| Case | Decision |
| --- | --- |
| All gates satisfied | allowed |
| Missing proof | rejected |
| Failed compute check (the Boat that exited 3) | rejected |
| Missing human OK | rejected |
| Empty test result (`{}` and blank text) | rejected |
| Forged test result (claims passed with exit code 1, or with no output) | rejected |

The run created 8 Boats directly and stopped all 8. Nothing was left unexecuted.

## How to run it

You need Git, Python 3.12, and [uv](https://docs.astral.sh/uv/).

```bash
python -m unittest discover -s tests -v
python -m factory demo
python -m factory proof
```

`python -m factory demo` clones the pinned CrystalFab commit, runs `crystalfab demo`, and writes `proof/PROOF.md`.

The pinned CrystalFab demo blueprint still names `zozo123/ariflow-swfactory`, and that repository no longer contains `demo/target`. For the Boat-only demo, this factory points that blueprint at `zozo123/crystalfab` for the duration of the run, then restores it.

If `BOAT_API_KEY` is set, the same command also tries:

```bash
# inside the pinned CrystalFab checkout
uv run crystalfab demo --sandbox boat
```

and a Boat prompt for the inference mode. If the key is missing, those steps are listed under **Not executed** in the proof. This repository does not invent Boat results.

Optional: `python -m factory sources` prints the 20 pins. `python -m factory engine` only installs CrystalFab.

## What we can do with this

- Run CrystalFab on one of Yossi's own repositories: write a `factory.toml` test contract, open an issue, let CrystalFab propose a pull request, then review and merge by hand.
- Prepare an upstream pull request: pin the upstream commit, let a Boat build and test the patch, and keep the human merge.
- Re-run a failing change in a fresh Boat so the test log is independent of the machine that wrote the patch.
- Use Boat-only when the job is compile and test. Use Boat with inference when a model needs to edit code, then send the result back through the compute check.
- Watch usage before a long run. CodexBar is pinned for that; this factory does not scrape live quota numbers.
- Keep a proof with each run: pins, commands, exit codes, and the CrystalFab report path.

## What this is not

This is not a claim that the 20 upstream tools are installed or that Boat ran in this environment unless `proof/PROOF.md` says so. CrystalFab is alpha software. A green demo replay is evidence that the pinned engine ran, not that a live model wrote production code.
