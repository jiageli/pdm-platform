# 测试门禁报告

- 时间：2026-12-06 00:54:06 +0800
- 分支：p1-closed-loop-ai-12041205
- 提交：5e0247b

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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	139.430s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.772s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	14.037s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	64.407s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.110s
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
✓ built in 5.53s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 157[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 35[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 91[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 46[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 142[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 360[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 404[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 632[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 605[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 705[2mms[22m[39m
   [33m[2m✓[22m[39m 设备详情 P0-B 趋势与 Token[2m > [22m默认 1h 查询趋势、空态可见，切换 24h 重新请求 [33m 314[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 280[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 66[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 135[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 38[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 163[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 185[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 243[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 343[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 612[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 349[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 822[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 354[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8287[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 751[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 359[2mms[22m[39m

[2m Test Files [22m [1m[32m21 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (23)[39m
[2m      Tests [22m [1m[32m97 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (104)[39m
[2m   Start at [22m 00:56:35
[2m   Duration [22m 12.35s[2m (transform 5.82s, setup 17.12s, collect 19.80s, tests 14.35s, environment 11.88s, prepare 2.65s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 85 tests in 0.095s

OK (skipped=58)
首轮未通过或存在 58 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "5c0686ddab3547f2a5158f4e336b1cbf", "status": "BLOCKED"}
{"durationMs": 6, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "5c0686ddab3547f2a5158f4e336b1cbf", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "a3c3e67808e94588b086444e1d8a558c", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "a3c3e67808e94588b086444e1d8a558c", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "554620dea2f943728ad2c2a97ef6306f", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "554620dea2f943728ad2c2a97ef6306f", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "3cb71a2b83e74060a82cedb260be5d0d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3cb71a2b83e74060a82cedb260be5d0d", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "043e1423a7c5499993686206aa7dcffe", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "043e1423a7c5499993686206aa7dcffe", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "a182eb10ee834e0891ebfbad79cc90df", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "1c9287f81ae24629b01a7641e349ba20", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "7a8aa1abb35c47569e5dbaeb7f63ba73", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "7a8aa1abb35c47569e5dbaeb7f63ba73", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "0ba8c32017524636a014a7ef54abd6c2", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "655113236c534c049230a76e93358662", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "68c0efcc6c1845ec947758dfb86849a7", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "75f7b4623f5940fa840b6a79e90c5f85", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "31c5dc9b391f49d793ca4f61e66e47c9", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "9def7012e95941dd83a97df4613ab595", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "5a2988c1cc884647810d03c6fd96ecef", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "9ba902b2474b47b99d35e0c3bd6c327c", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "7a3c8552df5140d19d96b878d801a7c0", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "e76123060b2b461281f299695d6b4298", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "502eb695f53a421e8c6fda0dd554a7f3", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "8137ae9f713048518edb4cd54d0785ee", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "8137ae9f713048518edb4cd54d0785ee", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "879e71746d4f4344b5df02aadd97c08d"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "879e71746d4f4344b5df02aadd97c08d"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "879e71746d4f4344b5df02aadd97c08d", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "879e71746d4f4344b5df02aadd97c08d", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "879e71746d4f4344b5df02aadd97c08d", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "67f1ff51b12a4a3693fd6ad46d29b97e"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "67f1ff51b12a4a3693fd6ad46d29b97e", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "67f1ff51b12a4a3693fd6ad46d29b97e", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "b027c0b8e2c844418aa4b6d3b17e34cb"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "b027c0b8e2c844418aa4b6d3b17e34cb", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b027c0b8e2c844418aa4b6d3b17e34cb", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "21fc833d2d224f8cbfdabd9163811b80"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "21fc833d2d224f8cbfdabd9163811b80", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "21fc833d2d224f8cbfdabd9163811b80", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "399c6ffa92ff4318a74124927c740a35", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "399c6ffa92ff4318a74124927c740a35", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "51f3d1155c564243bcd6ba85944e7652", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "51f3d1155c564243bcd6ba85944e7652", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "aafc7ee328da40d69cc85fe0e85eea82", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "aafc7ee328da40d69cc85fe0e85eea82", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "07e44282261246d380cf984884bd6cf0", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "07e44282261246d380cf984884bd6cf0", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "fcd5fdeb9f1d4f30b5acb859643950af", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fcd5fdeb9f1d4f30b5acb859643950af", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f2b4c93b69c74325ad6dfa9aee19d8af", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "43be25ada71943869f8da22c8ba441bb", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "869489fce58f4b97bd1ebee24ee63327", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "869489fce58f4b97bd1ebee24ee63327", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "eb4bbf754d9a47a4b4742643543d97c4", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "56b172fa67c146108541a45df8883489", "status": 400}
----------------------------------------------------------------------
Ran 85 tests in 1.784s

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
