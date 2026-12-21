# HTTPS 与设备接入引导

项目提供设备接入流程：打开安全访问页 → 直接下载或扫码下载证书 → 系统确认信任 → 单独检查 HTTPS → 进入聊天。证书由网关自动签发，后端提供公开证书、iOS 描述文件和二维码；用户无需执行证书生成或导出命令。

PC 网页收音需要可信的 HTTPS 或本机安全上下文。原生 Android 和鸿蒙客户端使用系统麦克风权限，连接 HTTPS 服务时还要验证证书。

## 用户入口

- PC 的语音通话窗口检测到非安全页面时，直接显示手机扫码入口与“设置安全访问”。
- PC 网页可打开 `/setup/voice` 设置 HTTPS；Android 原生客户端连接后端根地址。
- 引导页为 `/setup/voice`，无需预先登录；其中只包含公开的接入信息，不包含聊天内容、个人令牌或模型密钥。
- Android 直接下载 CA 根证书；iPhone/iPad 下载包含同一根证书的 `.mobileconfig` 描述文件，并显示平台专属信任步骤。
- 系统需要用户本人确认安装与信任。网页不能静默写入手机的系统信任库；扫码负责打开正确入口，不冒充已经完成安装。
- 网关未启动、证书无效或入口仍为 localhost 时，页面显示实际状态，不显示虚假的可安装状态。

引导页提供独立的 HTTPS 连接检查，以及在受信任 HTTPS 或安全本机回环地址下可用的 PC 浏览器麦克风检查，不调用模型服务。服务器本机使用 `http://localhost:端口`、`http://127.0.0.1:端口` 或 `http://[::1]:端口` 无需安装证书；仍需浏览器判定为安全上下文并允许麦克风。局域网 HTTP 禁止录音，上传已有录音转写继续保留。证书“就绪”表示公开根证书可读取，不代表 TLS 握手或设备信任已通过；必须另外检查 HTTPS 连接。手机使用 localhost 只能访问手机自身，不能替代服务器 IP。

## 使用配置文件部署局域网 HTTPS

