# 本地与外部 MCP 工具

进入「管理后台 → 工具与通知 → MCP 工具」。本地工具默认关闭，按需勾选，打开「允许助手在聊天中使用工具」后保存。确保「功能模型 → 辅助任务 → 工具调用规划」有可用模型。聊天规划和回答仍可能消耗模型额度。

| 本地工具 | 可授权的操作 | 运行条件 |
| --- | --- | --- |
| 计算器 | `calculate`，小数、括号和四则运算 | Go 进程内完成，浮点运算 |
| 时区与日期 | `convert_time`，`days_between`，可分别勾选 | Go 进程内完成，支持 IANA 时区与夏令时 |
| [Playwright](https://github.com/microsoft/playwright-mcp) | `browser_navigate`，打开公开网页并读取页面快照 | 部署机器上运行浏览器，需要能访问目标网站 |

以上工具都无需外部平台账号或密钥。保存后可以点击「检查连接」，该操作只查询工具目录。验证实际执行时，可以在聊天里分别发送“帮我用计算器算 (12.5+3)×2”“北京时间 2026 年 7 月 1 日 20 点在巴黎是几点”“打开 https://example.com 告诉我标题”。

原生[浏览器搜索与网页正文提取](web-search.md)独立于 Playwright MCP。仅使用原生搜索时，无需启用下面的浏览器服务。

## 启动 Playwright

在有 `compose.yaml` 的项目目录执行以下命令，启动服务及独立浏览器容器。

**Bash / Zsh · Fish**

```sh
docker compose --profile playwright up -d
```

默认部署不会下载或启动浏览器。已经升级到新版服务时，可单独执行 `sudo docker compose --profile playwright up -d playwright`。浏览器运行在单独容器，未发布端口，不挂载用户目录，后端通过 `http://playwright:8931/mcp` 访问。首次启动需能拉取 Microsoft 镜像，可用 `PARTNER_PLAYWRIGHT_IMAGE` 指定预先准备好的兼容镜像。

直接运行 Go 服务时，在部署主机安装 Chrome 和 Node.js 20 或以上版本，执行 `npm install -g @playwright/mcp@0.0.87`，并确保服务进程可从 PATH 找到 `playwright-mcp`。栖伴通过 stdio 启动临时进程。已有独立的 Playwright MCP 实例时，可在后端进程设置 `PARTNER_PLAYWRIGHT_MCP_URL` 指向受控的 Streamable HTTP 地址。此环境变量优先于本机命令。

每次读取在同一临时会话内依次执行导航和 `browser_snapshot`，最多返回 9000 个字符。助手无法通过这个内置连接操作个人 Chrome 登录状态、填写表单或运行任意脚本。网页内容可能进入规划或对话模型，请避免在链接中包含敏感信息。

初始地址仅接受公开 HTTP(S) 网址，端口限 80、443。初始地址校验无法完全约束网页重定向和子资源访问。官方容器默认以 `--no-sandbox` 运行 Chromium。访问不可信站点时，建议使用独立主机和出站网络策略，限制浏览器接触内网资源。参见 [Playwright 容器部署说明](https://playwright.dev/docs/docker)。

## 配置文件示例

把需要的条目合并到现有 `settings.tools.mcp`，保留已有的其他工具和连接。直接编辑文件后重启后端。

```yaml
settings:
  tools:
    enabled: true
    mcp:
      - id: calculator
        url: builtin://calculator
        enabled: true
        allowed_tools: [calculate]
      - id: time
        url: builtin://time
        enabled: true
        allowed_tools: [convert_time, days_between]
      - id: playwright
        url: builtin://playwright
        enabled: true
        allowed_tools: [browser_navigate]
```

## 第三方服务与自定义连接

保留 [Context7](https://github.com/upstash/context7) 文档查询、[GitHub](https://github.com/github/github-mcp-server/blob/main/docs/remote-server.md) 只读查询和自定义 Streamable HTTP 连接。旧版已添加的 Playwright HTTP 地址继续作为外部连接使用。托管服务的认证、额度与费用由供应商决定。

1. 展开「第三方服务与开源项目」，添加预设，或直接添加外部连接。填写后端可以访问的服务地址，按需提供 Bearer 令牌。
2. 保存后点击「读取工具列表」。新外部连接默认关闭、允许列表为空，可以保持关闭进行发现。
3. 勾选允许的操作并启用连接，再次保存。每个连接最多允许 50 项，本地和外部连接合计最多 10 个。

`POST /api/admin/mcp/discover` 仅发现已保存的连接，地址或密钥引用不一致时返回 409。每次最多展示 200 项，最多等待 30 秒。发现不会执行工具、改变允许列表或自动开启连接。
