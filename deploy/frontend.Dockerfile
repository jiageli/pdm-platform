# Frontend image: Vite build + nginx SPA. Build context is the repository root.
FROM node:22-bookworm-slim AS build
WORKDIR /src
COPY frontend/package*.json ./
# R-06: 用 npm ci 保证依赖与 lockfile 一致、可复现
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM nginx:1.27-alpine
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
