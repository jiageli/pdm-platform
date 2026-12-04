# 测试门禁报告

- 时间：2026-12-04 12:59:32 +0800
- 分支：p0a-foundation-master-data-12041247
- 提交：f90e605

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
?   	github.com/jiageli/pdm-platform/backend/internal/observability	[no test files]
?   	github.com/jiageli/pdm-platform/backend/internal/store	[no test files]
?   	github.com/jiageli/pdm-platform/backend/migrations	[no test files]
ok  	github.com/jiageli/pdm-platform/backend/internal/api	35.041s
ok  	github.com/jiageli/pdm-platform/backend/internal/auth	0.771s
ok  	github.com/jiageli/pdm-platform/backend/internal/config	0.004s
ok  	github.com/jiageli/pdm-platform/backend/internal/model	0.002s
ok  	github.com/jiageli/pdm-platform/backend/internal/service	2.178s
```
- 结果：PASS

### 前端 npm ci + build + test
```text
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 16s

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 812 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-D0B53Chy.css      22.04 kB │ gzip:   5.37 kB
dist/assets/index-9xWGTTdI.js      283.81 kB │ gzip:  95.47 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.08s

> pdm-frontend@0.2.0 test
> node scripts/test.mjs --run


[1m[46m RUN [49m[22m [36mv3.2.7 [39m[90m/workspace/pdm-platform/frontend[39m

 [32m✓[39m src/test/api-client.test.ts [2m([22m[2m6 tests[22m[2m)[22m[32m 80[2mms[22m[39m
 [32m✓[39m src/test/TrendChart.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 80[2mms[22m[39m
 [32m✓[39m src/test/unit.test.ts [2m([22m[2m14 tests[22m[2m)[22m[32m 40[2mms[22m[39m
 [32m✓[39m src/test/PermissionGate.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 43[2mms[22m[39m
 [32m✓[39m src/test/Dashboard.test.ts [2m([22m[2m1 test[22m[2m)[22m[32m 147[2mms[22m[39m
 [32m✓[39m src/test/ParameterLibrary.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 156[2mms[22m[39m
 [32m✓[39m src/test/EquipmentList.test.ts [2m([22m[2m5 tests[22m[2m)[22m[32m 258[2mms[22m[39m
 [32m✓[39m src/test/Thresholds.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 333[2mms[22m[39m
 [32m✓[39m src/test/Audits.test.ts [2m([22m[2m2 tests[22m[2m)[22m[33m 389[2mms[22m[39m
   [33m[2m✓[22m[39m 审计日志页面[2m > [22m渲染 action/操作人/IP/requestId，并可按条件查询 [33m 323[2mms[22m[39m
 [2m[90m↓[39m[22m src/test/e2e-real.test.ts [2m([22m[2m4 tests[22m[2m | [22m[33m4 skipped[39m[2m)[22m
 [32m✓[39m src/test/Login.test.ts [2m([22m[2m6 tests[22m[2m)[22m[33m 477[2mms[22m[39m
 [32m✓[39m src/test/AppAccess.test.ts [2m([22m[2m3 tests[22m[2m)[22m[32m 127[2mms[22m[39m

[2m Test Files [22m [1m[32m11 passed[39m[22m[2m | [22m[33m1 skipped[39m[90m (12)[39m
[2m      Tests [22m [1m[32m48 passed[39m[22m[2m | [22m[33m4 skipped[39m[90m (52)[39m
[2m   Start at [22m 13:00:30
[2m   Duration [22m 2.65s[2m (transform 3.52s, setup 7.66s, collect 7.84s, tests 2.13s, environment 5.85s, prepare 1.49s)[22m

```
- 结果：PASS

### AI 单元测试（干净 Python unittest）
```text
----------------------------------------------------------------------
Ran 11 tests in 0.054s

OK
```
- 结果：PASS

### Shell 脚本语法 bash -n
```text
```
- 结果：PASS

## 结论
PASS（5 个门禁）
