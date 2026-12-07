# 测试门禁报告

- 时间：2026-12-07 07:57:11 +0800
- 分支：p2-platform-integration-release-01010000
- 被测代码提交：6baaab2
- 说明：本报告随「证据提交」入库，证据提交仅改动 test-report.md 与 test-evidence.json，代码内容与被测提交一致（映射见 test-evidence.json）

## 门禁结果

### 契约检查 scripts/contract.py check
```text
checked_files=33 phases=4 sop_nodes=12
CONTRACT_OK
```
- 结果：PASS

### 后端 go vet + go test
```text
?   	github.com/jiageli/pdm-platform/backend/cmd/loadgen	[no test files]
?   	github.com/jiageli/pdm-platform/backend/cmd/server	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/ai	0.004s
?   	github.com/jiageli/pdm-platform/backend/internal/alarm	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	184.597s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.772s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.011s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.011s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.011s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.009s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.010s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	14.750s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.009s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	66.432s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.124s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 5s
npm notice
npm notice New major version of npm available! 10.9.9 -> 12.2.3
npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
npm notice To update run: npm install -g npm@12.2.3
npm notice

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 838 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-uozIMSgn.css      29.77 kB │ gzip:   6.66 kB
dist/assets/index-DvizGgxO.js      496.14 kB │ gzip: 159.72 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.36s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[30m[46m RUN [49m[39m[22m [36mv5.1.2 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 58[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m7 tests[22m[2m)[22m[32m 168[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 198[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 208[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 344[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 470[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 682[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 594[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 1007[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 145[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 22[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 47[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 87[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 151[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 239[2mms[22m[39m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 105[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 155[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 17[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 156[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 72[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 39[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 591[2mms[22m[39m
   [32m✓[39m 审计日志页面 [2m(3)[22m
     [33m[2m✓[22m[39m 渲染 action/操作人/IP/requestId，并可按条件查询[33m 312[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 299[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 729[2mms[22m[39m
 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 6547[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8233[2mms[22m[39m
   [32m✓[39m P1 页面流程（真实 HTTP mock + Svelte 页面） [2m(11)[22m
     [33m[2m✓[22m[39m 流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭[33m 694[2mms[22m[39m
     [33m[2m✓[22m[39m 流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索[33m 352[2mms[22m[39m

[2m Test Files [22m [1m[32m26 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (28)[39m
[2m      Tests [22m [1m[32m130 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (137)[39m
[2m   Start at [22m 08:00:29
[2m   Duration [22m 12.39s[2m (transform 39%, tests 29%, environment 19%, setup 8%, import 5%)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
======================================================================
ERROR: test_stub_mode_cannot_be_relabelled_non_mock (tests.test_p2_ai_contract.ModelModeCompatibilityTest.test_stub_mode_cannot_be_relabelled_non_mock)
----------------------------------------------------------------------
Traceback (most recent call last):
  File "/workspace/pdm-platform/ai/tests/test_p2_ai_contract.py", line 75, in test_stub_mode_cannot_be_relabelled_non_mock
    from app.schemas import MechanismResult
  File "/workspace/pdm-platform/ai/app/schemas.py", line 16, in <module>
    from pydantic import (
ModuleNotFoundError: No module named 'pydantic'

======================================================================
ERROR: test_chinese_adjacent_invented_citation_is_detected (tests.test_p2_ai_requirements.CitationBoundaryTest.test_chinese_adjacent_invented_citation_is_detected)
----------------------------------------------------------------------
Traceback (most recent call last):
  File "/workspace/pdm-platform/ai/tests/test_p2_ai_requirements.py", line 349, in test_chinese_adjacent_invented_citation_is_detected
    from app.router import _invalid_citation_ids
  File "/workspace/pdm-platform/ai/app/router.py", line 20, in <module>
    from fastapi import APIRouter, Header, Request, Response
ModuleNotFoundError: No module named 'fastapi'

----------------------------------------------------------------------
Ran 109 tests in 0.109s

FAILED (errors=2, skipped=73)
首轮未通过或存在 73 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "0567b730cfa8407c9fdde09161e99ff3", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "0567b730cfa8407c9fdde09161e99ff3", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "9f6612a9297c44808acbc9081b38bc43", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "9f6612a9297c44808acbc9081b38bc43", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "ab6b4dd15c0141a7bbcd214be1126540", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ab6b4dd15c0141a7bbcd214be1126540", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "4b41fcdc2182412fb3600a6388e4411d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "4b41fcdc2182412fb3600a6388e4411d", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "3967b9323a3840ea805e4da44d7e5220", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3967b9323a3840ea805e4da44d7e5220", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "066210d28e764e82a61fdfe9de1c45e5", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "a1d64a68ca7d4e5aa5889c85277a17f3", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "0b528118fdd94b0c8644663347ac1dad", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0b528118fdd94b0c8644663347ac1dad", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "01b8e3f9a3d14ac08dbb642ecdf199c8", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "48b1637f89314e83bfb4f99839bb18ee", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "e9e30b3f12f64c0aa430f3f33057b850", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "18af0d65e9ae4f679e70f6f4c7865349", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "7baf1f4f3b6346c9b9918b9f4a33cd71", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "e17f09195bb04aedac4a78f78f580f5c", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0a791d66abcf4a26ad88d91b953636cc", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "a35e956bc37c47a1badf255545929224", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "14ce6da7f1d74eada9d6ca57591a6e83", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "555c5a7f2ba34fd88506d8b92d56c111", "status": 401}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "c8ed955215324791b54258ae13785c9e", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "55a2ce9739d947b198dd1fd4ce932305"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "55a2ce9739d947b198dd1fd4ce932305", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "55a2ce9739d947b198dd1fd4ce932305", "status": 200}
{"answerLength": 500, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "37f94dd6858b4dfea8f26afdf69fef68", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "37f94dd6858b4dfea8f26afdf69fef68", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "0cf4b8f8d3434107a2164387edf6f24f", "safetyRetries": 0, "status": "OK"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0cf4b8f8d3434107a2164387edf6f24f", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "1a4dcafb58be4a028e13b09ce9594452"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "1a4dcafb58be4a028e13b09ce9594452"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "1a4dcafb58be4a028e13b09ce9594452", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "1a4dcafb58be4a028e13b09ce9594452", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "1a4dcafb58be4a028e13b09ce9594452", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "290a263dcae34080a362bdfe8e2b0e65"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "290a263dcae34080a362bdfe8e2b0e65", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "290a263dcae34080a362bdfe8e2b0e65", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "6fb16e2faaee4627b63788775dc1cc94"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "6fb16e2faaee4627b63788775dc1cc94", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "6fb16e2faaee4627b63788775dc1cc94", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "dcaa7ca9f65a4750817e324bb2f96174"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "dcaa7ca9f65a4750817e324bb2f96174", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "dcaa7ca9f65a4750817e324bb2f96174", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "36e2a35d06fe46deb980b0a42a91f706", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "36e2a35d06fe46deb980b0a42a91f706", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "d5bf1be924de4fcca66e5455c55a4ba6", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d5bf1be924de4fcca66e5455c55a4ba6", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "4a05bea2c7fa415aa9b0ee789b7bb120", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "4a05bea2c7fa415aa9b0ee789b7bb120", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "332517eb6c7648029a6aabaa2283d87c", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "332517eb6c7648029a6aabaa2283d87c", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "57770f65bbde4448bd43d03e2c284d68", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "57770f65bbde4448bd43d03e2c284d68", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5bca5d1cdccd4458a2df757d97ae8bdf", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "2e39963986d44889b18dc99c9f49cdcc", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "742aa5233b7d457da33e4ec494b266a1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "742aa5233b7d457da33e4ec494b266a1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "8cddb4a346d542feab432dc800e31673", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "aa75e91d434648e59d04c0dbb98cfd34", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "993b27e11b2d425595c67b6d30744dea", "status": 200}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "bd6729e7e428481fa6d65c84fabf469d", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-caps", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-caps", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-general", "retryable": true, "status": "DEGRADED"}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-qa", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "p2-qa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "7e0b8cadc0fa4c0597f058ad7f30697d", "status": 400}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "errorCode": "HTTP_503", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "p2-llm-failure"}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "p2-llm-failure", "retryable": true, "status": "DEGRADED"}
----------------------------------------------------------------------
Ran 109 tests in 3.048s

OK
venv 后: exit=0 skip=0
```
- 结果：PASS

