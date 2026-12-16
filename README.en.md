<h1 align="center"><img src="website/assets/leaf.svg" width="32" alt=""> Partner · 栖伴</h1>

<p align="center"><strong>A self-hosted AI companion that can pick up a conversation days later, in text or on a call.</strong></p>
<p align="center"><a href="README.md">简体中文</a> · English</p>
<p align="center"><a href="https://lemon956.github.io/ai-partner/">Website</a> · <a href="https://lemon956.github.io/ai-partner/quickstart.html">Setup guide</a> · <a href="https://github.com/lemon956/ai-partner/releases/download/android-v0.8.8/partner-android.apk">Download Android APK</a> · <a href="https://lemon956.github.io/ai-partner/harmony-client.html">Build for HarmonyOS</a></p>

![Android preview with sample data showing a conversation, a live call and editable memories](docs/images/partner-android.png)

> **You, last week**　I'd like to get back into reading. Maybe two pages a day.<br>
> **You, today**　I made it to page ten.<br>
> **Partner**　What part made it hard to put the book down today?

Host Partner on your own computer or server. Start a conversation in a desktop browser and pick it up on your phone. The exchange above is an illustration. Your model, companion profile and memory settings shape the actual reply.

## What you control

| Feature | Try it |
| --- | --- |
| [Memory](docs/memory.md) | Trace a memory back to the conversation it came from. Pin it, correct it or ask Partner to forget it. Companions can share your preferences while keeping their own conversations and agreements separate. |
| [Voice](docs/realtime-voice.md) | Send a voice note you can replay, or start a live call with captions and interrupt mid-reply. Call history stays separate from text chats. |
| [Tools](docs/tools-and-reminders.md) | Search the web and check the sources. Grant calendar access to schedule a Friday evening walk and let your phone’s calendar send the reminder. |
| [Model routing](docs/model-routers.md) | Choose separate models for chat, memory, vision and speech. Configure global routing and fallbacks, then [inspect a trace](docs/agent-tracing.md) to see which models and tools ran and how long they took. |

## Run it locally

Install Docker Compose v2 with `configs.content` support, curl and OpenSSL. Choose your shell below. The commands create a new `partner` directory, generate credentials and start the [prebuilt images](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner) for Linux AMD64 or ARM64. For an existing deployment, follow the [upgrade guide](docs/quickstart.md).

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

1. Open `partner/.env` in a text editor and copy the value of `PARTNER_ACCESS_TOKEN`. Keep the file private.
2. Sign in to the [local admin console](http://127.0.0.1:8000/admin/). Follow the [illustrated setup guide](docs/admin-configuration.md) to connect a provider, add a model and assign it to daily chat (`日常对话`). Run the verification.
3. Open [web chat](http://127.0.0.1:8000/). To connect a phone to the same backend, configure [LAN access](docs/deployment.md#局域网访问) or an [HTTPS gateway](docs/gateway.md).

**Data and costs**　Your server stores conversations and memories. When you enable external models, speech or search, the relevant requests go to those providers and may incur charges.

[Documentation in Chinese](docs/README.md) · [How it works](docs/principles.md) · [Memory evaluation](docs/memory-lab.md) · [Build from source](docs/deployment.md) · [Development](docs/development.md) · [Releases](docs/publishing.md)

## License

Partner uses the [MIT License](LICENSE). Personal and commercial use, modification and distribution are welcome. Include the copyright and permission notices in all copies or substantial portions of the software. Third-party components and models retain their own licenses.
