"""Grid of Boat ensembles.

An ensemble is a small group of Boats working on one task.
A grid is several ensembles laid out in rows and columns.

Layout: 2 rows by 3 columns, 6 nodes. Each row is one ensemble.

    column 1              column 2          column 3
    compute+inference     compute           compute

Row 1, ensemble A: the compute+inference node writes a program for the sum of
squares from 1 to 10. Both compute nodes run it and check for 385.
Row 2, ensemble B: the compute+inference node writes a program for the number
of primes below 100. Column 2 checks for 25. Column 3 checks the same program
against a wrong expected answer, 999, and must not be allowed.

A compute node is a credential-free Boat created with noEnv true. It runs and
checks a program. No model.
A compute+inference node is a Boat created with noEnv false. It runs a model
through Boat's prompt API, and it can also run commands.

The two ensembles run at the same time. Inside an ensemble, the two compute
nodes run at the same time after the program is written. Model-written code is
never run on this machine; it runs only on compute nodes.

Each compute result goes through the promotion gate. Human OK is false, so a
correct result is held for missing human OK. Every sandbox this run creates is
stopped in a finally block.
"""
from __future__ import annotations

import json
import threading
from concurrent.futures import ThreadPoolExecutor

from factory.banner import banner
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
from factory.final import CRED_CHECK, HUMAN_OK, check_command, extract_program, gate_for_case, task_prompt
from factory.paths import ROOT
from factory.proof import git_state, now

GRID_MD = ROOT / "proof" / "GRID.md"

COMPUTE = "compute"
COMPUTE_INFERENCE = "compute+inference"

ROWS = 2
COLS = 3

# One ensemble per row. "checks" lists the expected answer for each compute node,
# in column order. A wrong expected answer marks the rejection check.
ENSEMBLES = [
    {
        "ensemble": "A",
        "row": 1,
        "task": "sum of the squares of the integers from 1 to 10 (1*1 + 2*2 + ... + 10*10)",
        "answer": "385",
        "checks": ["385", "385"],
    },
    {
        "ensemble": "B",
        "row": 2,
        "task": "number of prime numbers below 100",
        "answer": "25",
        "checks": ["25", "999"],
    },
]


def layout() -> list[dict]:
    """Return every node in the grid, in row then column order."""
    nodes = []
    for ens in ENSEMBLES:
        nodes.append(
            {
                "ensemble": ens["ensemble"],
                "row": ens["row"],
                "col": 1,
                "kind": COMPUTE_INFERENCE,
                "noEnv": False,
                "role": "writes the program",
                "task": ens["task"],
                "expected": ens["answer"],
                "wrong_expected": False,
            }
        )
        for i, expected in enumerate(ens["checks"]):
            nodes.append(
                {
                    "ensemble": ens["ensemble"],
                    "row": ens["row"],
                    "col": 2 + i,
                    "kind": COMPUTE,
                    "noEnv": True,
                    "role": "runs the program and checks the output",
                    "task": ens["task"],
                    "expected": expected,
                    "wrong_expected": expected != ens["answer"],
                }
            )
    return nodes


def node_name(node: dict) -> str:
    return f"{node['ensemble']}{node['col']}"


