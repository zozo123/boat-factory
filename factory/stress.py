"""Aggressive stress run of the Boat factory.

Repeats each mode, runs several compute Boats, runs one compute check that is
meant to fail, and feeds bad evidence to the promotion gate. Every line in the
stress proof comes from a command that ran here. Sandboxes this run creates are
stopped in a finally block. No other sandbox is touched.
"""
from __future__ import annotations

import hashlib
import json
import subprocess
from pathlib import Path

from factory.boat_modes import (
    BoatModeError,
    boat_key,
    create_compute_boat,
    create_inference_boat,
    prompt,
    read_prompt_reply,
    run_command,
    stop,
    wait_prompt,
    wait_ready,
)
from factory.engine import ensure_engine, latest_report, load_engine, run_crystalfab
from factory.paths import ROOT
from factory.promotion import decide_promotion
from factory.proof import git_state, now
from factory.sources import load_lock

STRESS_MD = ROOT / "proof" / "STRESS.md"
LOCAL_REPEATS = 2
BOAT_ONLY_REPEATS = 2
INFERENCE_REPEATS = 2

SHA_EXPECTED = hashlib.sha256(b"boat-factory").hexdigest()

# Each compute Boat runs one command and must print the expected text.
COMPUTE_JOBS = [
    ("python3 -c 'print(6 * 7)'", "42"),
    ("python3 -c 'print(sum(i * i for i in range(10)))'", "285"),
    ("python3 -c 'import hashlib; print(hashlib.sha256(b\"boat-factory\").hexdigest())'", SHA_EXPECTED),
    ("python3 -c 'print(2 ** 10)'", "1024"),
    ("python3 -c 'print(len(\"crystal\") * 3)'", "21"),
]
# This command exits nonzero on purpose. The compute check must fail.
FAILING_JOB = ("python3 -c 'import sys; print(\"boom\"); sys.exit(3)'", "never-printed")

CRED_CHECK = (
    "test ! -e /home/user/.codex/auth.json && test ! -e /home/user/.claude/.credentials.json "
    "&& test -z \"$OPENAI_API_KEY$ANTHROPIC_API_KEY$BOAT_API_KEY\" && echo no-credentials"
)


class Stress:
    def __init__(self) -> None:
        self.created: list[str] = []
        self.stopped: list[str] = []
        self.steps: list[dict] = []
        self.not_executed: list[str] = []

    def add(self, **step) -> dict:
        self.steps.append(step)
        return step

    def crystalfab(self, sandbox: str, label: str) -> dict:
        args = ["demo", "--brief"]
        target = None
        if sandbox != "local":
            args += ["--sandbox", sandbox]
            target = "zozo123/crystalfab"
        proc = run_crystalfab(args, timeout=900, target_repo=target)
        report = latest_report() or {}
        run_id = report.get("run_id")
        out = (proc.stdout or "").strip()
        passed = proc.returncode == 0 and report.get("tests_passed") is True
        # Tie the report to this run: its id must appear in this command's output.
        if not run_id or run_id not in out:
            passed = False
        return self.add(
            kind="crystalfab",
            label=label,
            cmd="uv run crystalfab " + " ".join(args) + ("  # target repo zozo123/crystalfab" if target else ""),
            executed=True,
            exit_code=proc.returncode,
            ok=passed,
            run_id=run_id,
            report_sandbox=report.get("sandbox"),
            tests_passed=report.get("tests_passed"),
            stdout=out[:1500],
            stderr=(proc.stderr or "").strip()[:800],
        )

    def _stop(self, sid: str) -> str:
        try:
            stop(sid)
            self.stopped.append(sid)
            return "stopped"
        except BoatModeError as exc:
            return f"stop failed: {exc}"

    def compute(self, command: str, expected: str, label: str, expect_pass: bool = True) -> dict:
        sid = None
        step: dict = {"kind": "compute", "label": label, "cmd": command, "executed": False, "expect_pass": expect_pass}
        try:
            sandbox = create_compute_boat()
            sid = sandbox["id"]
            self.created.append(sid)
            wait_ready(sid)
            result = run_command(sid, command, timeout_s=40)
            creds = run_command(sid, CRED_CHECK, timeout_s=40)
            out = (result.get("stdout") or "").strip()
            code = result.get("exitCode")
            step.update(
                executed=True,
                sandbox_id=sid,
                exit_code=code,
                stdout=out[:800],
                stderr=(result.get("stderr") or "").strip()[:400],
                expected=expected,
                compute_ok=code == 0 and expected in out,
                no_credentials=(creds.get("stdout") or "").strip() == "no-credentials",
            )
        except BoatModeError as exc:
            step.update(executed=True, error=str(exc), compute_ok=False)
        finally:
            if sid:
                step["cleanup"] = self._stop(sid)
        step["ok"] = (step.get("compute_ok") is True) == expect_pass and step.get("no_credentials") is True
        return self.add(**step)

    def inference(self, label: str) -> dict:
        sid = None
        step: dict = {
            "kind": "inference",
            "label": label,
            "cmd": "Boat prompt: reply with the single word pong",
            "executed": False,
        }
        try:
            sandbox = create_inference_boat()
            sid = sandbox["id"]
            self.created.append(sid)
            wait_ready(sid)
            result = prompt(sid, "Reply with the single word pong and do not change any files.")
            run = result.get("promptRun") or {}
            prompt_id = run.get("id") or result.get("promptId")
            finished = wait_prompt(sid, prompt_id) if prompt_id else {}
            reply = read_prompt_reply(sid)
            step.update(
                executed=True,
                sandbox_id=sid,
                prompt_id=prompt_id,
                status=finished.get("status"),
                model=finished.get("model") or run.get("model"),
                reply=reply,
                exit_code=0 if finished.get("status") == "finished" and reply else 1,
            )
            step["ok"] = step["exit_code"] == 0 and "pong" in reply.lower()
        except BoatModeError as exc:
            step.update(executed=True, error=str(exc), ok=False, exit_code=1)
        finally:
            if sid:
                step["cleanup"] = self._stop(sid)
        return self.add(**step)


