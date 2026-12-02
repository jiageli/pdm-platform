# backend

Go 1.23 后端。当前为**可编译、可启动的骨架**，P0-A 阶段在此基础上补主数据与审计。

模块路径：`github.com/jiageli/pdm-platform/backend`

```bash
cd backend
go build ./...
go run ./cmd/server        # 默认 :8080
curl -sf http://127.0.0.1:8080/api/v1/health
```

约束：**只用标准库**，避免离线环境拉不到依赖。后续引入 Kratos 时，先把依赖 vendor 进仓库。
