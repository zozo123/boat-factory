<p align="center">
  <img src="assets/logo.jpg" alt="Warm sailboat logo for the Boat factory" width="180">
</p>

<h1 align="center">Boat factory</h1>

<p align="center"><b>Boat factory is your low-maintenance, affordable BFF</b></p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=d6a45c"></a>
  <img alt="Written in the Blood language" src="https://img.shields.io/badge/written%20in-Blood-b3261e">
  <img alt="Engine: CrystalFab, pinned" src="https://img.shields.io/badge/engine-CrystalFab%20ce48e61-c98a4b">
  <img alt="No Python needed" src="https://img.shields.io/badge/Python%20needed-none-2e7d32">
</p>

<p align="center">
  <img src="assets/banner.jpg" alt="A warm sunrise boat workshop, with one boat on the dock and another checking it" width="900">
</p>

<p align="center">
  <a href="#run-it">Run it</a> ·
  <a href="#install">Install</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#recorded-run">Recorded run</a> ·
  <a href="#engine-and-sources">Engine and sources</a>
</p>

One Boat writes a small program for your task. A separate compute-only Boat checks it. A receipt is saved, and a person decides whether the result moves forward.

A **Boat** is a cloud Linux machine from [boat.dev](https://boat.dev). A **software factory** is a fixed path from a task to a reviewed result: agents write and check in isolated machines, and a person still decides.

The whole factory is one command, `boatfactory`. It is written in the [Blood language](https://blood-lang.org/) and builds to one native program. It needs no Python on your machine.

<p align="center">
  <img src="assets/boatfactory-center.png" alt="The boatfactory command center: ASCII boat art, the tagline, the two Boat kinds, the pinned CrystalFab engine, the five stages, and the list of commands" width="760">
</p>

<p align="center"><i>Run <code>boatfactory</code> with no arguments to open this screen.</i></p>

## Run it

Give `boatfactory` your own task and the printed answer to check (needs `BOAT_API_KEY` and `curl`):

```bash
boatfactory run --task "the sum of cubes from 1 to 5" --expect "225"
```

One command runs the full holistic path:

| Step | What happens |
| --- | --- |
| 1. Context | Loads the factory rules (`AGENTS.md`), the short CrystalFab contract, the five OpenAI stage rules (`rules -> split -> build -> review -> ship`), and the Boat separation rule into the writer prompt. Run `boatfactory context` to inspect it. |
| 2. Pre-run audit | Checks the pinned CrystalFab commit, all 20 pinned source repos, and scans for leaked keys. Fails closed if any check fails. |
| 3. Pinned CrystalFab engine | Clones CrystalFab at the pinned commit, builds its native `swf` program when `cargo` is available, and runs `swf phase` (search-only reporting; no second scheduler). |
| 4. Writer Boat | Starts a compute+inference Boat (`noEnv=false`) with Codex `gpt-6.3-astra` (or `--model opus` for Opus 5.6 `opus-5-6`) to write a small Python 3 program. Stops the Boat right after. |
| 5. Separate compute check | Enforces a second, separate compute-only Boat (`noEnv=true`, zero model credentials) to run the program and compare its output with `--expect`. The writer never checks its own work, and model-written code never runs on your machine. |
| 6. Security scan & save | Scans the program and output for leaked keys, then saves the checked program to `out/program.py` (or `--out path`). |
| 7. Promotion gate & receipt | Writes `<out>.receipt.md` and `<out>.receipt.json` (even if work stops early). A correct result is **held** (exit 1) until a person passes `--human-ok`. A wrong answer is **rejected** even with `--human-ok`. |

```bash
boatfactory run --task "the sum of cubes from 1 to 5" --expect "225" --out out/cubes.py
boatfactory run --task "the sum of cubes from 1 to 5" --expect "225" --model opus --human-ok
```

**Built-in demo (no API key needed).** Run `boatfactory factory` to try the fixed demo tasks locally:

```bash
boatfactory factory                                   # local checks, no Boats
boatfactory factory --live                            # search checks on one compute-only Boat
boatfactory factory --live --live-loop --write-proof  # adds the live closed loop and writes the proof
```

**For coding agents and harnesses.** Read [`skills/boatfactory/SKILL.md`](skills/boatfactory/SKILL.md) (or run `boatfactory context --skill`) for the short harness contract.

Step 3 needs `git`. Building `swf` needs `cargo` (Rust 1.88 or newer). Without `cargo`, the pinned checkout is still verified and the run says `swf` was not built.

## Install

**Download a release.** Pick your system: `linux-amd64`, `linux-arm64`, or `darwin-arm64` (Apple Silicon Mac). There is no Intel Mac build.

```bash
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-amd64
chmod +x boatfactory
./boatfactory
```

Each release also has `checksums.txt`, so you can check the download with `sha256sum -c checksums.txt --ignore-missing`.

**Or build from source.** Install [Blood](https://blood-lang.org/) and Clang 16 or newer.

```bash
git clone https://github.com/zozo123/boat-factory.git
cd boat-factory/boatfactory
blood build --release -o boatfactory
./boatfactory
```

`boatfactory` talks to the Boat API directly, the same API the Boat CLI uses, and reads model replies from the Boat events API (what `boat events` shows).

## Commands

| Command | What it does | Needs a key |
| --- | --- | :---: |
| `boatfactory` | Open the command center. | |
| `boatfactory run` | Run your own task end to end (`--task`, `--expect`, `--out`, `--model`, `--human-ok`). | yes |
| `boatfactory context` | Print the rules, CrystalFab contract, and OpenAI 5-stage context (`--skill` prints the harness skill). | |
| `boatfactory factory` | Run the built-in demo end to end (see above). | only with `--live` or `--live-loop` |
| `boatfactory check` | Check the CrystalFab pin, the 20 pinned sources, and scan for leaked keys. | |
| `boatfactory anneal` | Search demo. `--live` runs the checks on one compute-only Boat. | only with `--live` |
| `boatfactory final` | Closed loop on live Boats for the fixed demo tasks (`--model opus` uses Opus 5.6). | yes |
| `boatfactory promote` | Run the promotion gate. Exit 0 means allowed, 1 means held or rejected. | |
| `boatfactory crystalfab` | Show the pinned CrystalFab engine. `crystalfab install` clones that commit. | |
| `boatfactory sources` | List the 20 pinned repos (`--stage`). | |
| `boatfactory insights` | Print the takeaways from the 10 pinned OpenAI repos. | |
| `boatfactory theory` | Print the short theory. | |
| `boatfactory proof` | Print a recorded run: `--kind factory\|final\|grid\|anneal\|stress\|demo`. | |
| `boatfactory version` | Print the version. | |

## How it works

<p align="center">
  <img src="assets/loop.png" alt="Closed loop: an inference Boat writes a program, a compute Boat checks it, and the promotion gate holds it until a person says OK" width="900">
</p>

1. **Holistic context first.** `boatfactory run` loads the factory rules (`AGENTS.md`), the short CrystalFab contract, and the five OpenAI stage rules into the writer prompt.
2. **A compute+inference Boat writes.** It runs Codex `gpt-6.3-astra` or Opus 5.6 `opus-5-6`. The program is extracted from the reply and never run on your machine.
3. **A separate compute-only Boat checks (enforced).** Created with `noEnv` true (zero model credentials) and verified to be a different Boat from the writer. A missing, skipped, or same-Boat check cannot pass the gate.
4. **Receipt and promotion gate.** Every run writes a Markdown and JSON receipt with the task, program, compute output, and what is still held for a person. The gate allows only when the compute check passed, the security scan is clean, the receipt is present, and a person passed `--human-ok`.

## Recorded run

`boatfactory factory --live --live-loop --write-proof`. Record: [`proof/FACTORY.md`](proof/FACTORY.md)

| Step | Result |
| --- | --- |
| Pre-run check | all 5 checks passed |
| CrystalFab engine | checkout HEAD matched the pin, `swf 2.6.0` built from it, `swf phase` said phase=liquid, mode=anneal, authority=search-only |
| Search on one compute-only Boat | kept `formula_exact` and `loop_exact` (385), dropped `off_by_one` (285) and `linear_sum_bug` (55) |
| Closed loop, good path 1 | 385, expected 385, held: missing human OK |
| Closed loop, good path 2 | 25, expected 25, held: missing human OK |
| Closed loop, rejection case | 385, expected 999, rejected: failed compute check |
| Boats | created 6, stopped 6 |

Earlier recorded runs are in [`proof/`](proof/): [`FINAL.md`](proof/FINAL.md) (closed loop), [`GRID.md`](proof/GRID.md) (2 by 3 grid of Boat ensembles), [`ANNEAL.md`](proof/ANNEAL.md), and [`STRESS.md`](proof/STRESS.md).

<p align="center">
  <img src="assets/grid.png" alt="Grid of Boat ensembles: 2 rows by 3 columns. Column 1 writes the program. Columns 2 and 3 check it. B3 checks a wrong answer and is not allowed." width="900">
</p>

## Engine and sources

**CrystalFab** is the default engine. It turns a GitHub issue into a reviewed pull request, and a person decides whether to merge. It is pinned at commit `ce48e61502e5e88cb57483df5eacae41c02d31fb` in [`engine.lock.json`](engine.lock.json). The pin is built into `boatfactory`. The CrystalFab code is not copied into this repo, and `boatfactory` does not add a second scheduler.

The factory follows 20 public repos from [this X post](https://x.com/0xMovez/status/2136121766472827077), pinned by commit and license in [`sources.lock.json`](sources.lock.json). Ten of them are OpenAI repos. Their ideas are kept as short rules, checks, and writer context inside `boatfactory`, in five stages:

| Stage | OpenAI repos | Used by |
| --- | --- | --- |
| Rules | `openai-cookbook`, `plugins` | `boatfactory check`, `boatfactory context`, `skills/boatfactory/SKILL.md` |
| Split | `symphony`, `openai-agents-python`, `openai-agents-js` | `boatfactory run` (isolated run + receipt), command center |
| Build | `codex`, `codex-universal` | `boatfactory run`, `boatfactory final`, `--live-loop` |
| Review | `codex-security`, `openai-cua-sample-app` | `boatfactory check`, `boatfactory run` (separate compute check + leak scan) |
| Ship | `codex-action` | `boatfactory promote`, `boatfactory run` (`noEnv=true` + human gate) |

Read the notes in [INSIGHTS.md](INSIGHTS.md). The short theory is in [THEORY.md](THEORY.md).

## What this is not

This is not a claim that the 20 source repos are installed. CrystalFab is alpha software, and Blood is early pre-alpha software. A passed check is evidence about that run, not a promise about production code.
