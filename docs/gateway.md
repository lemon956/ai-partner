# 网关配置

先选一种接入方式。如果只是想让另一台设备连接栖伴，也可以先看[局域网访问](deployment.md#局域网访问)。

| 需求 | 入口 | 默认端口 |
| --- | --- | --- |
| 在后台预览和发布网关配置 | Compose 的 `gateway` 服务 | HTTP 8080，HTTPS 9443 |
| 用配置文件提供局域网 HTTPS | Compose 的 `https` 服务 | HTTPS 8443 |
| 使用已经部署的 Caddy 或 Nginx | [外部域名网关](#使用外部域名网关) | 由外部网关决定 |

## 在后台管理网关

首次启动在部署目录执行。默认只监听本机。如果要让局域网设备访问，先在 `.env` 中把 `PARTNER_GATEWAY_BIND_ADDRESS` 设为服务器的局域网 IP。

**Bash / Zsh · Fish**

```sh
docker compose --profile gateway up -d partner gateway
```

1. 打开「管理后台 → 访问与网关」，确认显示「网关已连接」。
2. 选择「HTTP 网关」「局域网 HTTPS」或「公网 HTTPS」。填写域名或 IP，省略协议和端口。公网域名需指向服务器，并让公网 80 和 443 端口的流量到达网关。
3. 点「预览配置」，核对地址和端口。保存本页后点「发布到网关」。需要修改宿主机端口时，先调整 `.env` 里的 `PARTNER_GATEWAY_HTTP_PORT` 和 `PARTNER_GATEWAY_HTTPS_PORT`，再执行上面的命令更新端口映射。
4. 从实际使用的设备打开发布后的入口。选择局域网 HTTPS 时，按[证书引导](lan-https.md)完成信任和连接检查。

「发布到网关」只更新 `gateway` 服务。下面的 `https` 服务使用独立的配置文件和数据卷。

## 内置局域网 HTTPS

在项目根目录 `.env` 配置实际服务器地址（示例 IP 需替换）：

```dotenv
COMPOSE_PROFILES=https
PARTNER_HTTP_BIND_ADDRESS=192.168.1.10
PARTNER_HTTPS_BIND_ADDRESS=192.168.1.10
PARTNER_HTTPS_HOST=192.168.1.10
PARTNER_HTTPS_PORT=8443
PARTNER_GATEWAY_UPSTREAM=partner:8000
```

| 配置项 | 含义 / 默认值 |
| --- | --- |
| `COMPOSE_PROFILES` | `https` 启用内置网关；已有外部网关时可留空 |
| `PARTNER_HTTPS_BIND_ADDRESS` | 宿主机 HTTPS 绑定地址；默认跟随 `PARTNER_HTTP_BIND_ADDRESS`，再默认 `127.0.0.1` |
| `PARTNER_HTTPS_HOST` | 用户在地址栏输入的单个主机名或 IP；不含协议、端口或路径，默认 `localhost` |
| `PARTNER_HTTPS_PORT` | 宿主机 HTTPS 端口，默认 `8443` |
| `PARTNER_GATEWAY_UPSTREAM` | 网关容器可访问的后端，默认 `partner:8000`；容器中的 `127.0.0.1` 不是宿主机 |
| `PARTNER_CADDY_IMAGE` | 网关基础镜像，默认官方 `caddy:2.11.9-alpine` |
| `PARTNER_CADDYFILE` | 自定义文件的宿主机路径，配合下述 Compose 附加文件使用；单独设置不会启用挂载 |

启动 / 更新：

**Bash / Zsh · Fish**

```sh
docker compose up -d --build
docker compose logs --tail=100 https
```

修改 `.env` 后用 `up -d` 更新容器环境；`restart` 不更新环境变量。应用也需要新的入口地址，因此更改主机名或端口后应更新应用和网关。

默认配置见 [Caddyfile](../deploy/https/Caddyfile)。其中 `default_sni` 使用同一个 `PARTNER_HTTPS_HOST`，为没有发送 SNI 的 IP 连接选择正确证书；它不会关闭证书校验。[Caddy 官方配置说明](https://caddyserver.com/docs/caddyfile/options#default-sni)。

`partner-caddy-data` 卷保存 CA，更新容器继续使用该卷，客户端无需重新安装同一 CA。公开证书由容器网络 `http://https:8080/root.crt` 分发；8080 不发布到宿主机，Go 应用不挂载私钥卷。

## 直接挂载自定义 Caddyfile

复制默认配置作为自己的文件，保留现有证书分发 import，然后编辑监听策略、转发规则或访问日志：

**Bash / Zsh · Fish**

```sh
cp deploy/https/Caddyfile deploy/https/Caddyfile.local
```

在 `.env` 设置：

```dotenv
PARTNER_CADDYFILE=./deploy/https/Caddyfile.local
```

使用提供的 [Compose 附加文件](../deploy/https/compose.custom.example.yaml)：

**Bash / Zsh · Fish**

```sh
docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml --profile https up -d --build
```

附加文件只读挂载主 Caddyfile，保留原数据卷与镜像内的 `bootstrap.caddy`。路径相对于根 `compose.yaml`，也可填写绝对路径；不存在的文件会报错，不会自动创建空目录。

每次直接修改挂载文件后，先校验再重启网关读取新内容。内置网关关闭了 Caddy 管理 API，使用重启生效：

**Bash / Zsh**

```bash
docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml exec https caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile &&
    docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml restart https
```

**Fish**

```fish
docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml exec https caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
and docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml restart https
```

后续维护均需带同一组 `-f` 参数。若同时修改环境变量或镜像，使用同一组参数执行 `up -d --build --force-recreate https`。仅重建容器不删除 CA 卷。

## 使用外部域名网关

应用 `.env` 示例：

```dotenv
COMPOSE_PROFILES=
PARTNER_HTTP_BIND_ADDRESS=127.0.0.1
PARTNER_ACCESS_MODE=public_https
PARTNER_PUBLIC_URL=https://partner.example.com
```

将示例域名换为自己的真实域名，按实际 DNS 和证书方案部署网关，然后执行 `docker compose up -d --build partner` 更新应用。由内置网关切换过来时，可执行 `docker compose --profile https stop https` 停止原网关，保留证书卷。

也可取消上述 `PARTNER_ACCESS_MODE` 和 `PARTNER_PUBLIC_URL` 环境覆盖，在「管理后台 → 访问与网关 → 外部网关与设备引导」选择「已有受信任域名 HTTPS」，保存地址并按提示重启。外部网关和 DNS 的地址仍需同步配置。

提供两种宿主机网关示例：

- [外部 Caddy](../deploy/https/Caddyfile.external.example)：代理至同机 `127.0.0.1:8000`，自动处理 WebSocket，关闭 SSE 缓冲；示例默认按公网 ACME 验证条件签发证书。仅内网域名需自行配置 DNS-01 或既有证书。
- [外部 Nginx](../deploy/https/nginx.external.example.conf)：放在 `http {}` 上下文，替换域名和已有证书路径；包含 WebSocket Upgrade、原始 Host、`X-Forwarded-Proto`、SSE 不缓冲和长连接超时。证书申请和续期由部署者管理。

两份外部示例假设网关运行在宿主机。若网关也在容器中，将上游改为同一容器网络中的 `partner:8000`。浏览器页面、API、SSE、WebSocket 共用同一 HTTPS 来源；应用保留原有访问令牌认证。

使用外部示例前先替换域名、证书及上游信息，并执行 `caddy validate --config 你的配置文件 --adapter caddyfile` 或 `sudo nginx -t`；校验成功后再更新对应网关。内置本地 CA 示例不需要自行填入证书路径。

## 验证

1. 打开 HTTP `/setup/voice`，确认入口与公开证书信息。证书可下载只说明 CA 分发可用。
2. 设备完成系统信任后，在页面点击“检查 HTTPS 连接”，再直接打开 HTTPS 聊天页。
3. IP 部署需验证普通浏览器和无 SNI 的 TLS 客户端，不能只使用带 `-servername` 的测试。
4. 更新网关容器后核对根证书 SHA-256 不变；公开证书分发接口之外的文件路径应为 404。

HTTPS 不会开启移动网页当前禁用的实时通话。服务器本机可通过安全上下文中的 HTTP localhost / 127.0.0.1 / [::1] 免证书录音；局域网 HTTP 禁用收音，保留上传已有录音。PC 通话还需麦克风/AudioWorklet、已配置的语音模型与有效服务密钥；跨设备访问应使用受信任 HTTPS。
