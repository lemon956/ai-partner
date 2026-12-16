#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
compiler="${TSC:-frontend/node_modules/.bin/tsc}"
if [[ ! -x "$compiler" ]]; then compiler=tsc; fi
"$compiler" --skipLibCheck --strict --target ES2021 --module commonjs --outDir .build/hmos/test-js \
  harmony/entry/src/main/ets/core/{Wire,MapMath,Signal}.ts harmony/entry/src/main/ets/pages/DrawerMotion.ts
node harmony/tests/client.test.cjs
PARTNER_TEST_TSC="$(command -v "$compiler")" node harmony/tests/call-device.test.cjs
