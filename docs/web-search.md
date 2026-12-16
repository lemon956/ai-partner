# 配置联网搜索

## 不填 API Key 的首次使用

使用 Docker 部署并且没有现成浏览器时，先在安装目录启动可选的无头浏览器。

```sh
docker compose --profile browser up -d browser
```

打开「管理后台 → 工具与通知 → 联网与浏览器」。

1. 勾选「允许联网」。在页底确认已勾选「允许助手在聊天中使用工具」。
2. 「搜索策略」选择「自动选择」或「仅浏览器」。选好搜索引擎和运行环境，保存后点「检查浏览器」。

![联网与浏览器，① 允许联网，② 选择搜索策略](images/setup/search.png)

如需使用 Tavily 等服务，在本页添加搜索服务、填入密钥，确认搜索顺序后保存。避免再选「仅浏览器」。

## 在对话中核对来源

在「功能模型 → 辅助任务」检查工具调用规划，可使用日常对话模型。试着问“查一下 Go 的官方网站并附上来源”，再问“刚才用什么搜的？” 也可以在[链路追踪](agent-tracing.md)核对实际渠道。搜索与模型调用可能计费。

[查看搜索与网页读取原理](search-principles.md)

## 部署浏览器

直接运行 Go 时可以复用服务主机上可执行的 Chrome、Chromium、Edge 或 headless-shell。每次任务使用临时会话，不读取个人登录状态。运行时无需 Node.js 或 Playwright MCP。

Docker 部署建议在项目的 `.env` 中把 `browser` 追加到已有的 `COMPOSE_PROFILES`。例如已使用 HTTPS 时保留原配置并写成 `COMPOSE_PROFILES=https,browser`。保存后在安装目录执行启动命令。

```fish
docker compose up -d
```

新版本主服务已更新时，可单独执行 `sudo docker compose --profile browser up -d browser`。容器通过内部网络与后端通信，不发布 9222 端口，不挂载配置或个人目录。无头浏览器镜像独立下载，默认使用固定摘要的 [chromedp/headless-shell](https://github.com/chromedp/docker-headless-shell)，可用 `PARTNER_BROWSER_IMAGE` 指定本地兼容镜像。只使用搜索 API 和 HTTP 正文提取时无需该容器。

已有 PostgreSQL 和离线构建目录的部署，可只更新主服务并启动浏览器。离线目录只包含栖伴应用，完全离线的机器需提前导入匹配平台的镜像。

```fish
sudo docker compose -f compose.yaml -f deploy/compose.offline.yaml --profile browser up -d --build --no-deps partner browser
```

自动检测依次检查 `PARTNER_BROWSER_CDP_URL`、本机可执行文件和 Compose 指定的 `PARTNER_BROWSER_DOCKER_URL`，使用首先找到的配置。Docker 中的本机指容器内部。要使用专用远程 Chromium，选择「远程 CDP」并填写 HTTP(S) 调试根地址或 WS(S) 的 `/devtools/browser/…` 地址。请只连接自己控制的专用实例，不要公开调试端口。原有 [Playwright MCP](mcp-presets.md) 可以独立保留，两者不需要同时安装。

## sing-box 与 Fake-IP

若代理将域名解析到合成地址，可先换用能返回真实公网地址的搜索引擎，或在本机代理里为需要读取的域名使用正常 DNS。若已确认部署网络由可信 sing-box 接管 `198.18.0.0/15`，还可在 `.env` 显式设置 `PARTNER_WEB_ALLOW_FAKE_IP=1` 并重新创建后端容器。此选项默认关闭，仅用于 HTTPS 域名的合成解析结果，不允许直接访问该范围内的 IP 地址。不要在未接管这段地址的网络中开启。

## 配置文件

下面的字段位于 `settings.tools` 下。修改时请保留原有地图、通知、密钥引用等其他配置。

```yaml
enabled: true
search:
  enabled: true
  strategy: auto
  engine: bing
  browser: auto
  read_mode: auto
  disable_fallback: false
  interactions: false
  provider: searxng
  base_url: ""
  api_key_env: ""
  max_results: 5
```

完整选项见[示例文件](../config/partner.example.yaml)。修改文件后在管理后台重载。修改 Compose 环境变量时需要重新创建对应服务。
