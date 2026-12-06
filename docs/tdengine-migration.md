# MySQL 分区 → TDengine 迁移建议（P2 只出方案，不实施）

## 结论

P2 生产存储继续使用 MySQL 8 `telemetry_raw` 月分区；TDengine 迁移列为 P3 候选。
本阶段不引入 TDengine 依赖、不双写、不改 `timeseries.Store` 接口。

## 容量判断

- 2000 设备 × 1 Hz × 30 min = 3,600,000 点；当前 MySQL 单机在本环境压测的
  p95/落库延迟与磁盘占用见 `artifacts/p2/d07-loadtest.json`。
- 结论只在记录规格（`d07-loadtest.json` environment + `d07-rowcount.txt`）内成立；
  不把 30 min 结果写成 24 h 稳定性。
- 若月增量 > 5 亿点或压缩比 < 5:1、或查询 p95 随分区数线性劣化，触发迁移评估。

## 迁移四步（P3 执行，P2 不实施）

1. **双写**：`timeseries.Store` 增加 `DualStore`，写 MySQL（权威）+ TDengine；
   `telemetry_raw` 仍是回滚源，写失败只告警不回滚 MySQL。
2. **影子读**：按设备/时间范围并行读 TDengine 与 MySQL，比对点数、min/max/avg；
   差异率 > 0.01% 阻断切读。
3. **切读**：`PDM_TS_READ_BACKEND=tdengine` 灰度白名单，保留 MySQL 回滚开关。
4. **回滚**：切回 `mysql` 即恢复；TDengine 写入停止后保留 7 天只读窗口。

## 约束

- `internal/timeseries.Store` 接口（Write/Query/Latest/Health）不变；业务层不感知引擎。
- TDengine 超级表按 `equipment_id` 标签、`ts` 时间戳；保留策略 90 天，降采样 1m/1h。
- 不得在 P2 删除 MySQL 分区或迁移历史数据；历史数据迁移单独审批。
- 镜像不可用/许可未定时，迁移保持“未执行”，不得在报告中记为已迁移。
