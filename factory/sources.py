"""Load and fetch the pinned upstream repositories."""
from __future__ import annotations

import json
import subprocess
from pathlib import Path

from factory.paths import CACHE, LOCKFILE


def load_lock(path: Path = LOCKFILE) -> dict:
    data = json.loads(path.read_text())
    repos = data.get("repos") or []
    if len(repos) != 20:
        raise ValueError(f"expected 20 pinned repos, found {len(repos)}")
    for rec in repos:
        for key in ("full_name", "commit", "license_spdx", "stage"):
            if not rec.get(key):
                raise ValueError(f"pin {rec.get('n')} missing {key}")
        if len(rec["commit"]) != 40:
            raise ValueError(f"pin {rec['full_name']} commit is not a full SHA")
    return data


def fetch_one(rec: dict, dest_root: Path | None = None) -> Path:
    dest_root = dest_root or (CACHE / "sources")
    dest = dest_root / rec["full_name"].replace("/", "__")
    dest_root.mkdir(parents=True, exist_ok=True)
    url = rec["html_url"] + ".git"
    if not dest.exists():
        subprocess.run(
            ["git", "clone", "--filter=blob:none", "--no-checkout", url, str(dest)],
            check=True,
        )
    subprocess.run(["git", "-C", str(dest), "fetch", "--depth", "1", "origin", rec["commit"]], check=True)
    subprocess.run(["git", "-C", str(dest), "checkout", "--force", rec["commit"]], check=True)
    return dest
