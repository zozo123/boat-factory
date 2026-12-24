"""Two Boat modes used by this factory.

Boat-only: CrystalFab's Boat adapter. The VM is created with noEnv, so it can
compute and run tests, and it receives no model credentials.

Boat with inference: a separate Boat that is allowed to run a model through
Boat's prompt API. CrystalFab's pinned adapter still refuses Claude inside a
Boat cell, because that credential path is not wired. Inference therefore
happens on its own Boat; the compute Boat still verifies the result.

Neither mode prints BOAT_API_KEY.
"""
from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request

BASE_URL = os.environ.get("BOAT_BASE_URL", "https://boat.dev/api/v1").rstrip("/")


class BoatModeError(RuntimeError):
    def __init__(self, message: str, status: int | None = None):
        super().__init__(message)
        self.status = status


def boat_key() -> str | None:
    key = (os.environ.get("BOAT_API_KEY") or "").strip()
    return key or None


def _request(method: str, path: str, body: dict | None = None, timeout: float = 120) -> dict:
    key = boat_key()
    if not key:
        raise BoatModeError("BOAT_API_KEY is not set")
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE_URL + path, data=data, method=method)
    req.add_header("Authorization", "Bearer " + key)
    req.add_header("Accept", "application/json")
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read()
            status = resp.status
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        status = exc.code
        try:
            payload = json.loads(raw or b"{}")
        except ValueError:
            payload = {}
        message = payload.get("message") or payload.get("code") or f"HTTP {status}"
        raise BoatModeError(f"Boat {method} {path} failed: {message}", status) from None
    except (urllib.error.URLError, TimeoutError) as exc:
        raise BoatModeError(f"Boat {method} {path} network error: {exc}") from None
    if key.encode() in raw:
        raise BoatModeError("Boat response contained the API key; refused")
    try:
        payload = json.loads(raw or b"{}")
    except ValueError:
        raise BoatModeError(f"Boat {method} {path} returned invalid JSON") from None
    if status >= 400:
        raise BoatModeError(f"Boat {method} {path} failed: HTTP {status}", status)
    return payload


def create_compute_boat(ttl_seconds: int = 1800) -> dict:
    """Boat-only: credential-free compute VM, matching CrystalFab's adapter body."""
    payload = _request("POST", "/sandboxes", {"noEnv": True, "type": "small", "ttlSeconds": ttl_seconds})
    sandbox = payload.get("sandbox") or payload
    if not sandbox.get("id"):
        raise BoatModeError("Boat create returned no sandbox id")
    return sandbox


def create_inference_boat(ttl_seconds: int = 1800) -> dict:
    """Boat with inference: a VM that may receive a prompt. Still no GitHub token."""
    payload = _request("POST", "/sandboxes", {"noEnv": False, "type": "small", "ttlSeconds": ttl_seconds})
    sandbox = payload.get("sandbox") or payload
    if not sandbox.get("id"):
        raise BoatModeError("Boat create returned no sandbox id")
    return sandbox


def prompt(sandbox_id: str, text: str, provider: str = "codex") -> dict:
    return _request(
        "POST",
        f"/sandboxes/{sandbox_id}/prompt",
        {"prompt": text, "provider": provider, "conversation": "new"},
        timeout=180,
    )


def stop(sandbox_id: str) -> dict:
    return _request("POST", f"/sandboxes/{sandbox_id}/stop")


def wait_ready(sandbox_id: str, timeout_s: float = 180) -> dict:
    deadline = time.time() + timeout_s
    last = {}
    while time.time() < deadline:
        payload = _request("GET", f"/sandboxes/{sandbox_id}")
        last = payload.get("sandbox") or payload
        if last.get("state") in {"ready", "idle", "running"}:
            return last
        if last.get("state") in {"error", "archived", "cancelled"}:
            raise BoatModeError(f"Boat {sandbox_id} ended in state {last.get('state')}")
        time.sleep(2)
    raise BoatModeError(f"Boat {sandbox_id} was not ready: {last.get('state')}")


def run_command(sandbox_id: str, command: str, timeout_s: int = 60) -> dict:
    return _request(
        "POST",
        f"/sandboxes/{sandbox_id}/commands",
        {"command": command, "timeoutSeconds": timeout_s},
        timeout=timeout_s + 60,
    )


def wait_prompt(sandbox_id: str, prompt_id: str, timeout_s: float = 300) -> dict:
    deadline = time.time() + timeout_s
    last = {}
    while time.time() < deadline:
        payload = _request("GET", f"/sandboxes/{sandbox_id}/prompts/{prompt_id}")
        last = payload.get("promptRun") or payload
        if last.get("done") or last.get("status") in {"finished", "failed", "error", "cancelled"}:
            return last
        time.sleep(3)
    raise BoatModeError(f"prompt {prompt_id} did not finish: {last.get('status')}")


def read_prompt_reply(sandbox_id: str) -> str:
    """Read the latest Codex assistant reply from the sandbox session log."""
    script = r"""python3 - <<'PY'
import json
from pathlib import Path
root = Path("/home/user/.codex/sessions")
files = sorted(root.rglob("rollout-*.jsonl"), key=lambda p: p.stat().st_mtime)
reply = ""
for path in files[-3:]:
    for line in path.read_text(errors="ignore").splitlines():
        try:
            obj = json.loads(line)
        except ValueError:
            continue
        payload = obj.get("payload") or {}
        if payload.get("role") != "assistant":
            continue
        content = payload.get("content")
        bits = []
        if isinstance(content, list):
            for item in content:
                if isinstance(item, dict) and item.get("text"):
                    bits.append(item["text"])
        elif isinstance(content, str):
            bits.append(content)
        if bits:
            reply = " ".join(bits).strip()
print(reply)
PY"""
    result = run_command(sandbox_id, script, timeout_s=40)
    return (result.get("stdout") or "").strip()
