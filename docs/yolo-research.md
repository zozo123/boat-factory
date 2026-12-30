# YOLO Cooling Search — Research & Benchmark Note

**Summary.** `boatfactory yolo` is a single-command multi-walker cooling search over CrystalFab:
- **Phase 1 — Liquid:** Launches `N` parallel writer Boats (default `4`, `--liquid-boats N`) from the same base commit with varied approaches, checked with a fast command (`lightly-checked`).
- **Phase 2 — Fleets:** Promotes the best-ranked candidate as Fleet 0 plus one seeded random survivor from a different lineage as Fleet 1, launching 2 parallel writer Boats that continue from their actual parent patches and share board notes only within their fleet.
- **Phase 3 — Crystal:** Promotes 1 leader, runs small surgical repairs from its actual patch (isolated from the board), checks with the full `--verify-cmd`, optionally runs `--break-cmd` on 1 separate `noEnv=true` Boat, and ends at the unchanged gate: **two distinct `noEnv=true` final checker Boats** + a real `--human-ok`.

Every attempt (failures included) is persisted under `<run_dir>/attempts/<id>/` with its patch, parent ID, approach, check result, and failure reason (inspired by GitSwarm, Shah et al., 2026; as that paper notes, research histories alone do not establish that reuse improves performance, so we claim no unmeasured reuse gain).

**Important separation:** The benchmark numbers in Section 2 come from a **Python search-rule simulation** on 5 mathematical/scientific test problems run across 30 `noEnv=true` Boats — separate from the live Blood `boatfactory yolo` CLI, which was validated end-to-end on a real 4-parallel-writer live run (Section 3).

## 1. Ideas Considered, Kept, and Dropped

All simulation runs used equal unified cost (`C_total = 320`: propose=1, cheap check=1, mid check=2, full check=4, reserving 8 units for final verification).

| Idea | Origin / Inspiration | Verdict | Why |
| --- | --- | --- | --- |
| **Staged-trigger cooling (`Liquid → Fleets → Crystal`)** | Simulated annealing (Kirkpatrick et al., 1983) + staged triggers | **Kept** | Beat fixed-schedule cooling on 4/4 Wave 2 held-out problems and beat constant-hot exploration by a wide margin. |
| **Counterexample feedback + persistent attempt ledger** | CEGIS / formal verification; GitSwarm (Shah et al., 2026) | **Kept** | Largest single gain in the Python simulation on discrete problems (60W/0L vs relay on Spin Glass, 51W/9L on TCR binding, Holm `p < 0.0001`). Every attempt persists with patch, parent, and failure reason. |
| **Role-free voluntary board + intra-fleet scoping** | Self-organizing shared board (Jha et al., 2026, s³, arXiv:2611.08615; note: Boats use off-the-shelf models, not RL training) | **Kept** | Lower repeat rate than fixed-interval sharing on 3/4 Wave 2 held-out problems; strictly isolated by fleet and never passed to final checkers. |
| **Seeded random distinct-lineage survivor at Liquid → Fleets** | Diversity preservation (critic fix) | **Kept (CLI)** | Prevents premature collapse to one lineage when fast checks are noisy; in our live 4-writer run (`yolo-1798664136-220019`), the random distinct survivor (`liq-3 → flt-1`) won Crystal. |
| **Unified budget, reserved final checkers, gate-leak lock, 1-min evidence receipt** | Multi-brain critique + evidence-first human review | **Kept** | Reserves final checkers first, blocks patches editing check scripts / CI workflows / bare test-runner suites (`pytest`, `tests/`, `conftest.py`, `pyproject.toml`, git renames), and enforces `decision=held` + distinct checker IDs. |
| **Optional Crystal destructive pass (`--break-cmd`)** | Property-based testing (Bombadil / Antithesis) | **Kept (opt-in)** | Runs a user-supplied fuzz/property command on 1 separate `noEnv=true` Boat inside the same cap before final checkers; `approve` enforces `breaker_ok=true` whenever `breaker_ran=true`. |
| **Chaperone rescue** (partial undo on stall) | Molecular chaperones | **Dropped (core)** | Beat `baseline_relay` on 3/5 Wave 4 held-out problems (`hp_folding`, `navier_stokes`, `tcr_binding`; lost on `nk_heldout` and `spinglass_heldout`), no Holm-significant edge. |
| **Affinity maturation** (per-candidate shrinking step) | Clonal selection (Burnet, 1959; Tonegawa, 1983) | **Dropped** | Phase-level cooling already narrows scope with lower repeat rate on Navier-Stokes (`5.94%` vs `13.35%`). |
| **Kinetic proofreading** (2 sequential cheap checks) | Biochemical error reduction (Hopfield, 1974) | **Dropped** | Lost to `baseline_relay` on both Wave 3 tuning problems (`12W/18L` NK, `7W/18L` Spin Glass); the extra cheap check cost more budget than it saved. |
| **Parallel tempering & Lévy flights** | Replica exchange (Swendsen & Wang, 1986); heavy-tailed jumps | **Dropped** | Parallel tempering lost on 4/4 Wave 2 held-out problems; Lévy flights lost on 3/4 (`nk_heldout` 7W/33L, `spinglass_heldout` 7W/27L, `navier_stokes` 17W/23L; 15W/14L on `hp_folding`). |

