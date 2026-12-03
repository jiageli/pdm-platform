"""AI 服务离线单元测试：只依赖标准库，不需要安装 fastapi。

运行：cd ai && python3 -m unittest discover -s tests -t . -q
"""

from __future__ import annotations

import os
import sys
import unittest

_AI_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if _AI_ROOT not in sys.path:
    sys.path.insert(0, _AI_ROOT)

from app.main import health_payload  # noqa: E402


class HealthPayloadTest(unittest.TestCase):
    def test_status_is_up(self) -> None:
        self.assertEqual(health_payload()["status"], "UP")

    def test_service_name(self) -> None:
        self.assertEqual(health_payload()["service"], "pdm-ai")

    def test_model_configured_reflects_env(self) -> None:
        old = os.environ.pop("PDM_LLM_API_KEY", None)
        try:
            self.assertFalse(health_payload()["model_configured"])
            os.environ["PDM_LLM_API_KEY"] = "dummy"
            self.assertTrue(health_payload()["model_configured"])
        finally:
            os.environ.pop("PDM_LLM_API_KEY", None)
            if old is not None:
                os.environ["PDM_LLM_API_KEY"] = old


if __name__ == "__main__":
    unittest.main()
