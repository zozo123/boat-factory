"""Property-based checks. Inputs are generated, not only fixed examples."""
from __future__ import annotations

import json
import math
import random
import subprocess
import sys
import re
import unittest
from pathlib import Path

from factory.boat_modes import create_compute_boat, create_inference_boat
from factory.engine import load_engine
from factory.sources import load_lock
from factory.promotion import decide_promotion
from factory.stress import gate_cases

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

    def test_promotion_gate_allows_only_complete_evidence(self):
        """Generated evidence through the factory's own gate, factory.promotion.decide_promotion."""
        rng = random.Random(123)
        real_pass = {"tests_passed": True, "exit_code": 0, "output": "ok"}
        for _ in range(200):
            compute_ok = bool(rng.getrandbits(1))
            proof_present = bool(rng.getrandbits(1))
            human_ok = bool(rng.getrandbits(1))
            decision = decide_promotion(
                compute_ok=compute_ok,
                proof_present=proof_present,
                human_ok=human_ok,
                test_result=real_pass,
            )
            self.assertEqual(decision["allowed"], compute_ok and proof_present and human_ok)
            if not compute_ok:
                self.assertIn("failed compute check", decision["reasons"])
            if not proof_present:
                self.assertIn("missing proof", decision["reasons"])
            if not human_ok:
                self.assertIn("missing human OK", decision["reasons"])

    def test_promotion_gate_rejects_empty_and_forged_test_results(self):
        rng = random.Random(456)
        empty = [None, {}, "", "   ", {"exit_code": 0}, {"output": "ok"}]
        for _ in range(60):
            forged = rng.choice([
                {"tests_passed": True, "exit_code": rng.choice([1, 2, 3, 127, -1]), "output": "ok"},
                {"tests_passed": True, "output": "ok"},
                {"tests_passed": True, "exit_code": 0, "output": ""},
                {"tests_passed": True, "exit_code": 0},
                "passed",
            ])
            for bad, status in [(rng.choice(empty), "empty"), (forged, "forged")]:
                decision = decide_promotion(compute_ok=True, proof_present=True, human_ok=True, test_result=bad)
                self.assertFalse(decision["allowed"], msg=repr(bad))
                self.assertEqual(decision["test_result"], status, msg=repr(bad))
            failed = {"tests_passed": False, "exit_code": rng.randint(1, 9), "output": "boom"}
            decision = decide_promotion(compute_ok=True, proof_present=True, human_ok=True, test_result=failed)
            self.assertFalse(decision["allowed"])
            self.assertIn("failed test result", decision["reasons"])

    def test_promotion_gate_accepts_generated_real_passes(self):
        rng = random.Random(789)
        for _ in range(60):
            result = {"tests_passed": True, "exit_code": 0, "output": f"ran {rng.randint(1, 999)} checks"}
            decision = decide_promotion(compute_ok=True, proof_present=True, human_ok=True, test_result=result)
            self.assertTrue(decision["allowed"])
            self.assertEqual(decision["reasons"], [])

    def test_promote_command_exit_codes_follow_the_gate(self):
        """The CLI entry point `python -m factory promote` uses the same gate."""
        good = '{"tests_passed": true, "exit_code": 0, "output": "ok"}'
        base = [sys.executable, "-m", "factory", "promote"]
        cases = [
            (["--compute-ok", "--proof-present", "--human-ok", "--test-result", good], 0),
            (["--compute-ok", "--human-ok", "--test-result", good], 1),
            (["--proof-present", "--human-ok", "--test-result", good], 1),
            (["--compute-ok", "--proof-present", "--test-result", good], 1),
            (["--compute-ok", "--proof-present", "--human-ok", "--test-result", "{}"], 1),
            (["--compute-ok", "--proof-present", "--human-ok"], 1),
            (["--compute-ok", "--proof-present", "--human-ok", "--test-result",
              '{"tests_passed": true, "exit_code": 1, "output": "ok"}'], 1),
        ]
        for flags, expected in cases:
            proc = subprocess.run(base + flags, cwd=ROOT, capture_output=True, text=True, timeout=60)
            self.assertEqual(proc.returncode, expected, msg=f"{flags}: {proc.stdout} {proc.stderr}")
            self.assertEqual(json.loads(proc.stdout)["allowed"], expected == 0)

    def test_stress_gate_cases_reject_each_failure(self):
        """The stress runner's failure cases go through the factory gate and are rejected."""
        compute = [{"compute_ok": True}] * 3
        failing = {"compute_ok": False}
        cases = gate_cases(compute, failing, proof_present=True)
        by_name = {c["case"]: c for c in cases}
        self.assertTrue(by_name["all gates satisfied"]["allowed"])
        for name, case in by_name.items():
            if name != "all gates satisfied":
                self.assertFalse(case["allowed"], msg=name)
            self.assertTrue(case["ok"], msg=name)
        # If the Boat that should fail actually passed, the failed-compute case is not silently accepted.
        cases = gate_cases(compute, {"compute_ok": True}, proof_present=True)
        failed_case = [c for c in cases if c["case"].startswith("failed compute check")][0]
        self.assertFalse(failed_case["ok"])

    def test_repo_files_do_not_name_the_forbidden_sandbox(self):
        for path in ROOT.rglob("*"):
            if not path.is_file():
                continue
            if any(part in {".git", ".cache", ".runs", ".venv", "__pycache__", "bin"} for part in path.parts):
                continue
            if path.suffix in {".pyc", ".pyo"}:
                continue
            text = path.read_text(errors="ignore").lower()
            self.assertNotIn(FORBIDDEN, text, msg=str(path))


if __name__ == "__main__":
    unittest.main()
