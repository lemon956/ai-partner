ARG CADDY_IMAGE=docker.io/library/caddy:2.11.9-alpine
FROM ${CADDY_IMAGE}

# 将网关规则随镜像打包，配置文件更新后通过重新构建让部署工具识别变更。
# Configuration changes must produce a new image, so Compose recreates the
# gateway during the same --build update that deploys the application.
COPY Caddyfile bootstrap.caddy /etc/caddy/
