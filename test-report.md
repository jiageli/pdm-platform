# 测试门禁报告

- 时间：2026-12-06 00:07:20 +0800
- 分支：p1-closed-loop-ai-12041205
- 提交：31ae700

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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	141.660s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.773s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	14.039s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	66.497s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.098s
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
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-uozIMSgn.css      29.77 kB │ gzip:   6.66 kB
dist/assets/index-6yTrDreM.js      472.64 kB │ gzip: 152.38 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.30s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 131[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 55[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 89[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 76[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 129[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 300[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 433[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 566[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 656[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 692[2mms[22m[39m
   [33m[2m✓[22m[39m 设备详情 P0-B 趋势与 Token[2m > [22m默认 1h 查询趋势、空态可见，切换 24h 重新请求 [33m 304[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 174[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 311[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 74[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 149[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 49[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 179[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 219[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 347[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 559[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 348[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 795[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 338[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8258[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 758[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 335[2mms[22m[39m

[2m Test Files [22m [1m[32m21 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (23)[39m
[2m      Tests [22m [1m[32m97 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (104)[39m
[2m   Start at [22m 00:09:52
[2m   Duration [22m 12.28s[2m (transform 6.09s, setup 16.88s, collect 19.89s, tests 14.24s, environment 11.76s, prepare 2.43s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 85 tests in 0.091s

OK (skipped=58)
首轮未通过或存在 58 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "953def10d2404655916330e607462b43", "status": "BLOCKED"}
{"durationMs": 6, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "953def10d2404655916330e607462b43", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "ba543987b4d2490695029b0e514fc36c", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ba543987b4d2490695029b0e514fc36c", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "b275fa225f394619ac9711a739178b99", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b275fa225f394619ac9711a739178b99", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "a901693937684617ba190835eda3074f", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a901693937684617ba190835eda3074f", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "34912e42d157432bbffc16d5f6f61735", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "34912e42d157432bbffc16d5f6f61735", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "f098f39464404cb18fddb3a6bbf566ec", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "90f7f38adab2445eabd29585466ae122", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "0715badd656f4d849a32094603ce6fd7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "0715badd656f4d849a32094603ce6fd7", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "6669337e15f843fc9aa7b72a8a174b57", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "062943b8214546efa17cdb1de731432d", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "62122542720742bea089b82718733563", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "c42be0b4447e401899a73e4563ef8487", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "d0be126cc7a749aca5771d184f79f732", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "2931d5f952fa449391a3a0965188bc62", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "d90d02697aa9409a8cf2d246ceb83852", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "d4c79138f083458dad05857ebdb1e02f", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "f76e16af245a49e5814b8856b6bc01fb", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "0b2b9df672ed41eaaf37271eb7c2e540", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "0ba2e2baa7b743859c0af332b04afc73", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "7bb2159c8fa748c9ac6555f4dd6b4bdb", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "7bb2159c8fa748c9ac6555f4dd6b4bdb", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "c157fa9581a74b268e38552f2652cd34"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "c157fa9581a74b268e38552f2652cd34"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "c157fa9581a74b268e38552f2652cd34", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "c157fa9581a74b268e38552f2652cd34", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c157fa9581a74b268e38552f2652cd34", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "4a8aac32e36044b4945c80a2352faef8"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "4a8aac32e36044b4945c80a2352faef8", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "4a8aac32e36044b4945c80a2352faef8", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "13e600ce51b947baa632d5c0b4ea920b"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "13e600ce51b947baa632d5c0b4ea920b", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "13e600ce51b947baa632d5c0b4ea920b", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "997e5bc22ce9455ab09cfd2c259d7d65"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "997e5bc22ce9455ab09cfd2c259d7d65", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "997e5bc22ce9455ab09cfd2c259d7d65", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "d07c7ef6483a4c1cbda90203f3861e0f", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d07c7ef6483a4c1cbda90203f3861e0f", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "adb85ded2dbb40ffa6fc1693f12fc90c", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "adb85ded2dbb40ffa6fc1693f12fc90c", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "03ddf7c8f8bc451a955d7076bd8ff34a", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "03ddf7c8f8bc451a955d7076bd8ff34a", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "17d52a57c8434b0ba5e89bb993841b33", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "17d52a57c8434b0ba5e89bb993841b33", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "3ba587c6476f4cf3a21b3a541b16afb5", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3ba587c6476f4cf3a21b3a541b16afb5", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5f3eab43966f40e08c15c71d03baff01", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5c8893d9b54c499389fced9aefd9f578", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "31fefcbf60444b78b7e481fcdae41154", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "31fefcbf60444b78b7e481fcdae41154", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "96ec9e7cf1ca41d7ae3711b3d96fb9cb", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "c6cd3d8866e94485a06b5160b5e2d562", "status": 400}
----------------------------------------------------------------------
Ran 85 tests in 1.893s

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
