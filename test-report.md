# 测试门禁报告

- 时间：2026-12-05 17:43:39 +0800
- 分支：p1-closed-loop-ai-12041205
- 提交：b98db48

## 门禁结果

### 契约检查 scripts/contract.py check
```text
checked_files=33 phases=4 sop_nodes=12
CONTRACT_OK
```
- 结果：PASS

### 后端 go vet + go test
```text
?   	github.com/jiageli/pdm-platform/backend/cmd/server	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/alarm	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/ai	0.003s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	113.420s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.773s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.006s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.006s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	5.474s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	66.064s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.102s
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 49s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 832 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-BETIL3Op.css      29.71 kB │ gzip:   6.63 kB
dist/assets/index-BkurFAzw.js      468.53 kB │ gzip: 150.97 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.76s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 128[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 38[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 47[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 115[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 144[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 189[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 310[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 393[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 529[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 597[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 671[2mms[22m[39m
   [33m[2m✓[22m[39m 设备详情 P0-B 趋势与 Token[2m > [22m默认 1h 查询趋势、空态可见，切换 24h 重新请求 [33m 318[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 218[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 77[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 32[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 161[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 304[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 362[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 758[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 303[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m8 tests[22m[2m)[22m[33m 8060[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 668[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 2：/workorders?faultId 建单 → 派工 → 开始 → 完成 → 关闭 [33m 312[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 381[2mms[22m[39m

[2m Test Files [22m [1m[32m19 passed[39m[22m[2m | [22m[33m1 skipped[39m[90m (20)[39m
[2m      Tests [22m [1m[32m85 passed[39m[22m[2m | [22m[33m4 skipped[39m[90m (89)[39m
[2m   Start at [22m 17:46:30
[2m   Duration [22m 12.07s[2m (transform 6.15s, setup 15.10s, collect 18.51s, tests 13.13s, environment 10.90s, prepare 2.44s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 80 tests in 0.092s

OK (skipped=53)
首轮未通过或存在 53 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "1052bf8c9c3f4805aadd25eedd93283d", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "1052bf8c9c3f4805aadd25eedd93283d", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "454dbf8cca2b4bcab85bc61d89e9ffcb", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "454dbf8cca2b4bcab85bc61d89e9ffcb", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "c01bbb4d96514ecd9f168df2d8e868aa", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c01bbb4d96514ecd9f168df2d8e868aa", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "3ec0b5d2d7444d749b2777cf0a4d6177", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3ec0b5d2d7444d749b2777cf0a4d6177", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "ff541f8917f3477faf9a4315bd8c911b", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ff541f8917f3477faf9a4315bd8c911b", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "49bfcc7ff8de430ab54161a81a04114c", "status": 200}
HTTP Request: GET http://testserver/v1/contracts "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "e144373c368a4f74b28f28a1b377ba09", "status": 200}
HTTP Request: GET http://testserver/health "HTTP/1.1 200 OK"
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "a2cd8936e59d442d9b9ab829b3a8ff83", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a2cd8936e59d442d9b9ab829b3a8ff83", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "3201015ff7e1420da7b1da34bd5e6bdb", "status": 200}
HTTP Request: POST http://testserver/v1/rag/search "HTTP/1.1 200 OK"
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "17efe06705a64e7e9a70adce4491e689", "status": 422}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 422 Unprocessable Entity"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "21f759cb04fa4d27b005ba5b6c5fe0f2", "status": 200}
HTTP Request: GET http://testserver/health "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "1c4caf804bc04e10843e40b1d9d2da81", "status": 404}
HTTP Request: GET http://testserver/v1/contracts "HTTP/1.1 404 Not Found"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "3955ebe3eb244cc98e15a47ca4db7911", "status": 404}
HTTP Request: GET http://testserver/v1/diagnose "HTTP/1.1 404 Not Found"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "c77b8d6825284579811d7bcadc988242", "status": 404}
HTTP Request: GET http://testserver/v1/qa "HTTP/1.1 404 Not Found"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9489023af2734ef69e3bbe87dcb82028", "status": 413}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 413 Request Entity Too Large"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "8f1650ff1e2b4efb8692ff3fc3e354c9", "status": 200}
HTTP Request: GET http://testserver/health "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "241f971a1656495e82c792fff5411053", "status": 401}
HTTP Request: GET http://testserver/v1/contracts "HTTP/1.1 401 Unauthorized"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "36ad3609bd0d45edb73dac9367f54f0b", "status": 401}
HTTP Request: GET http://testserver/v1/contracts "HTTP/1.1 401 Unauthorized"
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "a710d011b85849caaaecb9904a8c4232", "status": 200}
HTTP Request: GET http://testserver/v1/contracts "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "b83be8b110e04e278018b43f2a7ea2ac", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b83be8b110e04e278018b43f2a7ea2ac", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "a54b5410bac942a28c9ac4cd5acb0e46"}
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "a54b5410bac942a28c9ac4cd5acb0e46"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "a54b5410bac942a28c9ac4cd5acb0e46", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "a54b5410bac942a28c9ac4cd5acb0e46", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a54b5410bac942a28c9ac4cd5acb0e46", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://deepseek.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 500 Internal Server Error"
HTTP Request: POST https://deepseek.invalid/v1/chat/completions "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 503 Service Unavailable"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 503 Service Unavailable"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "fff086be849b489c8bfec4dff579127d"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "fff086be849b489c8bfec4dff579127d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fff086be849b489c8bfec4dff579127d", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "421637f7b5a147f8aead3dd25ba41b9d"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "421637f7b5a147f8aead3dd25ba41b9d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "421637f7b5a147f8aead3dd25ba41b9d", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "6f8ea44f038d401093712c0ce8e86a40"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "6f8ea44f038d401093712c0ce8e86a40", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "6f8ea44f038d401093712c0ce8e86a40", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "509b8c2e6a8047fdba242430ba063da8", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "509b8c2e6a8047fdba242430ba063da8", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
HTTP Request: POST https://qwen.invalid/v1/chat/completions "HTTP/1.1 200 OK"
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "458ee07649994656876faa21b85ff196", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "458ee07649994656876faa21b85ff196", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "c0345b81655f4170a37485fdfa0efb63", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "c0345b81655f4170a37485fdfa0efb63", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "76382a76a9464d8c96f0167024e21195", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "76382a76a9464d8c96f0167024e21195", "status": 200}
HTTP Request: POST http://testserver/v1/diagnose "HTTP/1.1 200 OK"
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "e512168b56ce4fdb8870cc40a5c0e0f7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "e512168b56ce4fdb8870cc40a5c0e0f7", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "21f726046d374a378441c662f78716da", "status": 422}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 422 Unprocessable Entity"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9b1707055bbe417bae6d98b94d205a68", "status": 422}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 422 Unprocessable Entity"
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "bfbf9100b3c24ba3b4965b7f33cf114b", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "bfbf9100b3c24ba3b4965b7f33cf114b", "status": 200}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 200 OK"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "70bee66b11b84547a8931d90435e4c99", "status": 400}
HTTP Request: POST http://testserver/v1/qa "HTTP/1.1 400 Bad Request"
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "44bbb850db7345b0b665f15b0ce99f6a", "status": 400}
HTTP Request: POST http://testserver/v1/rag/search "HTTP/1.1 400 Bad Request"
----------------------------------------------------------------------
Ran 80 tests in 1.847s

OK
venv 后: exit=0 skip=0
```
- 结果：PASS

### Shell 脚本语法 bash -n
```text
```
- 结果：PASS

## 结论
PASS（5 个门禁）
