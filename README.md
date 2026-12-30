<h1 align="center"><img src="website/assets/leaf.svg" width="32" alt=""> 栖伴 · Partner</h1>

<p align="center"><strong>有人记得你上次没走完的那条路。</strong></p>
<p align="center">简体中文 · <a href="README.en.md">English</a></p>
<p align="center"><a href="https://lemon956.github.io/ai-partner/">官网</a>　·　<a href="https://lemon956.github.io/ai-partner/quickstart.html">安装图解</a>　·　<a href="https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk">下载 Android APK</a>　·　<a href="https://lemon956.github.io/ai-partner/harmony-client.html">鸿蒙签名与打包</a></p>

栖伴是可以部署在自己电脑或服务器上的个人 AI 伙伴。想说话时，发一段语音，或者打个电话。隔了几天再聊，栖伴可以从你愿意留下的记忆里，接上那天的话题。

![栖伴 Android 界面。聊天里接着聊上次被雨打断的散步，通话中小芽挥手，记忆页记录着湖边的柳树和你的偏好。](docs/images/partner-android.png)

<sub>Android 界面 · 虚构对话和记忆 · 中间为内置形象小芽的 3D 通话界面。</sub>

## 一起过些寻常的日子

**「我今天又去湖边了。」**

上次走到一半就下雨了。今天再提起那片湖，栖伴可能会问你，这回走到那棵大柳树了吗？打开[记忆](docs/memory-settings.md)，可以查看它记住了什么，纠正细节，或让它忘掉。

**「今天有点累，陪我说说话吧。」**

给[喜欢的伙伴](docs/companion-biographies.md)选一个名字和聊天风格，告诉它你希望先被倾听。想听见回应时，可以[打电话](docs/realtime-voice.md)，边听边看字幕，随时插话。每位伙伴都有自己的聊天，通话记录单独保存。在 Android 上，还可以给每位伙伴选一个[通话形象](docs/call-avatar.md)，让它在打招呼时向你挥手。

**「周五傍晚，想再去走走。」**

一件挂念的事可以留在[生活事件](docs/tools-and-reminders.md)里，等下次聊起。确定了出门时间，再授权栖伴把约定写进[系统日历](docs/tools-and-reminders.md#日程规则与类别)，到点由日历提醒。

你可以在电脑和手机上继续同一段聊天。对话和记忆保存在自己的服务里，[模型和语音服务](docs/admin-configuration.md)由你选择。开启外部模型、语音或搜索时，相关请求会发送给服务商，可能产生费用。

## 在自己的电脑上开始

第一次使用可以跟着[安装图解](docs/quickstart.md)走，也可以展开下方命令直接启动。[公开镜像](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner)支持 Linux AMD64 和 ARM64。

<details>
<summary>用 Docker 启动栖伴（Bash / Zsh 或 Fish）</summary>

准备支持 `configs.content` 的 Docker Compose v2、curl 和 OpenSSL。下面的命令会创建 `partner` 目录和随机凭据，拉取镜像并启动服务。

**Bash / Zsh**

```bash
umask 077
mkdir partner && cd partner &&
    curl -fsSL https://lemon956.github.io/ai-partner/compose.yaml -o compose.yaml &&
    printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\nPARTNER_ADMIN_USERNAME=admin\nPARTNER_ADMIN_PASSWORD=%s\n' "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" > .env &&
    docker compose up -d
```

**Fish**

```fish
umask 077
mkdir partner
and cd partner
and curl -fsSL https://lemon956.github.io/ai-partner/compose.yaml -o compose.yaml
and printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\nPARTNER_ADMIN_USERNAME=admin\nPARTNER_ADMIN_PASSWORD=%s\n' (openssl rand -hex 32) (openssl rand -hex 32) (openssl rand -hex 32) > .env
and docker compose up -d
```

</details>

1. 用编辑器打开部署目录的 `.env`，查看管理账号 `PARTNER_ADMIN_USERNAME` 和随机密码 `PARTNER_ADMIN_PASSWORD`。从早期镜像升级时，请先[补齐管理登录配置](docs/quickstart.md#4-登录管理后台)。
2. 打开[本机管理后台](http://127.0.0.1:8000/admin/)，按[配置图解](docs/admin-configuration.md)接入第一个模型，绑定「日常对话」并验证。
3. 用部署目录 `.env` 中的 `PARTNER_ACCESS_TOKEN` 登录[聊天网页](http://127.0.0.1:8000/)。手机需要连接同一后端，请先配置[局域网访问](docs/deployment.md#局域网访问)或 [HTTPS 网关](docs/gateway.md)。

[全部文档](docs/README.md) · [用量与预算](docs/usage-budget.md) · [工作原理](docs/principles.md) · [记忆评测](docs/memory-lab.md) · [源码部署](docs/deployment.md) · [开发与测试](docs/development.md) · [版本发布](docs/publishing.md)

## 许可证

栖伴采用 [MIT 许可证](LICENSE)，允许个人和商业使用、修改与分发。分发软件副本或实质性部分时，请保留版权和许可声明。第三方组件与模型遵循各自的许可条款。
