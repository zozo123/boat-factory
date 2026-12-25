# Stress proof

Earlier recorded run, from before the Blood CLI. The unit checks then ran with `python -m unittest`, and the gate CLI then was `python -m factory promote`. The current commands are `boatfactory check` and `boatfactory promote`.

This file records the stress run: repeated modes, several compute Boats, and
failure cases that the promotion gate must reject. It lists only what ran.

- Started at: 2026-12-24T22:15:10Z
- Written at: 2026-12-24T22:19:23Z
- Factory commit: 2eab610c01d1e33f7d2bb03f068d2ae8c0139e83
- Working tree clean at start: True
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Source lock: `20 repos`

## Summary

| Step | Result | Detail |
| --- | --- | --- |
| unit and property checks | pass | exit 0 |
| local CrystalFab demo, repeat 1 | pass | run 1125a686, tests_passed=True, sandbox local:work |
| local CrystalFab demo, repeat 2 | pass | run 91c0e8c7, tests_passed=True, sandbox local:work |
| Boat-only CrystalFab demo, repeat 1 | pass | run 1aeeb8df, tests_passed=True, sandbox swf-demo-1-crystalfab-1aeeb8df |
| Boat-only CrystalFab demo, repeat 2 | pass | run d48a65a2, tests_passed=True, sandbox swf-demo-1-crystalfab-d48a65a2 |
| Boat with inference, repeat 1 | pass | bx_ug8xvfcc, status finished, model gpt-6.3-astra, reply 'pong' |
| Boat with inference, repeat 2 | pass | bx_jr8p78pp, status finished, model gpt-6.3-astra, reply 'pong' |
| compute Boat 1 | pass | bx_8ak3ygmm, exit 0, output '42', compute_ok=True, no credentials=True |
| compute Boat 2 | pass | bx_6zs2n8gc, exit 0, output '285', compute_ok=True, no credentials=True |
| compute Boat 3 | pass | bx_cj5e4pet, exit 0, output '1ab9c1f54f366d1afd4e791295f3842df48a2eda51eccd5f8d8f87e5397bc1c4', compute_ok=True, no credentials=True |
| compute Boat 4 | pass | bx_bbrtdfjv, exit 0, output '1024', compute_ok=True, no credentials=True |
| compute Boat 5 | pass | bx_c7dn7xdx, exit 0, output '21', compute_ok=True, no credentials=True |
| compute Boat with a command that exits 3 | failed as expected | bx_ng4kqskk, exit 3, output 'boom', compute_ok=False, no credentials=True |

## Promotion gate cases

The promotion gate is `factory/promotion.py`. It decides whether a change may move forward.

| Case | Allowed | Reasons | As expected |
| --- | --- | --- | --- |
| all gates satisfied | True | - | yes |
| missing proof | False | missing proof | yes |
| failed compute check (Boat whose command exited 3) | False | failed compute check | yes |
| missing human OK | False | missing human OK | yes |
| empty test result ({}) | False | empty test result | yes |
| empty test result (blank text) | False | empty test result | yes |
| forged test result (passed=True, exit code 1) | False | forged test result | yes |
| forged test result (passed=True, no output) | False | forged test result | yes |

## Sandboxes

Only sandboxes created by this run were stopped.

- Created: bx_ug8xvfcc, bx_jr8p78pp, bx_8ak3ygmm, bx_6zs2n8gc, bx_cj5e4pet, bx_bbrtdfjv, bx_c7dn7xdx, bx_ng4kqskk
- Stopped: bx_ug8xvfcc, bx_jr8p78pp, bx_8ak3ygmm, bx_6zs2n8gc, bx_cj5e4pet, bx_bbrtdfjv, bx_c7dn7xdx, bx_ng4kqskk
- Created but not stopped: none

## Commands

### unit and property checks: `python -m unittest discover -s tests -v`

- Executed: True
- Exit code: 0

