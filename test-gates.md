# 测试门禁报告

- 时间：2026-12-07 20:25:28 +0800
- 分支：p2-productization-standardization-06121530
- 被测代码提交：388941c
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
ok  	github.com/jiageli/pdm-platform/backend/internal/api	192.715s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.771s
?   	github.com/jiageli/pdm-platform/backend/internal/buildinfo	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.010s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.006s
ok  	github.com/jiageli/pdm-platform/backend/internal/integration	0.004s
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/knowledge	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.003s
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/service	15.079s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.009s
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	65.459s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.127s
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 47s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 838 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-CNziSt-7.css      32.40 kB │ gzip:   6.95 kB
dist/assets/index-DRzufImF.js      509.25 kB │ gzip: 163.86 kB
dist/assets/echarts-CzJ1nSGZ.js  1,135.53 kB │ gzip: 382.15 kB
✓ built in 5.73s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[30m[46m RUN [49m[39m[22m [36mv5.1.2 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/ui-charts.test.ts [2m([22m[2m5 tests[22m[2m)[22m[32m 56[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m17 tests[22m[2m)[22m[32m 52[2mms[22m[39m
 [32m✓[39m src/test/ModelCircuitBanner.test.ts [2m([22m[2m7 tests[22m[2m)[22m[32m 167[2mms[22m[39m
 [32m✓[39m src/test/IntegrationStatus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 184[2mms[22m[39m
 [32m✓[39m src/test/AdviceCard.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 188[2mms[22m[39m
[90mstderr[2m | src/test/Alarms.test.ts[2m > [22m[2m告警中心[2m > [22m[2m渲染告警列表并按 dedupKey 只展示 1 条同日重复告警
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87
[90m    at processTicksAndRejections (node:internal/process/task_queues:103:5)[39m {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 337[2mms[22m[39m
[90mstderr[2m | src/test/Alarms.test.ts[2m > [22m[2m告警中心[2m > [22m[2m处理告警：填写说明后调用幂等接口并刷新
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87
[90m    at processTicksAndRejections (node:internal/process/task_queues:103:5)[39m {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

[90mstderr[2m | src/test/Alarms.test.ts[2m > [22m[2m告警中心[2m > [22m[2m无 alarm:handle 权限时不渲染处理入口与提交按钮
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87 {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

[90mstderr[2m | src/test/Alarms.test.ts[2m > [22m[2m告警中心[2m > [22m[2m10 s 增量变更按 dedupKey 展示到实时面板
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87 {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 685[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 640[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 929[2mms[22m[39m
 [32m✓[39m src/test/severity-compat.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 86[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 352[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 24[2mms[22m[39m
 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 45[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-p1-real.test.ts [2m([22m[2m3 tests[22m[2m | [22m[33m3 skipped[39m[2m)[22m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 263[2mms[22m[39m
 [32m✓[39m src/test/EquipmentHealth.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 128[2mms[22m[39m
 [32m✓[39m src/test/SsoCallback.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 107[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 340[2mms[22m[39m
 [32m✓[39m src/test/menus.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 20[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 171[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 105[2mms[22m[39m
 [32m✓[39m src/test/ui-chinese.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 22[2mms[22m[39m
[90mstderr[2m | src/test/pages-mock.test.ts[2m > [22m[2mmock API 页面流程（真实 HTTP + axios + Svelte 页面）[2m > [22m[2m流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态
[22m[39m图表初始化失败 Error: [vitest] No "default" export is defined on the "echarts" mock. Did you forget to return it from "vi.mock"?
If you need to partially mock a module, you can use "importOriginal" helper inside:

    at VitestMocker.createError [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:68:17[90m)[39m
    at Object.get [90m(file:///workspace/pdm-platform/frontend/[39mnode_modules/[4mvitest[24m/dist/chunks/index.C7Nn66Gy.js:458:16[90m)[39m
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87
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
    at [90m/workspace/pdm-platform/frontend/[39msrc/components/ChartPanel.svelte:48:87
[90m    at processTicksAndRejections (node:internal/process/task_queues:103:5)[39m {
  codeFrame: [32m'vi.mock(import("echarts"), async (importOriginal) => {\n'[39m +
    [32m'  const actual = await importOriginal()\n'[39m +
    [32m'  return {\n'[39m +
    [32m'    ...actual,\n'[39m +
    [32m'    // your mocked methods\n'[39m +
    [32m'  }\n'[39m +
    [32m'})'[39m
}

 [32m✓[39m src/test/pages-p2-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 613[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 670[2mms[22m[39m
   [32m✓[39m 审计日志页面 [2m(3)[22m
     [33m[2m✓[22m[39m 渲染中文操作/对象/操作人/IP，并可按条件查询[33m 368[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 363[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 66[2mms[22m[39m
 [32m✓[39m src/test/ui-states.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 116[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 37[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 909[2mms[22m[39m
   [32m✓[39m mock API 页面流程（真实 HTTP + axios + Svelte 页面） [2m(3)[22m
     [33m[2m✓[22m[39m 流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态[33m 389[2mms[22m[39m
 [32m✓[39m src/test/pages-p1-mock.test.ts [2m([22m[2m11 tests[22m[2m)[22m[33m 8402[2mms[22m[39m
   [32m✓[39m P1 页面流程（真实 HTTP mock + Svelte 页面） [2m(11)[22m
     [33m[2m✓[22m[39m 流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭[33m 840[2mms[22m[39m
     [33m[2m✓[22m[39m 流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索[33m 359[2mms[22m[39m

[2m Test Files [22m [1m[32m29 passed[39m[22m[2m | [22m[33m2 skipped[39m[90m (31)[39m
[2m      Tests [22m [1m[32m139 passed[39m[22m[2m | [22m[33m7 skipped[39m[90m (146)[39m
[2m   Start at [22m 20:29:35
[2m   Duration [22m 12.66s[2m (transform 40%, tests 22%, environment 22%, setup 10%, import 6%)[22m

[2m    Isolate [22m [33m31 workers spawned[39m[2m · ~659ms startup each (spawn + environment, per file)[22m
[2m            [22m [2mat least ~703ms faster with [22m[33misolate: false[39m[2m — reuses workers across files instead of one per file[22m

```
- 结果：PASS

### AI 单元测试（零 skip 才通过）
```text
----------------------------------------------------------------------
Ran 105 tests in 0.091s

OK (skipped=71)
首轮未通过或存在 71 项 skip，落 venv 安装依赖后重跑
/workspace/pdm-platform/ai/.venv/lib/python3.11/site-packages/starlette/testclient.py:40: DeprecationWarning: The anyio.abc.BlockingPortal alias is deprecated, use anyio.from_thread.BlockingPortal instead.
  _PortalFactoryType = typing.Callable[[], typing.ContextManager[anyio.abc.BlockingPortal]]
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_safety_block", "requestId": "9ee9a735fcb242bca7d57e4079c46178", "status": "BLOCKED"}
{"durationMs": 6, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "9ee9a735fcb242bca7d57e4079c46178", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "cb04e96e7eab4513805fc33049e4c8f6", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "cb04e96e7eab4513805fc33049e4c8f6", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "ai02-req-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "ai02-req-1", "status": 200}
{"categories": ["FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_safety_block", "llmCalled": false, "requestId": "fda9619cf8014a0ea1495956b080ee2f", "status": "BLOCKED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fda9619cf8014a0ea1495956b080ee2f", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "552209a8ae6a478e908e611738e68550", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "552209a8ae6a478e908e611738e68550", "status": 200}
{"contract": "AI-03", "event": "ai_qa_no_hit", "knowledgeBases": [], "llmCalled": false, "questionLength": 24, "requestId": "f3ac4b90e2224962a3797d597e5ceb0e", "status": "NO_HIT"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f3ac4b90e2224962a3797d597e5ceb0e", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "74ad6ba8f56c453d990bfc0fb665f848", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "e6e50eae73d549539ba9a9f95ff67441", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "9343b0c38eef403e80537ec39fd1cd12", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "9343b0c38eef403e80537ec39fd1cd12", "status": 200}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "39edbd8af5de4571919f25e7cd0e1064", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "hdr-request-1", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "hdr-request-1", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "ba859b0cdc3a47eaa176febb5f1b9b58", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "1c119902131a4bcd85a2b550def5291e", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "14ab62bc1fb1420c8cea464d1bac8e41", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/diagnose", "requestId": "1f2aa28be1e848d686c5a2c805b4edbe", "status": 404}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/qa", "requestId": "5abfda9930a04041b2198b801d58ad58", "status": 404}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "85eed8997b0a49fd9c6396ed74e48790", "status": 413}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/health", "requestId": "2199b6189b9e4b00be27ab060694c956", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "060e9ac6502d45c2b6b944a26b0dccd7", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "6d221bcc010943e08ff2bee3473373e8", "status": 401}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "661e864c021d4f47b0e948141f33b1db", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "errorCode": "INVALID_JSON", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "qwen", "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "OUTPUT_INCOMPLETE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"analysisLength": 30, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 0, "status": "OK", "suggestionLength": 88}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"answerLength": 36, "citationIds": ["KB-ROT-001", "KB-ROT-002"], "contract": "AI-03", "degraded": false, "event": "ai_qa_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "questionLength": 11, "requestId": "f323f849f2d3472e83b0c997635c73e8", "safetyRetries": 0, "status": "OK"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f323f849f2d3472e83b0c997635c73e8", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "35c5879172db4a1aa2c759af46cf7ca2"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-03", "event": "ai_qa_safety_retry", "llmCalled": true, "requestId": "35c5879172db4a1aa2c759af46cf7ca2"}
{"contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_safety_degraded", "llmCalled": true, "requestId": "35c5879172db4a1aa2c759af46cf7ca2", "status": "DEGRADED"}
{"citationIds": ["KB-ROT-001", "KB-ROT-002", "KB-GEN-001"], "contract": "AI-03", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "35c5879172db4a1aa2c759af46cf7ca2", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "35c5879172db4a1aa2c759af46cf7ca2", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"attempt": 2, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_safety_degraded", "llmCalled": true, "requestId": "mock-diag", "status": "DEGRADED"}
{"contract": "AI-02", "degradedReasonCode": "SAFETY_DEGRADED", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "mock-diag", "retryable": true, "status": "DEGRADED"}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "categories": ["ABSOLUTE_CLAIM", "FORBIDDEN_OPERATION"], "contract": "AI-02", "event": "ai_diagnose_safety_retry", "llmCalled": true, "requestId": "mock-diag"}
{"analysisLength": 16, "citationIds": ["KB-ROT-002", "KB-ROT-001"], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "mock-diag", "safetyRetries": 1, "status": "OK", "suggestionLength": 43}
{"durationMs": 3, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "mock-diag", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-P1-001"], "llmCalled": true, "provider": "qwen", "requestId": "22faf82361e1452fbe62475f1bfe9b09"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "22faf82361e1452fbe62475f1bfe9b09", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "22faf82361e1452fbe62475f1bfe9b09", "status": 200}
{"attempt": 1, "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_citation_out_of_scope", "invalidCitationIds": ["KB-FAKE-999"], "llmCalled": true, "provider": "qwen", "requestId": "afae8b7adc3543939f2e166472b20bbb"}
{"citationIds": ["KB-ROT-001"], "contract": "AI-03", "degradedReasonCode": "CITATION_OUT_OF_SCOPE", "event": "ai_qa_degraded", "llmCalled": true, "requestId": "afae8b7adc3543939f2e166472b20bbb", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "afae8b7adc3543939f2e166472b20bbb", "status": 200}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "errorCode": "TIMEOUT", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "64d8cd025d2642aab40a095e0ca34bfd"}
{"contract": "AI-02", "degradedReasonCode": "LLM_TIMEOUT", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "64d8cd025d2642aab40a095e0ca34bfd", "retryable": true, "status": "DEGRADED"}
{"durationMs": 2, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "64d8cd025d2642aab40a095e0ca34bfd", "status": 200}
{"confidence": 0.55, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "LOW_CONFIDENCE", "requestId": "f012f74f5f6a44138db329f9d612c500", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "f012f74f5f6a44138db329f9d612c500", "status": 200}
{"analysisLength": 36, "citationIds": [], "contract": "AI-02", "degraded": false, "event": "ai_diagnose_model_ok", "llmCalled": true, "modelVersion": "qwen:qwen-test", "provider": "qwen", "requestId": "4488b6ad73be4729906327f70478f5cf", "safetyRetries": 0, "status": "OK", "suggestionLength": 46}
{"durationMs": 5, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "4488b6ad73be4729906327f70478f5cf", "status": 200}
{"confidence": 0.0, "contract": "AI-02", "event": "ai_diagnose_rules", "llmCalled": false, "reason": "NO_MECHANISM", "requestId": "af214ce185d54c8da0b84477c4951e4f", "source": "RULES", "status": "NO_MECHANISM"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "af214ce185d54c8da0b84477c4951e4f", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "561de88cb6fa4dec96ee7a2857bd5a35", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "561de88cb6fa4dec96ee7a2857bd5a35", "status": 200}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "57324e720c0b42a8848e9eed15f3347e", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "57324e720c0b42a8848e9eed15f3347e", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "f6feb6e6709b4b3880d7854c89b98590", "status": 422}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "c6a70ead7c3b4e6abb9377aff9d1b637", "status": 422}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "41970449121f4e2fab7a2613e94fc50e", "retryable": true, "status": "DEGRADED"}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "41970449121f4e2fab7a2613e94fc50e", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "fecea85c7c9246028b880044069e9cca", "status": 400}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/rag/search", "requestId": "eda8b02f126047d7bd0e79d9174675f2", "status": 400}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-mock-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-mock-1", "status": 200}
{"durationMs": 1, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "6cb7c0bde5984508b860b32f16e9801d", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "GET", "path": "/v1/contracts", "requestId": "237a96355abb48438adaedc01bf85196", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-stub-1", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-stub-1", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-caps", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/diagnose", "requestId": "p2-caps", "status": 200}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-general", "retryable": true, "status": "DEGRADED"}
{"contract": "AI-03", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_qa_degraded", "llmCalled": false, "reason": "NOT_CONFIGURED", "requestId": "p2-qa", "retryable": true, "status": "DEGRADED"}
{"durationMs": 1, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "p2-qa", "status": 200}
{"durationMs": 0, "event": "ai_request", "method": "POST", "path": "/v1/qa", "requestId": "2cf5432842c04b7ba8a0352c6b445cff", "status": 400}
{"attempt": 1, "contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "errorCode": "HTTP_503", "event": "ai_diagnose_model_failed", "llmCalled": true, "provider": "", "requestId": "p2-llm-failure"}
{"contract": "AI-02", "degradedReasonCode": "LLM_UNAVAILABLE", "event": "ai_diagnose_degraded", "llmCalled": true, "requestId": "p2-llm-failure", "retryable": true, "status": "DEGRADED"}
----------------------------------------------------------------------
Ran 105 tests in 2.653s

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
- ui：3 个文件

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
| D07 | 4 | — | 无退出码文件 |
| D08 | 2 | 0 | exit=0 |
| D09 | 2 | 0 | exit=0 |
| D10 | 3 | 0 | exit=0 |
| D11 | 2 | 0 | exit=0 |
| D12 | 3 | 0 | exit=0 |
| D13 | 3 | 0 | exit=0 |
| D14 | 2 | 0 | exit=0 |
| D15 | 2 | 0 | exit=0 |

> 本矩阵由门禁按 artifacts 实际文件生成，只反映「哪些证据存在/退出码是多少」，逐条业务结论见对应 report。
test-report.sh 执行失败（见 test-gates.md）
