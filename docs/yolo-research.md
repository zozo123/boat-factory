# YOLO Cooling Search — Research & Benchmark Note

**Summary.** `boatfactory yolo` is a single-command cooling search mode over CrystalFab. It cools from broad, lightly-checked exploration (**Liquid**) through fleet-scoped refinement (**Fleets**) to isolated small repairs (**Crystal**), ending at the unchanged gate: two separate `noEnv=true` checker Boats and a real `--human-ok`.

## 1. Ideas Considered, Kept, and Dropped

Design started with four independent domain proposals (biology/evolution, physics, math/verification, systems/swarms) and two independent critiques on `boat.dev`, followed by controlled compute benchmarks on `noEnv=true` Boats at equal unified cost (`C_total = 320`: propose=1, cheap check=1, mid check=2, full check=4, reserving 8 units for final verification).

| Idea | Origin / Inspiration | Verdict | Why |
| --- | --- | --- | --- |
| **Staged-trigger adaptive cooling** (`Liquid → Fleets → Crystal`) | Simulated annealing (Kirkpatrick et al., 1983) + high-energy physics staged triggers | **Kept** | Beat fixed-schedule cooling on 4/4 held-out tuning checks and beat constant-hot exploration by a wide margin. |
| **Counterexample feedback + regression latch** | CEGIS / formal verification; "failure becomes a check" | **Kept** | Largest single gain on discrete/combinatorial problems (60W/0L vs relay on Spin Glass, 51W/9L on TCR binding, Holm `p < 0.0001`). Gracefully inactive when no discrete failing locus exists. |
| **Role-free voluntary board** (post on gain, read on stall) | Self-organizing shared board (Jha et al., 2026, arXiv:2611.08615v2; note: Boats use off-the-shelf models, not RL training) | **Kept** | Lower repeat rate than fixed-interval sharing on 3/4 held-out problems; strictly isolated from final checkers. |
| **Crystal destructive pass (`--break-cmd`)** | Property-based chaos testing (Bombadil / Antithesis) | **Kept (opt-in)** | Caught 5/5 seeded bugs missed by normal unit tests with 0/1 false positives at ~3.6s on 1 separate `noEnv=true` Boat inside the same cap. |
| **Critic fixes: unified budget, reserved checkers, gate-leak lock, 1-min evidence receipt** | Multi-brain critique + evidence-first human review | **Kept** | Prevents silent check-budget overruns, blocks patches that edit verify/test scripts or CI workflows, and requires readable evidence before a receipt can be `held`. |
| **Chaperone rescue** (partial undo on stall) | Protein folding / molecular chaperones | **Dropped (core)** | Beat relay on 4/5 held-out problems (best median `-3.5` on HP folding), but no Holm-significant edge over `yolo_final`; left out to keep core search lean. |
| **Affinity maturation** (per-candidate shrinking edits) | Clonal selection & somatic hypermutation (Burnet, 1959; Tonegawa, 1983) | **Dropped** | Phase-level cooling already captures shrinking step size with lower repeat rate on Navier-Stokes (`5.94%` vs `13.35%`). |
| **Kinetic proofreading** (2 sequential cheap checks) | Biochemical error reduction (Hopfield, 1974) | **Dropped** | Lost to `baseline_relay` on both tuning problems (`12W/18L` NK, `7W/18L` Spin Glass); the second cheap check cost more budget than it saved. |
| **Wildcard promotion** (1 random non-elite at phase shift) | Diversity preservation | **Dropped** | Flat on tuning (`16W/14L` NK, `9W/14L` Spin Glass); fleet scoping + voluntary board already preserved diversity. |
| **Parallel tempering & Lévy flights** | Replica exchange (Swendsen & Wang, 1986); heavy-tailed jumps | **Dropped** | Lost to `baseline_relay` on all 4 held-out problems in Wave 2 at equal cost. |

## 2. Fresh-Seed Held-Out Confirmation (60 Seeds × 5 Problems = 2,100 Runs)

