# 部署报告

- 时间：2026-12-04 13:25:40 +0800
- 分支：p0a-foundation-master-data-12041247
- 提交：634f744

docker daemon 未运行，尝试在容器内启动 dockerd（镜像加速 docker.m.daocloud.io）
- dockerd：UP
- compose 命令：docker-compose
检测到 Docker（docker-compose），使用 compose 部署
- compose v1：已生成 /tmp/pdm-compose.yml（移除顶层 name:）
Missing mandatory value for "environment" option interpolating {'MYSQL_ROOT_PASSWORD': '${PDM_DB_ROOT_PASSWORD:?必须显式设置 PDM_DB_ROOT_PASSWORD}', 'MYSQL_DATABASE': 'pdm', 'MYSQL_USER': 'pdm', 'MYSQL_PASSWORD': '${PDM_DB_PASSWORD:?必须显式设置 PDM_DB_PASSWORD}'} in service "mysql": 必须显式设置 PDM_DB_ROOT_PASSWORD
compose 启动失败（镜像拉取或构建），回退原生进程
容器内原生进程部署（不依赖 Docker daemon）
构建后端
- 后端构建：PASS
构建前端
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 2s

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
✓ built in 4.94s
- 前端构建：PASS
启动 AI :8090
启动后端 :8080
启动前端静态服务 :30030

## 健康检查
- 后端 :8080/api/v1/health：DOWN
- 前端 :30030：UP
- AI :8090/health：DOWN

## 已知限制
- 未启动 MySQL/Redis 时后端会降级，接口冒烟不等同完整验收。
- 容器内未安装 Docker CLI 时使用原生进程，不使用 compose。
## 结论
DEGRADED：构建完成但未达到完整栈健康（后端=0 前端=1 AI=0）；不把降级写成通过。