### Shell 脚本语法 bash -n
```text
```
- 结果：PASS


## 验收证据索引（真实栈产物）

| 验收项 | 证据文件 | 字节 |
| --- | --- | --- |
| C-01 | artifacts/p1/c01-fault.json | 746 |
| C-01 | artifacts/p1/c01.json | 736 |
| C-02 | artifacts/p1/c02.json | 738 |
| C-03 | artifacts/p1/c03.json | 728 |
| C-04 | artifacts/p1/c04-alarm.json | 522 |
| C-04 | artifacts/p1/c04.json | 525 |
| C-05 | artifacts/p1/c05.json | 462 |
| C-06 | artifacts/p1/c06-meta.txt | 72 |
| C-06 | artifacts/p1/c06-retry.json | 535 |
| C-06 | artifacts/p1/c06.json | 535 |
| C-07 | artifacts/p1/c07-audit.json | 396 |
| C-07 | artifacts/p1/c07.txt | 150 |
| C-08 | artifacts/p1/c08-source.json | 158 |
| C-08 | artifacts/p1/c08.json | 510 |
| C-09 | artifacts/p1/c09-web.json | 134 |
| C-09 | artifacts/p1/c09.json | 354 |
| C-10 | artifacts/p1/c10-fb.json | 38 |
| C-10 | artifacts/p1/c10-other.json | 96 |
| C-10 | artifacts/p1/c10.json | 325 |
| C-11 | artifacts/p1/c11-after.json | 152 |
| C-11 | artifacts/p1/c11.json | 340 |
| C-12 | artifacts/p1/c12-ASSIGN.json | 437 |
| C-12 | artifacts/p1/c12-CLOSE.json | 518 |
| C-12 | artifacts/p1/c12-COMPLETE.json | 483 |
| C-12 | artifacts/p1/c12-START.json | 468 |
| C-12 | artifacts/p1/c12-archive.json | 772 |
| C-12 | artifacts/p1/c12-close-audit.json | 411 |
| C-12 | artifacts/p1/c12-fault-handling.json | 578 |
| C-12 | artifacts/p1/c12-fault.json | 625 |
| C-13 | artifacts/p1/c13-diag.json | 105 |
| C-13 | artifacts/p1/c13-kb.json | 105 |
| C-14 | artifacts/p1/c14-audit.json | 404 |
| C-14 | artifacts/p1/c14-circuit-1.json | 532 |
| C-14 | artifacts/p1/c14-circuit-2.json | 532 |
| C-14 | artifacts/p1/c14-circuit-3.json | 532 |
| C-14 | artifacts/p1/c14-circuit-4-audit.json | 156 |
| C-14 | artifacts/p1/c14-circuit-4.json | 530 |
| C-14 | artifacts/p1/c14-circuit-routing.json | 438 |
| C-14 | artifacts/p1/c14-mock.json | 180 |
| C-14 | artifacts/p1/c14-real-failover.json | 414 |
| C-14 | artifacts/p1/c14-real.json | 489 |
| C-14 | artifacts/p1/c14-summary.txt | 253 |