## 2. Python Search-Rule Simulation (60 Fresh Held-Out Seeds × 5 Problems = 2,100 Runs)

Executed in Python on 30 parallel `noEnv=true` small Boats (fresh seeds `3000..3059`, zero errors, unified cost `320`). Lower energy `E` is better. `p_holm` is the Holm-Bonferroni corrected two-sided sign-test p-value vs `baseline_relay` across the 5 non-baseline methods tested per problem.

| Held-out test problem (Python simulation) | `baseline_restarts` med [IQR] | `baseline_relay` med [IQR] | `yolo_final` med [IQR] | `yolo` vs restarts | `yolo` vs relay (W/L/T) | `p_holm` | Repeat % |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **Spin Glass 8×8** (physics) | `-0.203` [-0.234, -0.172] | `-0.297` [-0.328, -0.250] | **`-0.547`** [-0.578, -0.516] | 60W/0L/0T (100%) | **60W/0L/0T (100%)** | **`<0.0001`** | 2.96% |
| **TCR–pMHC Binding** (biophysics) | `-0.274` [-0.398, -0.102] | `-0.383` [-0.503, -0.196] | **`-0.512`** [-0.600, -0.390] | 58W/2L/0T (97%) | **47W/13L/0T (78%)** | **`<0.0001`** | 9.89% |
| **NK Rugged N=24 K=6** (evolution) | `0.372` [0.353, 0.385] | `0.342` [0.328, 0.358] | **`0.330`** [0.315, 0.348] | 49W/11L/0T (82%) | **39W/21L/0T (65%)** | `0.1367` | 7.95% |
| **Navier-Stokes 2D** (fluid PDE) | `-0.225` [-0.280, -0.168] | `-0.352` [-0.395, -0.306] | **`-0.388`** [-0.411, -0.348] | 57W/3L/0T (95%) | **37W/23L/0T (62%)** | `0.3698` | 5.94% |
| **HP Protein Folding L=28** | `-2.000` [-3.000, -1.000] | `-3.000` [-4.000, -2.000] | **`-3.000`** [-5.000, -2.000] | 43W/7L/10T (86%) | **25W/17L/18T (60%)** | `1.0000` | 18.24% |

**Honest caveats.** Only Spin Glass and TCR–pMHC reached `p_holm < 0.05` individually at `n=60`; NK, Navier-Stokes, and HP Folding (18 ties, median tied at `-3.0` with better Q1 `-5.0` vs `-4.0`) were directional wins. The 64×64 Navier-Stokes vorticity visualization (`assets/yolo-navier-stokes.png`) uses fixed representative forcing harmonics computed on `noEnv=true` Boat `bx_y3u3xu6r` (not an output of the CLI).

## 3. Live 4-Parallel-Writer CLI Validation

Live run `yolo-1798664136-220019` (`--liquid-boats 4 --max-boats 16 --seed 42`) executed in `108s` with `16/16` Boats cleaned:
- **Liquid:** 4 parallel writers + 4 `noEnv=true` stage checkers (`liq-0..3`, all passed `fast_test.py`, `SCORE 10`).
- **Fleets:** 2 parallel writers + 2 `noEnv=true` stage checkers (`flt-0` from best `liq-0`, `flt-1` from seeded random distinct lineage `liq-3`, both passed `fleet_test.py`, `SCORE 20`).
- **Crystal + Final Gate:** 1 leader (`cry-0` from `flt-1`) + 1 full stage checker (`SCORE 30`) + 2 distinct `noEnv=true` final checkers (`bx_ae99q36w`, `bx_3kvvunau`, both exit 0). Winner lineage: `base -> liq-3 -> flt-1 -> cry-0`, `decision: "held"`; `boatfactory promote` without `--human-ok` failed closed.

## 4. References

- Burnet, F. M. (1959). *The Clonal Selection Theory of Acquired Immunity*. Cambridge University Press.
- Hopfield, J. J. (1974). Kinetic Proofreading: A New Mechanism for Reducing Errors in Biosynthetic Processes Requiring High Specificity. *PNAS*, 71(10), 4135–4139.
- Jha, K., et al. (2026). s³: Self-organizing shared-board coordination among agents. arXiv:2611.08615.
- Kauffman, S. A., & Weinberger, E. D. (1989). The NK model of rugged fitness landscapes and its application to maturation of the immune response. *Journal of Theoretical Biology*, 141(2), 211–245.
- Kirkpatrick, S., Gelatt, C. D., & Vecchi, M. P. (1983). Optimization by Simulated Annealing. *Science*, 220(4598), 671–680.
- Lau, K. F., & Dill, K. A. (1989). A lattice statistical mechanics model of the conformational and sequence spaces of proteins. *Macromolecules*, 22(10), 3986–3997.
- Shah, V., et al. (2026). GitSwarm: Decentralized Compounding Inference. arXiv:2610.04862.
- Swendsen, R. H., & Wang, J.-S. (1986). Replica Monte Carlo Simulation of Spin-Glasses. *Physical Review Letters*, 57(21), 2607–2609.
- Tonegawa, S. (1983). Somatic generation of antibody diversity. *Nature*, 302, 575–581.
