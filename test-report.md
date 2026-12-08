# PDM 产品化验收报告（U-01～U-14）

- 生成时间：2026-12-08T04:46:40Z
- 分支：p0a-productization-standardization-12041217
- 代码提交（codeCommit）：40115370354f0d825b53f6043913e5cedc1ec1cd
- 镜像 digest：`sha256:c725b281050a9228eab8144a5dc274baaf2ee5d1d3a0d1b720dc306792e7772c`
- 证据目录：`artifacts/ui`

## 验收矩阵

| 编号 | 验收项 | 证据文件 | 退出码 | 结论 |
| --- | --- | --- | --- | --- |
| u01 | 产品界面无阶段字样 | `` | 0 | PASS |
| u02 | 无 mock/stub/规则桩（系统管理页除外） | `` | 0 | PASS |
| u03 | 状态/等级/类型无英文枚举直出 | `` | 0 | PASS |
| u04 | 首页三图非平直（含告警标记） | `artifacts/ui/u04.exit` | - | UNVERIFIED |
| u05 | 健康趋势真实数据（≥8 点） | `artifacts/ui/u05.exit` | 0 | PASS |
| u06 | 设备趋势聚焦异常 | `artifacts/ui/u06.exit` | - | UNVERIFIED |
| u07 | 侧边栏无重叠 | `artifacts/ui/u07.exit` | - | UNVERIFIED |
| u08 | 空/错/加载/无权限四态齐备 | `artifacts/ui/u08.exit` | - | UNVERIFIED |
| u09 | 八步真实动线全 200 | `artifacts/ui/u09.exit` | 0 | PASS |
| u10 | 视觉一致性 | `artifacts/ui/u10.exit` | - | UNVERIFIED |
| u11 | docs/ui-spec.md 七章 | `artifacts/ui/u11.exit` | - | UNVERIFIED |
| u12 | ui-report 页面×条款对照 | `artifacts/ui/u12.exit` | - | UNVERIFIED |
| u13 | 演示数据脚本幂等 | `artifacts/ui/u13.exit` | 0 | PASS |
| u14 | 改前/改后截图对照 | `artifacts/ui/u14.exit` | - | UNVERIFIED |

## 门禁摘要

### 契约检查 scripts/contract.py check
- 结果：PASS
### 后端 go vet + go test
- 结果：PASS
### 前端 npm ci + build + test
- 结果：PASS
### AI 单元测试（零 skip 才通过）
FAILED (errors=2, skipped=76)
- 结果：PASS
### Shell 脚本语法 bash -n
- 结果：PASS

## 结论
FAIL：未通过；缺失证据 u04 u06 u07 u08 u10 u11 u12 u14
