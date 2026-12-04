# 架构

## 组件

```text
能源平台（外部）
   │  子应用挂载 / SSE 推送
   ▼
前端 Svelte (frontend/)          :5173 开发 / nginx 对外 :30030
   │  REST /api/v1/*
   ▼
后端 Go/Kratos (backend/)        :8080
   ├── MySQL      业务库（设备/测点/阈值/工单/审计）
   ├── Redis      缓存与去抖
   └── 时序存储   1Hz 原始点（ClickHouse 规划 / 开发期 SQLite）
   ▲
   │  异步
AI 服务 FastAPI (ai/)            :8090
   └── P0-A 仅 GET /health；P1 健康度、故障诊断、知识库问答（Qwen / DeepSeek）
```

## 端口

| 服务 | 端口 | 健康检查 |
|---|---|---|
| backend | 8080 | `GET /api/v1/health` |
| ai | 8090 | `GET /health` |
| frontend (dev) | 5173 | — |
| frontend (prod, nginx) | 30030（容器内 80） | 经 nginx 反代 `/api/` |

## 关键约束

1. **缺转速的测点不参与诊断推理**（只做趋势展示）；
2. 告警按「设备+测点+参数+类型+等级+日期」去重，同一天只扣一次分；
3. 健康分口径固定：故障 -30 / 隐患 -15，等级 健康≥90 / 亚健康≥70 / 故障≥60 / 严重故障<60；
4. AI 只在有明确机理结论后调用，模型失败要降级为规则结论，**不冒充模型输出**。

> 端口唯一口径见 `delivery.yaml` 的 `ports` 段；改端口先改那里。
