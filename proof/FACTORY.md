# Factory proof: boatfactory factory

- Command: `boatfactory factory` (written in the Blood language, no Python on your machine)
- Started at: 2026-12-25T02:16:32.940302617Z
- Search checks: live-boat-compute
- Live closed loop: true
- Human OK: false
- Passed: true

## 1. Pre-run check

| Check | Result | Detail |
| --- | --- | --- |
| rules:pinned-engine | PASS | zozo123/crystalfab @ ce48e61502e5 |
| rules:pinned-sources | PASS | 20 pinned repos (10 openai/*), 0 bad pins |
| split:stage-contract | PASS | rules -> split -> build -> review -> ship (single engine: CrystalFab) |
| review:security-scan | PASS | clean (no API keys or forbidden terms found) |
| ship:least-privilege-gate | PASS | compute-only Boats use noEnv=true; promotion always requires human OK |

## 2. Pinned CrystalFab engine

- Pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Checkout HEAD matches pin: true
- swf built from the pinned commit: true swf 2.6.0
- swf phase: phase=liquid, mode=anneal, authority=search-only

## 3. Search and check

| Candidate | Output | Kept |
| --- | --- | :---: |
| `formula_exact` | 385 | yes |
| `loop_exact` | 385 | yes |
| `off_by_one` | 285 | no |
| `linear_sum_bug` | 55 | no |

Winner: `formula_exact`

## 4. Closed loop on live Boats

| Case | Output | Expected | Gate |
| --- | --- | --- | --- |
| good path 1 | 385 | 385 | held: missing human OK |
| good path 2 | 25 | 25 | held: missing human OK |
| rejection case, wrong expected output | 385 | 999 | rejected: failed compute check, missing human OK, failed test result |

## 5. Promotion gate

- Winner decision: held: missing human OK

## 6. Boats

- Created: 6
- Stopped: 6
