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

One Boat writes a small program. Separate compute Boats check it. A person decides whether the result moves forward.

A **Boat** is a cloud Linux machine from [boat.dev](https://boat.dev). A **software factory** is a fixed path from a task to a reviewed change: agents may write and test, and a person still decides.

The whole factory is one command, `boatfactory`. It is written in the [Blood language](https://blood-lang.org/) and builds to one native program. It needs no Python on your machine.

<p align="center">
  <img src="assets/boatfactory-center.png" alt="The boatfactory command center: ASCII boat art, the tagline, the two Boat kinds, the pinned CrystalFab engine, the five stages, and the list of commands" width="760">
</p>

<p align="center"><i>Run <code>boatfactory</code> with no arguments to open this screen.</i></p>

## Run it

```bash
boatfactory factory
```

One command runs the factory end to end:

| Step | What happens |
| --- | --- |
| 1. Pre-run check | Checks the CrystalFab pin, the 20 pinned source repos, and scans for leaked keys. |
| 2. Pinned CrystalFab engine | Clones CrystalFab at the pinned commit, builds CrystalFab's own native `swf` program from it, and runs `swf phase`. `swf phase` is CrystalFab's offline check that reads how the search is going. It only reports; it does not schedule. |
| 3. Search and check | Tries 4 candidate answers, keeps only the ones whose output is exactly right, and narrows to the simplest one. |
| 4. Closed loop (optional) | With `--live-loop`, a writer Boat writes a program and compute-only Boats check it. |
| 5. Promotion gate | A correct result is held until a person says OK. A wrong result is rejected. |
| 6. Proof | Prints the record. `--write-proof` writes `proof/FACTORY.md` and `proof/FACTORY.json`. |

```bash
boatfactory factory                                   # local checks, no Boats
boatfactory factory --live                            # search checks on one compute-only Boat
boatfactory factory --live --live-loop --write-proof  # adds the live closed loop and writes the proof
```

Step 2 needs `git`. Building `swf` needs `cargo` (Rust 1.88 or newer). Without `cargo`, the pinned checkout is still verified and the run says `swf` was not built. Live runs need `BOAT_API_KEY` and `curl`.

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
| `boatfactory factory` | Run the factory end to end (see above). | only with `--live` or `--live-loop` |
| `boatfactory check` | Check the CrystalFab pin, the 20 pinned sources, and scan for leaked keys. | |
| `boatfactory anneal` | Search demo. `--live` runs the checks on one compute-only Boat. | only with `--live` |
| `boatfactory final` | Closed loop on live Boats: write, check, gate. `--model opus` uses Opus 5.6. | yes |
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

1. A **compute+inference Boat** may run a model, so it can write a program. The writer models are Codex `gpt-6.3-astra` and Opus 5.6 `opus-5-6`.
2. The program is taken out of the reply. It is never run on your machine.
3. A **compute-only Boat** is created with `noEnv` true, which means it gets no model credentials. It runs the program and compares the output with the known answer.
4. The **promotion gate** decides whether a result may move forward. It needs a passed compute check, a proof, a real passing test result, and a human OK.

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

The factory follows 20 public repos from [this X post](https://x.com/0xMovez/status/2136121766472827077), pinned by commit and license in [`sources.lock.json`](sources.lock.json). Ten of them are OpenAI repos. Their ideas are kept as short notes and checks inside `boatfactory`, in five stages:

| Stage | OpenAI repos | Used by |
| --- | --- | --- |
| Rules | `openai-cookbook`, `plugins` | `boatfactory check` |
| Split | `symphony`, `openai-agents-python`, `openai-agents-js` | command center |
| Build | `codex`, `codex-universal` | `boatfactory final`, `--live-loop` |
| Review | `codex-security`, `openai-cua-sample-app` | `boatfactory check` |
| Ship | `codex-action` | `boatfactory promote` |

Read the notes in [INSIGHTS.md](INSIGHTS.md). The short theory is in [THEORY.md](THEORY.md).

## What this is not

This is not a claim that the 20 source repos are installed. CrystalFab is alpha software, and Blood is early pre-alpha software. A passed check is evidence about that run, not a promise about production code.
