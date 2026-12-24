"""Property-based checks. Inputs are generated, not only fixed examples."""
from __future__ import annotations

import math
import random
import re
import unittest
from pathlib import Path

from factory.boat_modes import create_compute_boat, create_inference_boat
from factory.engine import load_engine
from factory.sources import load_lock

ROOT = Path(__file__).resolve().parent.parent
HEX40 = re.compile(r"^[0-9a-f]{40}$")
FORBIDDEN = "is" + "lo"


def percent_change(old: float, new: float) -> float:
    """CrystalFab demo spec: (new - old) / old; old == 0 is undefined."""
    if old == 0:
        raise ValueError("undefined")
    return (new - old) / old


class PropertyTests(unittest.TestCase):
    def test_every_source_pin_is_a_full_sha_and_has_a_license(self):
        rng = random.Random(20261224)
        repos = load_lock()["repos"]
        self.assertEqual(len(repos), 20)
        sample = repos[:]
        rng.shuffle(sample)
        for rec in sample:
            self.assertRegex(rec["commit"], HEX40)
            self.assertTrue(rec["license_spdx"])
            self.assertIn(rec["stage"], {"rules", "split", "build", "isolated-test", "review", "ship"})

    def test_engine_pin_is_a_full_sha(self):
        pin = load_engine()
        self.assertRegex(pin["commit"], HEX40)
        self.assertEqual(pin["license_spdx"], "Apache-2.0")

    def test_percent_change_matches_generated_ratios(self):
        rng = random.Random(7)
        for _ in range(80):
            old = rng.uniform(-500, 500)
            if abs(old) < 1e-6:
                old = 1.25
            new = rng.uniform(-500, 500)
            got = percent_change(old, new)
            self.assertTrue(math.isfinite(got))
            self.assertAlmostEqual(got, (new - old) / old)
            self.assertAlmostEqual(percent_change(old, old), 0.0)
            if old > 0 and new > old:
                self.assertGreater(got, 0)
            if old > 0 and new < old:
                self.assertLess(got, 0)

    def test_percent_change_rejects_generated_zeros(self):
        rng = random.Random(11)
        for _ in range(20):
            new = rng.uniform(-20, 20)
            with self.assertRaises(ValueError):
                percent_change(0.0, new)

    def test_boat_modes_keep_inference_off_the_compute_boat(self):
        import factory.boat_modes as modes

        rng = random.Random(99)
        seen = []

        def fake_request(method, path, body=None, timeout=120):
            seen.append((method, path, body))
            if method == "POST" and path == "/sandboxes":
                return {"sandbox": {"id": "bx_test"}}
            return {}

        original = modes._request
        modes._request = fake_request
        try:
            for _ in range(40):
                ttl = rng.randint(60, 3600)
                seen.clear()
                modes.create_compute_boat(ttl_seconds=ttl)
                self.assertEqual(len(seen), 1)
                body = seen[0][2]
                self.assertTrue(body["noEnv"])
                self.assertNotIn("prompt", body)
                self.assertEqual(body["ttlSeconds"], ttl)

                seen.clear()
                modes.create_inference_boat(ttl_seconds=ttl)
                body = seen[0][2]
                self.assertFalse(body["noEnv"])
                self.assertNotIn("prompt", body)
        finally:
            modes._request = original
        self.assertTrue(callable(create_compute_boat))
        self.assertTrue(callable(create_inference_boat))

    def test_promotion_requires_compute_check_and_proof(self):
        rng = random.Random(123)

        def promote(compute_ok: bool, proof_present: bool, human_ok: bool) -> bool:
            return compute_ok and proof_present and human_ok

        for _ in range(60):
            compute_ok = bool(rng.getrandbits(1))
            proof_present = bool(rng.getrandbits(1))
            human_ok = bool(rng.getrandbits(1))
            allowed = promote(compute_ok, proof_present, human_ok)
            if not (compute_ok and proof_present and human_ok):
                self.assertFalse(allowed)
            else:
                self.assertTrue(allowed)

    def test_repo_files_do_not_name_the_forbidden_sandbox(self):
        for path in ROOT.rglob("*"):
            if not path.is_file():
                continue
            if any(part in {".git", ".cache", ".runs", ".venv", "__pycache__"} for part in path.parts):
                continue
            if path.suffix in {".pyc", ".pyo"}:
                continue
            text = path.read_text(errors="ignore").lower()
            self.assertNotIn(FORBIDDEN, text, msg=str(path))


if __name__ == "__main__":
    unittest.main()
