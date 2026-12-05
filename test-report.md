# 测试门禁报告

- 时间：2026-12-05 20:18:21 +0800
- 分支：p1-closed-loop-ai-12041205
- 提交：7a4f574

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
ok  	github.com/jiageli/pdm-platform/backend/internal/ai	0.005s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	122.517s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.781s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.004s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	5.693s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	64.968s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.097s
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 2s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 832 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.40 kB
dist/assets/index-BETIL3Op.css      29.71 kB │ gzip:   6.63 kB
dist/assets/index-CX2TQJr7.js      468.87 kB │ gzip: 151.07 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.61s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 137[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 24[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 64[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 153[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 193[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 164[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 371[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 385[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 558[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 622[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 658[2mms[22m[39m
   [33m[2m✓[22m[39m 设备详情 P0-B 趋势与 Token[2m > [22m默认 1h 查询趋势、空态可见，切换 24h 重新请求 [33m 300[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 57[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 44[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 300[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 136[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 306[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 340[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 733[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 309[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8181[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 633[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 348[2mms[22m[39m

[2m Test Files [22m [1m[32m19 passed[39m[22m[2m | [22m[33m1 skipped[39m[90m (20)[39m
[2m      Tests [22m [1m[32m89 passed[39m[22m[2m | [22m[33m4 skipped[39m[90m (93)[39m
[2m   Start at [22m 20:20:34
[2m   Duration [22m 12.04s[2m (transform 6.33s, setup 14.00s, collect 17.82s, tests 13.43s, environment 10.56s, prepare 2.60s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 83 tests in 0.090s

OK (skipped=56)
首轮未通过或存在 56 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "053efc52c67c4787b91d3090d33d4805", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "053efc52c67c4787b91d3090d33d4805", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "85a39c94ec7042d29add6e1a197d58a8", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "85a39c94ec7042d29add6e1a197d58a8", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "9a9245cf61ac4b7b8ae07d58f287f59b", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9a9245cf61ac4b7b8ae07d58f287f59b", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "c9ee385524f547c1bf6ebf021eb112b8", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c9ee385524f547c1bf6ebf021eb112b8", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "246c40e5b2274c3798be40fcbff18313", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "246c40e5b2274c3798be40fcbff18313", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "d9d77dd2968648c68b665b625a2f2d64", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "0fe8893095ac455ab8ec16e53a675037", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "033c327b240a4068b28688c6983ce8d7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "033c327b240a4068b28688c6983ce8d7", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "6ead1d35315c459f9844289438617da8", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "e7aea07a7efb40b7a65b5dd39d412dbd", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "3077df99b38146a3bdf5c5b3def79b55", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "b00844cf5be44a3d98dbdb3be5253022", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "603cea92738d4c3fb09c353715399bcc", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "0560959469034c1ea3198b20aef3dd3a", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0cca93e97bb34d118d9878714e473f8e", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "7f9679f3ebb94288af56f8714031ae9a", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "43443077302f42e4a20bbc61e2ce8549", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "d5b55dd312924a4a95d999dbfd1f1a83", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "7b1b01b8c22a4574848118f9ba23d266", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "b269d33dae734ab2a9a09a9963f42239", "safetyRetries": 0, "status": "OK"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b269d33dae734ab2a9a09a9963f42239", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "b43804c8751948c4b163c3859b878f56"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "b43804c8751948c4b163c3859b878f56"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "b43804c8751948c4b163c3859b878f56", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "b43804c8751948c4b163c3859b878f56", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b43804c8751948c4b163c3859b878f56", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "b268832c88004435b726b1b073fe8644"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "b268832c88004435b726b1b073fe8644", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b268832c88004435b726b1b073fe8644", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "9ed90362692945c7ac903e0272a23389"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "9ed90362692945c7ac903e0272a23389", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9ed90362692945c7ac903e0272a23389", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "a0cfca37dd9748328d430144a1dd0156"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "a0cfca37dd9748328d430144a1dd0156", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "a0cfca37dd9748328d430144a1dd0156", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "10e0f1fcf2104dd8badb79a860914291", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "10e0f1fcf2104dd8badb79a860914291", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "7209401d725a43229ac6d2a47c8f293f", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "7209401d725a43229ac6d2a47c8f293f", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "cbcab08c208a4ae7b47035e6a04a6a68", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "cbcab08c208a4ae7b47035e6a04a6a68", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "19988067bd9049c3a86fea94dd7c8a00", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "19988067bd9049c3a86fea94dd7c8a00", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "f0b6bb64c6f44a9da5378f161ba03044", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f0b6bb64c6f44a9da5378f161ba03044", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f4b14e3028914107b26815c18ee0e5e3", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "64dae24844fb45acbdf7726eb17056b5", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "b2accfd2cb5142ae873254d76beb7d09", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b2accfd2cb5142ae873254d76beb7d09", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "37745f40012649999d8ceee18107c7dc", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "e277305cedb74870af986ac1d2d7dfe2", "status": 400}
----------------------------------------------------------------------
Ran 83 tests in 1.917s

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