```
test_crystalfab_is_the_engine (test_catalog.CatalogTests.test_crystalfab_is_the_engine) ... ok
test_twenty_sources_are_pinned (test_catalog.CatalogTests.test_twenty_sources_are_pinned) ... ok
test_boat_modes_keep_inference_off_the_compute_boat (test_properties.PropertyTests.test_boat_modes_keep_inference_off_the_compute_boat) ... ok
test_engine_pin_is_a_full_sha (test_properties.PropertyTests.test_engine_pin_is_a_full_sha) ... ok
test_every_source_pin_is_a_full_sha_and_has_a_license (test_properties.PropertyTests.test_every_source_pin_is_a_full_sha_and_has_a_license) ... ok
test_percent_change_matches_generated_ratios (test_properties.PropertyTests.test_percent_change_matches_generated_ratios) ... ok
test_percent_change_rejects_generated_zeros (test_properties.PropertyTests.test_percent_change_rejects_generated_zeros) ... ok
test_promote_command_exit_codes_follow_the_gate (test_properties.PropertyTests.test_promote_command_exit_codes_follow_the_gate)
The CLI entry point `python -m factory promote` uses the same gate. ... ok
test_promotion_gate_accepts_generated_real_passes (test_properties.PropertyTests.test_promotion_gate_accepts_generated_real_passes) ... ok
test_promotion_gate_allows_only_complete_evidence (test_properties.PropertyTests.test_promotion_gate_allows_only_complete_evidence)
Generated evidence through the factory's own gate, factory.promotion.decide_promotion. ... ok
test_promotion_gate_rejects_empty_and_forged_test_results (test_properties.PropertyTests.test_promotion_gate_rejects_empty_and_forged_test_results) ... ok
test_repo_files_do_not_name_the_forbidden_sandbox (test_properties.PropertyTests.test_repo_files_do_not_name_the_forbidden_sandbox) ... ok
test_stress_gate_cases_reject_each_failure (test_properties.PropertyTests.test_stress_gate_cases_reject_each_failure)
The stress runner's failure cases go through the factory gate and are rejected. ... ok

----------------------------------------------------------------------
Ran 13 tests in 0.419s

OK
```

### local CrystalFab demo, repeat 1: `uv run crystalfab demo --brief`

- Executed: True
- Exit code: 0

```
scripted replay 1125a686: passed
.factory/1125a686/report.json
```

### local CrystalFab demo, repeat 2: `uv run crystalfab demo --brief`

- Executed: True
- Exit code: 0

```
scripted replay 91c0e8c7: passed
.factory/91c0e8c7/report.json
```

### Boat-only CrystalFab demo, repeat 1: `uv run crystalfab demo --brief --sandbox boat  # target repo zozo123/crystalfab`

- Executed: True
- Exit code: 0

```
scripted replay 1aeeb8df: passed
.factory/1aeeb8df/report.json
```

### Boat-only CrystalFab demo, repeat 2: `uv run crystalfab demo --brief --sandbox boat  # target repo zozo123/crystalfab`

- Executed: True
- Exit code: 0

```
scripted replay d48a65a2: passed
.factory/d48a65a2/report.json
```

### Boat with inference, repeat 1: `Boat prompt: reply with the single word pong`

- Executed: True
- Exit code: 0
- Cleanup: stopped

### Boat with inference, repeat 2: `Boat prompt: reply with the single word pong`

- Executed: True
- Exit code: 0
- Cleanup: stopped

### compute Boat 1: `python3 -c 'print(6 * 7)'`

- Executed: True
- Exit code: 0
- Cleanup: stopped

```
42
```

### compute Boat 2: `python3 -c 'print(sum(i * i for i in range(10)))'`

- Executed: True
- Exit code: 0
- Cleanup: stopped

```
285
```

### compute Boat 3: `python3 -c 'import hashlib; print(hashlib.sha256(b"boat-factory").hexdigest())'`

- Executed: True
- Exit code: 0
- Cleanup: stopped

```
1ab9c1f54f366d1afd4e791295f3842df48a2eda51eccd5f8d8f87e5397bc1c4
```

### compute Boat 4: `python3 -c 'print(2 ** 10)'`

- Executed: True
- Exit code: 0
- Cleanup: stopped

```
1024
```

### compute Boat 5: `python3 -c 'print(len("crystal") * 3)'`

- Executed: True
- Exit code: 0
- Cleanup: stopped

```
21
```

### compute Boat with a command that exits 3: `python3 -c 'import sys; print("boom"); sys.exit(3)'`

- Executed: True
- Exit code: 3
- Cleanup: stopped

```
boom
```

## Not executed

- None.
