# 测试门禁报告

- 时间：2026-12-08 12:12:10 +0800
- 分支：p0a-productization-standardization-12041217
- 被测代码提交：a7072bf
- 说明：本报告随「证据提交」入库，证据提交仅改动 test-report.md 与 test-evidence.json，代码内容与被测提交一致（映射见 test-evidence.json）

## 门禁结果

### 契约检查 scripts/contract.py check
```text
checked_files=34 phases=4 sop_nodes=12
CONTRACT_OK
```
- 结果：PASS

### 后端 go vet + go test
```text
?   	github.com/jiageli/pdm-platform/backend/cmd/loadgen	[no test files]
?   	github.com/jiageli/pdm-platform/backend/cmd/server	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/ai	0.004s
?   	github.com/jiageli/pdm-platform/backend/internal/alarm	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	198.604s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.773s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.009s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.009s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.009s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.008s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.008s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	16.072s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.010s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	67.501s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.134s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 10s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 839 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-Bo19I_jA.css      32.76 kB │ gzip:   7.04 kB
dist/assets/index-vmB9Oy8H.js      507.92 kB │ gzip: 163.81 kB
dist/assets/echarts-CzJ1nSGZ.js  1,135.53 kB │ gzip: 382.15 kB
✓ built in 6.02s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[30m[46m RUN [49m[39m[22m [36mv5.1.2 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/ui-charts.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 75[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 29[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m7 tests[22m[2m)[22m[32m 155[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 191[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 334[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 397[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 543[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 739[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 971[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 204[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 82[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 150[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 26[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 59[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 229[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 121[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 21[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 273[2mms[22m[39m
 [32m✓[39m src/test/ui-chinese.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 21[2mms[22m[39m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 99[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 120[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 595[2mms[22m[39m
   [32m✓[39m 审计日志页面 [2m(3)[22m
     [33m[2m✓[22m[39m 渲染中文操作/对象/操作人/IP，并可按条件查询[33m 312[2mms[22m[39m
 [32m✓[39m src/test/ui-states.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 116[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 348[2mms[22m[39m
[90mstderr[2m | src/test/pages-mock.test.ts[2m > [22m[2mmock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m[2m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:54:87
[90m    at processTicksAndRejections (node:internal/process/task_queues:103:5)[39m {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}
图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:54:87
[90m    at processTicksAndRejections (node:internal/process/task_queues:103:5)[39m {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 39[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 72[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 816[2mms[22m[39m
   [32m✓[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面） [2m(3)[22m
     [33m[2m✓[22m[39m 流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态[33m 361[2mms[22m[39m
 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 6602[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8293[2mms[22m[39m
   [32m✓[39m P1 页面流程（真实 HTTP mock + Svelte 页面） [2m(11)[22m
     [33m[2m✓[22m[39m 流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭[33m 701[2mms[22m[39m
     [33m[2m✓[22m[39m 流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索[33m 378[2mms[22m[39m

[2m Test Files [22m [1m[32m29 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (31)[39m
[2m      Tests [22m [1m[32m143 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (150)[39m
[2m   Start at [22m 12:15:47
[2m   Duration [22m 12.97s[2m (transform 40%, tests 26%, environment 19%, setup 9%, import 5%)[22m

[2m    Isolate [22m [33m31 workers spawned[39m[2m · ~653ms startup each (spawn + environment, per file)[22m
[2m            [22m [2mat least ~697ms faster with [22m[33misolate: false[39m[2m — reuses workers across files instead of one per file[22m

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
  File "/workspace/pdm-platform/ai/tests/test_p2_ai_requirements.py", line 353, in test_chinese_adjacent_invented_citation_is_detected
    from app.router import _invalid_citation_ids
  File "/workspace/pdm-platform/ai/app/router.py", line 20, in <module>
    from fastapi import APIRouter, Header, Request, Response
ModuleNotFoundError: No module named 'fastapi'

----------------------------------------------------------------------
Ran 112 tests in 0.107s

FAILED (errors=2, skipped=76)
首轮未通过或存在 76 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "506c5ce9899440b5b508814327c8cacb", "status": "BLOCKED"}
{"durationMs": 8, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "506c5ce9899440b5b508814327c8cacb", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "c96ebcad6b174e9ca0f6b9070ab9650a", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "c96ebcad6b174e9ca0f6b9070ab9650a", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "17cd6b58fdbf444aa9fcedbce6aa07c2", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "17cd6b58fdbf444aa9fcedbce6aa07c2", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "45dfa1516cfe4c79ad5c21a6c2daa156", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "45dfa1516cfe4c79ad5c21a6c2daa156", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "ff1fb4280c7f4f1ba83c7185b3f08245", "status": "BLOCKED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ff1fb4280c7f4f1ba83c7185b3f08245", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ec9b26aa13a94b0ba5ba85de034cc635", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ec9b26aa13a94b0ba5ba85de034cc635", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "36d0fedb4e624b179fe1ec0b1eaf574a", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "36d0fedb4e624b179fe1ec0b1eaf574a", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "64bb757825ba4cebb9cb8875535da6a3", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "680d289ccba746e79bf614e5da2401b9", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "86fe1b6d22fd44369bbba4ad85637a32", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "86fe1b6d22fd44369bbba4ad85637a32", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "cde7313b2d41486dbccb954b98f7f3b5", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "619bd8304b354491bd35e91ece5bd21d", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "8ba59d866e2f4d23a6e242ffd2de2113", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "4d7e7ef17b174ec3a4f9c60e2b31376c", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "70518566702a46efab6e39e6bde7b531", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "95c76cfdc45146489f40b96f1d8ab745", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "95a4f828da3a42e19795f84ed60ed6e2", "status": 413}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "3a2f222c2b3a443485aed13a7d6620e8", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "bbb7d21585f0449586c5ac57ec5b5252", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "de066265465048faa523fc2db24e8059", "status": 401}
{"durationMs": 7, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "7496f4d0bce74f8d844fa77dd0789f45", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "b345b528ff704f3cb477c7d4004cb2b3"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "b345b528ff704f3cb477c7d4004cb2b3", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b345b528ff704f3cb477c7d4004cb2b3", "status": 200}
{"answerLength": 500, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "6686e0c8199b426cb4fcd117c39aa43b", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "6686e0c8199b426cb4fcd117c39aa43b", "status": 200}
{"analysisLength": 27, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 52}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "13977d9c20ee4a65ad574b59e3d575dc", "safetyRetries": 0, "status": "OK"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "13977d9c20ee4a65ad574b59e3d575dc", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "a7e4acbf4576431fb448be62156e9b6d"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "a7e4acbf4576431fb448be62156e9b6d"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "a7e4acbf4576431fb448be62156e9b6d", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "a7e4acbf4576431fb448be62156e9b6d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a7e4acbf4576431fb448be62156e9b6d", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "463c34b8ecb34e9ca8d14db7ba1c4a44"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "463c34b8ecb34e9ca8d14db7ba1c4a44", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "463c34b8ecb34e9ca8d14db7ba1c4a44", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "59587d5e9c6547a8a13dc0acf59f8730"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "59587d5e9c6547a8a13dc0acf59f8730", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "59587d5e9c6547a8a13dc0acf59f8730", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "9e010400de9b4465be528c8eeacbeb7d"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "9e010400de9b4465be528c8eeacbeb7d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "9e010400de9b4465be528c8eeacbeb7d", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "d313cb0bf38a4515baab36b64dc65de7", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d313cb0bf38a4515baab36b64dc65de7", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "1c132f2f615f4aa38010d53a60233278", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "1c132f2f615f4aa38010d53a60233278", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "d5b0e37e51f04c2b8ba93203a58eeeba", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d5b0e37e51f04c2b8ba93203a58eeeba", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "056a545ed6fd48b4937b93f9327d0ee3", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "056a545ed6fd48b4937b93f9327d0ee3", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "aa1ebc19243a469482e362a2d5aead6c", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "aa1ebc19243a469482e362a2d5aead6c", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0154f02811a84a2580c8eb037611d1d9", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "42972dfacc964c3d9395f44999512ff8", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "6725be1f5bd945e5b70c0e24045935f2", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "6725be1f5bd945e5b70c0e24045935f2", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "413f92b57cb449acbec0de9a19faf838", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "6fe0fbdd21a14e319e47555796dd51d3", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "609b14467a88424ab044d23a1ab7c47b", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "422576d488cd4028abcf760d65a4f9c0", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-caps", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-caps", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-general", "retryable": true, "status": "DEGRADED"}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-qa", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "p2-qa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c415f975a5e8492c987dd40be0c334f9", "status": 400}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "errorCode": "HTTP_503", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "p2-llm-failure"}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "p2-llm-failure", "retryable": true, "status": "DEGRADED"}
----------------------------------------------------------------------
Ran 112 tests in 2.808s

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
- p2：39 个文件
- ui：11 个文件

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
test-report.sh 执行失败（见 test-gates.md）