class Grid:
    def __init__(self) -> None:
        self.created: list[str] = []
        self.stopped: list[str] = []
        self.lock = threading.Lock()

    def _created(self, sid: str) -> None:
        with self.lock:
            self.created.append(sid)

    def _stop(self, sid: str) -> str:
        try:
            stop(sid)
            with self.lock:
                if sid not in self.stopped:
                    self.stopped.append(sid)
            return "stopped"
        except BoatModeError as exc:
            return f"stop failed: {exc}"

    def stop_all(self) -> None:
        for sid in list(self.created):
            if sid not in self.stopped:
                self._stop(sid)

    def write_program(self, node: dict) -> dict:
        """Compute+inference node: ask the model for a program."""
        rec = dict(node, executed=False, program=None)
        sid = None
        try:
            sandbox = create_inference_boat()
            sid = sandbox["id"]
            self._created(sid)
            rec["sandbox_id"] = sid
            wait_ready(sid)
            text = task_prompt(node["task"])
            rec["prompt"] = text
            result = prompt(sid, text)
            run = result.get("promptRun") or {}
            prompt_id = run.get("id") or result.get("promptId")
            finished = wait_prompt(sid, prompt_id) if prompt_id else {}
            # Reading the reply runs a command on this node, so it also shows
            # that a compute+inference node can run commands.
            reply = read_prompt_reply(sid)
            rec.update(
                executed=True,
                prompt_id=prompt_id,
                status=finished.get("status"),
                model=finished.get("model") or run.get("model"),
                reply=reply,
                ran_command=True,
            )
        except BoatModeError as exc:
            rec.update(executed=True, error=str(exc))
        finally:
            if sid:
                rec["cleanup"] = self._stop(sid)
        rec["program"] = extract_program(rec.get("reply"))
        rec["output"] = rec["program"]
        return rec

    def check_program(self, node: dict, program: str | None) -> dict:
        """Compute node: run the program and compare its output with the expected answer."""
        rec = dict(node, executed=False, compute_ok=False, output=None)
        if program is None:
            rec["skipped"] = "no program was extracted from the compute+inference node"
            rec["test_result"] = None
            return rec
        sid = None
        try:
            sandbox = create_compute_boat()
            sid = sandbox["id"]
            self._created(sid)
            rec["sandbox_id"] = sid
            wait_ready(sid)
            cmd = check_command(program)
            rec["cmd"] = "write the program to /tmp/model_program.py and run python3 on it"
            result = run_command(sid, cmd, timeout_s=40)
            creds = run_command(sid, CRED_CHECK, timeout_s=40)
            out = (result.get("stdout") or "").strip()
            code = result.get("exitCode")
            matched = code == 0 and out == node["expected"]
            rec.update(
                executed=True,
                exit_code=code,
                output=out[:800],
                stderr=(result.get("stderr") or "").strip()[:400],
                no_credentials=(creds.get("stdout") or "").strip() == "no-credentials",
                output_matches_expected=matched,
            )
            rec["compute_ok"] = matched and rec["no_credentials"]
            rec["test_result"] = {"tests_passed": bool(rec["compute_ok"]), "exit_code": code, "output": out}
        except BoatModeError as exc:
            rec.update(executed=True, error=str(exc), compute_ok=False, test_result=None)
        finally:
            if sid:
                rec["cleanup"] = self._stop(sid)
        return rec

    def run_ensemble(self, ensemble: str) -> list[dict]:
        nodes = [n for n in layout() if n["ensemble"] == ensemble]
        writer = nodes[0]
        checkers = nodes[1:]
        written = self.write_program(writer)
        program = written.get("program")
        with ThreadPoolExecutor(max_workers=len(checkers)) as pool:
            checked = list(pool.map(lambda n: self.check_program(n, program), checkers))
        for c in checked:
            c["program"] = program
        return [written] + checked


def judge(nodes: list[dict]) -> bool:
    """Send each compute node through the gate and mark whether it behaved as expected."""
    compute_nodes = [n for n in nodes if n["kind"] == COMPUTE]
    proof_present = bool(compute_nodes) and all(n.get("executed") for n in compute_nodes)
    for n in nodes:
        if n["kind"] != COMPUTE:
            n["gate"] = None
            n["decision"] = "wrote the program" if n.get("program") else "no program"
            n["ok"] = bool(n.get("program"))
            continue
        decision = gate_for_case(n, proof_present, human_ok=HUMAN_OK)
        n["gate"] = decision
        n["decision"] = "promoted" if decision["allowed"] else ("rejected" if n["wrong_expected"] else "held")
        if n["wrong_expected"]:
            n["ok"] = (
                n.get("executed") is True
                and n.get("compute_ok") is False
                and not decision["allowed"]
                and "failed compute check" in decision["reasons"]
            )
        else:
            n["ok"] = (
                n.get("compute_ok") is True
                and not decision["allowed"]
                and "missing human OK" in decision["reasons"]
                and "failed compute check" not in decision["reasons"]
            )
    return proof_present


def run_grid() -> int:
    started = now()
    state = git_state()
    g = Grid()
    nodes: list[dict] = []
    not_executed: list[str] = []
    try:
        if not boat_key():
            not_executed.append("The grid was not executed: BOAT_API_KEY is not set.")
        else:
            ensembles = [e["ensemble"] for e in ENSEMBLES]
            with ThreadPoolExecutor(max_workers=len(ensembles)) as pool:
                for part in pool.map(g.run_ensemble, ensembles):
                    nodes.extend(part)
    finally:
        g.stop_all()

    nodes.sort(key=lambda n: (n["row"], n["col"]))
    proof_present = judge(nodes) if nodes else False
    leftover = [sid for sid in g.created if sid not in g.stopped]
    record = {
        "started_at": started,
        "written_at": now(),
        "factory_commit": state["commit"],
        "working_tree_clean": state["clean"],
        "uncommitted_paths": state["dirty_paths"],
        "engine_commit": load_engine()["commit"],
        "layout": {"rows": ROWS, "cols": COLS, "ensembles": len(ENSEMBLES), "nodes": len(layout())},
        "human_ok": HUMAN_OK,
        "proof_present": proof_present,
        "nodes": nodes,
        "sandboxes_created": list(g.created),
        "sandboxes_stopped": list(g.stopped),
        "sandboxes_not_stopped": leftover,
        "not_executed": not_executed,
    }
    write_grid(record)
    print(banner())
    print()
    print(GRID_MD.read_text())
    ok = bool(nodes) and all(n["ok"] for n in nodes) and not leftover and not not_executed
    return 0 if ok else 1


