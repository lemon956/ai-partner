#!/usr/bin/env bash
# Run from any directory. The SDK and download cache stay outside the source tree.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
output="$root/.build/harmony-native"
# 形象原型只在显式开启的调试构建中临时加入资源目录，退出时清理本次生成的文件。
# Local prototype only. Keep renderer assets out of normal release and source packages.
if [[ "${PARTNER_CALL_AVATAR:-0}" == 1 ]]; then
  [[ "${HARMONY_MODE:-release}" == debug ]] || { echo "通话形象仅用于本地 debug 构建" >&2; exit 2; }
  node scripts/prepare-call-avatar.mjs --harmony
  portrait="$root/harmony/entry/src/main/resources/rawfile/portrait"
  mkdir "$portrait"
  cleanup_portrait() {
    for file in index.html sprout.glb prompt.txt three-LICENSE fflate-LICENSE; do
      if [[ -f "$portrait/$file" ]]; then unlink "$portrait/$file"; fi
    done
    rmdir "$portrait"
  }
  trap cleanup_portrait EXIT
  cp "$root/.build/harmony-assets/portrait/"{index.html,sprout.glb,prompt.txt,three-LICENSE,fflate-LICENSE} "$portrait/"
fi
mkdir -p "$output" "$root/.build/hmos/home"
# 自动选择项目内已准备好的命令行工具，显式指定的 SDK 路径优先。
if [[ -z "${HARMONY_CLI:-}" && -x "$root/.build/hmos/command-line-tools/bin/hvigorw" ]]; then
  HARMONY_CLI="$root/.build/hmos/command-line-tools"
fi
if [[ -n "${HARMONY_CLI:-}" ]]; then
  export DEVECO_SDK_HOME="${DEVECO_SDK_HOME:-$HARMONY_CLI/sdk}"
  export PATH="$HARMONY_CLI/tool/node/bin:$HARMONY_CLI/bin:$PATH"
fi
if [[ -z "${JAVA_HOME:-}" && -x "$root/.build/android-toolchain/jdk17/bin/java" ]]; then
  export JAVA_HOME="$root/.build/android-toolchain/jdk17"
fi
if [[ -n "${JAVA_HOME:-}" ]]; then export PATH="$JAVA_HOME/bin:$PATH"; fi
for cmd in ohpm hvigorw java python3; do
  command -v "$cmd" >/dev/null || { echo "找不到 $cmd，请参阅 docs/harmony-client.md" >&2; exit 1; }
done
python3 scripts/prepare-voiceprint.py --harmony
export HOME="${HARMONY_BUILD_HOME:-$root/.build/hmos/home}"
mkdir -p "$HOME"
cd harmony
ohpm install --all
mode="${HARMONY_MODE:-release}"
[[ "$mode" == release || "$mode" == debug ]] || exit 2
# 生成模块包后检查实际产物中的配置和资源，验证通过后再复制到输出目录。
hvigorw --mode module -p module=entry@default -p product=default -p buildMode="$mode" assembleHap --no-daemon
python3 "$root/scripts/check-harmony-hap.py" entry/build/default/outputs/default/entry-default-unsigned.hap "$output" "$mode"
cp "$root/LICENSE" "$output/LICENSE"
