#!/usr/bin/env bash
set -euo pipefail
partner_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
# 优先沿用调用者提供的 JDK 和 Android SDK，本地工具链只在对应变量未设置时作为候选。
if [[ -z "${JAVA_HOME:-}" && -x "$partner_root/.build/android-toolchain/jdk17/bin/java" ]]; then
    export JAVA_HOME="$partner_root/.build/android-toolchain/jdk17"
fi
if [[ -n "${JAVA_HOME:-}" ]]; then export PATH="$JAVA_HOME/bin:$PATH"; fi
if [[ -z "${ANDROID_HOME:-}" && -f "$partner_root/.build/android-sdk/platforms/android-35/android.jar" ]]; then
    export ANDROID_HOME="$partner_root/.build/android-sdk"
fi
export GRADLE_USER_HOME="${GRADLE_USER_HOME:-$partner_root/.build/gradle-cache}"
# 把离线参数同步传递给资源准备步骤，避免只让 Gradle 离线而其他步骤仍尝试联网。
partner_voiceprint_args=()
for partner_build_arg in "$@"; do if [[ "$partner_build_arg" == "--offline" ]]; then partner_voiceprint_args+=(--offline); fi; done
if [[ ! -f "$partner_root/frontend/node_modules/vite/dist/node/index.js" || ! -d "$partner_root/frontend/node_modules/three" || ! -d "$partner_root/frontend/node_modules/fflate" ]]; then
    npm --prefix "$partner_root/frontend" ci --no-audit --no-fund "${partner_voiceprint_args[@]}"
fi
# 准备声纹资源和签名后再调用构建任务，成功后将发布包与校验文件集中到输出目录。
python3 "$partner_root/scripts/prepare-voiceprint.py" "${partner_voiceprint_args[@]}"
python3 "$partner_root/scripts/generate-android-signing.py"
"$partner_root/android/gradlew" -p "$partner_root/android" assembleRelease testDebugUnitTest lintRelease --no-daemon --console=plain "$@"
mkdir -p "$partner_root/.build/android-native"
cp "$partner_root/android/app/build/outputs/apk/release/app-release.apk" "$partner_root/.build/android-native/partner-release.apk"
cp "$partner_root/LICENSE" "$partner_root/.build/android-native/LICENSE"
python3 - "$partner_root" <<'PY'
from pathlib import Path
import hashlib,sys
root=Path(sys.argv[1]);apk=root/'.build/android-native/partner-release.apk'
digest=hashlib.sha256(apk.read_bytes()).hexdigest()
apk.with_suffix('.apk.sha256').write_text(digest+'  '+apk.name+'\n')
print('已生成签名原生APK：'+str(apk))
print('SHA256：'+digest)
PY
