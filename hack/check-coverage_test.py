#!/usr/bin/env python3
"""Regression tests for coverage floors on constant-only package skeletons."""

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

CHECKER = Path(__file__).with_name("check-coverage.py")


class CoverageGateTest(unittest.TestCase):
    def run_gate(self, profile, floor):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "coverage.out"
            path.write_text(profile, encoding="utf-8")
            return subprocess.run(
                [sys.executable, str(CHECKER), str(path), f"service/batch/={floor}"],
                capture_output=True, text=True, check=False,
            )

    def test_explicit_zero_floor_accepts_constant_only_package(self):
        result = self.run_gate("mode: set\n", 0)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("no statements", result.stdout)

    def test_positive_floor_still_rejects_missing_statements(self):
        result = self.run_gate("mode: set\n", 70)
        self.assertEqual(result.returncode, 1)
        self.assertIn("no statements", result.stderr)

    def test_executable_code_must_meet_its_floor(self):
        result = self.run_gate("mode: set\nmodule/service/batch/batch.go:1.1,2.1 1 0\n", 70)
        self.assertEqual(result.returncode, 1)
        self.assertIn("[FAIL]", result.stdout)


if __name__ == "__main__":
    unittest.main()
