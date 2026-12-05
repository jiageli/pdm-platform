# 测试门禁报告

- 时间：2026-12-05 22:36:06 +0800
- 分支：p1-closed-loop-ai-12041205
- 提交：88874ca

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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	140.495s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.773s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.004s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	5.609s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	64.231s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.118s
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
dist/assets/index-Bt3YwEqy.js      471.94 kB │ gzip: 152.05 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.43s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 154[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 33[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 55[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 127[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 157[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 383[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 435[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 577[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 612[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 697[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 724[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 389[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 279[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 68[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 43[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 118[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 200[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 194[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 330[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 741[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 303[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8362[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 677[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 379[2mms[22m[39m

[2m Test Files [22m [1m[32m20 passed[39m[22m[2m | [22m[33m1 skipped[39m[90m (21)[39m
[2m      Tests [22m [1m[32m94 passed[39m[22m[2m | [22m[33m4 skipped[39m[90m (98)[39m
[2m   Start at [22m 22:38:37
[2m   Duration [22m 12.37s[2m (transform 6.59s, setup 15.38s, collect 18.72s, tests 14.29s, environment 11.05s, prepare 2.47s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 84 tests in 0.089s

OK (skipped=57)
首轮未通过或存在 57 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "13137a3a34644287a1355493de19d11b", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "13137a3a34644287a1355493de19d11b", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "6e30778c09c9432fbd231e7dcd3b1aa0", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "6e30778c09c9432fbd231e7dcd3b1aa0", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "4b5ea97922ea472586033dc57589257c", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "4b5ea97922ea472586033dc57589257c", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "fb3b6565baa64b4dbb4137673622f422", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fb3b6565baa64b4dbb4137673622f422", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "cb8a5c8d0e844bc598f1c88eea3bd21b", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "cb8a5c8d0e844bc598f1c88eea3bd21b", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "e43e6d01c20d4e0eb4b68c1f841f7403", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "7f59967f01ee47aab3d245ea7ca410c9", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "cd2704f86d3743c1ad9ddb66ea32f8ff", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "cd2704f86d3743c1ad9ddb66ea32f8ff", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "131fe91d108e4cb2958675452d2385ef", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a53d3e5c525c4c2cb0232a0c7ca73508", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "d10093074ff74b1fa001127dcbe44794", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "dc8520b489644650bf2c60f604d347c0", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "ec44e0d3705c47f6802a2aab889645b0", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "c527e207f377461682d50ef621559f9d", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b583deb3fede4f288b075397bde7ea89", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "0f9c79b7f6564af4a085eca582eee4a8", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "b20d5303fcab4c71acd06b55e73d57dd", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "6e933dfe009c4661a4d15afc2ef2f403", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "00eb1575432d41ffb53ab52d91b82fc2", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "cd79d424bbb941999ff93f0f75462608", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "cd79d424bbb941999ff93f0f75462608", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "183a347bf43846f6a0571670c40bdc64"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "183a347bf43846f6a0571670c40bdc64"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "183a347bf43846f6a0571670c40bdc64", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "183a347bf43846f6a0571670c40bdc64", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "183a347bf43846f6a0571670c40bdc64", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "8bbd829db25b458a80ce316e35f48fe7"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "8bbd829db25b458a80ce316e35f48fe7", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "8bbd829db25b458a80ce316e35f48fe7", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "c7bd642242c74d8ab88bc274d2d2cd16"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "c7bd642242c74d8ab88bc274d2d2cd16", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c7bd642242c74d8ab88bc274d2d2cd16", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "9d00053aafa4432e8264b2758951c969"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "9d00053aafa4432e8264b2758951c969", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "9d00053aafa4432e8264b2758951c969", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "b60267a13de04820981c93befb5c82f6", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "b60267a13de04820981c93befb5c82f6", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "2fcacfb4112c4d5c8f09972b5ad184a0", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "2fcacfb4112c4d5c8f09972b5ad184a0", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "684166c207764ecab755782e27c0e6a2", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "684166c207764ecab755782e27c0e6a2", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "b8b410c716144a8f82eecf6c39c0932a", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "b8b410c716144a8f82eecf6c39c0932a", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "69d0409458014e3ba3bd1fdeca743892", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "69d0409458014e3ba3bd1fdeca743892", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "24682d2c4d7c4d789ba01534c88f6ac4", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "3152ad66ebad46a39a984d6448fb6512", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "2dd5c8e945a24daba3e86770ca834310", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "2dd5c8e945a24daba3e86770ca834310", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "1fe2afbda4834f4d83c5c7c0789a50f1", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "a2d914f186584340bd31f49d51fdba8f", "status": 400}
----------------------------------------------------------------------
Ran 84 tests in 1.963s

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
