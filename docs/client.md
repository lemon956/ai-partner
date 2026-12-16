# 移动客户端入口

移动端维护两套原生工程。[Android](android-client.md) 使用 Kotlin 与原生 View，支持 Android 14 起。[HarmonyOS](harmony-client.md) 使用 ArkTS 与 ArkUI，支持 5.0.2 / API 14 起。两端通过 HTTP、SSE 与 WebSocket 连接同一 Go 后端。

2026-12-11 按项目要求移除 uni-app x：包括 `client/`、UTS/原生插件、移动网页资源、iOS/鸿蒙导出源工程和 HBuilderX 构建脚本。Docker 仅构建 PC Web 与管理后台，旧 `/client/` 返回 HTTP 410。旧 YAML 的 `server.mobile_dir` 会被忽略，导出时移除。

当前不提供 iOS 安装包。历史测试报告保留其当时环境和结果，不代表当前原生 Android 的验收结果。macOS EventKit 文件已移至 `connectors/macos/PartnerCalendarNative.swift`，独立桌面连接器继续维护。

- 鸿蒙构建使用 `bash scripts/build-native-harmony.sh`，签名与安装见[鸿蒙文档](harmony-client.md)。
- Android 构建使用 `bash scripts/build-native-android.sh`。
- 安装：`adb install -r .build/android-native/partner-release.apk`。
- [原生 UI 设计](design/android-native-ui-20261211.md)。
- [本轮测试报告](testing/android-native-ui-20261211.md)。
- [部署服务](deployment.md)与[日历连接器](calendar-connectors.md)。
