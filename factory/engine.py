"""Bootstrap the pinned CrystalFab checkout and run its lifecycle."""
from __future__ import annotations

import json
import os
import shutil
import subprocess
from pathlib import Path

from factory.paths import ENGINE_DIR, ENGINE_LOCK, ROOT


def load_engine(path: Path = ENGINE_LOCK) -> dict:
    data = json.loads(path.read_text())
    if data.get("full_name") != "zozo123/crystalfab":
        raise ValueError("engine lock must pin zozo123/crystalfab")
    if len(data.get("commit") or "") != 40:
        raise ValueError("engine commit must be a full SHA")
    return data


def _uv() -> str:
    found = shutil.which("uv")
    if found:
        return found
    local = Path.home() / ".local" / "bin" / "uv"
    if local.exists():
        return str(local)
    raise RuntimeError("uv is required to run CrystalFab. Install it from https://docs.astral.sh/uv/")


def ensure_engine(dest: Path = ENGINE_DIR) -> Path:
    pin = load_engine()
    dest.parent.mkdir(parents=True, exist_ok=True)
    if not (dest / ".git").exists():
        subprocess.run(
            ["git", "clone", "--filter=blob:none", pin["html_url"] + ".git", str(dest)],
            check=True,
        )
    subprocess.run(["git", "-C", str(dest), "fetch", "--depth", "1", "origin", pin["commit"]], check=True)
    subprocess.run(["git", "-C", str(dest), "checkout", "--force", pin["commit"]], check=True)
    head = subprocess.check_output(["git", "-C", str(dest), "rev-parse", "HEAD"], text=True).strip()
    if head != pin["commit"]:
        raise RuntimeError(f"CrystalFab checkout {head} does not match pin {pin['commit']}")
    env = os.environ.copy()
    env["PATH"] = str(Path.home() / ".local" / "bin") + os.pathsep + env.get("PATH", "")
    subprocess.run([_uv(), "sync", "--locked"], cwd=dest, check=True, env=env)
    return dest


def run_crystalfab(
    args: list[str],
    *,
    cwd: Path | None = None,
    timeout: int = 600,
    target_repo: str | None = None,
) -> subprocess.CompletedProcess:
    engine = cwd or ensure_engine()
    env = os.environ.copy()
    env["PATH"] = str(Path.home() / ".local" / "bin") + os.pathsep + env.get("PATH", "")
    blueprint = engine / "blueprints" / "default.toml"
    original = None
    if target_repo:
        original = blueprint.read_text()
        updated = original.replace('repo = "zozo123/ariflow-swfactory"', f'repo = "{target_repo}"', 1)
        if updated == original and f'repo = "{target_repo}"' not in original:
            raise RuntimeError("could not point the CrystalFab demo blueprint at " + target_repo)
        blueprint.write_text(updated)
    try:
        return subprocess.run(
            [_uv(), "run", "crystalfab", *args],
            cwd=engine,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
        )
    finally:
        if original is not None:
            blueprint.write_text(original)


def latest_report(engine: Path = ENGINE_DIR) -> dict | None:
    factory_dir = engine / ".factory"
    if not factory_dir.exists():
        return None
    reports = sorted(factory_dir.glob("*/report.json"), key=lambda p: p.stat().st_mtime, reverse=True)
    if not reports:
        return None
    return json.loads(reports[0].read_text())
