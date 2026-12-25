# What you can build with boatfactory v2.5

> Boat factory is your low-maintenance, affordable BFF

**boatfactory** runs an **ensemble** (several isolated cloud VMs working on one problem in parallel or across rounds) on [boat.dev](https://boat.dev) **Boats** (cloud Linux virtual machines). One or more **writer Boats** (with model access, `noEnv=false`) propose candidates, separate **compute-only Boats** (zero model credentials, `noEnv=true`) test and score them, a **Store Boat** shares files without Amazon S3, and a **person** decides whether to promote the result.

## 1. Scenarios you can run today

| Scenario | Pattern | What the fleet does | Command |
| --- | --- | --- | --- |
| **Single custom task** | 1 writer -> 1 checker -> gate | Writes a small program for your task, checks exact output on a separate compute Boat, saves program + receipt. | `boatfactory run --task "..." --expect "..."` |
| **Logo design (linear task)** | 1 writer -> 3 SVG candidates -> 1 compute checker -> human pick | Proposes 3 distinct SVG brand marks, uploads them to the Store Boat, verifies valid XML/viewBox/no-scripts/palette on a compute Boat, and holds all 3 for a person to choose. | `boatfactory fleet --scenario logo --live` |
| **Bioinformatics: Tree of Life** | 4 founder clades -> 3 generations -> 2 compute Boats -> lineage tree | Evolves a small population of synthetic 24-nt DNA motifs across 3 generations (mutation + selection + fitness scoring on separate compute Boats) and outputs a Newick tree, JSON lineage, and SVG tree. *(Small synthetic demo, not biological discovery.)* | `boatfactory fleet --scenario evolution --live` |
| **Hard physics / math** | 3 parallel methods -> 2 independent compute Boats -> cross-check | Solves Pell's equation `x^2 - 61*y^2 = 1` (fundamental solution `x = 1766319049, y = 226153980`, unreachable by brute force) via 3 distinct algorithms in parallel, runs them on Compute Boat 1, and cross-checks exact arithmetic on Compute Boat 2. *(Classical math verification, not a new proof.)* | `boatfactory fleet --scenario math --live` |
| **Indie S3 benchmark** | 1 Store Boat + 1 Worker Boat | Starts an in-RAM HTTP object store on one Boat, exposes it over HTTPS, and measures real Boat-to-Boat `PUT` and `GET` latency for 1 KB and 64 KB objects. | `boatfactory store --live` |

## 2. Other possibilities the same fleet unlocks

- **CI workflow optimization ("vibe optimization")**: propose 5-20 build/test split configs, time each on a compute-only Boat, keep the fastest valid survivor across rounds.
- **Compiler, kernel, and parser fuzzing**: writer Boats propose edge-case test generators; compute Boats run them against a target binary and upload only crashing inputs to the Store Boat.
- **Multi-solver benchmarks**: pit 3 algorithms (for example, dynamic programming, SAT, and branch-and-bound) against the same test harness in parallel and keep the fastest verified solver.
- **Data-pipeline and schema validation**: generate transform scripts, test them on synthetic fixtures inside `noEnv=true` Boats, and emit a signed receipt before any real data is touched.
- **Design and diagram iteration**: generate several SVG/HTML visual layouts, check automated layout/accessibility rules on compute Boats, and present the top 3 to a person.
- **Repository PR factory (CrystalFab)**: turn a GitHub issue into a reviewed pull request using the pinned CrystalFab engine (`zozo123/crystalfab`) without adding a second scheduler.

## 3. How the ensemble actually runs

1. **Pre-run audit (fail closed)**: checks the pinned CrystalFab commit, all 20 pinned source repos, and scans for leaked keys before creating any Boat.
2. **Start the Store Boat**: creates one `noEnv=true` Boat running an in-RAM (`/dev/shm`) HTTP `PUT`/`GET`/`/_list` server on port 8765, exposed on a Boat HTTPS URL (`POST /sandboxes/{id}/host`) and protected by a per-run `X-Store-Token` header.
3. **Propose candidates**: a writer Boat (`noEnv=false`) receives the loaded factory context (`AGENTS.md`, CrystalFab contract, OpenAI 5-stage rules) and proposes candidates. The coordinator scans the output for secrets and uploads clean candidates to the Store Boat.
4. **Verify and evolve on compute-only Boats**: one or more `noEnv=true` compute Boats pull candidates **directly** from the Store Boat over HTTPS, execute or score them, and push scores, offspring populations, and artifacts back to the Store Boat.
5. **Pull artifacts and stop every Boat**: the coordinator downloads the final artifacts and scores from the Store Boat, saves receipts locally, and stops every Boat the run created (Store + Writer + Compute).
6. **Human promotion gate**: correct results stay **held** until a person reviews the saved artifacts and passes `--human-ok`. Wrong results are **rejected** even with `--human-ok`.

## 4. How indies share files without Amazon S3

Many indie builders do not want to set up an AWS account, S3 bucket, or IAM keys just to pass files between cloud sandboxes. **Boat Store** walks around S3 using one extra `noEnv=true` Boat:

- **Where files live**: in RAM (`/dev/shm/bfstore`) on the Store Boat during the run — fast, ephemeral, zero disk cleanup.
- **How Boats talk**: `POST /sandboxes/{id}/host` registers an HTTPS subdomain for port 8765 on the Store Boat. Every compute Boat and the local coordinator read and write directly over HTTPS with `curl` and the per-run `X-Store-Token` header.
- **Who writes what**:
  - **Coordinator** writes initial briefs and secret-scanned writer outputs (`PUT /<scenario>/...`) and pulls final artifacts (`GET /_list`, `GET /...`).
  - **Compute Boats** pull candidates (`GET`), write scores, next-generation populations, and verification JSON (`PUT`).
  - **Writer Boats** never receive the store token; their text is always scanned by the coordinator first.
- **Cost & lifecycle**: one small Boat for the duration of the run (typically 30-120 seconds), stopped automatically when the run ends.