def _short(text: object, n: int = 70) -> str:
    s = "" if text is None else str(text).replace("\n", " ").replace("|", "/")
    return s if len(s) <= n else s[: n - 3] + "..."


def write_grid(record: dict) -> None:
    lay = record["layout"]
    lines = [
        "# Grid proof: Boat ensembles",
        "",
        "`python -m factory grid` runs a grid of Boat ensembles.",
        "An ensemble is a small group of Boats working on one task. A grid is several ensembles in rows and columns.",
        "",
        f"Layout: {lay['rows']} rows by {lay['cols']} columns, {lay['nodes']} nodes, {lay['ensembles']} ensembles. Each row is one ensemble.",
        "Column 1 is a compute+inference node (noEnv false): it asks a model to write the program, and it runs a command to read the reply.",
        "Columns 2 and 3 are compute nodes (noEnv true, no model credentials): each runs the program and checks the output.",
        "",
        "Model-written code runs only on compute nodes, never on this machine.",
        "Human OK is false, so a correct result is held for missing human OK.",
        "",
        f"- Started at: {record['started_at']}",
        f"- Written at: {record['written_at']}",
        f"- Factory commit: {record.get('factory_commit') or 'unknown (not a git checkout)'}",
        f"- Working tree clean at start: {record.get('working_tree_clean')}",
    ]
    if record.get("uncommitted_paths"):
        lines.append("- Uncommitted paths at start: " + ", ".join(f"`{x}`" for x in record["uncommitted_paths"]))
    lines += [
        "",
        "## Nodes",
        "",
        "| Node | Row | Col | Kind | Sandbox | Output | Expected | Gate |",
        "| --- | --- | --- | --- | --- | --- | --- | --- |",
    ]
    for n in record["nodes"]:
        gate = n.get("gate")
        if gate is None:
            decision = n.get("decision")
        else:
            decision = f"{n['decision']}: " + (", ".join(gate["reasons"]) or "none")
        expected = n["expected"] if n["kind"] == COMPUTE else "(writes program)"
        lines.append(
            f"| {node_name(n)} | {n['row']} | {n['col']} | {n['kind']} | `{n.get('sandbox_id')}` | "
            f"`{_short(n.get('output'))}` | {expected} | {decision} |"
        )
    lines.append("")
    for n in record["nodes"]:
        lines += [f"### {node_name(n)}: {n['kind']}, ensemble {n['ensemble']}", ""]
        lines.append(f"- Task: {n['task']}")
        lines.append(f"- Sandbox: `{n.get('sandbox_id')}` (noEnv={n['noEnv']})")
        if n["kind"] == COMPUTE_INFERENCE:
            lines.append(f"- Prompt status: {n.get('status')}, model: {n.get('model')}")
            lines.append(f"- Ran a command on this node: {n.get('ran_command')}")
            lines += ["", "Program written:", "", "```python", n.get("program") or "(none)", "```", ""]
        else:
            lines += [
                f"- Exit code: {n.get('exit_code')}",
                f"- Output: `{n.get('output')}`",
                f"- Expected: `{n['expected']}`" + (" (wrong on purpose)" if n["wrong_expected"] else ""),
                f"- No model credentials: {n.get('no_credentials')}",
                f"- Compute OK: {n.get('compute_ok')}",
                f"- Test result sent to the gate: `{json.dumps(n.get('test_result'))}`",
                f"- Gate: {n['decision']} (allowed={n['gate']['allowed']}), reasons: {', '.join(n['gate']['reasons']) or 'none'}",
            ]
        if n.get("skipped"):
            lines.append(f"- Skipped: {n['skipped']}")
        if n.get("error"):
            lines.append(f"- Error: {n['error']}")
        lines.append(f"- Cleanup: {n.get('cleanup')}")
        lines.append(f"- As expected: {'yes' if n['ok'] else 'NO'}")
        lines.append("")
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
    GRID_MD.parent.mkdir(parents=True, exist_ok=True)
    GRID_MD.write_text("\n".join(lines) + "\n")
    GRID_MD.with_suffix(".json").write_text(json.dumps(record, indent=2) + "\n")
