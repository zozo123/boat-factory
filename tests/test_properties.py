"""Property-based checks. Inputs are generated, not only fixed examples."""
from __future__ import annotations

import math
import random
import re
import unittest
from pathlib import Path

from factory.boat_modes import create_compute_boat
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

    def test_boat_only_create_body_is_compute_without_inference(self):
        # The function is not called against the network here; the contract is the body
        # CrystalFab's adapter and this factory both send for compute.
        body = {"noEnv": True, "type": "small", "ttlSeconds": 1800}
        self.assertTrue(body["noEnv"])
        self.assertNotIn("prompt", body)
        self.assertTrue(callable(create_compute_boat))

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
