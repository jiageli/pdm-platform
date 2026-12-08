# 测试门禁报告

- 时间：2026-12-08 18:39:47 +0800
- 分支：p1-frontend-prototype-alignment-12081710
- 被测代码提交：000801a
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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	202.123s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.774s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.008s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.010s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.010s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.009s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.008s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	15.746s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.009s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	65.651s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.131s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 27s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 840 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-D0krZtcY.css      41.06 kB │ gzip:   8.42 kB
dist/assets/index-BD5FGrjv.js      537.99 kB │ gzip: 173.94 kB
dist/assets/echarts-CzJ1nSGZ.js  1,135.53 kB │ gzip: 382.15 kB
✓ built in 5.85s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[30m[46m RUN [49m[39m[22m [36mv5.1.2 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/ui-charts.test.ts [2m([22m[2m9 tests[22m[2m)[22m[32m 62[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 34[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m7 tests[22m[2m)[22m[32m 163[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 170[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 407[2mms[22m[39m
Error: Error: connect ECONNREFUSED 127.0.0.1:3000
    at Object.dispatchError (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/xhr-utils.js:62:19)
    at Request.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/XMLHttpRequest-impl.js:655:18)
    at Request.emit (node:events:531:35)
    at ClientRequest.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/helpers/http-request.js:127:14)
    at ClientRequest.emit (node:events:519:28)
    at emitErrorEvent (node:_http_client:108:11)
    at Socket.socketErrorListener (node:_http_client:575:5)
    at Socket.emit (node:events:519:28)
    at emitErrorNT (node:internal/streams/destroy:170:8)
    at emitErrorCloseNT (node:internal/streams/destroy:129:3) undefined
Error: Error: connect ECONNREFUSED 127.0.0.1:3000
    at Object.dispatchError (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/xhr-utils.js:62:19)
    at Request.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/XMLHttpRequest-impl.js:655:18)
    at Request.emit (node:events:531:35)
    at ClientRequest.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/helpers/http-request.js:127:14)
    at ClientRequest.emit (node:events:519:28)
    at emitErrorEvent (node:_http_client:108:11)
    at Socket.socketErrorListener (node:_http_client:575:5)
    at Socket.emit (node:events:519:28)
    at emitErrorNT (node:internal/streams/destroy:170:8)
    at emitErrorCloseNT (node:internal/streams/destroy:129:3) undefined
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 503[2mms[22m[39m
   [32m✓[39m 运行总览 [2m(3)[22m
     [33m[2m✓[22m[39m 展示在线/告警/健康均值卡片与历史趋势[33m 319[2mms[22m[39m
Error: Error: connect ECONNREFUSED 127.0.0.1:3000
    at Object.dispatchError (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/xhr-utils.js:62:19)
    at Request.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/XMLHttpRequest-impl.js:655:18)
    at Request.emit (node:events:531:35)
    at ClientRequest.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/helpers/http-request.js:127:14)
    at ClientRequest.emit (node:events:519:28)
    at emitErrorEvent (node:_http_client:108:11)
    at Socket.socketErrorListener (node:_http_client:575:5)
    at Socket.emit (node:events:519:28)
    at emitErrorNT (node:internal/streams/destroy:170:8)
    at emitErrorCloseNT (node:internal/streams/destroy:129:3) undefined
Error: Error: connect ECONNREFUSED 127.0.0.1:3000
    at Object.dispatchError (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/xhr-utils.js:62:19)
    at Request.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/xhr/XMLHttpRequest-impl.js:655:18)
    at Request.emit (node:events:531:35)
    at ClientRequest.<anonymous> (/workspace/pdm-platform/frontend/node_modules/jsdom/lib/jsdom/living/helpers/http-request.js:127:14)
    at ClientRequest.emit (node:events:519:28)
    at emitErrorEvent (node:_http_client:108:11)
    at Socket.socketErrorListener (node:_http_client:575:5)
    at Socket.emit (node:events:519:28)
    at emitErrorNT (node:internal/streams/destroy:170:8)
    at emitErrorCloseNT (node:internal/streams/destroy:129:3) undefined
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 636[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 729[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 956[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 306[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 165[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 147[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 42[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 80[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 23[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [32m✓[39m src/test/Algorithm.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 391[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 124[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 21[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 425[2mms[22m[39m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 92[2mms[22m[39m
 [32m✓[39m src/test/ui-chinese.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 22[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 150[2mms[22m[39m
 [32m✓[39m src/test/ui-states.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 137[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 633[2mms[22m[39m
   [32m✓[39m 审计日志页面 [2m(3)[22m
     [33m[2m✓[22m[39m 渲染中文操作/对象/操作人/IP，并可按条件查询[33m 340[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 53[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 74[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 866[2mms[22m[39m
   [32m✓[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面） [2m(3)[22m
     [33m[2m✓[22m[39m 流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态[33m 380[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 342[2mms[22m[39m
 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 6705[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8393[2mms[22m[39m
   [32m✓[39m P1 页面流程（真实 HTTP mock + Svelte 页面） [2m(11)[22m
     [33m[2m✓[22m[39m 流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭[33m 852[2mms[22m[39m
     [33m[2m✓[22m[39m 流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索[33m 375[2mms[22m[39m

[2m Test Files [22m [1m[32m30 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (32)[39m
[2m      Tests [22m [1m[32m150 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (157)[39m
[2m   Start at [22m 18:43:43
[2m   Duration [22m 12.83s[2m (transform 38%, tests 28%, environment 19%, setup 9%, import 5%)[22m

[2m    Isolate [22m [33m32 workers spawned[39m[2m · ~641ms startup each (spawn + environment, per file)[22m
[2m            [22m [2mat least ~726ms faster with [22m[33misolate: false[39m[2m — reuses workers across files instead of one per file[22m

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
Ran 112 tests in 0.099s

FAILED (errors=2, skipped=76)
首轮未通过或存在 76 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "c40cf20abdad406798f9345e6f21e715", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "c40cf20abdad406798f9345e6f21e715", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "de8f07f6edbc4cdd94abad8fa23581c5", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "de8f07f6edbc4cdd94abad8fa23581c5", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "5b7eea997b154a7f9e3d4e8af346ecf8", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "5b7eea997b154a7f9e3d4e8af346ecf8", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "bcec1d6ddb3148318b5676d035e2a9f7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "bcec1d6ddb3148318b5676d035e2a9f7", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "1c665b4253e44790b92263dc7eb1ba44", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "1c665b4253e44790b92263dc7eb1ba44", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "db6a5138257741fcb0bec87dc8af83da", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "db6a5138257741fcb0bec87dc8af83da", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "6b1b682713e14c96995331a9da7bf0df", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "6b1b682713e14c96995331a9da7bf0df", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "5ea1293bfec74ab882aa55654f671e1a", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "8597bd5f18c74bdd8be26de1440d56cd", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "a316ddceff4d4ea9b5a3a479021a7b08", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a316ddceff4d4ea9b5a3a479021a7b08", "status": 200}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "e3e8fece5e9343719520e8d0d38f536a", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "e90043baa12b4bf4942df6ea269a248d", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "d27b1d037fd14e5a86091f0e1f902024", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "7b687eb3beef4bed83973d1d8062e8b3", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "c44586674ae1449f932ebf987264cd49", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "884cde706f9442c4bd646c05d3453d14", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "21ae3f5522bd4a59ba18319885caf688", "status": 413}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "ac3692fac86b4b04b05d2987e1e9d68c", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "c673420ebab54eda862914d2b0bb171c", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "5794926e0b764b14812892526b0942f5", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "8eda6954924642a1b6f7ff557750caa5", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "8bd7da2179284cf79a1ca559bc4ed6c2"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "8bd7da2179284cf79a1ca559bc4ed6c2", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "8bd7da2179284cf79a1ca559bc4ed6c2", "status": 200}
{"answerLength": 500, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "9596bd5214d140e48b2a36c37bd8f26b", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9596bd5214d140e48b2a36c37bd8f26b", "status": 200}
{"analysisLength": 27, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 52}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "a644dcff9d5f4eb78a1157034964dedf", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a644dcff9d5f4eb78a1157034964dedf", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "24e3833b3e1544f293b02314215bb50d"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "24e3833b3e1544f293b02314215bb50d"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "24e3833b3e1544f293b02314215bb50d", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "24e3833b3e1544f293b02314215bb50d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "24e3833b3e1544f293b02314215bb50d", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "c04e4eb63a294e2c8a1688a771262040"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "c04e4eb63a294e2c8a1688a771262040", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c04e4eb63a294e2c8a1688a771262040", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "7338148c1287422a94e1f85b4e9769ef"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "7338148c1287422a94e1f85b4e9769ef", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "7338148c1287422a94e1f85b4e9769ef", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "d8e11f82df7941bd9fe5a92c356a7bef"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "d8e11f82df7941bd9fe5a92c356a7bef", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d8e11f82df7941bd9fe5a92c356a7bef", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "2d2bb1e0f18a4bafa6449e407c72f771", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "2d2bb1e0f18a4bafa6449e407c72f771", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "1dc14d4382f44f80995867a409a62cc3", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "1dc14d4382f44f80995867a409a62cc3", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "878500160de74f15bf01657a5fbd19a9", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "878500160de74f15bf01657a5fbd19a9", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "eab996e3c0384ad5ac6a70b63b392a86", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "eab996e3c0384ad5ac6a70b63b392a86", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ef9b3b4732594f10a932b35f6fe5c97e", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ef9b3b4732594f10a932b35f6fe5c97e", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "255f92de141045d98b0e31f3b81f196c", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "131dc1a676aa4c728d75d04dbc719812", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "3c4f7b0504644d72a84efd13155cd680", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3c4f7b0504644d72a84efd13155cd680", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "1902efa3c0414cda9e094b345062c9bd", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "c7e7da5b610548b1b8b6a114e5575233", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "405d49df79dc4315adee4240904feb35", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "35ba1727a40348b8a5c13717f52cd340", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-caps", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-caps", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-general", "retryable": true, "status": "DEGRADED"}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-qa", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "p2-qa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "82ec6819434b4fc2bccf138f01e29b70", "status": 400}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "errorCode": "HTTP_503", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "p2-llm-failure"}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "p2-llm-failure", "retryable": true, "status": "DEGRADED"}
----------------------------------------------------------------------
Ran 112 tests in 2.774s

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
- ui：22 个文件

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
