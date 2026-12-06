# 测试门禁报告

- 时间：2026-12-07 03:31:13 +0800
- 分支：p2-platform-integration-release-01010000
- 被测代码提交：3a36568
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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	179.584s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.776s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.008s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.007s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.004s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.003s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	15.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.003s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	63.530s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.108s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 5s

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
✓ built in 5.55s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[30m[46m RUN [49m[39m[22m [36mv5.1.2 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 50[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m7 tests[22m[2m)[22m[32m 174[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 226[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 172[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 359[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 431[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 547[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 656[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 960[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 68[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 26[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 63[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 137[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 141[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 96[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 164[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 262[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 19[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 164[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 72[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 45[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 600[2mms[22m[39m
   [32m✓[39m 审计日志页面 [2m(3)[22m
     [33m[2m✓[22m[39m 渲染 action/操作人/IP/requestId，并可按条件查询[33m 342[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 295[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 825[2mms[22m[39m
   [32m✓[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面） [2m(3)[22m
     [33m[2m✓[22m[39m 流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态[33m 335[2mms[22m[39m
 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 6612[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8179[2mms[22m[39m
   [32m✓[39m P1 页面流程（真实 HTTP mock + Svelte 页面） [2m(11)[22m
     [33m[2m✓[22m[39m 流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭[33m 750[2mms[22m[39m
     [33m[2m✓[22m[39m 流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索[33m 346[2mms[22m[39m

[2m Test Files [22m [1m[32m26 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (28)[39m
[2m      Tests [22m [1m[32m130 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (137)[39m
[2m   Start at [22m 03:34:27
[2m   Duration [22m 12.29s[2m (transform 39%, tests 29%, environment 19%, setup 8%, import 5%)[22m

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
Ran 109 tests in 0.100s

FAILED (errors=2, skipped=73)
首轮未通过或存在 73 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "14f51c8ab66c4a2c9d3f8747d3d77c05", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "14f51c8ab66c4a2c9d3f8747d3d77c05", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "b3a4f5c033a24a209966c7648a29659a", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "b3a4f5c033a24a209966c7648a29659a", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "d37b6cdaf9bf47578c51444e75407883", "status": "BLOCKED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "d37b6cdaf9bf47578c51444e75407883", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "9cbf63626da442d4823f4f598bb92914", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9cbf63626da442d4823f4f598bb92914", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "fdbc19de2aa841779b084a16d4fcea57", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fdbc19de2aa841779b084a16d4fcea57", "status": 200}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "c124b54fa26d4885b7c8e5b35f782580", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "0e3e00bad2cf4d1da827c8d07d81f4d8", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "87a29ecb451d4292a84613f616edb6ff", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "87a29ecb451d4292a84613f616edb6ff", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "d2504010f2f441049a8b8b5ba64bb0c2", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a3d84fb01dae41dc8b650bf290abf218", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "1d1f0fea71b94c4d9a6fdee07ff85b9c", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "e87189fb45944d88a5436693b8a11ae0", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "58b4377863094e9ba6510b03697faa30", "status": 404}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "4021bdabdca44c8ca8dcb7ec9903174a", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a96435c7ca244bf988e0b973e7001a26", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "185a918aca2b468787df36bd71283dfa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "c04b73744a5045e2ace0fddff8198902", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "79d4de2e7cd0426ea69bed450bb1c881", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "bb5027eeceff449f924f063991bfda34", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "f4a833508b3340febb2b52e37e7a9788"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "f4a833508b3340febb2b52e37e7a9788", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f4a833508b3340febb2b52e37e7a9788", "status": 200}
{"answerLength": 500, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "65a20247abfe4fee8cb3350bac5c3da5", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "65a20247abfe4fee8cb3350bac5c3da5", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "97faec18a8f0486895d839e72a5a61de", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "97faec18a8f0486895d839e72a5a61de", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "5bfbb3c99963486993cbdf196c0bd13d"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "5bfbb3c99963486993cbdf196c0bd13d"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "5bfbb3c99963486993cbdf196c0bd13d", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "5bfbb3c99963486993cbdf196c0bd13d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5bfbb3c99963486993cbdf196c0bd13d", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "46db9532a24d413e86729b8b772a7c8f"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "46db9532a24d413e86729b8b772a7c8f", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "46db9532a24d413e86729b8b772a7c8f", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "0c9dd350e82c4ae191884e708da0141c"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "0c9dd350e82c4ae191884e708da0141c", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0c9dd350e82c4ae191884e708da0141c", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "7294ffcc9e694781843449b4c8392d3a"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "7294ffcc9e694781843449b4c8392d3a", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "7294ffcc9e694781843449b4c8392d3a", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "0a0caaf571234f5780a4d6e5b0c0b9a5", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "0a0caaf571234f5780a4d6e5b0c0b9a5", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "f8d3bcc5e26248f19e42d78432c79b50", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "f8d3bcc5e26248f19e42d78432c79b50", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "85359323ecb844e6943f1e9ac25f55b0", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "85359323ecb844e6943f1e9ac25f55b0", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "58c2bfbd4ba542949f22c635360b8e14", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "58c2bfbd4ba542949f22c635360b8e14", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "f3f52a1fbd524a50bea0d74964fa8aa7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f3f52a1fbd524a50bea0d74964fa8aa7", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "36c435c6b0ea46fa9fabc15091b3dfd3", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c6039f646e0f4ed0a5eec1b7c8a83fa9", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "aa4ba270247d4e6e9a535b27bb34fe42", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "aa4ba270247d4e6e9a535b27bb34fe42", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5c32ecd4e2de409eab8120c9c7ad4659", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "e879fb1d93354dc5b0e6ba759299b7e2", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "132bc432ecfd40549f064f8030f2268a", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "9b575aeb0a5d4cf4840ce91581d68756", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-caps", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-caps", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-general", "retryable": true, "status": "DEGRADED"}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-qa", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "p2-qa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "47c666a315194d0786bb033d88237cdd", "status": 400}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "errorCode": "HTTP_503", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "p2-llm-failure"}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "p2-llm-failure", "retryable": true, "status": "DEGRADED"}
----------------------------------------------------------------------
Ran 109 tests in 2.825s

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
- p2：42 个文件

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
