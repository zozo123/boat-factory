from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LOCKFILE = ROOT / "sources.lock.json"
ENGINE_LOCK = ROOT / "engine.lock.json"
RUNS = ROOT / ".runs"
CACHE = ROOT / ".cache"
ENGINE_DIR = CACHE / "crystalfab"
PROOF = ROOT / "proof" / "PROOF.md"
