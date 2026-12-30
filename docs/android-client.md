# Android 客户端

[下载 Android 0.8.10 安装包](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk) · [SHA-256 校验文件](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk.sha256?download=1) · [历史版本与源码](https://github.com/lemon956/ai-partner/releases)

适用于 **Android 14 及以上**。使用原生鸿蒙请查看[鸿蒙签名与打包图解](harmony-client.md)。

> Android 0.8.10 在发送消息后自动滚动到新消息，聊天中可查看设备操作进度和结果。用量趋势图支持切换 Token、费用和调用次数。建议配合[服务端 0.8.19](quickstart.md)使用。已安装官方 0.8.9 的用户可直接覆盖安装。

## 安装与更新

1. 在手机上下载 `partner-android.apk`，打开文件并按系统提示安装。GitHub 列出的 `Source code` 是源码压缩包。
2. 更新时请使用相同签名的安装包覆盖安装。如果系统提示签名冲突，请先核对安装来源。自行编译的包和官方包通常使用不同密钥，卸载会清除本机设置和未发送草稿。

![栖伴 GitHub Release 的 Assets，下载 APK 和同名校验文件](images/setup/android-download.png)

截图来源为[栖伴在 GitHub Releases 发布的 Android 安装包](https://github.com/lemon956/ai-partner/releases/tag/android-v0.8.10)。

3. 准备[已部署的服务](quickstart.md)、服务地址和个人访问令牌。模型、服务商密钥、机器人和路由统一在独立的管理后台配置。

需要验证安装包时，将 APK 与校验文件放在同一目录。安装 Android SDK Build Tools 后可执行第二条命令查看签名证书。

**Bash / Zsh · Fish**

```sh
sha256sum -c partner-android.apk.sha256
apksigner verify --print-certs partner-android.apk
```

官方包名为 `io.partner.companion`，证书的 SHA-256 指纹如下。文件校验值随版本变化，证书指纹用于确认签名身份。

```text
97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce
```

## 三种后端连接

| 连接方式 | 手机上怎么填 |
| --- | --- |
| 局域网 | 先按[局域网访问](deployment.md#局域网访问)配置服务器。填写服务器实际的局域网 IP 或主机名，端口默认为 `8000` |
| IP 和端口 | 分别填写手机可达的服务器地址和服务端口。手机上的 `127.0.0.1` 指向手机自身 |
| HTTPS | 填写完整根地址，如 `https://partner.example.com`。证书须受设备信任，使用反向代理时保留路径前缀 |

先测试网络，成功后输入个人访问令牌并连接。服务根地址无需附加 `/api` 或 `/admin/`。HTTP 明文传输，公网请使用 [HTTPS 网关](gateway.md)。

登录后设备凭据由 Android Keystore 保护，退出登录可撤销凭据。App 无需保存模型密钥。

## 聊天与系统权限

- 打开左上角抽屉可以切换机器人、查看通话记录。点左下角头像进入[个人主页](privacy-and-companions.md#个人主页)，点右下角「更多」打开记忆、日程和设置。
- 在「更多 → 通话设置」可预览[通话形象](call-avatar.md)。右上角电话进入实时通话。在输入栏切换按住说话，松开发送，上滑取消，最长 60 秒。语音条点按播放，长按查看转写。
- 加号支持拍照、相册、文件和创作。系统分享时选择要发送到的机器人。详见[多媒体消息](chat-media.md)。
- 在「更多 → 隐私设置」管理麦克风、日历和位置等授权。通过「更多 → 通话设置」录入、停用或删除本人的本地声纹。
- 日程写入选定的系统日历，到点由日历应用提醒。多份日历可在「更多 → 应用设置 → 日历管理」切换。请核对系统日历里是否已有事件与提醒时间。详见[日历工作方式](tools-and-reminders.md)。

## 聊天地图

授权一次定位后，可在对话中点击缩略图展开、拖动或双指缩放地图。右下角可跳转到手机地图应用。「更多 → 应用设置 → 地图来源」可切换底图。详见[地图服务设置](map-sources.md)和[位置数据与权限](native-device-capabilities.md#地图数据和权限)。

## 构建与安装

自行开发时，安装 JDK 17、Node.js 24 和 npm、Python 3、Android SDK Platform 35 和 Build Tools 35.0.0。将 `JAVA_HOME`、`ANDROID_HOME` 指向各自的安装目录，使用完整项目源码，在仓库根目录执行以下命令。

**Bash / Zsh · Fish**

```sh
bash scripts/build-native-android.sh
adb install -r .build/android-native/partner-release.apk
```

第一条命令准备声纹模型与依赖、打包离线 3D 通话资源、执行测试和 Lint，并输出 APK。Node.js 仅在构建时使用。第二条命令仅在已连接并授权 USB 调试的手机上使用。

构建脚本首次生成本地 RSA 3072 位密钥，再次构建时沿用同一密钥。请加密备份 `.signing/partner-release.p12` 和 `.signing/signing.properties`，不要提交或分享。维护者发布流程见[发布 Android 安装包](publishing.md#发布-android-安装包)。
