# Conviction Audit (v7.0.0 Rewrite)

Every command, phase, flag, and module in `boatfactory` v6.3.0 (`cf4a4f0`) audited against one bar: **is it proven live and covered by tests, or is it unproven complexity?**

## Summary

- **Keep (high conviction):** one front-door command (`run`) with 1 writer Boat + 1 check Boat, at most 1 clean-base retry with a stripped handoff note on genuine task failure, `git`-based check-file protection, two distinct `noEnv=true` final checker Boats, receipt + `promote --human-ok` / `apply --human-ok` / `diff`, API-confirmed Boat cleanup, evidence summary, `--detach`, `ps`, `logs`, `stop`, `gc`, `doctor`, `engine` (CrystalFab pin), `version`, `help`.
- **Unproven -> Cut:** multi-phase Liquid/Fleets/Crystal search (`yolo`), overlapping orchestration commands (`loop`, `spawn`, `fanout`, `fleet`, `autocaptain`, `store`, `relay`, `fractal`, `blind`, `queue`, `factory`, `status`, `attach`, `base`, `limits`, `context`, `sources`, `check`), auto self-update, and unused flags.

## Audit Table

| Part | Type | Evidence (live runs & tests) | Verdict |
| --- | --- | --- | --- |
| `run "<task>" --workspace .` (1 writer + 1 check -> 2 final `noEnv=true` checkers) | Command | Proven live across 10+ real tasks: e.g. `run-1798678133-528373` (4 Boats, held, promoted, applied), `run-1798678210-202484` (markdown), `run-1798679187-39094` (markdown), `run-1798679288-495133` (markdown), `run-1798679465-768711` (bottle), `run-1798679803-315081` (mistune). Covered by unit & property tests. | **Keep** |
| Single clean-base retry with stripped `.boatfactory/handoff.md` note | Phase | Note capture, 600-char cap, sanitization, symlink-safe fallback, scratch stripping, and untrusted fencing are unit-tested. **Not proven live:** `run-1798677978-8093` was a v6 `yolo` run whose checks failed with `No module named pytest` (a setup error), not a genuine task failure, so it does not show the retry working. Unit test: a genuine task failure gets exactly one retry costing 2 more Boats; infra errors and zero-test results get none. | **Keep** (cheap, at most +2 Boats; unproven live) |
| Check-file protection via `git` in a scratch tree (`patch.blood`, `checks.blood`) | Module | 34+ adversarial unit/property tests covering path traversal, C-quoted headers, renames, stdlib shadowing, test/config edits, and base-file restoration on final checkers. | **Keep** |
| Receipt verification, `promote --human-ok`, `apply --human-ok`, `diff` (`approve.blood`, `gate.blood`, `ledger.blood`) | Command / Module | Proven live end-to-end (`run-1798678133-528373`); SHA-256 disk check, distinct checker IDs, local ledger lookup, and `--human-ok` enforcement covered by property tests. | **Keep** |
| API-confirmed Boat cleanup (`boat.blood`, `boats.log`, `stop`, `gc`) | Command / Module | Every Boat confirmed HTTP 404 across live runs; killed-process cleanup proven live in `loop-1798678173-844800` (`boats_cleaned=1`, 404) and tested in `ledger.blood`. | **Keep** |
| Evidence summary (original goal, changed/added files, untrusted note, conditional `Next command`) | Phase | Proven live and unit-tested; rejected runs no longer suggest `promote`. | **Keep** |
| `--detach`, `__detach-launch`, `ps`, `logs`, `stop`, `gc` | Command / Flag | Detached start smoke-tested on Linux, macOS (arm64 + Intel), and Windows (x64 + arm64) in CI; dead PIDs reconciled to `exited` in `ledger.blood`. | **Keep** |
| `doctor`, `engine` (`engine.lock.json` CrystalFab pin), `version`, `help` | Command / Module | Verified in CI; preserves hard rule that CrystalFab is pinned as default engine and not vendored. | **Keep** |
| Step 2 multi-phase escalation: Liquid, Fleets, Crystal (`yolo`, `yolo.blood`, `__yolo-attempt`) | Phase / Command / Module | **Unproven:** 0 genuine first-failure task rescues across 12 real OSS tasks (6 in Stage 2 comparison, 6 in `kabbalah-flow`). Added ~2,300 lines and subprocess fan-out complexity. | **Unproven -> Cut** |
| `--effort`, `--max-boats`, `--fast-cmd`, `--fleet-cmd`, `--break-cmd`, `--liquid-boats`, `--seed` | Flags | Only existed to tune multi-phase `yolo` search budgets; unneeded with 1 writer + at most 1 retry (4–6 Boats fixed). | **Unproven -> Cut** |
| `loop` (`loop.blood`, multi-harness racing, `--review`, `--max-iters`, `--from`) | Command / Module | Overlapped with `run`; only `upload_workspace_to_boat` and `run_checker_once` were needed (folded into `run.blood`). | **Unproven -> Cut** |
| `spawn`, `fanout`/`wave` (`race.blood`) | Command / Module | Overlapped with `run --detach`; multi-track wave fan-out unproven live. | **Unproven -> Cut** |
| `fleet`, `autocaptain`/`captain`, `store`, `factory`/`e2e`, `anneal` (`fleet.blood`, `captain.blood`, `store.blood`, `factory.blood`, `anneal.blood`, `properties.blood`) | Commands / Modules | Synthetic logo/math/evolution demos and Store Boat machinery; never needed for real repo workflows (~2,500 lines). | **Cut** |
| `fractal` (`fractal.blood`) | Command / Module | 1,781 lines of recursive tree orchestration; unproven live. | **Unproven -> Cut** |
| `relay` (`relay.blood`) | Command / Module | 1,220 lines of scored multi-leg relay; unproven live for real repo fixes. | **Unproven -> Cut** |
| `blind` (`blind.blood`), `queue` (`queue.blood`) | Commands / Modules | 1,352 lines of blind-pair and merge-queue bisect; unproven live. | **Unproven -> Cut** |
| `status`, `attach`, `base`, `limits`, `context` (`control.blood`) | Commands / Module | Overlapping wrappers around `ps`, `logs`, `stop`, `gc`, and `doctor`. | **Cut** |
| `sources`, `check` (`data.blood`) | Commands / Module | 440 lines of embedded repo snapshots and lock copies; `engine.lock.json` pin stays in `engine.blood`. | **Cut** |
| Auto self-update (`update.blood`) | Module | Network side-effect on CLI startup; unproven and unnecessary. | **Cut** |
| Toy single-program mode (`run --task ... --expect ...`) | Mode | Superseded by repo-first `boatfactory run "<task>" --workspace .`. | **Cut** |
| `docs/yolo-research.md` | Doc | Research notes for the deleted `yolo` search mode. | **Cut** |
