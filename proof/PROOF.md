# Proof

This file records commands that actually ran and the outputs they produced.
It does not invent timings, scores, or Boat results.

- Written at: 2026-12-24T20:51:45Z
- Factory commit: uncommitted working tree
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Source lock: `20 repos`

## Claims

- CrystalFab local demo run a13199ea finished with tests_passed=True.
- Boat-only CrystalFab demo run e2bfc966 completed on a credential-free Boat with tests_passed=True.
- Boat-with-inference prompt finished on sandbox bx_rakuqa82 with reply 'pong'.
- Compute Boat bx_jxhm2ukh was created with noEnv, computed 6*7=42, and was then stopped.
- GitHub is the landing place: this private repository and its pull request hold the work.
- A human still decides whether to merge. The factory does not merge.

## Commands

### `uv run crystalfab demo --brief`

- Exit code: 0
- Executed: True

```
scripted replay a13199ea: passed
.factory/a13199ea/report.json
```

### `uv run crystalfab demo --brief --sandbox boat  # target repo zozo123/crystalfab`

- Exit code: 0
- Executed: True

```
scripted replay e2bfc966: passed
.factory/e2bfc966/report.json
```

### `Boat prompt on an inference sandbox`

- Exit code: 0
- Executed: True

```
{
  "sandbox_id": "bx_rakuqa82",
  "prompt_id": "b3614187-5d3b-438f-ae0d-47c959a05328",
  "status": "finished",
  "model": "gpt-6.3-astra",
  "reply": "pong"
}
```

### `create and stop a noEnv compute Boat`

- Exit code: 0
- Executed: True

```
{"id": "bx_jxhm2ukh", "noEnv": true, "stdout": "42\ncompute-ok", "exitCode": 0}
```

## Not executed

- None.

## Evidence files

- `proof/crystalfab-report.json`
- `proof/crystalfab-pr.md`
- `proof/PROOF.md`
- `proof/PROOF.json`
- `proof/boat-only-report.json`
