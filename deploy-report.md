# 部署报告

- 时间：2026-12-04 06:18:25 +0800
- 分支：p0a-foundation-master-data-1
- 提交：0e57a45

容器内原生进程部署（不依赖 Docker daemon）
构建后端
go: downloading github.com/go-kratos/kratos/v2 v2.7.3
go: downloading github.com/glebarez/sqlite v1.11.0
go: downloading github.com/redis/go-redis/v9 v9.6.1
go: downloading gorm.io/driver/mysql v1.5.7
go: downloading gorm.io/gorm v1.25.12
go: downloading github.com/golang-jwt/jwt/v5 v5.2.1
go: downloading golang.org/x/crypto v0.26.0
go: downloading github.com/prometheus/client_golang v1.20.2
go: downloading github.com/xuri/excelize/v2 v2.8.1
go: downloading github.com/glebarez/go-sqlite v1.21.2
go: downloading modernc.org/sqlite v1.23.1
go: downloading github.com/go-sql-driver/mysql v1.7.0
go: downloading github.com/klauspost/compress v1.17.9
go: downloading github.com/prometheus/client_model v0.6.1
go: downloading github.com/prometheus/common v0.55.0
go: downloading github.com/beorn7/perks v1.0.1
go: downloading github.com/cespare/xxhash/v2 v2.3.0
go: downloading github.com/prometheus/procfs v0.15.1
go: downloading google.golang.org/protobuf v1.34.2
go: downloading github.com/jinzhu/now v1.1.5
go: downloading github.com/jinzhu/inflection v1.0.0
go: downloading golang.org/x/text v0.17.0
go: downloading github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f
go: downloading golang.org/x/sys v0.23.0
go: downloading modernc.org/libc v1.22.5
go: downloading github.com/mohae/deepcopy v0.0.0-20170929034955-c48cc78d4826
go: downloading github.com/richardlehane/mscfb v1.0.4
go: downloading github.com/xuri/efp v0.0.0-20231025114914-d1ff6096ae53
go: downloading github.com/xuri/nfp v0.0.0-20230919160717-d98342af3f05
go: downloading golang.org/x/net v0.26.0
go: downloading github.com/go-kratos/aegis v0.2.0
go: downloading github.com/google/uuid v1.3.0
go: downloading github.com/gorilla/mux v1.8.1
go: downloading github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822
go: downloading google.golang.org/genproto/googleapis/rpc v0.0.0-20230629202037-9506855d4529
go: downloading google.golang.org/grpc v1.56.3
go: downloading github.com/richardlehane/msoleps v1.0.3
go: downloading github.com/go-playground/form/v4 v4.2.0
go: downloading gopkg.in/yaml.v3 v3.0.1
go: downloading github.com/golang/protobuf v1.5.3
go: downloading github.com/mattn/go-isatty v0.0.17
go: downloading github.com/dustin/go-humanize v1.0.1
go: downloading modernc.org/memory v1.5.0
go: downloading modernc.org/mathutil v1.5.0
go: downloading github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec
- 后端构建：PASS
构建前端
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 171 packages in 5s
npm notice
npm notice New major version of npm available! 10.9.9 -> 12.2.3
npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
npm notice To update run: npm install -g npm@12.2.3
npm notice

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 812 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-D0B53Chy.css      22.04 kB │ gzip:   5.37 kB
dist/assets/index-842jq7PV.js      282.21 kB │ gzip:  94.85 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 4.95s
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
