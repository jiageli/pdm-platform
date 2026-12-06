# 测试门禁报告

- 时间：2026-12-06 18:00:40 +0800
- 分支：p2-integration-release-12060503
- 被测代码提交：3833315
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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	178.553s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.771s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.015s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.015s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.015s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.015s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.015s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	15.532s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.017s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	67.821s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.127s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 32s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 838 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-uozIMSgn.css      29.77 kB │ gzip:   6.66 kB
dist/assets/index-5bs7Oekz.js      495.19 kB │ gzip: 159.57 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.88s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 54[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 133[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 166[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 221[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 312[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 415[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 506[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 652[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m9 tests[22m[2m)[22m[33m 709[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 34[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 340[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 75[2mms[22m[39m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 158[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 171[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 234[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 258[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 96[2mms[22m[39m
 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 682[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 291[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 21[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 1073[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 1：登录态 → /monitor 在线监测列表展示设备/健康分/告警标识 [33m 313[2mms[22m[39m
   [33m[2m✓[22m[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态 [33m 442[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 691[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 431[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 33[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 56[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 296[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8735[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭 [33m 1019[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 2：/workorders?faultId 建单 → 派工 → 开始 → 完成 → 关闭 [33m 314[2mms[22m[39m
   [33m[2m✓[22m[39m P1 页面流程（真实 HTTP mock + Svelte 页面）[2m > [22m流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索 [33m 371[2mms[22m[39m

[2m Test Files [22m [1m[32m26 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (28)[39m
[2m      Tests [22m [1m[32m122 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (129)[39m
[2m   Start at [22m 18:04:19
[2m   Duration [22m 13.06s[2m (transform 6.02s, setup 19.71s, collect 24.34s, tests 16.41s, environment 14.84s, prepare 3.23s)[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 94 tests in 0.098s

OK (skipped=62)
首轮未通过或存在 62 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "c925a1f551ff4282a0503bf6e722f468", "status": "BLOCKED"}
{"durationMs": 7, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "c925a1f551ff4282a0503bf6e722f468", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "42f81066add94987838e65fd73d50ef3", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "42f81066add94987838e65fd73d50ef3", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "4ee71f1be10844fe97295cdbd264602b", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "4ee71f1be10844fe97295cdbd264602b", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "9ba5f05f2c4240648773bfc05cf26c3e", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9ba5f05f2c4240648773bfc05cf26c3e", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "18043ef18e9647fa91137a9dc303d3f1", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "18043ef18e9647fa91137a9dc303d3f1", "status": 200}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "75b019c9e7bd427785fb8d13499f3fd5", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "a9236fb1685642c78dc7d45dba3d2902", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "e4d0d2b454e74cfeb2341026f500feea", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "e4d0d2b454e74cfeb2341026f500feea", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "630f8b4eb9af4fa7a98b4f32481ccb98", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "8650295a6063436791a07d7902c9730a", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "dcfb96cb8952424fbedd550a45ae296b", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "7fb8f8b051d24947858e51c7d3ff2bfd", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "37208c155d20418d82885790e969c567", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "8bf9e3fe398f4aad95376701bc8faec9", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "e39e885e53fa46d3b1b49c2250d4f03a", "status": 413}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "6a08bac6331f4e3f8ca74a0b488601f7", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "81080b82fd3d40e5bf78ff18d28fc357", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "dda25baf6e2c48ef86f01be0091c95b1", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "e69ced7d43054e50a2aeb83b46dfbe86", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "a8cc6d92f8be49cd9350a2a2a96bb318", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "a8cc6d92f8be49cd9350a2a2a96bb318", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "b6d636fee06d4c65ac0fa00a326d6198"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "b6d636fee06d4c65ac0fa00a326d6198"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "b6d636fee06d4c65ac0fa00a326d6198", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "b6d636fee06d4c65ac0fa00a326d6198", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "b6d636fee06d4c65ac0fa00a326d6198", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "79b876d23d7b424c856a12252913ee5b"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "79b876d23d7b424c856a12252913ee5b", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "79b876d23d7b424c856a12252913ee5b", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "ec403cfb7f85457497ef716dfa821231"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "ec403cfb7f85457497ef716dfa821231", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ec403cfb7f85457497ef716dfa821231", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "bcd1c626ff3f4c7fbffa7f9683fd62f6"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "bcd1c626ff3f4c7fbffa7f9683fd62f6", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "bcd1c626ff3f4c7fbffa7f9683fd62f6", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "8846c3c20626402f99be0775ceb7e4a1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "8846c3c20626402f99be0775ceb7e4a1", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "d965018028bf45a6a513934dbe0af659", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "d965018028bf45a6a513934dbe0af659", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "943ffa7fd6fd42bd9924da91afcd7e02", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "943ffa7fd6fd42bd9924da91afcd7e02", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "b7fa69b45f6243fe93ec1246fdab3829", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "b7fa69b45f6243fe93ec1246fdab3829", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "09d42345971e4d52b5ead94f10ffd4ff", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "09d42345971e4d52b5ead94f10ffd4ff", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "de67a19a5d7d4b3daaaefeb54416d902", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9fc8a801d5454077a55606783fe0d31d", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "6521c3a7b8d14f0495086eed7c33d89c", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "6521c3a7b8d14f0495086eed7c33d89c", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "1fef22cdfb764478922b4843353d103e", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "86bec3676d9a49e88be17880bd2f455d", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "a52ee0b1983c4dd4a0900d9e9b1da656", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "32b6913634814a61b9b14fe4d851f80a", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
----------------------------------------------------------------------
Ran 94 tests in 2.012s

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
- p2：36 个文件

> 逐项结论与 HTTP 细节见 `backend-report.md`、`ai-report.md`、`ui-report.md` 与 `artifacts/`；本索引只列实际存在的产物。

> ⚠️ 前端存在 7 个未执行的测试（skip）：相关场景标注为「未验证」，不计入通过项。
## 结论
PASS（5 个门禁）
