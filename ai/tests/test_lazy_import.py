"""Verify FastAPI is imported lazily, not while collecting tests.

Runs a fresh interpreter so the assertion is independent of whether the
test runner itself has FastAPI installed.
"""

from __future__ import annotations

import os
import subprocess
import sys
import unittest

_AI_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


class LazyImportTest(unittest.TestCase):
    def test_module_import_does_not_import_fastapi(self) -> None:
        code = (
            "import sys; import app.main; "
            "print('IMPORTED' if 'fastapi' in sys.modules else 'LAZY')"
        )
        env = dict(os.environ)
        env["PYTHONPATH"] = _AI_ROOT
        env["PYTHONNOUSERSITE"] = "1"
        proc = subprocess.run(
            [sys.executable, "-c", code],
            cwd=_AI_ROOT,
            env=env,
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(proc.stdout.strip(), "LAZY", proc.stdout)

    def test_health_payload_available_without_fastapi(self) -> None:
        code = (
            "import sys; from app.main import health_payload; "
            "assert health_payload()['status'] == 'UP'; "
            "print('fastapi' in sys.modules)"
        )
        env = dict(os.environ)
        env["PYTHONPATH"] = _AI_ROOT
        env["PYTHONNOUSERSITE"] = "1"
        proc = subprocess.run(
            [sys.executable, "-c", code],
            cwd=_AI_ROOT,
            env=env,
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(proc.stdout.strip(), "False", proc.stdout)


if __name__ == "__main__":
    unittest.main()
