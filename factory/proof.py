"""Write a short, checkable proof of what ran."""
from __future__ import annotations

import json
from datetime import datetime, timezone
from pathlib import Path

from factory.paths import PROOF, ROOT


def write_proof(record: dict, path: Path = PROOF) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    lines = [
        "# Proof",
        "",
        "This file records commands that actually ran and the outputs they produced.",
        "It does not invent timings, scores, or Boat results.",
        "",
        f"- Written at: {record.get('written_at')}",
        f"- Factory commit: {record.get('factory_commit') or 'uncommitted working tree'}",
        f"- CrystalFab pin: `{record.get('engine_commit')}`",
        f"- Source lock: `{record.get('source_count')} repos`",
        "",
        "## Claims",
        "",
    ]
    for claim in record.get("claims") or []:
        lines.append(f"- {claim}")
    lines += ["", "## Commands", ""]
    for item in record.get("commands") or []:
        lines.append(f"### `{item['cmd']}`")
        lines.append("")
        lines.append(f"- Exit code: {item.get('exit_code')}")
        lines.append(f"- Executed: {item.get('executed')}")
        if item.get("blocked"):
            lines.append(f"- Blocked: {item['blocked']}")
        stdout = (item.get("stdout") or "").strip()
        stderr = (item.get("stderr") or "").strip()
        if stdout:
            lines += ["", "```", stdout[:4000], "```"]
        if stderr:
            lines += ["", "stderr:", "", "```", stderr[:2000], "```"]
        lines.append("")
    lines += ["## Not executed", ""]
    blocked = record.get("not_executed") or []
    if not blocked:
        lines.append("- None.")
    else:
        for item in blocked:
            lines.append(f"- {item}")
    lines += ["", "## Evidence files", ""]
    for item in record.get("evidence") or []:
        lines.append(f"- `{item}`")
    path.write_text("\n".join(lines) + "\n")
    sidecar = path.with_suffix(".json")
    sidecar.write_text(json.dumps(record, indent=2) + "\n")
    return path


def git_head() -> str | None:
    import subprocess

    try:
        return subprocess.check_output(["git", "-C", str(ROOT), "rev-parse", "HEAD"], text=True).strip()
    except subprocess.CalledProcessError:
        return None


def now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
