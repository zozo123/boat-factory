import unittest

from factory.engine import load_engine
from factory.sources import load_lock


class CatalogTests(unittest.TestCase):
    def test_twenty_sources_are_pinned(self):
        lock = load_lock()
        names = [rec["full_name"] for rec in lock["repos"]]
        self.assertEqual(len(names), 20)
        self.assertEqual(len(set(names)), 20)
        self.assertIn("openai/codex", names)
        self.assertIn("openclaw/crabbox", names)

    def test_crystalfab_is_the_engine(self):
        pin = load_engine()
        self.assertEqual(pin["full_name"], "zozo123/crystalfab")
        self.assertEqual(pin["boat_adapter"], "src/swfactory/boat.py")


if __name__ == "__main__":
    unittest.main()
