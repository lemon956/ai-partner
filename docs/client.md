# 移动客户端入口

移动端维护两套原生工程。[Android](android-client.md) 使用 Kotlin 与原生 View，支持 Android 14 起。[HarmonyOS](harmony-client.md) 使用 ArkTS 与 ArkUI，支持 5.0.2 / API 14 起。两端通过 HTTP、SSE 与 WebSocket 连接同一 Go 后端。

| 平台 | 安装 | 开发 |
| --- | --- | --- |
| Android | [下载 APK](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk) | [构建与签名](android-client.md#构建与安装) |
| HarmonyOS | [在自己的手机上运行](harmony-client.md#自动签名) | [调试证书与打包](harmony-client.md#手动签名) |

手机需要连接[已部署的服务](quickstart.md)。Docker 镜像只包含服务端、PC 网页与管理后台。当前不提供 iOS 安装包。电脑端日历接入见[日历连接器](calendar-connectors.md)。
