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
        f"- Factory commit: {record.get('factory_commit') or 'unknown (not a git checkout)'}",
        f"- CrystalFab pin: `{record.get('engine_commit')}`",
        f"- Source lock: `{record.get('source_count')} repos`",
        f"- Working tree clean at run: {record.get('working_tree_clean')}",
    ]
    if record.get("uncommitted_paths"):
        lines.append("- Uncommitted paths at run: " + ", ".join(f"`{x}`" for x in record["uncommitted_paths"]))
    lines += [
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


def git_state() -> dict:
    """Return the checked-out commit and whether the working tree has changes.

    The commit is named even when files are modified; the dirty paths are listed
    separately so a proof never hides which code ran.
    """
    import subprocess

    def git(*args: str) -> str:
        # No strip here: porcelain status lines can start with a space.
        return subprocess.check_output(["git", "-C", str(ROOT), *args], text=True, stderr=subprocess.DEVNULL)

    try:
        commit = git("rev-parse", "HEAD").strip() or None
    except (subprocess.CalledProcessError, OSError):
        return {"commit": None, "clean": None, "dirty_paths": []}
    try:
        dirty = [line[3:].strip() for line in git("status", "--porcelain").splitlines() if line.strip()]
    except (subprocess.CalledProcessError, OSError):
        dirty = []
    # Proof files are rewritten by the run itself, so they do not count as code changes.
    dirty = [d for d in dirty if not d.startswith("proof/")]
    return {"commit": commit, "clean": not dirty, "dirty_paths": dirty}


def git_head() -> str | None:
    return git_state()["commit"]


def now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
