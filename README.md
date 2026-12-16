# 栖伴 · Partner

可自托管的个人 AI 陪伴助手，支持多机器人、长期记忆、实时语音和联网工具。可在 PC 网页、Android 和原生鸿蒙使用。

[项目官网](https://lemon956.github.io/ai-partner/) · [首次安装](https://lemon956.github.io/ai-partner/quickstart.html) · [后台图解](https://lemon956.github.io/ai-partner/admin-configuration.html) · [工作原理](https://lemon956.github.io/ai-partner/principles.html) · [下载 Android APK](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.8/partner-android.apk) · [鸿蒙签名图解](https://lemon956.github.io/ai-partner/harmony-client.html)

[公开镜像](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner)支持 Linux AMD64 和 ARM64，包含聊天网页、管理后台和 Go 服务。可匿名拉取，无需本地编译。

```sh
docker pull ghcr.io/lemon956/ai-partner:0.8.17
```

首次部署请在空目录下载 [compose.yaml](https://lemon956.github.io/ai-partner/compose.yaml)，按[安装指南](docs/quickstart.md)生成 `.env`，运行 `docker compose up -d`。Compose 会自动拉取应用和数据库镜像，可省略上面的单独拉取步骤。

打开 [本机管理后台](http://127.0.0.1:8000/admin/) 配置模型，再进入 [聊天网页](http://127.0.0.1:8000/)。

仓库根目录的 `compose.yaml` 用于[源码构建](docs/deployment.md)。[开发与测试](docs/development.md) · [版本发布](docs/publishing.md) · [全部文档](docs/README.md)
