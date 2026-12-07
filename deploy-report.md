# 部署报告

- 时间：2026-12-07 12:37:38 +0800
- 分支：p2-platform-integration-release-01010000
- 提交：cb78e7c

docker daemon 未运行，尝试在容器内启动 dockerd（镜像加速 docker.m.daocloud.io）
- dockerd：UP
- compose 命令：docker-compose
检测到 Docker（docker-compose），使用 compose 部署
Creating network "deploy_pdm-internal" with driver "bridge"
Creating volume "deploy_mysql-data" with default driver
Creating volume "deploy_redis-data" with default driver
Creating volume "deploy_import-data" with default driver
Creating volume "deploy_ts-archive" with default driver
Pulling mysql (mysql:8.0)...
8.0: Pulling from library/mysql
Digest: sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b
Status: Downloaded newer image for mysql:8.0
Pulling redis (redis:7-alpine)...
7-alpine: Pulling from library/redis
Digest: sha256:7f7d30b7fdd09467bac58198a1f166dd69789d348d4fe859cccb20e0cf287fbe
Status: Downloaded newer image for redis:7-alpine
Building migrate
#0 building with "default" instance using docker driver

#1 [internal] load build definition from backend.Dockerfile
#1 transferring dockerfile: 1.16kB done
#1 DONE 0.0s

#2 [internal] load .dockerignore
#2 transferring context: 282B done
#2 DONE 0.0s

#3 [internal] load metadata for docker.io/library/golang:1.26.11-alpine
#3 DONE 3.7s

#4 [build 1/7] FROM docker.io/library/golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab
#4 resolve docker.io/library/golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab 0.0s done
#4 ...

#5 [internal] load build context
#5 transferring context: 10.49MB 0.1s done
#5 DONE 0.1s

#4 [build 1/7] FROM docker.io/library/golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab
#4 sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab 10.30kB / 10.30kB done
#4 sha256:f496f8c537ed506626ee1a6913afb32c45068a48697163c088f604cc775a0c38 1.92kB / 1.92kB done
#4 sha256:c759fe8ff9acf53c9179cb435419f2e673e121fa5432c1e945c12e509a99a5cc 2.19kB / 2.19kB done
#4 sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 0B / 3.85MB 0.2s
#4 sha256:407d6181972c5c0c17b9ef164cc0e6c659c9a6a57b05347f559decdfc4b9c524 0B / 244.48kB 0.2s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 0B / 67.42MB 0.2s
#4 sha256:407d6181972c5c0c17b9ef164cc0e6c659c9a6a57b05347f559decdfc4b9c524 244.48kB / 244.48kB 2.8s done
#4 sha256:909e815342c1afa6ce5872dd9288edd18c68f719e619aebfd28eb8a1d6444de6 0B / 127B 2.9s
#4 sha256:909e815342c1afa6ce5872dd9288edd18c68f719e619aebfd28eb8a1d6444de6 127B / 127B 4.1s done
#4 sha256:4f4fb700ef54461cfa02571ae0db9a0dc1e0cdb5577484a6d75e68dc38e8acc1 0B / 32B 4.3s
#4 sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 1.05MB / 3.85MB 4.9s
#4 sha256:4f4fb700ef54461cfa02571ae0db9a0dc1e0cdb5577484a6d75e68dc38e8acc1 32B / 32B 4.7s done
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 0B / 67.42MB 5.3s
#4 sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 2.10MB / 3.85MB 7.6s
#4 sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 3.15MB / 3.85MB 9.8s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 2.10MB / 67.42MB 10.4s
#4 extracting sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17
#4 sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 3.85MB / 3.85MB 10.6s done
#4 extracting sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17 0.1s done
#4 extracting sha256:407d6181972c5c0c17b9ef164cc0e6c659c9a6a57b05347f559decdfc4b9c524
#4 extracting sha256:407d6181972c5c0c17b9ef164cc0e6c659c9a6a57b05347f559decdfc4b9c524 0.1s done
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 4.19MB / 67.42MB 15.5s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 7.34MB / 67.42MB 20.7s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 11.53MB / 67.42MB 24.8s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 15.73MB / 67.42MB 28.0s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 19.92MB / 67.42MB 31.0s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 24.12MB / 67.42MB 33.3s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 28.31MB / 67.42MB 35.3s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 32.51MB / 67.42MB 37.3s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 36.70MB / 67.42MB 38.8s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 40.89MB / 67.42MB 40.4s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 45.09MB / 67.42MB 41.8s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 49.28MB / 67.42MB 43.9s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 53.48MB / 67.42MB 45.4s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 57.67MB / 67.42MB 47.4s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 61.87MB / 67.42MB 49.0s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 66.06MB / 67.42MB 51.8s
#4 sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 67.42MB / 67.42MB 52.2s done
#4 extracting sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21
#4 extracting sha256:6dbc954da649613d4c282586205a0e44ab2d9d17be5dfde8d18d13f7461fad21 3.0s done
#4 extracting sha256:909e815342c1afa6ce5872dd9288edd18c68f719e619aebfd28eb8a1d6444de6
#4 extracting sha256:909e815342c1afa6ce5872dd9288edd18c68f719e619aebfd28eb8a1d6444de6 0.8s done
#4 extracting sha256:4f4fb700ef54461cfa02571ae0db9a0dc1e0cdb5577484a6d75e68dc38e8acc1
#4 extracting sha256:4f4fb700ef54461cfa02571ae0db9a0dc1e0cdb5577484a6d75e68dc38e8acc1 0.8s done
#4 DONE 57.2s

