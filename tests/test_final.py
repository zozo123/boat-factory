"""Checks for the closed loop: program extraction and the gate decision. No network."""
from __future__ import annotations

import base64
import random
import re
import unittest

from factory.final import HUMAN_OK, check_command, extract_program, gate_for_case

PROGRAM = "print(sum(i * i for i in range(1, 11)))"


class ExtractionTests(unittest.TestCase):
    def test_fenced_python_block(self):
        self.assertEqual(extract_program(f"```python\n{PROGRAM}\n```"), PROGRAM)

    def test_fenced_block_with_text_around_it(self):
        reply = f"Here is the program:\n\n```python\n{PROGRAM}\n```\nDone."
        self.assertEqual(extract_program(reply), PROGRAM)

    def test_bare_program(self):
        self.assertEqual(extract_program(PROGRAM + "\n"), PROGRAM)

    def test_plain_fence_without_language(self):
        self.assertEqual(extract_program(f"```\n{PROGRAM}\n```"), PROGRAM)

    def test_rejects_empty_and_non_python(self):
        for bad in [None, "", "   ", "pong!", "Sorry, I cannot help.", "```python\n\n```", "```python\ndef (:\n```"]:
            self.assertIsNone(extract_program(bad), msg=repr(bad))

    def test_generated_programs_round_trip_through_fences(self):
        rng = random.Random(2026)
        for _ in range(100):
            n = rng.randint(1, 500)
            prog = f"print(sum(range({n})))"
            fence = rng.choice(["```python", "```py", "```"])
            before = rng.choice(["", "Sure.\n", "Here:\n\n"])
            reply = f"{before}{fence}\n{prog}\n```"
            self.assertEqual(extract_program(reply), prog)

    def test_extraction_does_not_run_the_program(self):
        # A program that would fail if executed is still extracted, because extraction only parses.
        prog = "raise SystemExit(3)"
        self.assertEqual(extract_program(f"```python\n{prog}\n```"), prog)

    def test_check_command_carries_the_program_unchanged(self):
        rng = random.Random(5)
        for _ in range(50):
            prog = f"print({rng.randint(0, 10**6)})  # 'quotes' and \"more\""
            cmd = check_command(prog)
            blob = re.search(r"echo (\S+) \| base64 -d", cmd).group(1)
            self.assertEqual(base64.b64decode(blob).decode(), prog)
            self.assertIn("python3 /tmp/model_program.py", cmd)


class GateTests(unittest.TestCase):
    def good(self, output="385"):
        return {"compute_ok": True, "test_result": {"tests_passed": True, "exit_code": 0, "output": output}}

    def wrong(self, output="385"):
        return {"compute_ok": False, "test_result": {"tests_passed": False, "exit_code": 0, "output": output}}

    def test_human_ok_is_false_by_default(self):
        self.assertIs(HUMAN_OK, False)

    def test_correct_checked_result_is_held_without_human_ok(self):
        d = gate_for_case(self.good(), proof_present=True)
        self.assertFalse(d["allowed"])
        self.assertEqual(d["reasons"], ["missing human OK"])

    def test_correct_result_would_pass_only_with_human_ok(self):
        d = gate_for_case(self.good(), proof_present=True, human_ok=True)
        self.assertTrue(d["allowed"])

    def test_wrong_output_is_rejected(self):
        d = gate_for_case(self.wrong(), proof_present=True)
        self.assertFalse(d["allowed"])
        self.assertIn("failed compute check", d["reasons"])
        self.assertIn("failed test result", d["reasons"])

    def test_missing_program_is_rejected(self):
        d = gate_for_case({"compute_ok": False, "test_result": None}, proof_present=True)
        self.assertFalse(d["allowed"])
        self.assertIn("empty test result", d["reasons"])

    def test_generated_loop_decisions(self):
        rng = random.Random(42)
        for _ in range(200):
            ok = bool(rng.getrandbits(1))
            human = bool(rng.getrandbits(1))
            proof = bool(rng.getrandbits(1))
            case = self.good(str(rng.randint(0, 999))) if ok else self.wrong(str(rng.randint(0, 999)))
            d = gate_for_case(case, proof_present=proof, human_ok=human)
            self.assertEqual(d["allowed"], ok and human and proof)


if __name__ == "__main__":
    unittest.main()