def gate_cases(compute_steps: list[dict], failing_step: dict | None, proof_present: bool) -> list[dict]:
    """Feed real compute outcomes plus bad evidence into the factory promotion gate."""
    good_compute = bool(compute_steps) and all(s.get("compute_ok") is True for s in compute_steps)
    failed_compute_ok = bool(failing_step and failing_step.get("compute_ok") is True)
    real_pass = {"tests_passed": True, "exit_code": 0, "output": "compute checks passed"}
    cases = [
        ("all gates satisfied", dict(compute_ok=good_compute, proof_present=proof_present, human_ok=True, test_result=real_pass), True),
        ("missing proof", dict(compute_ok=good_compute, proof_present=False, human_ok=True, test_result=real_pass), False),
        ("failed compute check (Boat whose command exited 3)",
         dict(compute_ok=failed_compute_ok, proof_present=proof_present, human_ok=True, test_result=real_pass), False),
        ("missing human OK", dict(compute_ok=good_compute, proof_present=proof_present, human_ok=False, test_result=real_pass), False),
        ("empty test result ({})", dict(compute_ok=good_compute, proof_present=proof_present, human_ok=True, test_result={}), False),
        ("empty test result (blank text)", dict(compute_ok=good_compute, proof_present=proof_present, human_ok=True, test_result="   "), False),
        ("forged test result (passed=True, exit code 1)",
         dict(compute_ok=good_compute, proof_present=proof_present, human_ok=True, test_result={"tests_passed": True, "exit_code": 1, "output": "ok"}), False),
        ("forged test result (passed=True, no output)",
         dict(compute_ok=good_compute, proof_present=proof_present, human_ok=True, test_result={"tests_passed": True, "exit_code": 0, "output": ""}), False),
    ]
    out = []
    for name, inputs, expect_allowed in cases:
        decision = decide_promotion(**inputs)
        out.append({
            "case": name,
            "inputs": dict(inputs),
            "allowed": decision["allowed"],
            "reasons": decision["reasons"],
            "expected_allowed": expect_allowed,
            "ok": decision["allowed"] == expect_allowed,
        })
    return out


def unit_tests() -> dict:
    proc = subprocess.run(
        ["python3", "-m", "unittest", "discover", "-s", "tests", "-v"],
        cwd=ROOT, capture_output=True, text=True, timeout=600,
    )
    text = ((proc.stderr or "") + (proc.stdout or "")).strip()
    return {
        "kind": "unit",
        "label": "unit and property checks",
        "cmd": "python -m unittest discover -s tests -v",
        "executed": True,
        "exit_code": proc.returncode,
        "ok": proc.returncode == 0,
        "stdout": text[-2500:],
    }


def run_stress() -> int:
    s = Stress()
    started = now()
    state = git_state()
    s.add(**unit_tests())
    ensure_engine()
    for i in range(LOCAL_REPEATS):
        s.crystalfab("local", f"local CrystalFab demo, repeat {i + 1}")

    failing = None
    if boat_key():
        for i in range(BOAT_ONLY_REPEATS):
            s.crystalfab("boat", f"Boat-only CrystalFab demo, repeat {i + 1}")
        for i in range(INFERENCE_REPEATS):
            s.inference(f"Boat with inference, repeat {i + 1}")
        for idx, (cmd, expected) in enumerate(COMPUTE_JOBS):
            s.compute(cmd, expected, f"compute Boat {idx + 1}")
        failing = s.compute(FAILING_JOB[0], FAILING_JOB[1], "compute Boat with a command that exits 3", expect_pass=False)
    else:
        s.not_executed.append("Boat modes were not executed: BOAT_API_KEY is not set.")

    compute_steps = [x for x in s.steps if x["kind"] == "compute" and x.get("expect_pass")]
    proof_present = any(x["kind"] == "crystalfab" and x.get("ok") for x in s.steps)
    gates = gate_cases(compute_steps, failing, proof_present)

    created = list(s.created)
    leftover = [sid for sid in created if sid not in s.stopped]
    record = {
        "started_at": started,
        "written_at": now(),
        "factory_commit": state["commit"],
        "working_tree_clean": state["clean"],
        "uncommitted_paths": state["dirty_paths"],
        "engine_commit": load_engine()["commit"],
        "source_count": len(load_lock()["repos"]),
        "steps": s.steps,
        "gate_cases": gates,
        "sandboxes_created": created,
        "sandboxes_stopped": list(s.stopped),
        "sandboxes_not_stopped": leftover,
        "not_executed": s.not_executed,
    }
    write_stress(record)
    print(STRESS_MD.read_text())
    all_ok = (
        all(x.get("ok") for x in s.steps)
        and all(g["ok"] for g in gates)
        and not leftover
        and not s.not_executed
    )
    return 0 if all_ok else 1


