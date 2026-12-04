# 测试门禁报告

- 时间：2026-12-04 17:07:38 +0800
- 分支：p0b-telemetry-alarm-ingest-12040632
- 提交：c2cfbd9

## 门禁结果

### 契约检查 scripts/contract.py check
```text
checked_files=27 phases=4 sop_nodes=12
CONTRACT_OK
```
- 结果：PASS

### 后端 go vet + go test
```text
?   	github.com/jiageli/pdm-platform/backend/cmd/server	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/ai	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/alarm	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/jobs	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	63.479s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.774s
ok  	github.com/jiageli/pdm-platform/backend/internal/collector	0.005s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.004s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/monitor	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	3.766s
ok  	github.com/jiageli/pdm-platform/backend/internal/service/health	0.003s
ok  	github.com/jiageli/pdm-platform/backend/internal/telemetry	117.918s
ok  	github.com/jiageli/pdm-platform/backend/internal/timeseries	0.121s
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 8s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 820 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-Ba7aPwYg.css      24.19 kB │ gzip:   5.72 kB
dist/assets/index-D-hN5P4j.js      344.08 kB │ gzip: 114.80 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 4.96s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 91[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m16 tests[22m[2m)[22m[32m 56[2mms[22m[39m
 [32m✓[39m src/test/AlarmFeed.test.ts [2m([22m[2m4 tests[22m[2m)[22m[32m 33[2mms[22m[39m
 [32m✓[39m src/test/MonitorDevice.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 154[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 181[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 232[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[33m 324[2mms[22m[39m
 [32m✓[39m src/test/Monitor.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 474[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 502[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 398[2mms[22m[39m
 [32m✓[39m src/test/EquipmentTrend.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 517[2mms[22m[39m
   [33m[2m✓[22m[39m 设备详情 P0-B 趋势与 Token[2m > [22m默认 1h 查询趋势、空态可见，切换 24h 重新请求 [33m 311[2mms[22m[39m
 [32m✓[39m src/test/Alarms.test.ts [2m([22m[2m4 tests[22m[2m)[22m[33m 610[2mms[22m[39m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 649[2mms[22m[39m
   [33m[2m✓[22m[39m 登录表单[2m > [22m提交账号密码成功后写入会话并跳转 dashboard [33m 317[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 162[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 51[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 39[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[32m 287[2mms[22m[39m
 [32m✓[39m src/test/pages-mock.test.ts [2m([22m[2m3 tests[22m[2m)[22m[33m 632[2mms[22m[39m

[2m Test Files [22m [1m[32m17 passed[39m[22m[2m | [22m[33m1 skipped[39m[90m (18)[39m
[2m      Tests [22m [1m[32m71 passed[39m[22m[2m | [22m[33m4 skipped[39m[90m (75)[39m
[2m   Start at [22m 17:09:51
[2m   Duration [22m 4.12s[2m (transform 6.18s, setup 12.14s, collect 15.26s, tests 4.99s, environment 10.39s, prepare 2.30s)[22m

```
- 结果：PASS

### AI 单元测试（干净 unittest 优先，缺依赖回落 venv）
```text
----------------------------------------------------------------------
Ran 59 tests in 0.092s

OK (skipped=32)
```
- 结果：PASS

### Shell 脚本语法 bash -n
```text
```
- 结果：PASS

## 结论
PASS（5 个门禁）
