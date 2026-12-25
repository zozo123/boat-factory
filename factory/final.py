"""Closed loop: a Boat with inference writes a program, a compute Boat checks it.

1. An inference Boat (a Boat that may run a model) is asked to write a small
   Python program for a task whose answer is known.
2. The program is pulled out of the reply. It is never run on this machine.
3. A separate compute Boat, created with noEnv (no model credentials), runs the
   program and compares its output with the known answer.
4. The evidence goes through the promotion gate in factory/promotion.py.
   Human OK is false unless a person approved, so a correct result is held,
   not promoted.

The good path runs twice. One more case uses a wrong expected output and must
be rejected. Every sandbox this run creates is stopped in a finally block.
"""
from __future__ import annotations

import ast
import base64
import json
import re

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
from factory.engine import load_engine
from factory.banner import banner
from factory.paths import ROOT
from factory.promotion import decide_promotion
from factory.proof import git_state, now

FINAL_MD = ROOT / "proof" / "FINAL.md"

# Yossi has not approved promoting any change from this loop.
HUMAN_OK = False

GOOD_TASKS = [
    ("sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)", "385"),
    ("number of prime numbers below 100", "25"),
]
GOOD_REPEATS = 2
# Rejection case: the model's program is checked against a wrong expected output.
WRONG_EXPECTED = "999"

CRED_CHECK = (
    "test ! -e /home/user/.codex/auth.json && test ! -e /home/user/.claude/.credentials.json "
    "&& test -z \"$OPENAI_API_KEY$ANTHROPIC_API_KEY$BOAT_API_KEY\" && echo no-credentials"
)

FENCE = re.compile(r"```(?:python|py)?[ \t]*\n(.*?)\n?```", re.DOTALL)


def task_prompt(task: str) -> str:
    return (
        f"Write a small Python 3 program that prints only this value: the {task}. "
        "Use only the Python standard library. Do not read or write files. "
        "Reply with only the program inside one fenced block that starts with ```python "
        "and ends with ```. Do not add any other text."
    )


def extract_program(reply: str | None) -> str | None:
    """Pull the Python program out of a model reply.

    Uses the first fenced code block if there is one, otherwise the whole reply.
    Returns None when there is nothing, or when the text is not valid Python.
    Only parses the text; it never runs it.
    """
    if not reply or not reply.strip():
        return None
    match = FENCE.search(reply)
    text = (match.group(1) if match else reply).strip()
    if not text:
        return None
    try:
        ast.parse(text)
    except SyntaxError:
        return None
    return text


def check_command(program: str) -> str:
    """Command that writes the program to a file on the compute Boat and runs it."""
    blob = base64.b64encode(program.encode()).decode()
    return (
        f"echo {blob} | base64 -d > /tmp/model_program.py && "
        "python3 /tmp/model_program.py"
    )


def gate_for_case(case: dict, proof_present: bool, human_ok: bool = HUMAN_OK) -> dict:
    """Send one checked case through the existing promotion gate."""
    return decide_promotion(
        compute_ok=case.get("compute_ok") is True,
        proof_present=proof_present,
        human_ok=human_ok,
        test_result=case.get("test_result"),
    )


