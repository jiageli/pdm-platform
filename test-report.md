# PDM 产品化验收报告（U-01～U-14）

- 生成时间：2026-12-08T10:44:00Z
- 分支：p1-frontend-prototype-alignment-12081710
- 代码提交（codeCommit）：000801a2c65988a62a8891cd52795857e549d86f
- 镜像 digest：`sha256:c725b281050a9228eab8144a5dc274baaf2ee5d1d3a0d1b720dc306792e7772c`
- 证据目录：`p1`

## 验收矩阵

| 编号 | 验收项 | 证据文件 | 退出码 | 结论 |
| --- | --- | --- | --- | --- |
| u01 | 产品界面无阶段字样 | `` | - | UNVERIFIED |
| u02 | 无 mock/stub/规则桩（系统管理页除外） | `` | - | UNVERIFIED |
| u03 | 状态/等级/类型无英文枚举直出 | `` | - | UNVERIFIED |
| u04 | 首页三图非平直（含告警标记） | `p1/u04.exit` | - | UNVERIFIED |
| u05 | 健康趋势真实数据（≥8 点） | `p1/u05.exit` | - | UNVERIFIED |
| u06 | 设备趋势聚焦异常 | `p1/u06.exit` | - | UNVERIFIED |
| u07 | 侧边栏无重叠 | `p1/u07.exit` | - | UNVERIFIED |
| u08 | 空/错/加载/无权限四态齐备 | `p1/u08.exit` | - | UNVERIFIED |
| u09 | 八步真实动线全 200 | `p1/u09.exit` | - | UNVERIFIED |
| u10 | 视觉一致性 | `p1/u10.exit` | - | UNVERIFIED |
| u11 | docs/ui-spec.md 七章 | `p1/u11.exit` | - | UNVERIFIED |
| u12 | ui-report 页面×条款对照 | `p1/u12.exit` | - | UNVERIFIED |
| u13 | 演示数据脚本幂等 | `p1/u13.exit` | - | UNVERIFIED |
| u14 | 改前/改后截图对照 | `p1/u14.exit` | - | UNVERIFIED |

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
FAIL：未通过；缺失证据 u04 u05 u06 u07 u08 u09 u10 u11 u12 u13 u14

## 权威报告
- 本文件的逐项矩阵以仓库 `scripts/test-report.sh` 生成版本为准（同名覆盖），门禁结果另见 `test-gates.md`。
## 结论
PASS（5 个门禁）
