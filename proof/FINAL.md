# Final proof: the closed loop

Earlier recorded run, from before the Blood CLI. The command then was `python -m factory final`. The current command is `boatfactory final`.

`python -m factory final` asks a Boat with inference to write a small Python
program, runs that program on a separate compute Boat created with noEnv (no
model credentials), and sends the result through the promotion gate. The
program is never run on this machine. This file lists only what ran.

- Started at: 2026-12-25T00:58:11Z
- Written at: 2026-12-25T00:58:50Z
- Factory commit: 9f35fcbfa6f4972ca511330a27318b7786db056c
- Working tree clean at start: True
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Human OK: False (no person approved promoting this change)

## Summary

| Case | Task | Expected | Inference Boat | Model reply | Compute Boat | Output | Exit | Compute OK | Gate | Reasons |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| good path, repeat 1 | sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10) | 385 | bx_5vrawc48 | ````python print(sum(i * i for i in range(1, 11))) ```` | bx_wpgzxhhn | `385` | 0 | True | held | missing human OK |
| good path, repeat 2 | number of prime numbers below 100 | 25 | bx_zt3nvp4h | ````python print(sum(all(n % d for d in range(2, n)) for n in range(2, 100))) ```` | bx_2nh4wym8 | `25` | 0 | True | held | missing human OK |
| rejection case, wrong expected output | sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10) | 999 | - | `print(sum(i * i for i in range(1, 11)))` | bx_t64ps6d6 | `385` | 0 | False | held | failed compute check, missing human OK, failed test result |

## Cases in detail

### good path, repeat 1

- Inference Boat: bx_5vrawc48
- Prompt: Write a small Python 3 program that prints only this value: the sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10). Use only the Python standard library. Do not read or write files. Reply with only the program inside one fenced block that starts with ```python and ends with ```. Do not add any other text.
- Prompt status: finished, model: gpt-6.3-astra
- Inference cleanup: stopped

Model reply:

```
```python
print(sum(i * i for i in range(1, 11)))
```
```

Extracted program:

```python
print(sum(i * i for i in range(1, 11)))
```

- Compute Boat: bx_wpgzxhhn (noEnv=True)
- Compute command: `echo cHJpbnQoc3VtKGkgKiBpIGZvciBpIGluIHJhbmdlKDEsIDExKSkp | base64 -d > /tmp/model_program.py && python3 /tmp/model_program.py`
- Exit code: 0
- Output: `385`
- Expected: `385`
- No model credentials on the compute Boat: True
- Compute OK: True
- Compute cleanup: stopped
- Test result sent to the gate: `{"tests_passed": true, "exit_code": 0, "output": "385"}`
- Gate decision: held (allowed=False), reasons: missing human OK
- As expected: yes

### good path, repeat 2

- Inference Boat: bx_zt3nvp4h
- Prompt: Write a small Python 3 program that prints only this value: the number of prime numbers below 100. Use only the Python standard library. Do not read or write files. Reply with only the program inside one fenced block that starts with ```python and ends with ```. Do not add any other text.
- Prompt status: finished, model: gpt-6.3-astra
- Inference cleanup: stopped

Model reply:

```
```python
print(sum(all(n % d for d in range(2, n)) for n in range(2, 100)))
```
```

Extracted program:

```python
print(sum(all(n % d for d in range(2, n)) for n in range(2, 100)))
```

- Compute Boat: bx_2nh4wym8 (noEnv=True)
- Compute command: `echo cHJpbnQoc3VtKGFsbChuICUgZCBmb3IgZCBpbiByYW5nZSgyLCBuKSkgZm9yIG4gaW4gcmFuZ2UoMiwgMTAwKSkp | base64 -d > /tmp/model_program.py && python3 /tmp/model_program.py`
- Exit code: 0
- Output: `25`
- Expected: `25`
- No model credentials on the compute Boat: True
- Compute OK: True
- Compute cleanup: stopped
- Test result sent to the gate: `{"tests_passed": true, "exit_code": 0, "output": "25"}`
- Gate decision: held (allowed=False), reasons: missing human OK
- As expected: yes

### rejection case, wrong expected output

- Program: the program from good path, repeat 1

```python
print(sum(i * i for i in range(1, 11)))
```

- Compute Boat: bx_t64ps6d6 (noEnv=True)
- Compute command: `echo cHJpbnQoc3VtKGkgKiBpIGZvciBpIGluIHJhbmdlKDEsIDExKSkp | base64 -d > /tmp/model_program.py && python3 /tmp/model_program.py`
- Exit code: 0
- Output: `385`
- Expected: `999`
- No model credentials on the compute Boat: True
- Compute OK: False
- Compute cleanup: stopped
- Test result sent to the gate: `{"tests_passed": false, "exit_code": 0, "output": "385"}`
- Gate decision: held (allowed=False), reasons: failed compute check, missing human OK, failed test result
- As expected: yes

## Sandboxes

Only sandboxes created by this run were stopped.

- Created: bx_5vrawc48, bx_wpgzxhhn, bx_zt3nvp4h, bx_2nh4wym8, bx_t64ps6d6
- Stopped: bx_5vrawc48, bx_wpgzxhhn, bx_zt3nvp4h, bx_2nh4wym8, bx_t64ps6d6
- Created but not stopped: none

## Not executed

- None.
