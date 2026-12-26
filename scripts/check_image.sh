#!/usr/bin/env bash
# 日常 CI 与正式发布共用相同的 Compose 检查、镜像构建和容器启动测试。
# 不登录仓库，也不读取部署目录中的真实 .env。
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/image_compose.py --check
for file in compose.yaml deploy/compose.ghcr.yaml; do
  POSTGRES_PASSWORD=example PARTNER_ACCESS_TOKEN=test \
    docker compose --env-file .env.example -f "$file" --profile '*' config --quiet
done
docker buildx create --driver docker-container --use
docker buildx build --platform linux/amd64 --load -t local/partner:check .
bash scripts/smoke_image.sh local/partner:check
