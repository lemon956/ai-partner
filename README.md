<h1 align="center"><img src="website/assets/leaf.svg" width="32" alt=""> 栖伴 · Partner</h1>

<p align="center"><strong>能记住上次聊到哪儿，也能接起一通电话的个人 AI 伙伴。</strong></p>
<p align="center">简体中文 · <a href="README.en.md">English</a></p>
<p align="center"><a href="https://lemon956.github.io/ai-partner/">官网</a>　·　<a href="https://lemon956.github.io/ai-partner/quickstart.html">安装图解</a>　·　<a href="https://github.com/lemon956/ai-partner/releases/download/android-v0.8.8/partner-android.apk">下载 Android APK</a>　·　<a href="https://lemon956.github.io/ai-partner/harmony-client.html">鸿蒙签名与打包</a></p>

![栖伴 Android 界面预览，从左到右为聊天、实时通话和可编辑的长期记忆。内容使用演示数据。](docs/images/partner-android.png)

> **上周的你**　想慢慢恢复阅读，先从每天两页开始吧。<br>
> **今天的你**　读到第十页了。<br>
> **栖伴**　今天是哪一段让你舍不得合上书了？

栖伴是一套可以部署在自己电脑或服务器上的个人 AI 助手。你可以在电脑上聊一半，出门后用手机继续。上面是一段示例对话，实际回复由你选择的模型、机器人和记忆设置共同决定。

## 你能决定什么

| 功能 | 试试看 |
| --- | --- |
| [哪些事值得记住](docs/memory.md) | 查看一条记忆来自哪次聊天，置顶、纠正或让它忘掉。多个机器人可以共享你的偏好，各自保留独立的聊天和约定。 |
| [怎么陪你聊天](docs/realtime-voice.md) | 发一条可回放的语音，或拨通实时电话，边说边看字幕，随时插话。通话记录和文字聊天分开保存。 |
| [能替你做什么](docs/tools-and-reminders.md) | 让它搜索网页、查看来源，或授权手机日历，把“周五傍晚去散步”写成日程。到点后由系统日历提醒。 |
| [每一步用哪个模型](docs/model-routers.md) | 聊天、记忆、看图、语音可分别选模型，也可设置全局路由和降级。通过[调用追踪](docs/agent-tracing.md)查看实际调用的模型、工具与耗时。 |

## 在自己的电脑上开始

准备支持 `configs.content` 的 Docker Compose v2、curl 和 OpenSSL。下面的命令会创建 `partner` 目录和随机凭据，拉取[公开镜像](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner)并启动服务。镜像支持 Linux AMD64 和 ARM64，无需本地编译。已有部署请看[更新指南](docs/quickstart.md)。

**Bash / Zsh**

```bash
umask 077
mkdir partner && cd partner &&
    curl -fsSL https://lemon956.github.io/ai-partner/compose.yaml -o compose.yaml &&
    printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\n' "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" > .env &&
    docker compose up -d
```

**Fish**

```fish
umask 077
mkdir partner
and cd partner
and curl -fsSL https://lemon956.github.io/ai-partner/compose.yaml -o compose.yaml
and printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\n' (openssl rand -hex 32) (openssl rand -hex 32) > .env
and docker compose up -d
```

1. 用编辑器打开 `partner/.env`，复制 `PARTNER_ACCESS_TOKEN` 的值。请勿分享这个文件。
2. 打开[本机管理后台](http://127.0.0.1:8000/admin/)，按[配置图解](docs/admin-configuration.md)接入第一个模型，绑定「日常对话」并验证。
3. 进入[聊天网页](http://127.0.0.1:8000/)。手机需要连接同一后端，请先配置[局域网访问](docs/deployment.md#局域网访问)或 [HTTPS 网关](docs/gateway.md)。

**数据与费用**　聊天记录和记忆保存在你部署的服务中。使用外部模型、语音或搜索服务时，请求内容会按功能发送给相应服务商，可能产生费用。

[全部文档](docs/README.md) · [工作原理](docs/principles.md) · [记忆评测](docs/memory-lab.md) · [源码部署](docs/deployment.md) · [开发与测试](docs/development.md) · [版本发布](docs/publishing.md)

## 许可证

栖伴采用 [MIT 许可证](LICENSE)，允许个人和商业使用、修改与分发。分发软件副本或实质性部分时，请保留版权和许可声明。第三方组件与模型遵循各自的许可条款。
