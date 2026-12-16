# 网关配置与服务器访问

管理后台“访问与网关”支持配置并发布专用 Caddy 网关：HTTP 转发、局域网本地证书 HTTPS、公网域名 HTTPS。服务地址仍可直接使用后端 IP:8000。首次网关容器启动、端口发布和 DNS 由部署环境完成；已启动网关的规则可以在网页修改。

## 首次启用

在项目根目录执行：

**Bash / Zsh · Fish**

```sh
sudo docker compose --profile gateway up -d --build partner gateway
```

网关初始为 HTTP 转发。默认对外 HTTP 8080、HTTPS 9443，绑定地址继承 PARTNER_HTTP_BIND_ADDRESS；也可在 .env 配置：

```dotenv
PARTNER_GATEWAY_BIND_ADDRESS=0.0.0.0
PARTNER_GATEWAY_HTTP_PORT=80
PARTNER_GATEWAY_HTTPS_PORT=443
```

保留已有数据库密码和访问令牌。修改映射后重新执行启动命令，后台显示当前映射；网页中的端口与映射不一致时不能发布。防火墙、云安全组和 DNS 需要在服务器／云平台设置。

## 网页操作

1. 进入“访问与网关”，选择 HTTP、局域网 HTTPS 或公网 HTTPS。
2. 填写域名或 IP、转发目标（内置部署为 partner:8000）与对外端口。HTTP 主机可留空匹配全部主机；公网证书模式需要域名。
3. 点击本页保存，再点击“发布到网关”。保存只写入应用配置，发布才改变 Caddy 规则。无需重建应用即可更新规则。
4. 打开实际入口验证。公网证书签发还取决于 DNS 和公网证书验证流量；局域网证书仍需设备手动信任。发布成功不等于外部入口与证书已验证。

预览和导出部署包可在保存前使用；ZIP 包含 Caddyfile、gateway.env 和说明，不含密钥。导出的 Caddyfile 面向专用网关，不应覆盖承载其他网站的共用 Caddy。

## 配置文件方式

合并到已有配置文件，保留其他字段：

```yaml
server:
  gateway:
    mode: public_https
    host: your-domain.example
    upstream: partner:8000
    http_port: 80
    https_port: 443
    redirect_http: true
  access:
    mode: auto
    https_url: ""
    certificate_url: ""
```

部署环境若固定了 PARTNER_ACCESS_MODE、PARTNER_PUBLIC_URL 或 PARTNER_CERTIFICATE_URL，需要先解除覆盖，才能让托管网关同步设备入口。重载文件后在网页发布。公网域名需替换为自己的真实域名，并匹配部署的对外端口。

已有外部 Caddy/Nginx 的部署，可展开“外部网关与设备引导”登记入口，沿用原有配置方式。原先 https profile 的本地 CA 服务继续独立使用。

## 发布、恢复与边界

应用只连接部署环境指定的 PARTNER_GATEWAY_ADMIN_URL，网页不能指定控制接口地址。内置部署使用专用 gateway-control 容器网络；仅发布业务端口，不发布管理端口 2019 和证书分发内网端口 8080。应用不持有 Docker socket 或主机管理权限。

发布带配置版本校验，Caddy 校验并加载新配置。失败时请求恢复旧配置；若恢复也无法确认，页面明确提示检查实际状态。发布记录写入受保护文件 partner.yaml.gateway.json，设备引导使用最近成功发布的入口，未发布草稿不会替换实际入口。网关通过持久卷和 --resume 恢复发布配置；备份应保留应用配置卷及网关配置、证书卷。

HTTP 跳转到 HTTPS 后，最终页面是 HTTPS；最终仍为远程 HTTP 时，浏览器麦克风、AudioWorklet 和 Web Push 的安全上下文限制仍存在。原移动网页已退役，原生 Android 保留原生音频链路。

依据：[Caddy 配置 API](https://caddyserver.com/docs/api)、[Caddy 启动与恢复](https://caddyserver.com/docs/command-line)、[浏览器安全上下文](https://developer.mozilla.org/en-US/docs/Web/Security/Defenses/Secure_Contexts)。
