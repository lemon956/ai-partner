# 访问与网关

**Docker Compose 部署后无需另装 Nginx。** 按[快速开始](quickstart.md)部署后，本机可以直接打开 <http://127.0.0.1:8000/>。需要从其他设备访问时，按下方场景选择入口。

- [**同一个局域网** 手机和电脑在家中连接，使用本地证书](#局域网访问)
- [**只有公网 IP** 从自己的电脑通过 SSH 安全访问](#只有公网-ip)
- [**公网域名 HTTPS** 购买域名、配置 DNS，启用内置 Caddy](#公网域名-https)
- [**已有反向代理** 继续使用自己的 Caddy 或 Nginx](#使用外部域名网关)

## 在后台管理网关

快速开始中的 `docker compose up -d` 默认只启动应用和数据库。内置 Caddy 网关需要单独启用。首次在服务器的部署目录设置 `.env` 并启动网关，后续在[管理后台 → 服务管理 → 访问与网关](gateway-admin.md)配置域名和转发规则。

**先按下方场景配置地址和端口。** 首次启动或修改端口后，在原部署目录运行这组命令。镜像版和源码版通用，沿用原项目名、Compose 文件及数据卷。只执行 `restart` 不会更新端口映射。

**Bash / Zsh · Fish**

```sh
docker compose --profile gateway config --quiet
docker compose --profile gateway up -d partner gateway
docker compose --profile gateway ps
```

| Compose 服务 | 默认端口 | 谁负责更新 |
| --- | --- | --- |
| `gateway` | HTTP 8080，HTTPS 9443 | 管理后台保存并发布 |
| `https` | HTTPS 8443 | [配置文件与 Caddyfile](#内置局域网-https) |

两套服务的证书卷相互独立，通常选一套即可。源码版 `.env.example` 预设了 `COMPOSE_PROFILES=https`。新装想用后台管理，可改为 `gateway`，其他已使用的服务名用逗号保留。已有 `https` 服务和受信任的证书时，可以继续使用原入口。

## 局域网访问

假设部署电脑的局域网地址是 `192.168.1.10`。请换成实际 IP，并确认手机和电脑能互相访问。

**只有 IP 地址** 时，直接按[配置文件方案](lan-https.md#使用配置文件部署局域网-https)启动 `https`，使用 `https://192.168.1.10:8443`。它兼容连接 IP 时不发送服务器名的客户端。无需执行下面的步骤。

**希望在后台管理** 时，先在路由器或局域网 DNS 中将一个主机名（如 `partner.home.arpa`）指向 `192.168.1.10`，确保每台设备都能解析。这里的主机名需要自己设置。

1. 在原 `.env` 中合并以下设置。应用端口 8000 只供本机使用，局域网设备通过网关访问。

```dotenv
PARTNER_HTTP_BIND_ADDRESS=127.0.0.1
PARTNER_GATEWAY_BIND_ADDRESS=192.168.1.10
PARTNER_GATEWAY_HTTP_PORT=8080
PARTNER_GATEWAY_HTTPS_PORT=9443
```

2. [启动网关](#在后台管理网关)，只允许受信任的局域网设备访问 TCP 8080 和 9443。打开本机的 [管理后台](http://127.0.0.1:8000/admin/)，选「局域网 HTTPS」，填 `partner.home.arpa`，首次取消「HTTP 自动跳转 HTTPS」。按[图解保存并发布](gateway-admin.md#3-预览保存发布)。
3. 在目标设备打开 `http://partner.home.arpa:8080/setup/voice`，按[证书引导](lan-https.md#用户入口)核对并信任证书。这个地址仅用于引导，登录请走 HTTPS。
4. 点击「检查 HTTPS 连接」，通过后打开 `https://partner.home.arpa:9443`。所有设备完成信任后，可开启自动跳转并重新发布。新设备仍需要一个可用的证书安装入口。

只想在可信局域网排查连通性时，可以先选「HTTP 网关」，检查 `http://192.168.1.10:8080/api/health`。HTTP 流量未加密，不要在公网使用它传输密码、令牌或聊天内容。

## 只有公网 IP

栖伴后台的「公网 HTTPS」要求可验证的域名，不能直接填 IP。只有自己的电脑临时访问时，可用 [SSH 本地端口转发](https://man.openbsd.org/ssh#L)，服务器只需已有的 SSH 入口。

在**自己的电脑**执行，将 `user` 和 `203.0.113.10` 换成 SSH 用户名和服务器公网 IP。示例假设服务器上的应用已绑定 `127.0.0.1:8000`。

**Bash / Zsh · Fish**

```sh
ssh -N -L 127.0.0.1:18000:127.0.0.1:8000 user@203.0.113.10
```

保持终端打开，在这台电脑访问 [聊天页](http://127.0.0.1:18000/) 或 [管理后台](http://127.0.0.1:18000/admin/)。按 Ctrl+C 结束转发。手机上的 `127.0.0.1` 指向手机自身，无法复用电脑的隧道。要给多台设备长期使用，继续看下节。

## 公网域名 HTTPS

下面用 `partner.example.com` 演示。准备一台能接收公网 TCP 80 和 443 流量的服务器。若已有 Nginx 或 Caddy 占用这两个端口，完成解析后直接[复用外部网关](#使用外部域名网关)，跳过第 3、4 步。

**域名与 DNS 官方图文教程**　按实际使用的平台选择。域名注册商和 DNS 服务商可以不同。

| 平台 | 购买域名 | 配置 DNS |
| --- | --- | --- |
| 腾讯云 / DNSPod | [注册单个域名](https://cloud.tencent.com/document/product/242/9595) | [添加 A 记录](https://docs.dnspod.cn/dns/help-a/) |
| 阿里云 | [查询、注册与认证](https://help.aliyun.com/zh/dws/user-guide/how-to-register-a-domain-name) | [添加 A 记录并验证解析](https://help.aliyun.com/zh/dns/beginner-s-guide) |

### 1. 注册域名

已有 `example.com` 的管理权限？直接[添加子域名解析](#2-添加-dns-记录)，无需再买域名。首次购买时，查询可注册的名称，核对首年和续费价格，按平台提示完成付款和验证。

![腾讯云域名注册的查询框、后缀选择和域名购物车](images/setup/domain-register.png)

图源：[腾讯云 · 单个域名注册](https://cloud.tencent.com/document/product/242/9595)

### 2. 添加 DNS 记录

在域名**当前使用的 DNS 服务商**控制台中选择 `example.com`，点击「添加记录」。要使用 `partner.example.com`，主机记录填 `partner`。如果官方示例使用 `www` 或 `@`，请换成 `partner`，保留原网站的记录。

![DNSPod 添加记录，依次填写主机记录、记录类型、线路类型、记录值和 TTL](images/setup/dns-record.png)

图源：[DNSPod · 设置 A 记录](https://docs.dnspod.cn/dns/help-a/)

| 主机记录 | 记录类型 | 线路 | 记录值 | TTL |
| --- | --- | --- | --- | --- |
| `partner` | `A` | 默认 | 服务器公网 IPv4，不带协议和端口 | 保留默认值 |

保存后，将下面的域名换成自己的。直连时，查询结果中的 A 记录应为服务器公网 IPv4。若还配置了 AAAA，确认 IPv6 也能到达同一网关。[错误的 AAAA 记录可能影响签发证书](https://letsencrypt.org/docs/ipv6-support/)。

**Bash / Zsh · Fish**

```sh
nslookup partner.example.com
```

### 3. 映射端口

在服务器的 `.env` 中合并以下设置。首次启动的网关会提供 HTTP 转发，先在云安全组或上游防火墙限制公网入站，待第 4 步发布 HTTPS 规则后再放行。

```dotenv
PARTNER_HTTP_BIND_ADDRESS=127.0.0.1
PARTNER_GATEWAY_BIND_ADDRESS=0.0.0.0
PARTNER_GATEWAY_HTTP_PORT=80
PARTNER_GATEWAY_HTTPS_PORT=443
```

`0.0.0.0` 表示[监听所有 IPv4 网卡](https://docs.docker.com/engine/network/port-publishing/)，不能填入客户端。只需绑定某块网卡时，可改成宿主机上实际存在的地址。云平台映射的公网 IP 可能不在主机网卡上。

[按上面的命令启动网关](#在后台管理网关)。本机通过 `http://127.0.0.1:8000/admin/` 登录，远程部署用[SSH 转发](#只有公网-ip)登录。保留此入口，方便配置有误时修正。

### 4. 发布并验证

1. 在[后台设置](gateway-admin.md)选择「公网 HTTPS」，填 `partner.example.com`，HTTP 端口 `80`、HTTPS 端口 `443`，转发到 `partner:8000`，勾选自动跳转。
2. 预览地址应为 `https://partner.example.com`。点右上角「保存访问与网关」，再点「发布到网关」。
3. 允许公网 TCP 80、443 到达网关。家用路由器需将这两个端口转发到部署电脑的对应端口，并确认运营商提供公网入站能力。保留原来的 SSH 管理入口，不要公开应用 8000、数据库 5432 或 Caddy 管理端口 2019。
4. [Caddy 自动申请和续期证书](https://caddyserver.com/docs/automatic-https)。证书签发需要时间，网络恢复后网关会重试。手机关闭 Wi-Fi，用移动网络打开 `https://partner.example.com/api/health`，确认浏览器信任证书且响应里有 `"status":"ok"`。

> 默认转发覆盖整个站点，包含 `/admin/`。请使用独立的管理员密码。若只允许内网管理，可用自己的反向代理限制 `/admin/` 和 `/api/admin/`，并保留本机或 SSH 登录方式。

## 验证

| 看到的现象 | 检查方法 |
| --- | --- |
| 「网关待连接」或发布按钮变灰 | 查看[后台提示和处理方法](gateway-admin.md#发布按钮不可用) |
| 本机正常，手机超时 | 检查监听地址、同网段设备隔离、防火墙和端口转发。公网域名用移动网络测试 |
| 证书不受信任 | 公网查 DNS、80/443 和网关日志。局域网核对访问地址与证书、设备信任，避免直接跳过校验 |
| 证书还没装就跳到 HTTPS | 暂时取消自动跳转并再次发布，再打开 HTTP 的 `/setup/voice` |
| 返回 502 | 确认应用健康，内置网关的转发目标为 `partner:8000` |
| 能登录但回复不流式或通话断开 | 外部代理检查 SSE 缓冲、WebSocket 升级和超时。移动网页当前不支持实时通话 |

在部署目录检查网关映射、最近日志和应用本机健康状态。示例假设应用绑定 `127.0.0.1:8000`。

**Bash / Zsh · Fish**

```sh
docker compose --profile gateway ps
docker compose --profile gateway logs --tail=100 gateway
curl -fsS http://127.0.0.1:8000/api/health
```

最终在客户端填写服务根地址，不带 `/api/health`、`/admin/` 或 `/setup/voice`。使用个人访问令牌登录，发一条消息确认回复能正常显示。

## 使用外部域名网关

已有 Nginx 或 Caddy 时，在原服务上为栖伴添加一个站点即可。无需启动内置 `gateway` 或 `https`，避免两个代理争用同一地址的 80 和 443 端口。先完成[域名解析](#2-添加-dns-记录)，再选一份宿主机配置示例。

| 已有服务 | 配置文件与操作 |
| --- | --- |
| Caddy | [Caddyfile 示例](../deploy/https/Caddyfile.external.example)。将示例域名改成自己的，合并到现有站点配置。自动申请证书，支持 WebSocket 和流式回复 |
| Nginx | [Nginx 示例](../deploy/https/nginx.external.example.conf)。放在 `http {}` 上下文里，替换域名和证书路径。自行维护证书续期，保留 WebSocket 和 SSE 设置 |

宿主机代理的转发目标是 `127.0.0.1:8000`。若代理运行在容器中，应先将两个服务接入同一个 Docker 网络，再改用 `partner:8000`。保留原始 Host 和 `X-Forwarded-Proto`，让聊天页、后台、API 和 WebSocket 共用同一域名。

用 `caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile` 或 `sudo nginx -t` 校验实际配置，通过后再重载对应服务。已有内置网关占用端口时，确认替代入口和管理通道后停止对应的 `gateway` 或 `https` 服务，并从 `COMPOSE_PROFILES` 移除对应名称，保留其他服务和证书卷。

最后在[后台登记访问地址](gateway-admin.md#登记外部网关)，或在原 `.env` 中设置以下三项并执行 `docker compose up -d partner`。环境变量优先，选一种维护方式即可。

```dotenv
PARTNER_HTTP_BIND_ADDRESS=127.0.0.1
PARTNER_ACCESS_MODE=public_https
PARTNER_PUBLIC_URL=https://partner.example.com
```

## 内置局域网 HTTPS

希望只用配置文件管理证书时，使用独立的 `https` 服务。详见[启动与设备信任步骤](lan-https.md#使用配置文件部署局域网-https)。该服务默认使用 8443，后台的「发布到网关」只控制 `gateway`。

| 配置项 | 作用 |
| --- | --- |
| `PARTNER_HTTPS_HOST` | 客户端使用的单个 IP 或主机名，默认 `localhost`。不带协议、端口或路径 |
| `PARTNER_HTTPS_BIND_ADDRESS` | 宿主机监听地址，依次回退到 `PARTNER_HTTP_BIND_ADDRESS`、`127.0.0.1` |
| `PARTNER_HTTPS_PORT` | 对外 HTTPS 端口，默认 `8443` |
| `PARTNER_GATEWAY_UPSTREAM` | `https` 容器能访问的后端，默认 `partner:8000` |
| `PARTNER_CADDY_IMAGE` | Caddy 基础镜像，版本见 [Compose 文件](../deploy/compose.ghcr.yaml) |
| `PARTNER_CADDYFILE` | 源码版挂载自定义文件时的宿主机路径，需配合下方附加文件 |

通过 IP 访问时，部分客户端握手不发送服务器名。[默认 Caddyfile](../deploy/https/Caddyfile) 使用 [default_sni](https://caddyserver.com/docs/caddyfile/options#default-sni) 选择对应的证书。若局域网 IP 直连在握手阶段失败，可改用此方案，或改为设备能解析到服务器的局域网主机名。

## 直接挂载自定义 Caddyfile

以下命令用于源码仓库的 `https` 服务。先在项目根目录复制默认文件，保留证书分发的 `import`，再按需修改转发和日志。

**Bash / Zsh · Fish**

```sh
cp deploy/https/Caddyfile deploy/https/Caddyfile.local
```

在 `.env` 中指定路径。

```dotenv
PARTNER_CADDYFILE=./deploy/https/Caddyfile.local
```

启动时指定 [Compose 附加文件](../deploy/https/compose.custom.example.yaml)。

**Bash / Zsh · Fish**

```sh
docker compose -f compose.yaml -f deploy/https/compose.custom.example.yaml --profile https up -d --build
```

附加文件只读挂载主 Caddyfile，保留原数据卷与镜像内的 `bootstrap.caddy`。路径相对于根 `compose.yaml`，也可填写绝对路径；不存在的文件会报错，不会自动创建空目录。

这个服务关闭了 Caddy 管理接口。每次修改挂载文件后，先校验，再重启该服务。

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

后续维护均需带同一组 `-f` 参数。若同时修改环境变量或镜像，使用同一组参数执行 `up -d --build --force-recreate partner https`。仅重建容器不删除 CA 卷。
