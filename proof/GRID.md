# Grid proof: Boat ensembles

Earlier recorded run, from before the Blood CLI. The command then was `python -m factory grid`. The current command is `boatfactory factory --live-loop`.

`python -m factory grid` runs a grid of Boat ensembles.
An ensemble is a small group of Boats working on one task. A grid is several ensembles in rows and columns.

Layout: 2 rows by 3 columns, 6 nodes, 2 ensembles. Each row is one ensemble.
Column 1 is a compute+inference node (noEnv false): it asks a model to write the program, and it runs a command to read the reply.
Columns 2 and 3 are compute nodes (noEnv true, no model credentials): each runs the program and checks the output.

Model-written code runs only on compute nodes, never on this machine.
Human OK is false, so a correct result is held for missing human OK.

- Started at: 2026-12-25T01:07:09Z
- Written at: 2026-12-25T01:07:26Z
- Factory commit: 7bf0f2f4f95d8ad1c578f48a61a01714dd5b3c39
- Working tree clean at start: True

## Nodes

| Node | Row | Col | Kind | Sandbox | Output | Expected | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | 1 | 1 | compute+inference | `bx_3bp5fr9c` | `print(sum(i * i for i in range(1, 11)))` | (writes program) | wrote the program |
| A2 | 1 | 2 | compute | `bx_4cr9sb2g` | `385` | 385 | held: missing human OK |
| A3 | 1 | 3 | compute | `bx_nemnubru` | `385` | 385 | held: missing human OK |
| B1 | 2 | 1 | compute+inference | `bx_72e2jhp5` | `print(sum(all(n % d != 0 for d in range(2, n)) for n in range(2, 10...` | (writes program) | wrote the program |
| B2 | 2 | 2 | compute | `bx_37xfyvxd` | `25` | 25 | held: missing human OK |
| B3 | 2 | 3 | compute | `bx_p9g8dqjc` | `25` | 999 | rejected: failed compute check, missing human OK, failed test result |

### A1: compute+inference, ensemble A

- Task: sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)
- Sandbox: `bx_3bp5fr9c` (noEnv=False)
- Prompt status: finished, model: gpt-6.3-astra
- Ran a command on this node: True

Program written:

```python
print(sum(i * i for i in range(1, 11)))
```

- Cleanup: stopped
- As expected: yes

### A2: compute, ensemble A

- Task: sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)
- Sandbox: `bx_4cr9sb2g` (noEnv=True)
- Exit code: 0
- Output: `385`
- Expected: `385`
- No model credentials: True
- Compute OK: True
- Test result sent to the gate: `{"tests_passed": true, "exit_code": 0, "output": "385"}`
- Gate: held (allowed=False), reasons: missing human OK
- Cleanup: stopped
- As expected: yes

### A3: compute, ensemble A

- Task: sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)
- Sandbox: `bx_nemnubru` (noEnv=True)
- Exit code: 0
- Output: `385`
- Expected: `385`
- No model credentials: True
- Compute OK: True
- Test result sent to the gate: `{"tests_passed": true, "exit_code": 0, "output": "385"}`
- Gate: held (allowed=False), reasons: missing human OK
- Cleanup: stopped
- As expected: yes

### B1: compute+inference, ensemble B

- Task: number of prime numbers below 100
- Sandbox: `bx_72e2jhp5` (noEnv=False)
- Prompt status: finished, model: gpt-6.3-astra
- Ran a command on this node: True

Program written:

```python
print(sum(all(n % d != 0 for d in range(2, n)) for n in range(2, 100)))
```

- Cleanup: stopped
- As expected: yes

### B2: compute, ensemble B

- Task: number of prime numbers below 100
- Sandbox: `bx_37xfyvxd` (noEnv=True)
- Exit code: 0
- Output: `25`
- Expected: `25`
- No model credentials: True
- Compute OK: True
- Test result sent to the gate: `{"tests_passed": true, "exit_code": 0, "output": "25"}`
- Gate: held (allowed=False), reasons: missing human OK
- Cleanup: stopped
- As expected: yes

### B3: compute, ensemble B

- Task: number of prime numbers below 100
- Sandbox: `bx_p9g8dqjc` (noEnv=True)
- Exit code: 0
- Output: `25`
- Expected: `999` (wrong on purpose)
- No model credentials: True
- Compute OK: False
- Test result sent to the gate: `{"tests_passed": false, "exit_code": 0, "output": "25"}`
- Gate: rejected (allowed=False), reasons: failed compute check, missing human OK, failed test result
- Cleanup: stopped
- As expected: yes

## Sandboxes

Only sandboxes created by this run were stopped.

- Created: bx_72e2jhp5, bx_3bp5fr9c, bx_4cr9sb2g, bx_nemnubru, bx_p9g8dqjc, bx_37xfyvxd
- Stopped: bx_3bp5fr9c, bx_72e2jhp5, bx_4cr9sb2g, bx_nemnubru, bx_p9g8dqjc, bx_37xfyvxd
- Created but not stopped: none

## Not executed

- None.
