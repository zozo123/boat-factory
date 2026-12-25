"""boat-factory CLI. CrystalFab is the default engine."""
from __future__ import annotations

import argparse
import json
import sys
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
from factory.paths import ENGINE_DIR, PROOF, ROOT
from factory.proof import git_state, now, write_proof
from factory.promotion import decide_promotion
from factory.stress import run_stress
from factory.final import run_final
from factory.grid import run_grid
from factory.sources import load_lock


def cmd_sources(_args) -> int:
    lock = load_lock()
    for rec in lock["repos"]:
        print(f"{rec['n']:02d}  {rec['stage']:<14}  {rec['full_name']}  {rec['commit'][:12]}  {rec['license_spdx']}")
    return 0


def cmd_engine(_args) -> int:
    pin = load_engine()
    path = ensure_engine()
    print(f"crystalfab {pin['commit']} at {path}")
    return 0


def _run_demo(sandbox: str) -> dict:
    ensure_engine()
    args = ["demo", "--brief"]
    target_repo = None
    if sandbox != "local":
        args += ["--sandbox", sandbox]
        # The pinned CrystalFab demo blueprint still clones zozo123/ariflow-swfactory,
        # which no longer contains demo/target. Point that one run at CrystalFab.
        target_repo = "zozo123/crystalfab"
    proc = run_crystalfab(args, timeout=900, target_repo=target_repo)
    report = latest_report()
    return {
        "cmd": "uv run crystalfab " + " ".join(args),
        "exit_code": proc.returncode,
        "executed": True,
        "stdout": proc.stdout,
        "stderr": proc.stderr,
        "report": report,
        "sandbox": sandbox,
    }


def cmd_demo(args) -> int:
    mode = args.mode
    commands = []
    claims = []
    not_executed = []
    evidence = []

    local = _run_demo("local")
    commands.append({k: local[k] for k in ("cmd", "exit_code", "executed", "stdout", "stderr")})
    if local["exit_code"] == 0 and local.get("report"):
        report = local["report"]
        claims.append(
            f"CrystalFab local demo run {report.get('run_id')} finished with tests_passed={report.get('tests_passed')}."
        )
        report_src = ENGINE_DIR / ".factory" / report["run_id"] / "report.json"
        pr_src = ENGINE_DIR / ".factory" / report["run_id"] / "pr.md"
        proof_dir = ROOT / "proof"
        proof_dir.mkdir(parents=True, exist_ok=True)
        if report_src.exists():
            (proof_dir / "crystalfab-report.json").write_text(report_src.read_text())
            evidence.append("proof/crystalfab-report.json")
        if pr_src.exists():
            (proof_dir / "crystalfab-pr.md").write_text(pr_src.read_text())
            evidence.append("proof/crystalfab-pr.md")
    else:
        claims.append("CrystalFab local demo did not pass.")

    boat_only = {
        "cmd": "uv run crystalfab demo --brief --sandbox boat",
        "executed": False,
        "exit_code": None,
        "stdout": "",
        "stderr": "",
    }
    inference = {
        "cmd": "Boat prompt on an inference sandbox",
        "executed": False,
        "exit_code": None,
        "stdout": "",
        "stderr": "",
    }

    if mode in ("boat-only", "all", "auto"):
        if not boat_key():
            boat_only["blocked"] = "BOAT_API_KEY is not set"
            not_executed.append("Boat-only CrystalFab demo (`--sandbox boat`) was not executed: BOAT_API_KEY is not set.")
        else:
            ran = _run_demo("boat")
            boat_only = {k: ran[k] for k in ("cmd", "exit_code", "executed", "stdout", "stderr")}
            boat_only["cmd"] = "uv run crystalfab demo --brief --sandbox boat  # target repo zozo123/crystalfab"
            if ran["exit_code"] == 0:
                report = ran.get("report") or {}
                claims.append(
                    "Boat-only CrystalFab demo run "
                    + str(report.get("run_id"))
                    + f" completed on a credential-free Boat with tests_passed={report.get('tests_passed')}."
                )
            else:
                claims.append("Boat-only CrystalFab demo ran and did not pass.")
    commands.append(boat_only)

    if mode in ("inference", "all", "auto"):
        if not boat_key():
            inference["blocked"] = "BOAT_API_KEY is not set"
            not_executed.append("Boat-with-inference prompt was not executed: BOAT_API_KEY is not set.")
        else:
            sid = None
            try:
                sandbox = create_inference_boat()
                sid = sandbox["id"]
                wait_ready(sid)
                result = prompt(
                    sid,
                    "Reply with the single word pong and do not change any files.",
                )
                run = result.get("promptRun") or {}
                prompt_id = run.get("id") or result.get("promptId")
                finished = wait_prompt(sid, prompt_id) if prompt_id else {}
                reply = read_prompt_reply(sid)
                inference.update(
                    {
                        "executed": True,
                        "exit_code": 0 if finished.get("status") == "finished" and reply else 1,
                        "stdout": json.dumps(
                            {
                                "sandbox_id": sid,
                                "prompt_id": prompt_id,
                                "status": finished.get("status"),
                                "model": finished.get("model") or run.get("model"),
                                "reply": reply,
                            },
                            indent=2,
                        )[:4000],
                    }
                )
                if inference["exit_code"] == 0:
                    claims.append(
                        f"Boat-with-inference prompt finished on sandbox {sid} with reply {reply!r}."
                    )
                else:
                    claims.append(f"Boat-with-inference prompt on sandbox {sid} did not return a reply.")
                    not_executed.append("Boat-with-inference finished without a recorded reply.")
            except BoatModeError as exc:
                inference.update({"executed": True, "exit_code": 1, "stderr": str(exc)})
                not_executed.append(f"Boat-with-inference did not complete: {exc}")
            finally:
                if sid:
                    try:
                        stop(sid)
                    except BoatModeError:
                        pass
    commands.append(inference)

    # Compute check that does not need a model: CrystalFab already ran tests in the demo.
    # If a Boat key exists, also prove a noEnv compute Boat can be created and stopped.
    compute = {
        "cmd": "create and stop a noEnv compute Boat",
        "executed": False,
        "exit_code": None,
        "stdout": "",
        "stderr": "",
    }
    if boat_key() and mode in ("boat-only", "all", "auto"):
        sid = None
        try:
            sandbox = create_compute_boat()
            sid = sandbox["id"]
            wait_ready(sid)
            checked = run_command(sid, "python3 -c 'print(6 * 7)' && test ! -d /home/user/.codex/auth.json; echo compute-ok", timeout_s=40)
            out = (checked.get("stdout") or "").strip()
            ok = checked.get("exitCode") == 0 and "42" in out and "compute-ok" in out
            compute.update(
                {
                    "executed": True,
                    "exit_code": 0 if ok else 1,
                    "stdout": json.dumps({"id": sid, "noEnv": True, "stdout": out, "exitCode": checked.get("exitCode")}),
                }
            )
            if ok:
                claims.append(f"Compute Boat {sid} was created with noEnv, computed 6*7=42, and was then stopped.")
            else:
                claims.append(f"Compute Boat {sid} ran and did not pass the compute check.")
        except BoatModeError as exc:
            compute.update({"executed": True, "exit_code": 1, "stderr": str(exc)})
            not_executed.append(f"Compute Boat create/stop failed: {exc}")
        finally:
            if sid:
                try:
                    stop(sid)
                except BoatModeError:
                    pass
    else:
        compute["blocked"] = "BOAT_API_KEY is not set"
        not_executed.append("Live compute Boat create/stop was not executed: BOAT_API_KEY is not set.")
    commands.append(compute)

    claims.append("GitHub is the landing place: this private repository and its pull request hold the work.")
    claims.append("A human still decides whether to merge. The factory does not merge.")

    state = git_state()
    record = {
        "written_at": now(),
        "factory_commit": state["commit"],
        "working_tree_clean": state["clean"],
        "uncommitted_paths": state["dirty_paths"],
        "engine_commit": load_engine()["commit"],
        "source_count": len(load_lock()["repos"]),
        "claims": claims,
        "commands": commands,
        "not_executed": not_executed,
        "evidence": evidence + [str(PROOF.relative_to(ROOT)), "proof/PROOF.json"],
        "mode": mode,
    }
    write_proof(record)
    print(PROOF.read_text())
    failed = local["exit_code"] != 0
    return 1 if failed else 0