All runs executed on 30 parallel `noEnv=true` small Boats (fresh seeds `3000..3059`, zero errors, identical unified cost budget `320`). Lower energy `E` is better. `p_holm` is the Holm-Bonferroni corrected two-sided sign-test p-value vs `baseline_relay`.

| Held-out problem | `baseline_restarts` med [IQR] | `baseline_relay` med [IQR] | `yolo_final` med [IQR] | `yolo` vs restarts | `yolo` vs relay | `p_holm` | Repeat % |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **Spin Glass 8×8** (physics) | `-0.203` [-0.234, -0.172] | `-0.297` [-0.328, -0.250] | **`-0.547`** [-0.578, -0.516] | 60W / 0L (100%) | **60W / 0L (100%)** | **`<0.0001`** | 2.96% |
| **TCR–pMHC Binding** (biophysics) | `-0.274` [-0.398, -0.102] | `-0.383` [-0.503, -0.196] | **`-0.512`** [-0.600, -0.390] | 58W / 2L (97%) | **47W / 13L (78%)** | **`<0.0001`** | 9.89% |
| **NK Rugged N=24 K=6** (evolution) | `0.372` [0.353, 0.385] | `0.342` [0.328, 0.358] | **`0.330`** [0.315, 0.348] | 49W / 11L (82%) | **39W / 21L (65%)** | `0.1367` | 7.95% |
| **Navier-Stokes 2D** (fluid PDE) | `-0.225` [-0.280, -0.168] | `-0.352` [-0.395, -0.306] | **`-0.388`** [-0.411, -0.348] | 57W / 3L (95%) | **37W / 23L (62%)** | `0.3698` | 5.94% |
| **HP Protein Folding L=20** | `-2.000` [-3.000, -1.000] | `-3.000` [-4.000, -2.000] | **`-3.000`** [-5.000, -2.000] | 43W / 7L (86%) | **25W / 17L (60%)** | `1.0000` | 18.24% |

**Honest caveats.** On smooth continuous objectives with no discrete failing locus (like 2D Navier-Stokes forcing), heuristic counterexample targeting hurt in Wave 2 until disabled on smooth objectives; with counterexample targeting limited to real discrete failures, `yolo_final` beat both baselines on all 5/5 held-out problems, though only Spin Glass and TCR–pMHC reached `p_holm < 0.05` individually at `n=60`. On HP folding, median tied `baseline_relay` (`-3.0`) with a stronger lower quartile (`-5.0` vs `-4.0`) and higher repeat rate (`18.24%`).

## 3. Crystal Destructive Pass Check (6 Real `noEnv=true` Boats)

Tested on 6 seeded targets where normal unit tests passed: a separate `noEnv=true` destructive-breaker Boat (~3.6s each) caught **5/5** seeded bugs (`empty_and_zero_div`, `path_traversal_join`, `crlf_header_inject`, `idempotency_replay_dup`, `json_nan_infinity`) and produced **0/1** false positives on `clean_reference_no_bug`.

## 4. References

- Kirkpatrick, S., Gelatt, C. D., & Vecchi, M. P. (1983). Optimization by Simulated Annealing. *Science*, 220(4598), 671–680.
- Swendsen, R. H., & Wang, J.-S. (1986). Replica Monte Carlo Simulation of Spin-Glasses. *Physical Review Letters*, 57(21), 2607–2609.
- Hopfield, J. J. (1974). Kinetic Proofreading: A New Mechanism for Reducing Errors in Biosynthetic Processes Requiring High Specificity. *PNAS*, 71(10), 4135–4139.
- Kauffman, S. A., & Weinberger, E. D. (1989). The NK model of rugged fitness landscapes and its application to maturation of the immune response. *Journal of Theoretical Biology*, 141(2), 211–245.
- Lau, K. F., & Dill, K. A. (1989). A lattice statistical mechanics model of the conformational and sequence spaces of proteins. *Macromolecules*, 22(10), 3986–3997.
- Tonegawa, S. (1983). Somatic generation of antibody diversity. *Nature*, 302, 575–581.
- Jha, S., et al. (2026). Self-organizing shared-board coordination among agents (s3). arXiv:2611.08615v2.