#6 [build 2/7] RUN apk add --no-cache ca-certificates
#6 6.195 WARNING: fetching https://dl-cdn.alpinelinux.org/alpine/v3.24/main/x86_64/APKINDEX.tar.gz: DNS: transient error (try again later)
#6 11.20 WARNING: fetching https://dl-cdn.alpinelinux.org/alpine/v3.24/community/x86_64/APKINDEX.tar.gz: DNS: transient error (try again later)
#6 11.20 OK: 8419 KiB in 17 packages
#6 DONE 11.2s

#7 [build 3/7] WORKDIR /src
#7 DONE 0.8s

#8 [build 4/7] COPY backend/go.mod backend/go.sum ./
#8 DONE 0.8s

#9 [build 5/7] RUN go mod download
#9 61.00 go: github.com/beorn7/perks@v1.0.1: Get "https://goproxy.cn/github.com/beorn7/perks/@v/v1.0.1.mod": dial tcp: lookup goproxy.cn on [2001:4860:4860::8888]:53: dial udp [2001:4860:4860::8888]:53: connect: cannot assign requested address
#9 ERROR: executor failed running [/bin/sh -c go mod download]: exit code: 1
------
 > [build 5/7] RUN go mod download:
61.00 go: github.com/beorn7/perks@v1.0.1: Get "https://goproxy.cn/github.com/beorn7/perks/@v/v1.0.1.mod": dial tcp: lookup goproxy.cn on [2001:4860:4860::8888]:53: dial udp [2001:4860:4860::8888]:53: connect: cannot assign requested address
------
ERROR: failed to solve: executor failed running [/bin/sh -c go mod download]: exit code: 1
Service 'migrate' failed to build : Build failed
compose 启动失败（镜像拉取或构建），回退原生进程
容器内原生进程部署（不依赖 Docker daemon）
构建后端
go: downloading go1.26.11 (linux/amd64)
go: downloading github.com/go-kratos/kratos/v2 v2.7.3
go: downloading github.com/golang-jwt/jwt/v5 v5.2.2
go: downloading golang.org/x/crypto v0.60.0
go: downloading github.com/prometheus/client_golang v1.20.2
go: downloading github.com/glebarez/sqlite v1.11.0
go: downloading github.com/redis/go-redis/v9 v9.6.3
go: downloading gorm.io/driver/mysql v1.5.7
go: downloading gorm.io/gorm v1.25.12
go: downloading github.com/xuri/excelize/v2 v2.11.1-0.20260930021559-01a9ff32fb3c
go: downloading github.com/go-sql-driver/mysql v1.7.0
go: downloading github.com/glebarez/go-sqlite v1.21.2
go: downloading modernc.org/sqlite v1.23.1
go: downloading github.com/jinzhu/now v1.1.5
go: downloading golang.org/x/text v0.44.0
go: downloading github.com/jinzhu/inflection v1.0.0
go: downloading modernc.org/libc v1.22.5
go: downloading golang.org/x/sys v0.50.0
go: downloading github.com/prometheus/client_model v0.6.1
go: downloading github.com/klauspost/compress v1.20.2
go: downloading github.com/prometheus/common v0.55.0
go: downloading github.com/cespare/xxhash/v2 v2.3.0
go: downloading github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f
go: downloading github.com/beorn7/perks v1.0.1
go: downloading github.com/prometheus/procfs v0.15.1
go: downloading google.golang.org/protobuf v1.34.2
go: downloading github.com/richardlehane/mscfb v1.0.8
go: downloading github.com/tiendc/go-deepcopy v1.7.2
go: downloading github.com/xuri/efp v0.0.2
go: downloading golang.org/x/net v0.63.0
go: downloading github.com/xuri/nfp v0.0.2-0.20250530014748-2ddeb826f9a9
go: downloading github.com/go-kratos/aegis v0.2.0
go: downloading github.com/google/uuid v1.3.0
go: downloading github.com/gorilla/mux v1.8.1
go: downloading github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822
go: downloading google.golang.org/grpc v1.56.3
go: downloading google.golang.org/genproto/googleapis/rpc v0.0.0-20230629202037-9506855d4529
go: downloading github.com/go-playground/form/v4 v4.2.0
go: downloading gopkg.in/yaml.v3 v3.0.1
go: downloading github.com/richardlehane/msoleps v1.0.6
go: downloading github.com/dustin/go-humanize v1.0.1
go: downloading github.com/mattn/go-isatty v0.0.17
go: downloading modernc.org/mathutil v1.5.0
go: downloading modernc.org/memory v1.5.0
go: downloading github.com/golang/protobuf v1.5.3
go: downloading github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec
- 后端构建：PASS
构建前端
npm warn deprecated whatwg-encoding@3.1.1: Use @exodus/bytes instead for a more spec-conformant and faster implementation
npm warn deprecated @testing-library/jest-dom@6.10.0: Incorrect minor release with breaking changes (Node >=22 and required @testing-library/dom peer). Use 6.9.1 for the 6.x line, or upgrade to 7.0.0.

added 155 packages in 29s
npm notice
npm notice New major version of npm available! 10.9.9 -> 12.2.3
npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
npm notice To update run: npm install -g npm@12.2.3
npm notice

> pdm-frontend@0.2.0 build
> node scripts/build.mjs

vite v6.4.6 building for production...
transforming...
✓ 838 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                      0.58 kB │ gzip:   0.39 kB
dist/assets/index-uozIMSgn.css      29.77 kB │ gzip:   6.66 kB
dist/assets/index-DvizGgxO.js      496.14 kB │ gzip: 159.72 kB
dist/assets/echarts-DSzJ3VcN.js  1,143.20 kB │ gzip: 384.93 kB
✓ built in 5.70s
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
