# Kotlin原生Android交付记录

日期：2026-12-04，Asia/Shanghai。本轮按用户更正改用独立Kotlin / Android SDK工程，替代此前uni-app x Android方案。旧版记录保留为历史证据；当前Android安装包以`android/`为准。

## 交付

- 安装包：`.build/android-native/partner-release.apk`，约3.1MiB；`io.partner.companion`，版本0.2.0 / code200，最低Android14 / API34，target API35。
- 源码：`.build/android-native/partner-android-native-source.zip`，38个文件，包含Gradle Wrapper、原生代码、资源、构建与签名脚本及说明；不包含SDK、缓存、本机路径、发布私钥或密码。
- 免费签名：本机生成RSA3072 PKCS12证书，保存在`.signing/`，目录0700、文件0600；脚本不覆盖已有密钥。Git与Docker已排除此目录。APK证书与生成的公开PEM证书一致。
- 精确摘要、源文件哈希与检查结果见[构建证据](evidence/android-native-20261204/build-summary.json)。

## 实现边界

界面为Android原生View。`ApiClient`使用OkHttp，按选中的服务地址发送设备凭据、禁止携带凭据跳转其他地址；SSE按UTF-8和记录边界读取。`SessionStore`用Android Keystore/AES-GCM加密持久化设备凭据，绑定服务地址；活跃进程复用已解密凭据，避免每个音频帧反复调用Keystore。根访问令牌仅用于首次验证，不持久化。

原生页面接入聊天/历史/停止/删除、双向图片与生成、消息录音/文件STT、单条TTS、短期状态与工具记录、记忆搜索/历史/修正/核心记忆/遗忘/召回参数、提醒与日程、生活事件、通知、日历设备、只读费用及个人数据导出。模型、密钥、人格和服务器策略继续由独立管理后台维护。

实时通话使用原生AudioRecord和AudioTrack，处理16kHz输入、24kHz播放、播放后回执、字幕、静音、插话、挂断、音频焦点与资源释放；复用Go的ASR→聊天/记忆/工具→TTS链路。保留分段HTTP STT/TTS兼容模式。Android明文HTTP/WS可收音，不受浏览器安全上下文限制；HTTPS仍验证系统CA与主机名，应用层端到端加密尚未实现。

Calendar Provider直接操作用户主动选择的日历，注册、命令认领、系统写入回执和窗口快照沿用Go协议。日期/时刻通过后端`/time/resolve`解析，避免静默调整不存在的夏令时时刻。系统闹铃留空表示不更新已有设备闹铃，取消日程会删除对应日程。通知前台轮询、后台JobScheduler补同步；后台周期最短15分钟并受系统省电影响，不承诺秒级推送。

## 已执行检查

| 检查 | 结果 |
| --- | --- |
| Release与Debug Kotlin/Java编译、APK打包 | 通过 |
| 4项JVM协议测试 | 通过，0失败、0错误 |
| UTF-8分片/CRLF/多行SSE及不完整尾帧 | 通过 |
| 服务地址、代理前缀、非法凭据/路径拒绝 | 通过 |
| 凭据仅进请求头、跨服务重定向不跟随、健康检查无凭据 | 通过 |
| PCM WAV采样率及真实数据长度 | 通过 |
| Android Lint | 0错误；保留7条警告，见下文 |
| `apksigner verify` | 通过，APK Signature Scheme v2，RSA3072 |
| 16KiB页对齐校验 | 通过 |
| DEX依赖检查 | 未包含DCloud运行时或WebView引用 |
| APK与源码包签名秘密扫描 | 不含私钥文件或生成的签名密码 |
| 一键构建脚本离线复用缓存 | 通过，原签名保留，APK已归档 |

保留警告包括固定AGP版本提示、为用户要求的任意局域网/IP HTTP地址保留明文兼容、中文动态文案的国际化提示。音频路由清理、固定周期定时器、凭据清理和设备备份边界的警告已修复；未通过禁用TLS或关闭Lint解决问题。首次构建中断的Google检查工具依赖已从官方仓库下载并校验，最终完整检查通过。

## 未执行

尚未安装到真实Android设备，也未完成真实麦克风、回声/蓝牙/听筒、跨网络通话、系统日历读写/权限撤销及锁屏后台通知验收。JVM测试、编译、签名与DEX检查不能替代这些设备测试；未发起真实模型或语音供应商调用。

本轮未修改正式Go配置、正式数据库或运行中的容器。当前后端可继续使用，原生App安装后在连接页设置可达地址与首次访问令牌即可。
