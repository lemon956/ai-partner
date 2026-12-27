#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
compiler="${TSC:-frontend/node_modules/.bin/tsc}"
if [[ ! -x "$compiler" ]]; then compiler=tsc; fi
# 只编译不依赖系统运行时的共享逻辑，再运行客户端与设备交互测试。原生包仍需单独构建验证。
"$compiler" --skipLibCheck --strict --target ES2021 --module commonjs --outDir .build/hmos/test-js \
  harmony/entry/src/main/ets/core/{Wire,MapMath,Signal,UsageSummary,ProfileSummary}.ts harmony/entry/src/main/ets/pages/DrawerMotion.ts
node harmony/tests/client.test.cjs
PARTNER_TEST_TSC="$(command -v "$compiler")" node harmony/tests/call-device.test.cjs