其他证据目录：
- p1：70 个文件
- p2：41 个文件

> 逐项结论与 HTTP 细节见 `backend-report.md`、`ai-report.md`、`ui-report.md` 与 `artifacts/`；本索引只列实际存在的产物。

> ⚠️ 前端存在 7 个未执行的测试（skip）：相关场景标注为「未验证」，不计入通过项。

## 逐项验收矩阵（p1，按 artifacts 实际产物生成）

| 验收项 | 证据文件数 | 退出码文件 | 结论 |
| --- | --- | --- | --- |
| C01 | 2 | — | 无退出码文件 |
| C02 | 1 | — | 无退出码文件 |
| C03 | 1 | — | 无退出码文件 |
| C04 | 2 | — | 无退出码文件 |
| C05 | 1 | — | 无退出码文件 |
| C06 | 3 | — | 无退出码文件 |
| C07 | 2 | — | 无退出码文件 |
| C08 | 2 | — | 无退出码文件 |
| C09 | 2 | — | 无退出码文件 |
| C10 | 3 | — | 无退出码文件 |
| C11 | 2 | — | 无退出码文件 |
| C12 | 8 | — | 无退出码文件 |
| C13 | 2 | — | 无退出码文件 |
| C14 | 11 | — | 无退出码文件 |

> 本矩阵由门禁按 artifacts 实际文件生成，只反映「哪些证据存在/退出码是多少」，逐条业务结论见对应 report。

## 逐项验收矩阵（p2，按 artifacts 实际产物生成）

| 验收项 | 证据文件数 | 退出码文件 | 结论 |
| --- | --- | --- | --- |
| D01 | 2 | 0 | exit=0 |
| D02 | 2 | 0 | exit=0 |
| D03 | 2 | 0 | exit=0 |
| D04 | 2 | 0 | exit=0 |
| D05 | 2 | 0 | exit=0 |
| D06 | 2 | 0 | exit=0 |
| D07 | 5 | 0 | exit=0 |
| D08 | 2 | 0 | exit=0 |
| D09 | 2 | 0 | exit=0 |
| D10 | 3 | 0 | exit=0 |
| D11 | 3 | 0 | exit=0 |
| D12 | 3 | 0 | exit=0 |
| D13 | 3 | 0 | exit=0 |
| D14 | 1 | — | 无退出码文件 |
| D15 | 2 | 0 | exit=0 |

> 本矩阵由门禁按 artifacts 实际文件生成，只反映「哪些证据存在/退出码是多少」，逐条业务结论见对应 report。
## 结论
PASS（5 个门禁）
