# Proof

This file records commands that actually ran and the outputs they produced.
It does not invent timings, scores, or Boat results.

- Written at: 2026-12-24T20:46:16Z
- Factory commit: ca463838b504a959e210a0979a28a00276411d35
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Source lock: `20 repos`

## Claims

- CrystalFab local demo run e3051053 finished with tests_passed=True.
- GitHub is the landing place: this private repository and its pull request hold the work.
- A human still decides whether to merge. The factory does not merge.

## Commands

### `uv run crystalfab demo --brief`

- Exit code: 0
- Executed: True

```
scripted replay e3051053: passed
.factory/e3051053/report.json
```

### `uv run crystalfab demo --brief --sandbox boat`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

### `Boat prompt on an inference sandbox`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

### `create and stop a noEnv compute Boat`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

## Not executed

- Boat-only CrystalFab demo (`--sandbox boat`) was not executed: BOAT_API_KEY is not set.
- Boat-with-inference prompt was not executed: BOAT_API_KEY is not set.
- Live compute Boat create/stop was not executed: BOAT_API_KEY is not set.

## Evidence files

- `proof/crystalfab-report.json`
- `proof/crystalfab-pr.md`
- `proof/PROOF.md`
- `proof/PROOF.json`