下面以源码部署的 `https` 服务为例。使用管理后台发布配置时，请看[在后台管理网关](gateway.md#在后台管理网关)。

复制 `.env.example` 后，按实际环境配置数据库密码、个人访问令牌和访问地址。例如局域网部署：

```dotenv
COMPOSE_PROFILES=https
PARTNER_HTTP_BIND_ADDRESS=192.168.1.10
PARTNER_HTTPS_HOST=192.168.1.10
PARTNER_HTTPS_PORT=8443
```

`192.168.1.10` 是示例，需要替换为服务器实际 IP。然后按普通部署命令启动：

**Bash / Zsh · Fish**

```sh
docker compose up -d --build
```

从源码部署并复制 `.env.example` 时默认启用 `https`。已有其他 profile 时，在 `COMPOSE_PROFILES` 里用逗号追加 `https`。若已经通过其他反向代理提供域名 HTTPS，可将此值留空。

容器启动后，Caddy 自动生成并续期证书；`partner-caddy-data` 卷持久化 CA 和私钥。同一部署重建应用或更新镜像时沿用该卷，手机无需重复安装根证书。更换 CA、删除该卷或迁移时丢失该卷，才需要重新建立设备信任。

修改 Caddyfile 或证书分发配置后，可执行 `docker compose up -d --build https` 更新网关。沿用同一持久化卷可以保留 CA。

网关也支持直接配置 `.env` 和挂载自定义 Caddyfile，另提供外部 Caddy/Nginx 示例，见 [网关配置](gateway.md)。内置 Caddy 为不发送 SNI 的 IP 客户端配置 `default_sni`，不依赖浏览器额外发送服务器名。

用户从普通 HTTP 网页点击安全访问引导，完成信任后打开 `https://服务器IP:8443/`。HTTPS 来源需要重新登录；如移动端连接设置仍指向旧 HTTP 根地址，应切换为 HTTPS 地址。

## 管理后台与文件配置

在「管理后台 → 访问与网关」展开「外部网关与设备引导」，按部署方式选择「访问方案」。

- 自动使用部署配置：读取内置 HTTPS 网关的默认入口。
- 局域网证书与扫码引导：使用本地 CA，自动提供证书安装流程。
- 已有受信任域名 HTTPS：直接引导进入域名入口，无需安装本地根证书。
- 关闭引导：关闭本部署的证书安装引导。

配置保存在 YAML，服务重启后使用。也可以直接配置：

```yaml
server:
  access:
    mode: local_ca
    https_url: https://partner.lan.example:8443
    certificate_url: http://https:8080/root.crt
```

`mode` 支持 `auto`、`local_ca`、`public_https`、`disabled`。内置 Compose 部署可将两个 URL 留空，自动使用网关部署值。环境覆盖为 `PARTNER_ACCESS_MODE`、`PARTNER_PUBLIC_URL` 和 `PARTNER_CERTIFICATE_URL`；后台显示覆盖状态。

`certificate_url` 是后端读取公开根证书的内部地址，不会返回给普通用户。内置网关只在容器网络提供该端口，Go 服务不挂载含有 CA 私钥的 Caddy 数据卷。下载接口只接受有效、未过期、自签名的公开 CA 根证书；拒绝私钥、混合内容、过大响应和跳转。

管理后台设置控制应用的设备引导。变更证书主机名时，还需同步网关的 `PARTNER_HTTPS_HOST` 或外部反向代理与 DNS 配置；网页不直接管理宿主机 Docker 权限。

## 设备与证书要求

| 方案 | 设备端要求 | 适用情况 |
| --- | --- | --- |
| 域名 + 受信任 HTTPS 证书 | 无需安装本地 CA；录音时按需授权 | 域名可通过局域网 DNS 指向内网 IP |
| 内置本地 CA + 网页/扫码引导 | 每台设备首次确认安装与信任 | 没有域名、不希望依赖外部服务的局域网部署 |
| 原生 Android 客户端 | 系统录音权限与正确的网络信任配置 | 使用安装包；收音不依赖浏览器 AudioWorklet |
| HTTP localhost / 127.0.0.1 / [::1] | 无需证书，需安全上下文、麦克风授权和音频 API | 仅适用于浏览器与服务在同一台电脑上的情况 |

域名证书可以通过 ACME DNS-01 验证申请，使聊天服务继续仅在局域网提供。域名注册、DNS 配置和证书签发由部署者管理。应用中选择 `public_https` 并填写受信任 HTTPS 根地址后，页面不再提供本地 CA 安装步骤。WebRTC、PWA 或改用其他云端语音模型，仍不能绕过浏览器对网页麦克风的安全上下文要求。

## 公共接入接口

| 路径 | 内容 |
| --- | --- |
| `/setup/voice` | 独立的设备引导页，支持手机与 PC |
| `/api/access/setup` | 入口、状态、公开证书指纹和二维码地址 |
| `/api/access/certificate` | DER 格式公开根证书 |
| `/api/access/ios-profile` | 包含同一证书的 iOS 描述文件 |
| `/api/access/qr?target=setup` | 手机设置页二维码 |
| `/api/access/qr?target=https` | 当前部署的 HTTPS 入口二维码 |
| `/api/access/check` | 无凭据的 HTTPS 可达性检查 |

二维码在当前部署中生成，不使用外部二维码服务，也不携带个人令牌。业务 API 仍使用原有认证。下载接口不允许用户指定任意来源 URL，证书状态有短期缓存，CA 失效后不会继续提供有效状态。

## 验收边界

服务端测试覆盖公开引导与业务认证隔离、证书校验、描述文件内容、二维码生成、未就绪状态和域名模式。界面构建与服务端自动化不能代替 Android/iOS/鸿蒙的真实系统安装与信任操作；不同系统和浏览器的用户 CA 支持仍需设备验收。

参考：[Caddy 本地 HTTPS](https://caddyserver.com/docs/automatic-https#local-https)、[Caddy DNS 验证](https://caddyserver.com/docs/automatic-https#dns-challenge)、[Apple 手动证书信任](https://support.apple.com/en-us/102390)、[浏览器安全上下文](https://developer.mozilla.org/en-US/docs/Web/Security/Defenses/Secure_Contexts)。
