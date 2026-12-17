from pathlib import Path
import unittest


class FixtureTest(unittest.TestCase):
    def test_fixture_is_synthetic(self):
        sample = (Path(__file__).resolve().parents[1] / 'fixture.txt').read_text()
        self.assertRegex(sample, r'\Asynthetic [a-z]+\n\Z')