class Final:
    def __init__(self) -> None:
        self.created: list[str] = []
        self.stopped: list[str] = []
        self.cases: list[dict] = []
        self.not_executed: list[str] = []

    def _stop(self, sid: str) -> str:
        try:
            stop(sid)
            self.stopped.append(sid)
            return "stopped"
        except BoatModeError as exc:
            return f"stop failed: {exc}"

    def ask_model(self, task: str) -> dict:
        sid = None
        rec: dict = {"prompt": task_prompt(task), "executed": False}
        try:
            sandbox = create_inference_boat()
            sid = sandbox["id"]
            self.created.append(sid)
            rec["sandbox_id"] = sid
            wait_ready(sid)
            result = prompt(sid, rec["prompt"])
            run = result.get("promptRun") or {}
            prompt_id = run.get("id") or result.get("promptId")
            finished = wait_prompt(sid, prompt_id) if prompt_id else {}
            reply = read_prompt_reply(sid)
            rec.update(
                executed=True,
                prompt_id=prompt_id,
                status=finished.get("status"),
                model=finished.get("model") or run.get("model"),
                reply=reply,
            )
        except BoatModeError as exc:
            rec.update(executed=True, error=str(exc))
        finally:
            if sid:
                rec["cleanup"] = self._stop(sid)
        rec["program"] = extract_program(rec.get("reply"))
        return rec

    def check_on_compute(self, program: str | None, expected: str) -> dict:
        rec: dict = {"expected": expected, "executed": False, "compute_ok": False}
        if program is None:
            rec["skipped"] = "no program was extracted from the model reply"
            rec["test_result"] = None
            return rec
        sid = None
        try:
            sandbox = create_compute_boat()
            sid = sandbox["id"]
            self.created.append(sid)
            rec["sandbox_id"] = sid
            rec["noEnv"] = True
            wait_ready(sid)
            cmd = check_command(program)
            rec["cmd"] = cmd
            result = run_command(sid, cmd, timeout_s=40)
            creds = run_command(sid, CRED_CHECK, timeout_s=40)
            out = (result.get("stdout") or "").strip()
            code = result.get("exitCode")
            matched = code == 0 and out == expected
            rec.update(
                executed=True,
                exit_code=code,
                stdout=out[:800],
                stderr=(result.get("stderr") or "").strip()[:400],
                no_credentials=(creds.get("stdout") or "").strip() == "no-credentials",
                output_matches_expected=matched,
            )
            rec["compute_ok"] = matched and rec["no_credentials"]
            rec["test_result"] = {
                "tests_passed": bool(rec["compute_ok"]),
                "exit_code": code,
                "output": out,
            }
        except BoatModeError as exc:
            rec.update(executed=True, error=str(exc), compute_ok=False, test_result=None)
        finally:
            if sid:
                rec["cleanup"] = self._stop(sid)
        return rec


def run_final() -> int:
    started = now()
    state = git_state()
    f = Final()
    if not boat_key():
        f.not_executed.append("The closed loop was not executed: BOAT_API_KEY is not set.")
    else:
        for i in range(GOOD_REPEATS):
            task, expected = GOOD_TASKS[i % len(GOOD_TASKS)]
            case = {"label": f"good path, repeat {i + 1}", "kind": "good", "task": task, "expected": expected}
            case["inference"] = f.ask_model(task)
            case["compute"] = f.check_on_compute(case["inference"].get("program"), expected)
            f.cases.append(case)
        # Rejection case: reuse the first good program, but check it against a wrong answer.
        first = f.cases[0] if f.cases else {}
        program = (first.get("inference") or {}).get("program")
        bad = {
            "label": "rejection case, wrong expected output",
            "kind": "reject",
            "task": first.get("task"),
            "expected": WRONG_EXPECTED,
            "program_source": "the program from good path, repeat 1",
            "program": program,
            "compute": f.check_on_compute(program, WRONG_EXPECTED),
        }
        f.cases.append(bad)

    proof_present = bool(f.cases) and all(c["compute"].get("executed") for c in f.cases)
    for case in f.cases:
        decision = gate_for_case(case["compute"], proof_present)
        case["gate"] = decision
        case["decision"] = "promoted" if decision["allowed"] else "held"
        if case["kind"] == "good":
            case["ok"] = (
                case["compute"].get("compute_ok") is True
                and not decision["allowed"]
                and "missing human OK" in decision["reasons"]
                and "failed compute check" not in decision["reasons"]
            )
        else:
            case["ok"] = (
                case["compute"].get("executed") is True
                and case["compute"].get("compute_ok") is False
                and not decision["allowed"]
                and "failed compute check" in decision["reasons"]
            )

    leftover = [sid for sid in f.created if sid not in f.stopped]
    record = {
        "started_at": started,
        "written_at": now(),
        "factory_commit": state["commit"],
        "working_tree_clean": state["clean"],
        "uncommitted_paths": state["dirty_paths"],
        "engine_commit": load_engine()["commit"],
        "human_ok": HUMAN_OK,
        "proof_present": proof_present,
        "cases": f.cases,
        "sandboxes_created": list(f.created),
        "sandboxes_stopped": list(f.stopped),
        "sandboxes_not_stopped": leftover,
        "not_executed": f.not_executed,
    }
    write_final(record)
    print(banner())
    print(FINAL_MD.read_text())
    ok = bool(f.cases) and all(c["ok"] for c in f.cases) and not leftover and not f.not_executed
    return 0 if ok else 1


