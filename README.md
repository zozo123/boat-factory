<p align="center">
  <img src="assets/logo.jpg" alt="Warm sailboat logo for the Boat factory" width="200">
</p>

<h1 align="center">Boat factory</h1>

<p align="center"><b>Boat factory is your low-maintenance, affordable BFF</b></p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=d6a45c"></a>
  <img alt="Go 1.22+, no Python" src="https://img.shields.io/badge/Go-1.22%2B%20%C2%B7%20no%20Python-6fb3ad">
  <img alt="Engine: CrystalFab, pinned" src="https://img.shields.io/badge/engine-CrystalFab%20ce48e61-c98a4b">
</p>

<p align="center">
  <img src="assets/banner.jpg" alt="A warm sunrise boat workshop, with one boat on the dock and another checking it" width="900">
</p>

<p align="center">
  <a href="#blood-command-center">Blood command center</a> ·
  <a href="#install">Install</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#recorded-runs">Recorded runs</a> ·
  <a href="#engine-and-sources">Engine and sources</a> ·
  <a href="#proof-files">Proof files</a>
</p>

One Boat writes a small program. Separate compute Boats check it. A person decides whether the result moves forward.

A **Boat** is a cloud Linux machine from [boat.dev](https://boat.dev). A **software factory** is a fixed path from a task to a reviewed change: agents may write and test, and a person still decides.

The whole factory is one command, `blood`. It is a single Go program. It needs no Python on your machine.

## Blood command center

<p align="center">
  <img src="assets/blood-center.png" alt="The Blood command center: ASCII boat art, the tagline, the two Boat kinds, the pinned CrystalFab engine, the five stages, and the list of commands" width="760">
</p>

Run `blood` with no arguments to open this screen.

## Install

**Download a release.** Pick your system: `linux-amd64`, `linux-arm64`, `darwin-amd64`, or `darwin-arm64`.

```bash
curl -fsSL -o blood https://github.com/zozo123/boat-factory/releases/latest/download/blood-linux-amd64
chmod +x blood
./blood
```

Each release also has `checksums.txt`, so you can check the download with `sha256sum -c checksums.txt --ignore-missing`.

**Or build from source.** You need Go 1.22 or newer.

```bash
git clone https://github.com/zozo123/boat-factory.git
cd boat-factory
CGO_ENABLED=0 go build -o bin/blood ./cmd/blood
./bin/blood
```

Live Boat runs need a Boat API key in `BOAT_API_KEY`. `blood` talks to the Boat API directly, the same API the Boat CLI uses, and reads model replies from the Boat events API (what `boat events` shows). Everything else runs without a key.

## Commands

| Command | What it does | Needs a key |
| --- | --- | :---: |
| `blood` / `blood center` | Open the command center. | |
| `blood demo` | Short tour: the pre-run check, the pinned engine, the search demo, and the promotion gate. | |
| `blood check` | Check the CrystalFab pin, the 20 pinned sources, and scan for leaked keys. | |
| `blood anneal` | Search demo. `--live` runs the checks on one compute-only Boat. | only with `--live` |
| `blood final` | Closed loop on live Boats: write, check, gate. | yes |
| `blood grid` | 2 by 3 grid of Boat ensembles on live Boats. | yes |
| `blood stress` | Compute checks and gate rejection cases. `--live` uses compute-only Boats. | only with `--live` |
| `blood run` | Run one live Boat: `--mode compute` or `--mode inference --model codex\|opus`. | yes |
| `blood promote` | Run the promotion gate. Exit 0 means allowed, 1 means held or rejected. | |
| `blood plan` | Plan a grid layout, for example `blood plan --grids 10000`. Starts no Boats. | |
| `blood models` | Show the writer models. `--live` checks Boat's model list. | |
| `blood crystalfab` | Show the pinned CrystalFab engine. `blood crystalfab install` clones that commit. | |
| `blood sources` | List the 20 pinned repos (`--stage`, `--json`). | |
| `blood insights` | Print the takeaways from the 10 pinned OpenAI repos. | |
| `blood theory` | Print the short theory. | |
| `blood proof` | Print a recorded run: `--kind demo\|final\|grid\|stress\|anneal`. | |
| `blood version` | Print the version. | |

`final`, `grid`, `stress`, and `anneal` write their record to `proof/` only when you pass `--write-proof`.

## How it works

<p align="center">
  <img src="assets/loop.png" alt="Closed loop: an inference Boat writes a program, a compute Boat checks it, and the promotion gate holds it until a person says OK" width="900">
</p>

1. A **compute+inference Boat** may run a model, so it can write a program. The writer models are Codex `gpt-6.3-astra` and Opus 5.6 `opus-5-6`.
2. The program is taken out of the reply. It is never run on your machine.
3. A **compute-only Boat** is created with `noEnv` true, which means it gets no model credentials. It runs the program and compares the output with the known answer.
4. The **promotion gate** decides whether a result may move forward. It needs a passed compute check, a proof, a real passing test result, and a human OK. A correct result is held until a person says OK. A wrong result is rejected.

```bash
blood final              # writer: Codex gpt-6.3-astra
blood final --model opus # writer: Opus 5.6
```

## Recorded runs

These tables are from runs that happened. Nothing here is estimated.

### Closed loop

Record: [`proof/FINAL.md`](proof/FINAL.md)

| Case | Output | Expected | Gate |
| --- | --- | --- | --- |
| Good path, repeat 1: sum of squares from 1 to 10 | 385 | 385 | held: missing human OK |
| Good path, repeat 2: primes below 100 | 25 | 25 | held: missing human OK |
| Rejection: wrong expected answer | 385 | 999 | rejected: failed compute check |

The run created 5 Boats and stopped all 5.

### Grid of Boat ensembles

<p align="center">
  <img src="assets/grid.png" alt="Grid of Boat ensembles: 2 rows by 3 columns. Column 1 writes the program. Columns 2 and 3 check it. B3 checks a wrong answer and is not allowed." width="900">
</p>

An **ensemble** is a small group of Boats on one task. A **grid** is several ensembles in rows and columns. Record: [`proof/GRID.md`](proof/GRID.md)

| Node | Kind | Output | Expected | Gate |
| --- | --- | --- | --- | --- |
| A1 | compute + inference | wrote the program | writes the program | wrote the program |
| A2 | compute | 385 | 385 | held: missing human OK |
| A3 | compute | 385 | 385 | held: missing human OK |
| B1 | compute + inference | wrote the program | writes the program | wrote the program |
| B2 | compute | 25 | 25 | held: missing human OK |
| B3 | compute | 25 | 999, wrong on purpose | rejected: failed compute check |

The run created 6 Boats and stopped all 6.

### Search demo

`blood anneal` tries several candidate answers in rounds, keeps the ones whose output is exactly right, and narrows to the simplest one. Record: [`proof/ANNEAL.md`](proof/ANNEAL.md)

| Candidate | Output | Kept |
| --- | --- | :---: |
| `formula_exact` | 385 | yes |
| `loop_exact` | 385 | yes |
| `off_by_one` | 285 | no |
| `linear_sum_bug` | 55 | no |

The winner `formula_exact` was held: missing human OK. The live run used one compute-only Boat and stopped it.

### Stress run

The earlier stress run repeated each mode, ran 5 compute Boats, and fed bad evidence to the gate. Every bad case was rejected. Record: [`proof/STRESS.md`](proof/STRESS.md)

## Engine and sources

**CrystalFab** is the default engine. It turns a GitHub issue into a reviewed pull request, and a person decides whether to merge. It is pinned at commit `ce48e61502e5e88cb57483df5eacae41c02d31fb` in [`engine.lock.json`](engine.lock.json). The pin is built into `blood`. The CrystalFab code is not copied into this repo, and `blood` does not add a second scheduler.

The factory follows 20 public repos from [this X post](https://x.com/0xMovez/status/2136121766472827077), pinned by commit and license in [`sources.lock.json`](sources.lock.json). Ten of them are OpenAI repos. Their ideas are kept as short notes and checks inside `blood`, in five stages:

| Stage | OpenAI repos | Used by |
| --- | --- | --- |
| Rules | `openai-cookbook`, `plugins` | `blood check` |
| Split | `symphony`, `openai-agents-python`, `openai-agents-js` | `blood center` |
| Build | `codex`, `codex-universal` | `blood final`, `blood grid` |
| Review | `codex-security`, `openai-cua-sample-app` | `blood check` |
| Ship | `codex-action` | `blood promote` |

Read the notes in [INSIGHTS.md](INSIGHTS.md). The short theory is in [THEORY.md](THEORY.md).

## Proof files

| File | What it records |
| --- | --- |
| [`proof/FINAL.md`](proof/FINAL.md) | Closed loop |
| [`proof/GRID.md`](proof/GRID.md) | Grid of ensembles |
| [`proof/ANNEAL.md`](proof/ANNEAL.md) | Search demo |
| [`proof/STRESS.md`](proof/STRESS.md) | Stress run |
| [`proof/PROOF.md`](proof/PROOF.md) | Earlier CrystalFab demo |

The runs recorded before this rewrite were made by the earlier Python version. Their files are kept as they were written.

## What this is not

This is not a claim that the 20 source repos are installed. A plan for 10,000 grids is a plan, not a live run. CrystalFab is alpha software. A passed check is evidence about that run, not a promise about production code.
