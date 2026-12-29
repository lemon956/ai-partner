#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# 从后端版本生成站点中的镜像引用，先检查仓库中的部署示例是否与当前版本一致。
repo=${GITHUB_REPOSITORY:-lemon956/ai-partner}
version=$(python3 scripts/image_compose.py --version)
python3 scripts/image_compose.py --check
# 网站使用独立 Go 模块，子进程内关闭主项目工作区，先测试再生成页面。
(
  cd website
  export GOWORK=off
  # 指南和截图位于 website 模块之外，Go 的测试缓存无法可靠感知这些文件的变化。
  go test -count=1 ./...
  go run . -repo "$repo" -version "$version"
)
python3 scripts/image_compose.py --repository "$repo" --output website/dist/compose.yaml
