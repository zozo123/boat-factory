# Proof

This file records commands that actually ran and the outputs they produced.
It does not invent timings, scores, or Boat results.

- Written at: 2026-12-24T22:21:30Z
- Factory commit: 2eab610c01d1e33f7d2bb03f068d2ae8c0139e83
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Source lock: `20 repos`
- Working tree clean at run: True

## Claims

- CrystalFab local demo run ad15f803 finished with tests_passed=True.
- Boat-only CrystalFab demo run 175e7784 completed on a credential-free Boat with tests_passed=True.
- Boat-with-inference prompt finished on sandbox bx_cfsv24v4 with reply 'pong'.
- Compute Boat bx_jy5byvyb was created with noEnv, computed 6*7=42, and was then stopped.
- GitHub is the landing place: this private repository and its pull request hold the work.
- A human still decides whether to merge. The factory does not merge.

## Commands

### `uv run crystalfab demo --brief`

- Exit code: 0
- Executed: True

```
scripted replay ad15f803: passed
.factory/ad15f803/report.json
```

### `uv run crystalfab demo --brief --sandbox boat  # target repo zozo123/crystalfab`

- Exit code: 0
- Executed: True

```
scripted replay 175e7784: passed
.factory/175e7784/report.json
```

### `Boat prompt on an inference sandbox`

- Exit code: 0
- Executed: True

```
{
  "sandbox_id": "bx_cfsv24v4",
  "prompt_id": "738bec3f-ecf8-4691-a502-ce675438bd9d",
  "status": "finished",
  "model": "gpt-6.3-astra",
  "reply": "pong"
}
```

### `create and stop a noEnv compute Boat`

- Exit code: 0
- Executed: True

```
{"id": "bx_jy5byvyb", "noEnv": true, "stdout": "42\ncompute-ok", "exitCode": 0}
```

## Not executed

- None.

## Evidence files

- `proof/crystalfab-report.json`
- `proof/crystalfab-pr.md`
- `proof/PROOF.md`
- `proof/PROOF.json`
- `proof/boat-only-report.json`