def cmd_promote(args) -> int:
    """Apply the promotion gate to one set of evidence. Exit 0 if allowed, 1 if rejected."""
    if args.test_result_file:
        raw = Path(args.test_result_file).read_text()
        try:
            test_result = json.loads(raw)
        except ValueError:
            test_result = raw
    elif args.test_result is not None:
        try:
            test_result = json.loads(args.test_result)
        except ValueError:
            test_result = args.test_result
    else:
        test_result = None
    decision = decide_promotion(
        compute_ok=args.compute_ok,
        proof_present=args.proof_present,
        human_ok=args.human_ok,
        test_result=test_result,
    )
    print(json.dumps(decision, indent=2))
    return 0 if decision["allowed"] else 1


def cmd_proof(_args) -> int:
    if not PROOF.exists():
        print("No proof yet. Run: python -m factory demo", file=sys.stderr)
        return 1
    print(PROOF.read_text())
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="factory", description="Boat factory driven by CrystalFab")
    sub = parser.add_subparsers(dest="cmd", required=True)
    sub.add_parser("sources", help="print the 20 pinned source repos")
    sub.add_parser("engine", help="clone and install the pinned CrystalFab engine")
    demo = sub.add_parser("demo", help="run CrystalFab, then Boat modes if credentials exist")
    demo.add_argument(
        "--mode",
        choices=("auto", "local", "boat-only", "inference", "all"),
        default="auto",
        help="auto runs local CrystalFab and attempts Boat modes only when BOAT_API_KEY is set",
    )
    sub.add_parser("proof", help="print the last proof")
    sub.add_parser("stress", help="repeat modes, run several compute Boats, and check rejection cases")
    sub.add_parser("final", help="closed loop: an inference Boat writes a program, a compute Boat checks it, the gate decides")
    sub.add_parser("grid", help="grid of Boat ensembles: compute+inference nodes write programs, compute nodes check them")
    promote = sub.add_parser("promote", help="apply the promotion gate; exit 1 when the change is rejected")
    promote.add_argument("--compute-ok", action="store_true", help="the compute check passed")
    promote.add_argument("--proof-present", action="store_true", help="a proof is present")
    promote.add_argument("--human-ok", action="store_true", help="a human approved")
    promote.add_argument("--test-result", help='test result as JSON, for example {"tests_passed": true, "exit_code": 0, "output": "ok"}')
    promote.add_argument("--test-result-file", help="path to a file holding the test result")
    args = parser.parse_args(argv)
    if args.cmd == "sources":
        return cmd_sources(args)
    if args.cmd == "engine":
        return cmd_engine(args)
    if args.cmd == "demo":
        return cmd_demo(args)
    if args.cmd == "proof":
        return cmd_proof(args)
    if args.cmd == "stress":
        return run_stress()
    if args.cmd == "final":
        return run_final()
    if args.cmd == "grid":
        return run_grid()
    if args.cmd == "promote":
        return cmd_promote(args)
    return 2
