<p align="center">
  <img src="assets/banner.jpg" alt="Boat factory harbor workshop" width="100%" />
</p>

<h1 align="center">boatfactory v2.5.3</h1>

<p align="center">
  <strong>Boat factory is your low-maintenance, affordable BFF</strong>
</p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=1F7A8C&label=release" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-C97A36" alt="macOS, Windows, Linux" />
  <img src="https://img.shields.io/badge/language-Blood%200.0.23-3A2618" alt="Blood 0.0.23" />
</p>

<p align="center">
  One standalone CLI binary for <strong>Mac, Windows, and Linux</strong> — no Boat CLI, no Blood toolchain, and no Python on your machine.<br/>
  Run multi-Boat ensembles on <a href="https://boat.dev">boat.dev</a> with an in-RAM Store Boat (no Amazon S3 needed), separate compute-only verifiers, and a human promotion gate.
</p>

---

## Install & quick start (Mac, Windows, Linux)

<p align="center">
  <img src="assets/platforms.png" alt="One standalone CLI across Mac, Windows, and Linux" width="100%" />
</p>

You only need **`BOAT_API_KEY`** (from [boat.dev](https://boat.dev)) and your OS's built-in **`curl`** (`curl.exe` on Windows 10/11). No repo checkout, no Boat CLI, no Blood, no Python, and no AWS/S3 account required.

### macOS (Apple Silicon & Intel)

```bash
# Apple Silicon (M1/M2/M3/M4):
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-arm64
# Intel Mac:
# curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-amd64

chmod +x boatfactory
./boatfactory version
./boatfactory autocaptain   # offline plan (no API key needed)
```

### Windows (x64 & ARM64 — PowerShell)

```powershell
# Windows x64:
curl.exe -fsSL -o boatfactory.exe https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-amd64.exe
# Windows ARM64:
# curl.exe -fsSL -o boatfactory.exe https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-arm64.exe

.\boatfactory.exe version
.\boatfactory.exe autocaptain   # offline plan (no API key needed)
```

### Linux (amd64 & arm64 — portable GLIBC &le; 2.34)

```bash
# Linux x86_64:
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-amd64
# Linux ARM64:
# curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-arm64

chmod +x boatfactory
./boatfactory version
./boatfactory autocaptain   # offline plan (no API key needed)
```

### Run live ensembles on boat.dev

Set `BOAT_API_KEY` (`export BOAT_API_KEY="..."` on macOS/Linux, or `$env:BOAT_API_KEY="..."` in PowerShell):

```bash
# 1. Single custom task: writer Boat -> separate compute Boat -> human gate
./boatfactory run --task "sum of squares of 1 to 10" --expect "385"

# 2. Fleet ensemble (logo, evolution, or math) using the no-S3 Boat Store
./boatfactory fleet --scenario logo --live
./boatfactory fleet --scenario evolution --live
./boatfactory fleet --scenario math --live

# 3. AutoCaptain: multi-lane grid sharing ONE Store Boat
./boatfactory autocaptain --live --lanes logo,math

# 4. Benchmark the indie no-S3 Boat Store directly
./boatfactory store --live
```

---

## How the fleet works (and how indies skip Amazon S3)

<p align="center">
  <img src="assets/fleet-architecture.png" alt="boatfactory v2.5.3 AutoCaptain Fleet and Indie Boat Store architecture" width="100%" />
</p>

- **Writer Boats (`noEnv=false`)** propose programs, SVG designs, or founder populations using Boat's built-in inference providers: **Codex** (`gpt-6.3-astra`, default) or **Claude Code** (`opus-5-6`, via `--model opus`). They never receive the Store Boat token and never check their own work.
- **Shared Store Boat (`noEnv=true`)** replaces Amazon S3 for indie builders. It runs an in-RAM (`/dev/shm/bfstore`) HTTP `PUT`/`GET`/`/_list` server on port 8765, exposed on an HTTPS URL via `POST /sandboxes/{id}/host`, protected by a per-run `X-Store-Token` header. Measured live Boat-to-Boat latency: **149 ms PUT / 118 ms GET** (1 KB) and **130 ms PUT / 186 ms GET** (64 KB, 65,536 bytes verified).
- **Compute-only Boats (`noEnv=true`)** have zero model credentials. They pull candidates directly from the Store Boat over HTTPS, execute or score them, and push verified JSON and SVG artifacts back.
- **AutoCaptain (`boatfactory autocaptain`)** manages a grid of ensembles: it reuses **one shared Store Boat** across lanes, stops every writer and compute Boat immediately when its step finishes, writes a unified grid receipt, and holds all winners for a person.
- **Promotion Gate** holds every passing result until a person inspects the saved artifacts and passes `--human-ok`. Wrong results are always rejected, even with `--human-ok`.

---

## Three live fleet scenarios

<p align="center">
  <img src="assets/scenarios.png" alt="Three live fleet scenarios verified end to end on boat.dev" width="100%" />
</p>

### 1. Linear design task: Logo ensemble (`--scenario logo`)

Writer Boat `bx_hnuk4uk5` proposed 3 distinct warm SVG brand marks, uploaded them to Store Boat `bx_qcgmzabm`, and separate compute-only Boat `bx_r7uamfxj` (`noEnv=true`) verified XML validity, `viewBox`, safety (no scripts or external links), shape count, and warm palette. All 3 scored 100/100 and were held for a person to pick. *(3 Boats created, 3 stopped.)*

<p align="center">
  <img src="assets/runs/logo/logo-gallery.png" alt="Three real SVG logo candidates from live fleet run" width="100%" />
</p>

### 2. Bioinformatics demo: Tree of Life across 3 generations (`--scenario evolution`)

A small synthetic demo (not real biological discovery). Writer Boat `bx_fncr7kwn` proposed 4 founder 24-nt DNA clades into Store Boat `bx_pvhx74z5`. Compute Boat 1 (`bx_f7dffsp4`) scored Gen 0 and mutated Gen 1; Compute Boat 2 (`bx_fqj2fx9r`) pulled Gen 1 from the Store Boat, evolved Gen 2 (**fitness 46 -> 58 -> 70/106**, winner `Clade_A_g1_1_g2_2`), and emitted Newick (`tree.nwk`), JSON lineage, and this SVG tree. *(4 Boats created, 4 stopped.)*

<p align="center">
  <img src="assets/runs/evolution/tree_of_life.png" alt="Real 3-generation Tree of Life SVG from live fleet run" width="92%" />
</p>

### 3. Hard math verification: Pell's equation `x^2 - 61*y^2 = 1` (`--scenario math`)

Classical number-theory verification (not a new proof). Writer Boat `bx_h3zw52a2` wrote 3 distinct Python 3 solvers (Continued Fraction, Chakravala method, Brahmagupta composition) into Store Boat `bx_3mvsga5g`. Compute Boat 1 (`bx_fvr4rg2w`) ran all 3 and confirmed 3/3 agreement on `x = 1766319049, y = 226153980`. Compute Boat 2 (`bx_uxk5uktj`) independently cross-checked `x^2 - 61*y^2 == 1` and `gcd(x, y) == 1`. *(4 Boats created, 4 stopped.)*

---

## Single-task loop & possibilities

<p align="center">
  <img src="assets/loop.png" alt="The closed loop: Inference Boat -> Compute Boat -> Promotion gate" width="88%" />
</p>

Read [POSSIBILITIES.md](POSSIBILITIES.md) (or run `boatfactory possibilities`) for the plain-language guide to what you can build with ensembles, how the fleet communicates, and how Boat Store works without S3.

## Platform & GitHub Actions matrix

Every push and every release tag is built and smoke-tested on 6 native OS runners. Releases fail closed if any binary is missing, if a Linux binary needs GLIBC above 2.34, or if SHA-256 checksum verification fails.

| OS | Architecture | Release binary | Runtime needs | Smoke-tested runner |
| --- | --- | --- | --- | --- |
| macOS | Apple Silicon (`arm64`) | `boatfactory-darwin-arm64` | `BOAT_API_KEY` + built-in `curl` | `macos-15` |
| macOS | Intel (`x86_64`) | `boatfactory-darwin-amd64` | `BOAT_API_KEY` + built-in `curl` | `macos-15-intel` |
| Windows | x64 (`amd64`) | `boatfactory-windows-amd64.exe` | `BOAT_API_KEY` + built-in `curl.exe` | `windows-2025` |
| Windows | ARM64 | `boatfactory-windows-arm64.exe` | `BOAT_API_KEY` + built-in `curl.exe` | `windows-11-arm` |
| Linux | x86_64 (`amd64`) | `boatfactory-linux-amd64` | `BOAT_API_KEY` + `curl` (GLIBC &le; 2.34) | `ubuntu-24.04` |
| Linux | ARM64 | `boatfactory-linux-arm64` | `BOAT_API_KEY` + `curl` (GLIBC &le; 2.34) | `ubuntu-24.04-arm` |

## Commands

| Command | What it does |
| --- | --- |
| `boatfactory autocaptain [--lanes logo,math] [--live]` | Grid fleet manager: reuses 1 Store Boat across lanes, stops Boats immediately, holds winners for `--human-ok`. |
| `boatfactory fleet --scenario logo\|evolution\|math [--live]` | Runs one multi-Boat ensemble via Boat Store and saves artifacts + receipts. |
| `boatfactory store [--live] [--write-proof]` | Explains the no-S3 Boat Store; `--live` runs a 2-Boat latency benchmark. |
| `boatfactory run --task "..." --expect "..."` | Single custom task: writer Boat -> separate compute-only Boat -> program + receipt -> human gate. |
| `boatfactory factory` | Built-in offline demo (audit -> pinned CrystalFab engine -> search -> gate -> proof). |
| `boatfactory possibilities` | Plain-language scenarios and ensemble guide. |
| `boatfactory context [--skill]` | Prints loaded factory rules, CrystalFab contract, and OpenAI 5-stage rules. |
| `boatfactory check` | Pre-run rules and security audit. |
| `boatfactory crystalfab [install]` | Shows or installs the pinned CrystalFab default engine (`zozo123/crystalfab @ ce48e61502e5`). |
| `boatfactory sources` | Lists the 20 pinned source repos (10 from OpenAI). |
| `boatfactory promote` | Standalone promotion gate check. |

## Dependencies

- **Runtime (prebuilt release binary)**: `BOAT_API_KEY` (from [boat.dev](https://boat.dev)) and `curl` (preinstalled on macOS, Windows 10/11, and standard Linux). No Boat CLI, no Blood, no Python, no repo checkout required.
- **Model providers**: Uses Boat's built-in `codex` (`gpt-6.3-astra`, default) and `claude-code` (`opus-5-6`, via `--model opus`) via the writer Boat.
- **Building from source**: [Blood 0.0.23](https://blood-lang.org/) and Clang 16+ (`cd boatfactory && blood build --release -o ../bin/boatfactory`).
- **Default engine**: [CrystalFab](https://github.com/zozo123/crystalfab) (pinned `ce48e61502e5e88cb57483df5eacae41c02d31fb`, Apache-2.0). Never vendored; no second scheduler is added.

## Enforced rules

1. **Pre-run audit fails closed** before creating any Boat.
2. **CrystalFab stays the single default engine** (pinned, Apache-2.0).
3. **Separate compute check is enforced**: writer Boats (`noEnv=false`) never check their own code; compute Boats (`noEnv=true`) have zero model credentials; model-written code never runs on your machine.
4. **Post-write secret scan** runs before anything enters the Store Boat or local disk.
5. **Zero-idle cleanup**: every Boat a run creates (Store, Writer, Compute) is stopped and counted honestly (`created` vs `stopped`).
6. **A person decides**: correct outputs stay **held** until `--human-ok`; wrong outputs are **rejected** even with `--human-ok`.
