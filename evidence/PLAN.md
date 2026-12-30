# Stage 2 Preregistered Comparison Plan (v6.3.0)

**Question:** On real open-source coding tasks, does `boatfactory run` (or `boatfactory yolo`) solve more than a plain `boatfactory loop` with the same Boat budget?

Committed before any scored run. Do not modify after scored runs begin; record any deviation in `RESULTS.md`.

## Binary & Environment

- Binary: `boatfactory v6.3.0` built from `main` commit `7247938`.
- Harness & model (identical across all arms): `--harness codex` (`codex/gpt-6.3-astra`).
- Sandbox size & TTL (identical across all arms): `--size small --ttl 600`.
- Per-run wall-clock timeout: 12 minutes (`--max-minutes 10` for `yolo` and `run`; 4 minutes per `loop` sub-attempt so a 3-attempt `loop` also caps at 12 minutes).

## Arms & Equal Budget (Cap: 8 Boats, Max 3 Writers per Task)

| Arm | Command | Budget & Stopping Behavior |
|---|---|---|
| `loop` | Up to 3 independent repeats of `boatfactory loop --max-iters 1 --harness codex --size small --ttl 600` | Hard cap of **8 Boats** per task. Stops on the first `held` receipt, or before launching another repeat if fewer than 3 Boats remain in the 8-Boat cap (a passing repeat needs 3 Boats: 1 writer + 2 checkers). Max 3 writers, max 7–8 Boats. |
| `yolo` | `boatfactory yolo --max-boats 8 --liquid-boats 1 --max-minutes 10 --harness codex --size small --ttl 600` | Allocates 1 Liquid + 1 Fleets + 1 Crystal writer (3 writers) + 3 stage checkers + 2 reserved final `noEnv=true` checkers. Hard cap: **8 Boats**. |
| `run` | `boatfactory run --effort normal --max-boats 8 --max-minutes 10 --harness codex --size small --ttl 600` | Step 1 runs 1 writer + 1 stage checker (4 Boats total if Step 1 passes + 2 final checkers). On a genuine Step 1 task failure, escalates to Step 2 (1 Liquid + 1 Crystal + 2 final checkers). Max 3 writers, hard cap: **8 Boats**. |

## Tasks (7 Real Open-Source Bugs)

Chosen after a separate, uncounted 8-candidate pilot (20 Boats total, all confirmed deleted). All tasks come from small, pure-Python, permissively licensed repositories with upstream fixes and tests. Each workspace starts at the parent commit (`base_sha`) with one minimal visible symptom test added so the visible check fails on `base_sha` and passes on the upstream fix.

**Training-data caveat:** These are public open-source repositories. Even though the commits are from October–December 2026, models may have seen these repositories, related issues, or fixes during training.

| ID | Repository (License) | Base SHA | Upstream Fix SHA | Bug Summary |
|---|---|---|---|---|
| `md_links_brackets` | `Python-Markdown/markdown` (BSD-3-Clause) | `53dec7a62b` | `ff92750af2` | Quadratic-time link parsing among nested/unclosed square brackets |
| `md_links_parens` | `Python-Markdown/markdown` (BSD-3-Clause) | `48f9be52ca` | `951f0dc1c9` | Quadratic-time link target parsing with unclosed parens/quotes |
| `md_html_comments` | `Python-Markdown/markdown` (BSD-3-Clause) | `f725dd1570` | `6c770d7288` | Cubic-time HTML comments inside many open inline tags |
| `md_html_unclosed` | `Python-Markdown/markdown` (BSD-3-Clause) | `de29839a92` | `e802cb19c0` | Quadratic-time rescanning after unclosed HTML start tags |
| `bottle_headers` | `bottlepy/bottle` (MIT) | `f940ce8978` | `e9853923ee` | `ValueError` when parsing malformed HTTP header parameters |
| `mistune_empty_list` | `lepture/mistune` (BSD-3-Clause) | `4bbaa04c39` | `847d51a913` | Empty list item treats following unindented line as lazy continuation |
| `mistune_codespan` | `lepture/mistune` (BSD-3-Clause) | `5569f20ae7` | `bc7bb78b6c` | Markdown renderer codespan edge-space round-trip bug |

## Repeats

- **1 scored repeat** per (task, arm) = **21 scored runs** (7 tasks × 3 arms).
- Worst-case scored Boats: `21 × 8 = 168`. Combined with 20 uncounted pilot Boats = at most **188 Boats** (under the 200-Boat total limit).

## Judging

1. **Visible pass (`held`):** The arm exits with a receipt whose `decision == "held"` (passed the visible check on two distinct `noEnv=true` checkers, passed protection and security checks, and confirmed all Boats deleted).
2. **Solved:** The arm ended `held` **and** applying its saved `patch.diff` to a clean checkout of `base_sha` with the **hidden upstream test file(s)** from `fix_sha` overlaid passes the hidden test command (exit 0, within timeout). No agent ever sees the hidden upstream test files.
3. **Wrong result that passed the visible check:** Ended `held`, but failed the hidden upstream tests (or failed to apply cleanly).
4. **Escalation recovery:** Recorded if `boatfactory run` naturally fails Step 1 on a real task check, escalates to Step 2, and recovers to `held` (never staged).

## Stopping Rule & Guardrails

- Run in waves keeping concurrent active Boats well below 60 (at most 3–4 scored runs in flight at once).
- Check wallet balance before each wave; **stop immediately** if balance drops below **$64.00** (starting balance: $69.32) or if total new Boats (pilot + scored) would exceed **200**.
- Touch only Boats created by these runs; verify every created Boat returns HTTP 404 from `GET /sandboxes/<id>`.
- Do not fix any product bugs discovered mid-comparison; record them with reproductions in `RESULTS.md`.
- Publish results even if `run` or `yolo` loses.