def write_final(record: dict) -> None:
    lines = [
        "# Final proof: the closed loop",
        "",
        "`python -m factory final` asks a Boat with inference to write a small Python",
        "program, runs that program on a separate compute Boat created with noEnv (no",
        "model credentials), and sends the result through the promotion gate. The",
        "program is never run on this machine. This file lists only what ran.",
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
        f"- Human OK: {record['human_ok']} (no person approved promoting this change)",
        "",
        "## Summary",
        "",
        "| Case | Task | Expected | Inference Boat | Model reply | Compute Boat | Output | Exit | Compute OK | Gate | Reasons |",
        "| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |",
    ]
    for c in record["cases"]:
        inf = c.get("inference") or {}
        comp = c["compute"]
        reply = (inf.get("reply") or c.get("program") or "").replace("\n", " ").replace("|", "/")
        if len(reply) > 120:
            reply = reply[:117] + "..."
        lines.append(
            f"| {c['label']} | {c.get('task')} | {c['expected']} | {inf.get('sandbox_id') or '-'} | "
            f"`{reply}` | {comp.get('sandbox_id') or '-'} | `{comp.get('stdout')}` | {comp.get('exit_code')} | "
            f"{comp.get('compute_ok')} | {c['decision']} | {', '.join(c['gate']['reasons']) or '-'} |"
        )
    lines += ["", "## Cases in detail", ""]
    for c in record["cases"]:
        lines.append(f"### {c['label']}")
        lines.append("")
        inf = c.get("inference")
        if inf:
            lines += [
                f"- Inference Boat: {inf.get('sandbox_id')}",
                f"- Prompt: {inf.get('prompt')}",
                f"- Prompt status: {inf.get('status')}, model: {inf.get('model')}",
                f"- Inference cleanup: {inf.get('cleanup')}",
            ]
            if inf.get("error"):
                lines.append(f"- Inference error: {inf['error']}")
            lines += ["", "Model reply:", "", "```", (inf.get("reply") or "").strip(), "```", ""]
            lines += ["Extracted program:", "", "```python", inf.get("program") or "(none)", "```", ""]
        else:
            lines += [f"- Program: {c.get('program_source')}", "", "```python", c.get("program") or "(none)", "```", ""]
        comp = c["compute"]
        lines += [
            f"- Compute Boat: {comp.get('sandbox_id')} (noEnv={comp.get('noEnv')})",
            f"- Compute command: `{comp.get('cmd')}`",
            f"- Exit code: {comp.get('exit_code')}",
            f"- Output: `{comp.get('stdout')}`",
            f"- Expected: `{c['expected']}`",
            f"- No model credentials on the compute Boat: {comp.get('no_credentials')}",
            f"- Compute OK: {comp.get('compute_ok')}",
            f"- Compute cleanup: {comp.get('cleanup')}",
        ]
        if comp.get("skipped"):
            lines.append(f"- Skipped: {comp['skipped']}")
        if comp.get("error"):
            lines.append(f"- Compute error: {comp['error']}")
        lines += [
            f"- Test result sent to the gate: `{json.dumps(comp.get('test_result'))}`",
            f"- Gate decision: {c['decision']} (allowed={c['gate']['allowed']}), reasons: {', '.join(c['gate']['reasons']) or 'none'}",
            f"- As expected: {'yes' if c['ok'] else 'NO'}",
            "",
        ]
    lines += [
        "## Sandboxes",
        "",
        "Only sandboxes created by this run were stopped.",
        "",
        f"- Created: {', '.join(record['sandboxes_created']) or 'none'}",
        f"- Stopped: {', '.join(record['sandboxes_stopped']) or 'none'}",
        f"- Created but not stopped: {', '.join(record['sandboxes_not_stopped']) or 'none'}",
        "",
        "## Not executed",
        "",
    ]
    lines += [f"- {x}" for x in record["not_executed"]] or ["- None."]
    FINAL_MD.parent.mkdir(parents=True, exist_ok=True)
    FINAL_MD.write_text("\n".join(lines) + "\n")
    FINAL_MD.with_suffix(".json").write_text(json.dumps(record, indent=2) + "\n")
