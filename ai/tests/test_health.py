"""P0-A AI health contract tests.

Only the Python standard library is used.  The test must pass on a clean
system interpreter without FastAPI, httpx or pytest installed:

    cd ai && PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v
"""

from __future__ import annotations

import os
import sys
import unittest

_AI_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if _AI_ROOT not in sys.path:
    sys.path.insert(0, _AI_ROOT)

from app.config import Settings  # noqa: E402
from app.main import HEALTH_FIELDS, health_payload  # noqa: E402


class HealthPayloadTest(unittest.TestCase):
    def test_status_is_up(self) -> None:
        self.assertEqual(health_payload()["status"], "UP")

    def test_service_name_and_phase(self) -> None:
        payload = health_payload()
        self.assertEqual(payload["service"], "pdm-ai")
        self.assertEqual(payload["phase"], "P0-A")

    def test_exact_contract_fields(self) -> None:
        payload = health_payload()
        self.assertEqual(tuple(payload.keys()), HEALTH_FIELDS)
        self.assertNotIn("capabilities", payload)
        self.assertNotIn("contracts", payload)

    def test_empty_configuration_is_valid(self) -> None:
        settings = Settings.from_env({})
        self.assertFalse(settings.model_configured)
        self.assertFalse(health_payload(settings)["model_configured"])

    def test_model_configured_requires_all_three_values(self) -> None:
        partial = Settings(
            llm_base_url="https://example.invalid/v1",
            llm_api_key="dummy-key",
        )
        self.assertFalse(partial.model_configured)

        complete = Settings(
            llm_base_url="https://example.invalid/v1",
            llm_api_key="dummy-key",
            llm_model="dummy-model",
        )
        self.assertTrue(complete.model_configured)
        self.assertTrue(health_payload(complete)["model_configured"])

    def test_secret_is_not_exposed(self) -> None:
        settings = Settings(
            llm_base_url="https://example.invalid/v1",
            llm_api_key="super-secret-key",
            llm_model="dummy-model",
        )
        public = settings.public_dict()
        self.assertNotIn("super-secret-key", repr(settings))
        self.assertNotIn("super-secret-key", repr(public))
        self.assertNotIn("llm_api_key", public)


if __name__ == "__main__":
    unittest.main()
