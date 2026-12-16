# HTTP 网页禁止录音 · 2026-12-01

> 历史记录：2026-12-03 已按用户要求放行安全上下文中的本机回环 HTTP；局域网 HTTP 仍禁止录音。最新实现和验证见[本机录音例外报告](web-loopback-upload-report-20261203.md)，下文保留旧规则与当时证据。

当前产品规则：**浏览器只在受信任的 HTTPS 下开放麦克风录音；HTTP（包括 localhost）统一禁用。** 原生 App 继续使用系统录音与权限机制。移动网页实时通话仍按此前决定保持关闭。

## 行为

- PC 和移动网页的 HTTP 消息录音按钮置灰，并显示禁止原因。
- PC HTTP 通话入口、通话启动及底层收音均受限制；请求在调用麦克风前被拦截。
- 引导页在 HTTP 下禁用“检查麦克风”，包括被浏览器视为安全上下文的 localhost。
- 上传已有录音、转写以及单条语音播放保留；它们仍取决于对应模型、密钥和浏览器播放支持。
- HTTPS 下继续检查实际麦克风 API 和权限。HTTPS 不会开启移动网页主动禁用的实时通话。

网页策略集中在 [recording-policy.ts](../../shared/voice/recording-policy.ts)，PC 与移动网页共用；原生条件编译不包含该网页策略。

## 验证结果

| 用例 | 结果 |
| --- | --- |
| HTTP localhost 即使 isSecureContext=true 也禁止录音 | 通过；手工录音与实时收音均在请求权限前拦截 |
| 手工 Web 录音被拒时 getUserMedia 调用次数 | 通过，0 次 |
| 可信 HTTPS 下继续检查 API 支持，录音取消后释放迟到权限 | 通过 |
| PC HTTP 录音 / 通话入口 | 浏览器中均 disabled |
| PC HTTP 上传录音入口 | 浏览器中 enabled |
| 移动 HTTP 录音 / 上传入口 | 录音 disabled=true，上传入口无 disabled；原因文字可见 |
| HTTP 引导页麦克风检查 | 浏览器中 disabled |
| 移动与共享语音测试 | 43 项通过 |
| PC TypeScript / Vite 构建 | 通过 |
| 移动 Web 构建 | 通过，uni-app x 编译器 5.34.2026102821.2458 |
| Go TestAccess 系列 | 通过 |
| Android/iOS/HarmonyOS 条件预处理 | 网页策略被移除，原生录音调用保留；不代表签名安装包或真机验收 |

浏览器回归环境为仅本机访问的静态产物与合成 API，配置了可用的 STT 能力以排除“模型未配置”造成按钮禁用。没有请求真实模型、上传文件或操作正式数据。页面证据见 [PC](evidence/http-recording-20261201/pc-http.txt)、[移动入口属性](evidence/http-recording-20261201/mobile-controls.json)、[引导](evidence/http-recording-20261201/guide-http.txt)、[原生预处理](evidence/http-recording-20261201/native-preprocess.json)。预览服务已停止。

这些是代码和构建产物的验证，现有 Docker 实例需重新构建后生效：

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build
```

![PC HTTP 录音禁用及提示](evidence/http-recording-20261201/pc-http.jpg)
