#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=${GITHUB_REPOSITORY:-lemon956/ai-partner}
version=$(python3 scripts/image_compose.py --version)
python3 scripts/image_compose.py --check
(
  cd website
  export GOWORK=off
  go test ./...
  go run . -repo "$repo" -version "$version"
)
python3 scripts/image_compose.py --repository "$repo" --output website/dist/compose.yaml
