# Boatfactory Roadmap (2027–2028)

Each item is one line and ships only when its evidence gate is met.

## Proven in v12.0.0
- **Typed writer failures + per-harness adapter table** (`ok`, `limit`, `stall`, `crash`, `timeout`) recorded in receipts — **Proven** by unit tests and 15-task benchmark.
- **Stall detection (`--stall-seconds`, default 180s) + same-Boat infra retry (up to 3x with session continuation)** — **Proven**: rescued all 3 v10.1 720s timeout tasks on the same 15-task benchmark (11/15 → 14/15 passed, 58/58 Boats verified HTTP 404, wallet unchanged at $69.32).
- **Display-only structured result JSON (`summary`, `files`, `why`) with one reminder** — **Proven**: captured on 14/14 passing runs without gating.
- **Per-attempt cost accounting (wall seconds, Boat-seconds, infra retries)** — **Proven** in receipts and evidence summaries. *Still unproven:* token counts reported 0 because Boat's prompt API did not include token usage fields on these runs; non-Codex harness session resume and multi-round quality retries remain unproven under live load.

## 2027 Q1
- Measure `low` vs `normal` vs `max` pass rate and dollars per held patch across 20 real open-source tasks — **Gate**: reproducible CSV with >=20 runs and zero leaked Boats.
- Add pre-warmed Boat base snapshots per language toolchain to cut cold-start time — **Gate**: median Boat setup time drops >=40% across 10 runs without weakening `noEnv=true` isolation.

## 2027 Q2
- Support structured JSON output (`--json`) on `run`, `ps`, and `diff` for CI and scripts — **Gate**: schema-validated in `verify-invariants.sh` with zero breaking changes to human output.
- Add per-run budget cap (`--max-dollars`) enforced against `/api/v1/limits` before each round — **Gate**: unit + live test proving a run halts cleanly before exceeding its cap.

## 2027 Q3
- Add read-only baseline test-count caching per repo commit so zero-test and regression guards tighten — **Gate**: zero false positives on 10 real repos with mixed pytest/cargo/go test suites.
- Support custom protected-path rules in `.boatfactory.json` on top of the built-in test/CI guard — **Gate**: end-to-end invariant test proves built-in rules cannot be weakened.

## 2027 Q4
- Publish signed release binaries with SLSA provenance for Linux (amd64/arm64) and macOS (arm64/x86_64) — **Gate**: clean install + checksum + provenance verification on a fresh Boat.
- Evaluate multi-harness rotation (`--harnesses`) on hard failures where a single harness stalls — **Gate**: >=15% rescue lift over single-harness `normal` on a 20-task hard set.

## 2028 Q1
- Add resumable multi-task runs (`--resume <batch-id>`) that skip already-held tasks — **Gate**: killed batch resumes cleanly with zero duplicate Boats or lost receipts.
- Add optional read-only PR draft export (`boatfactory diff <id> --pr-body`) without auto-pushing — **Gate**: verified offline with zero network writes.

## 2028 Q2
- Upstream CrystalFab engine upgrades via `engine.lock.json` only (never vendored) — **Gate**: all CI invariant checks pass on the new pinned commit.
- Stabilize `v10` CLI and receipt schema with backward-compatibility tests — **Gate**: 100% of v10 receipts verify cleanly under every minor release.

## 2028 Q3–Q4
- Publish open benchmark suite of 50+ real-world Boatfactory tasks with cost and rescue curves — **Gate**: public dataset and replayable commands with independent verification.
- Keep the binary 100% Blood, CLI-only, and Boat-only with zero runtime dependencies — **Gate**: `scripts/verify-invariants.sh` stays green on every commit.
