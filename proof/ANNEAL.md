# Blood Search Demo Proof (Genomics, Liquid, Protein Folding, Annealing)

- **Mode:** `live-boat-compute`
- **Task:** sum of squares 1..10 (expected `385`)
- **Recorded (UTC):** 2026-12-25T01:30:40Z
- **Boat compute sandbox:** `bx_4g3249kx` (noEnv=true, cleanup: `stopped`)

## Round 1 — Genomics + Liquid + Protein Folding

| Candidate | Flow | Output | Valid shape | Kept |
| --- | --- | --- | --- | --- |
| `formula_exact` | `liquid:fast-small` | `385` | true | true |
| `loop_exact` | `liquid:escalated-loop` | `385` | true | true |
| `off_by_one` | `liquid:fast-small` | `285` | false | false |
| `linear_sum_bug` | `liquid:fast-small` | `55` | false | false |

## Round 2 — Annealing + Consensus

| Read | Flow | Output | Valid shape | Kept |
| --- | --- | --- | --- | --- |
| `formula_exact#read1` | `anneal:narrow-consensus` | `385` | true | true |
| `formula_exact#read2` | `anneal:narrow-consensus` | `385` | true | true |

## Promotion Gate

- **Winner (`formula_exact`):** allowed=`false`, reasons=`missing human OK`
- **Rejected (`off_by_one`):** allowed=`false`, reasons=`failed compute check, missing human OK, failed test result`
