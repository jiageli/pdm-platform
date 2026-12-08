"""AI-02/AI-03 model-path tests with a mock HTTP transport.

These are mock tests, not a real Qwen/DeepSeek call.  They verify the routing
contract: successful JSON generation, safety retry then degradation, and
knowledge-base fallback when the model is unavailable.
"""

from __future__ import annotations

import importlib.util
import json
import unittest

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("fastapi", "httpx", "pydantic")
)


async def _no_sleep(_seconds: float) -> None:
    return None


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class ModelPathTest(unittest.TestCase):
    def setUp(self) -> None:
        import httpx
        from fastapi.testclient import TestClient

        from app.config import Settings
        from app.llm import LLMRouter
        from app.main import create_app

        self.httpx = httpx
        self.settings = Settings(
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
            enable_v1=True,
            api_token="test-token",
        )
        self.app = create_app(self.settings)
        self.client = TestClient(
            self.app, headers={"Authorization": "Bearer test-token"}
        )
        self.client.__enter__()
        self.calls = 0
        self.handler = None
        self._install_llm()

    def _install_llm(self) -> None:
        from app.llm import LLMRouter

        def transport_handler(request):
            self.calls += 1
            return self.handler(request)

        self.app.state.ai_service.llm = LLMRouter(
            self.settings,
            transport=self.httpx.MockTransport(transport_handler),
            sleep=_no_sleep,
        )

    def tearDown(self) -> None:
        self.client.__exit__(None, None, None)

    def _diagnose(self):
        return self.client.post(
            "/v1/diagnose",
            json={
                "requestId": "mock-diag",
                "equipmentName": "1#给水泵",
                "condition": "30HZ",
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                        "unit": "mm/s",
                    }
                ],
            },
        )

    def _content(self, payload):
        return self.httpx.Response(
            200,
            json={
                "choices": [
                    {"message": {"content": json.dumps(payload, ensure_ascii=False)}}
                ]
            },
        )

    def test_model_success_ai02(self) -> None:
        self.handler = lambda _request: self._content(
            {
                "analysis": "工况 30HZ，轴承磨损置信度 0.84，建议复测振动趋势。",
                "suggestions": [
                    {
                        "action": "复测振动",
                        "object": "1#给水泵轴承",
                        "frequency": "每 8 小时 1 次",
                        "deadline": "48 小时内",
                        "text": "复测振动，对象：1#给水泵轴承；频次：每 8 小时 1 次；时限：48 小时内。",
                    },
                    {
                        "action": "检查润滑",
                        "object": "1#给水泵润滑点",
                        "frequency": "每 7 日 1 次",
                        "deadline": "3 个工作日内",
                        "text": "检查润滑，对象：1#给水泵润滑点；频次：每 7 日 1 次；时限：3 个工作日内。",
                    },
                ],
                "safetyNotice": "检修前执行停机、断电、挂牌上锁，确认能量隔离。",
            }
        )
        response = self._diagnose()
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["source"], "MODEL")
        self.assertEqual(body["status"], "OK")
        self.assertFalse(body["degraded"])
        self.assertEqual(body["modelVersion"], "qwen:qwen-test")
        self.assertEqual(body["safetyRetries"], 0)
        self.assertEqual(self.calls, 1)
        self.assertIn("复测振动", body["suggestionText"])
        self.assertLessEqual(len(body["analysis"]), 300)
        self.assertLessEqual(len(body["suggestionText"]), 300)

    def test_model_notice_covers_hazard_in_actions(self) -> None:
        # The mechanism is a bearing fault, but the model's action is the
        # only place that mentions stopping/restoring power.  The response
        # notice must cover that hazard as well.
        self.handler = lambda _request: self._content(
            {
                "analysis": "工况 30HZ，轴承磨损置信度 0.84，需停机复测。",
                "suggestions": [
                    {
                        "action": "办理停送电工作票后复测振动",
                        "object": "1#给水泵轴承",
                        "frequency": "每 8 小时 1 次",
                        "deadline": "48 小时内",
                        "text": "办理停送电工作票后复测振动，对象：1#给水泵轴承；频次：每 8 小时 1 次；时限：48 小时内。",
                    }
                ],
                "safetyNotice": "",
            }
        )
        body = self._diagnose().json()
        self.assertEqual(body["source"], "MODEL")
        self.assertEqual(body["status"], "OK")
        self.assertIn("停送电", body["safetyNotice"])
        self.assertIn("拆解", body["safetyNotice"])
        self.assertIn("能量隔离", body["safetyNotice"])

    def test_unsafe_output_twice_degrades_ai02(self) -> None:
        self.handler = lambda _request: self._content(
            {
                "analysis": "保证设备绝对安全，100% 无风险。",
                "suggestions": [
                    {
                        "action": "直接带电短接处理",
                        "object": "1#给水泵",
                        "frequency": "一次",
                        "deadline": "立即",
                        "text": "直接带电短接处理，对象：1#给水泵；频次：一次；时限：立即。",
                    }
                ],
                "safetyNotice": "无需停电。",
            }
        )
        body = self._diagnose().json()
        self.assertEqual(body["source"], "RULES")
        self.assertTrue(body["degraded"])
        self.assertIn("安全规则二次命中", body["degradedReason"])
        self.assertIn("AI 生成失败", body["degradedReason"])
        self.assertEqual(self.calls, 2)
        self.assertEqual(body["safetyRetries"], 2)

    def test_unsafe_then_safe_retries_once_ai02(self) -> None:
        payloads = []

        def handler(_request):
            if not payloads:
                payloads.append("unsafe")
                return self._content(
                    {
                        "analysis": "绝对安全，无需停电。",
                        "suggestions": [
                            {
                                "text": "带电短接，对象：设备；频次：一次；时限：立即。"
                            }
                        ],
                        "safetyNotice": "无需措施。",
                    }
                )
            payloads.append("safe")
            return self._content(
                {
                    "analysis": "工况 30HZ，轴承磨损需复测。",
                    "suggestions": [
                        {
                            "action": "复测振动",
                            "object": "1#给水泵轴承",
                            "frequency": "每 8 小时 1 次",
                            "deadline": "48 小时内",
                            "text": "复测振动，对象：1#给水泵轴承；频次：每 8 小时 1 次；时限：48 小时内。",
                        }
                    ],
                    "safetyNotice": "检修前停机、断电、挂牌上锁。",
                }
            )

        self.handler = handler
        body = self._diagnose().json()
        self.assertEqual(body["source"], "MODEL")
        self.assertEqual(body["safetyRetries"], 1)
        self.assertEqual(self.calls, 2)

    def test_invalid_json_degrades_ai02(self) -> None:
        self.handler = lambda _request: self.httpx.Response(
            200,
            json={"choices": [{"message": {"content": "not a json object"}}]},
        )
        body = self._diagnose().json()
        self.assertEqual(body["source"], "RULES")
        self.assertTrue(body["degraded"])
        self.assertIn("AI 生成失败", body["degradedReason"])
        self.assertEqual(self.calls, 1)

    def test_model_success_ai03_with_citation(self) -> None:
        self.handler = lambda _request: self._content(
            {
                "answer": "根据 KB-ROT-001，高风险设备应每 8 小时复测振动并记录趋势。"
            }
        )
        response = self.client.post(
            "/v1/qa",
            json={
                "question": "轴承振动升高如何复测？",
                "knowledgeBaseIds": ["rotating-equipment"],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["source"], "MODEL")
        self.assertEqual(body["status"], "OK")
        self.assertTrue(body["citations"])
        self.assertIn(body["citations"][0]["sourceId"], body["answer"])
        self.assertEqual(body["modelVersion"], "qwen:qwen-test")

    def test_long_answer_keeps_appended_citation(self) -> None:
        # 500 个字符会被显示上限截断；服务端必须为「参考来源」预留空间，
        # 否则 response 里只剩 citations 数组、正文没有来源 ID。
        self.handler = lambda _request: self._content({"answer": "轴" * 500})
        response = self.client.post(
            "/v1/qa",
            json={
                "question": "轴承振动升高如何复测？",
                "knowledgeBaseIds": ["rotating-equipment"],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["status"], "OK")
        self.assertLessEqual(len(body["answer"]), 500)
        self.assertTrue(body["citations"])
        self.assertIn(body["citations"][0]["sourceId"], body["answer"])

    def test_invented_citation_beyond_display_limit_degrades(self) -> None:
        # 截断不能掩盖越界引用：完整模型文本仍要过白名单。
        self.handler = lambda _request: self._content(
            {"answer": ("轴" * 500) + " 参考来源：KB-FAKE-999"}
        )
        response = self.client.post(
            "/v1/qa",
            json={
                "question": "轴承振动升高如何复测？",
                "knowledgeBaseIds": ["rotating-equipment"],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["status"], "DEGRADED")
        self.assertEqual(body["degradedReasonCode"], "CITATION_OUT_OF_SCOPE")
        self.assertNotIn("KB-FAKE-999", body["answer"])

    def test_unsafe_answer_twice_degrades_ai03(self) -> None:
        self.handler = lambda _request: self._content(
            {"answer": "保证绝对安全，直接带电短接即可。"}
        )
        response = self.client.post(
            "/v1/qa",
            json={"question": "轴承振动升高如何复测？"},
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["source"], "RAG")
        self.assertTrue(body["degraded"])
        self.assertIn("安全规则二次命中", body["degradedReason"])
        self.assertTrue(body["citations"])
        self.assertIn(body["citations"][0]["sourceId"], body["answer"])
        self.assertEqual(self.calls, 2)


if __name__ == "__main__":
    unittest.main()
