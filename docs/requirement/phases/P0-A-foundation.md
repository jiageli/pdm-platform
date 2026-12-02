# P0-A 基座与主数据

> 标签：`pdm`、`p0-a`

## 1. 目标与成功标准

**目标**：交付一个可启动、可登录、可管理设备主数据、可审计的最小闭环，为 P0-B 的时序与告警提供数据基础。

完成后用户能：

1. 用 5 个角色（管理员/设备管理员/运行人员/检修人员/访客）登录，看到按组织范围过滤的设备列表；
2. 新增/编辑/软删/恢复设备，导入 zip 模板并看到逐行校验报告；
3. 维护参数库、传感器、测点、四级阈值（预警/报警/严重/停机），引用关系被正确阻止删除；
4. 在审计页看到所有写操作的前后值与操作人；
5. `docker compose up -d` 后 `/api/v1/health` 为 UP。

## 2. 不做

- 时序数据接入（P0-B）；
- 健康度与 AI 诊断（P1）；
- 能源平台集成（P2）。

## 3. 关键数据模型

设备（org_id, code, name, type, status, deleted_at）、参数库（param_code, unit, range）、传感器（sensor_sn, device_id, type）、测点（point_code, sensor_id, param_code, speed_hz）、阈值（point_id, level, op, value）、审计（actor, action, target, before, after）。

> 注意：**缺 `speed_hz` 的测点仍可入库**，但 P1 诊断阶段会被剔除，只做趋势展示。

## 4. 验收命令

```bash
python3 scripts/contract.py check
bash scripts/ci.sh
```
