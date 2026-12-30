<h1 align="center"><img src="website/assets/leaf.svg" width="32" alt=""> Partner · 栖伴</h1>

<p align="center"><strong>Someone who remembers the walk you never finished.</strong></p>
<p align="center"><a href="README.md">简体中文</a> · English</p>
<p align="center"><a href="https://lemon956.github.io/ai-partner/">Website</a> · <a href="https://lemon956.github.io/ai-partner/quickstart.html">Setup guide</a> · <a href="https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk">Download Android APK</a> · <a href="https://lemon956.github.io/ai-partner/harmony-client.html">Build for HarmonyOS</a></p>

Partner is a personal AI companion you host on your computer or server. Send a voice note, call for a chat, or come back a few days later. The memories you choose to keep can help Partner pick up where you left off.

![Partner on Android. A conversation about a walk cut short by rain, a call with Xiaoya, and a memory of the willow by the lake.](docs/images/partner-android.png)

<sub>Android screens with fictional conversations and memories. The center shows Xiaoya, the built-in 3D avatar, during a call.</sub>

## The little things you share

**“I went back to the lake today.”**

Last time, it started raining halfway there. Partner might ask, “Did you make it to the big willow this time?” Open [your memories](docs/memory-settings.md) to see what stuck, correct a detail, or let it go.

**“I'm tired. Could you just keep me company?”**

[Choose a companion](docs/companion-biographies.md) and tell them how you like to talk, even if that means listening first and saving advice for later. [Start a call](docs/realtime-voice.md), follow the live captions and interrupt whenever you like. Each companion has a separate chat. Calls have their own history. On Android, give each companion a [3D avatar](docs/call-avatar.md) that can wave hello.

**“I'd love to go back on Friday.”**

Keep track of something you care about as a [life event](docs/tools-and-reminders.md). Once you know when to leave, give Partner permission to add the walk to [your system calendar](docs/tools-and-reminders.md#日程规则与类别). Your calendar handles the reminder.

Pick up the same conversation on your phone or computer. Your server stores chats and memories. You [choose the models and voices](docs/admin-configuration.md). External AI, speech and search providers receive the relevant requests and may charge for them.

## Run it locally

Follow the [illustrated installation guide](docs/quickstart.md) or expand the commands below. The [prebuilt images](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner) support Linux AMD64 and ARM64.

<details>
<summary>Start Partner with Docker (Bash / Zsh or Fish)</summary>

Install Docker Compose v2 with `configs.content` support, curl and OpenSSL. The commands create a new `partner` directory, generate credentials, pull the images and start the service.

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

1. Open `.env` in your deployment directory to find `PARTNER_ADMIN_USERNAME` and the generated `PARTNER_ADMIN_PASSWORD`. When upgrading from an earlier image, [set up admin access](docs/quickstart.md#4-登录管理后台) first.
2. Sign in to the [local admin console](http://127.0.0.1:8000/admin/). Follow the [illustrated setup guide](docs/admin-configuration.md) to connect a provider, add a model and assign it to daily chat (`日常对话`). Run the verification.
3. Sign in to [web chat](http://127.0.0.1:8000/) with `PARTNER_ACCESS_TOKEN` from the deployment directory’s `.env` file. To connect a phone to the same backend, configure [LAN access](docs/deployment.md#局域网访问) or an [HTTPS gateway](docs/gateway.md).

[Documentation in Chinese](docs/README.md) · [Usage and budgets](docs/usage-budget.md) · [How it works](docs/principles.md) · [Memory evaluation](docs/memory-lab.md) · [Build from source](docs/deployment.md) · [Development](docs/development.md) · [Releases](docs/publishing.md)

## License

Partner uses the [MIT License](LICENSE). Personal and commercial use, modification and distribution are welcome. Include the copyright and permission notices in all copies or substantial portions of the software. Third-party components and models retain their own licenses.