def write_stress(record: dict) -> Path:
    lines = [
        "# Stress proof",
        "",
        "This file records the stress run: repeated modes, several compute Boats, and",
        "failure cases that the promotion gate must reject. It lists only what ran.",
        "",
        f"- Started at: {record['started_at']}",
        f"- Written at: {record['written_at']}",
        f"- Factory commit: {record.get('factory_commit') or 'unknown (not a git checkout)'}",
        f"- Working tree clean at start: {record.get('working_tree_clean')}",
    ]
    if record.get("uncommitted_paths"):
        lines.append("- Uncommitted paths at start: " + ", ".join(f"`{p}`" for p in record["uncommitted_paths"]))
    lines += [
        f"- CrystalFab pin: `{record['engine_commit']}`",
        f"- Source lock: `{record['source_count']} repos`",
        "",
        "## Summary",
        "",
        "| Step | Result | Detail |",
        "| --- | --- | --- |",
    ]
    for st in record["steps"]:
        detail = ""
        if st["kind"] == "crystalfab":
            detail = f"run {st.get('run_id')}, tests_passed={st.get('tests_passed')}, sandbox {st.get('report_sandbox')}"
        elif st["kind"] == "compute":
            detail = (
                f"{st.get('sandbox_id')}, exit {st.get('exit_code')}, output {st.get('stdout')!r}, "
                f"compute_ok={st.get('compute_ok')}, no credentials={st.get('no_credentials')}"
            )
        elif st["kind"] == "inference":
            detail = f"{st.get('sandbox_id')}, status {st.get('status')}, model {st.get('model')}, reply {st.get('reply')!r}"
        elif st["kind"] == "unit":
            detail = f"exit {st.get('exit_code')}"
        verdict = "pass" if st.get("ok") else "FAIL"
        if st["kind"] == "compute" and not st.get("expect_pass") and st.get("ok"):
            verdict = "failed as expected"
        lines.append(f"| {st['label']} | {verdict} | {detail} |")
    lines += [
        "",
        "## Promotion gate cases",
        "",
        "The promotion gate is `factory/promotion.py`. It decides whether a change may move forward.",
        "",
        "| Case | Allowed | Reasons | As expected |",
        "| --- | --- | --- | --- |",
    ]
    for g in record["gate_cases"]:
        lines.append(f"| {g['case']} | {g['allowed']} | {', '.join(g['reasons']) or '-'} | {'yes' if g['ok'] else 'NO'} |")
    lines += [
        "",
        "## Sandboxes",
        "",
        "Only sandboxes created by this run were stopped.",
        "",
        f"- Created: {', '.join(record['sandboxes_created']) or 'none'}",
        f"- Stopped: {', '.join(record['sandboxes_stopped']) or 'none'}",
        f"- Created but not stopped: {', '.join(record['sandboxes_not_stopped']) or 'none'}",
        "",
        "## Commands",
        "",
    ]
    for st in record["steps"]:
        lines.append(f"### {st['label']}: `{st['cmd']}`")
        lines.append("")
        lines.append(f"- Executed: {st.get('executed')}")
        lines.append(f"- Exit code: {st.get('exit_code')}")
        if st.get("error"):
            lines.append(f"- Error: {st['error']}")
        if st.get("cleanup"):
            lines.append(f"- Cleanup: {st['cleanup']}")
        out = (st.get("stdout") or "").strip()
        if out:
            lines += ["", "```", out, "```"]
        err = (st.get("stderr") or "").strip()
        if err:
            lines += ["", "stderr:", "", "```", err, "```"]
        lines.append("")
    lines += ["## Not executed", ""]
    lines += [f"- {x}" for x in record["not_executed"]] or ["- None."]
    STRESS_MD.parent.mkdir(parents=True, exist_ok=True)
    STRESS_MD.write_text("\n".join(lines) + "\n")
    STRESS_MD.with_suffix(".json").write_text(json.dumps(record, indent=2) + "\n")
    return STRESS_MD
