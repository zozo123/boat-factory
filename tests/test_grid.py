"""Checks for the grid of Boat ensembles: layout, node kinds, and gate decisions. No network."""
from __future__ import annotations

import unittest

from factory.grid import COLS, COMPUTE, COMPUTE_INFERENCE, ROWS, judge, layout, node_name


class LayoutTests(unittest.TestCase):
    def setUp(self):
        self.nodes = layout()

    def test_two_by_three_grid(self):
        self.assertEqual((ROWS, COLS), (2, 3))
        self.assertEqual(len(self.nodes), 6)
        self.assertEqual({(n["row"], n["col"]) for n in self.nodes}, {(r, c) for r in (1, 2) for c in (1, 2, 3)})

    def test_each_row_is_one_ensemble(self):
        for row, name in ((1, "A"), (2, "B")):
            members = [n for n in self.nodes if n["row"] == row]
            self.assertEqual(len(members), 3)
            self.assertEqual({n["ensemble"] for n in members}, {name})

    def test_node_kinds(self):
        for n in self.nodes:
            if n["col"] == 1:
                self.assertEqual(n["kind"], COMPUTE_INFERENCE)
                self.assertIs(n["noEnv"], False)
            else:
                self.assertEqual(n["kind"], COMPUTE)
                self.assertIs(n["noEnv"], True)

    def test_one_writer_per_ensemble(self):
        for name in ("A", "B"):
            writers = [n for n in self.nodes if n["ensemble"] == name and n["kind"] == COMPUTE_INFERENCE]
            self.assertEqual(len(writers), 1)

    def test_exactly_one_wrong_check(self):
        wrong = [n for n in self.nodes if n["wrong_expected"]]
        self.assertEqual(len(wrong), 1)
        self.assertEqual(node_name(wrong[0]), "B3")
        self.assertEqual(wrong[0]["kind"], COMPUTE)
        self.assertEqual(wrong[0]["expected"], "999")

    def test_names(self):
        self.assertEqual([node_name(n) for n in self.nodes], ["A1", "A2", "A3", "B1", "B2", "B3"])


def fake_nodes(outputs: dict[str, str]) -> list[dict]:
    nodes = layout()
    for n in nodes:
        if n["kind"] == COMPUTE_INFERENCE:
            n["program"] = "print(1)"
            continue
        out = outputs[node_name(n)]
        matched = out == n["expected"]
        n.update(
            executed=True,
            compute_ok=matched,
            output=out,
            test_result={"tests_passed": matched, "exit_code": 0, "output": out},
        )
    return nodes


class GateTests(unittest.TestCase):
    def test_correct_checks_are_held_and_wrong_check_is_rejected(self):
        nodes = fake_nodes({"A2": "385", "A3": "385", "B2": "25", "B3": "25"})
        judge(nodes)
        by = {node_name(n): n for n in nodes}
        for name in ("A2", "A3", "B2"):
            self.assertEqual(by[name]["decision"], "held")
            self.assertFalse(by[name]["gate"]["allowed"])
            self.assertEqual(by[name]["gate"]["reasons"], ["missing human OK"])
            self.assertTrue(by[name]["ok"])
        self.assertEqual(by["B3"]["decision"], "rejected")
        self.assertFalse(by["B3"]["gate"]["allowed"])
        self.assertIn("failed compute check", by["B3"]["gate"]["reasons"])
        self.assertIn("failed test result", by["B3"]["gate"]["reasons"])
        self.assertTrue(by["B3"]["ok"])

    def test_wrong_output_on_a_good_check_is_not_ok(self):
        nodes = fake_nodes({"A2": "384", "A3": "385", "B2": "25", "B3": "25"})
        judge(nodes)
        by = {node_name(n): n for n in nodes}
        self.assertFalse(by["A2"]["ok"])
        self.assertFalse(by["A2"]["gate"]["allowed"])

    def test_rejection_cell_that_matches_is_not_ok(self):
        # If B3 printed 999, the wrong expected answer would have matched, and the run is not as expected.
        nodes = fake_nodes({"A2": "385", "A3": "385", "B2": "25", "B3": "999"})
        judge(nodes)
        by = {node_name(n): n for n in nodes}
        self.assertFalse(by["B3"]["ok"])

    def test_nothing_is_promoted_without_human_ok(self):
        nodes = fake_nodes({"A2": "385", "A3": "385", "B2": "25", "B3": "25"})
        judge(nodes)
        for n in nodes:
            if n["gate"] is not None:
                self.assertFalse(n["gate"]["allowed"])


if __name__ == "__main__":
    unittest.main()
