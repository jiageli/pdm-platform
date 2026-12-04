# 运维手册

## 部署

```bash
cp deploy/.env.example deploy/.env      # 填 DB/Redis/AI key
bash scripts/deploy-server.sh --dry-run # 只校验配置，不真部署
PDM_DEPLOY=1 bash scripts/deploy-server.sh
```

## 健康检查

```bash
bash scripts/healthcheck.sh http://127.0.0.1:30030/api/v1/health
```

## 回滚

```bash
docker compose -f deploy/docker-compose.yml down
docker compose -f deploy/docker-compose.yml up -d --no-build   # 用上一镜像 tag
bash scripts/healthcheck.sh
```

## 高频故障

| 现象 | 排查 | 处置 |
|---|---|---|
| 30030 不通 | `docker compose ps`、`bash scripts/healthcheck.sh`、容器日志 | 看 nginx/后端健康、DB 连接与迁移是否完成；容器内 127.0.0.1:8080 仅供 liveness |
| 时序写入卡住 | 队列积压、磁盘 | 降采样写入、清理旧分片 |
| AI 超时（P1） | `PDM_LLM_BASE_URL`、配额 | P0-A 无 LLM 调用；P1 自动降级为规则建议，不阻塞主流程 |
| 磁盘满 | `du -sh data/ logs/` | 清理过期备份与日志 |

## 备份

业务库每日全量 + binlog；时序库按分区保留 90 天。备份脚本纳入 `scripts/`（待 P0-B 补）。
