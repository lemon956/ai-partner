# 快速开始

先用公开镜像在本机启动栖伴，再到管理后台接通第一个文字模型。准备好 Docker、支持 `configs.content` 的 Docker Compose v2、curl 和 OpenSSL。在命令框上方选择 **Bash / Zsh** 或 **Fish**。选择会在各页间保留，行内命令两者通用。

> **从旧镜像升级**　请先[备份](deployment.md#数据与配置备份)，保留原来的数据库密码和客户端令牌。如果之前使用令牌登录管理后台，请按[第 4 步](#4-登录管理后台)补齐管理账号和密码。

## 1. 下载镜像版 Compose

在**新的空目录**中执行。也可以[直接下载部署文件](../deploy/compose.ghcr.yaml)，命名为 `compose.yaml`。

**Bash / Zsh · Fish**

```sh
curl -fL https://lemon956.github.io/ai-partner/compose.yaml -o compose.yaml
```

这份文件会自动拉取 [GHCR 公开镜像](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner)和 PostgreSQL。仓库根目录的同名文件用于[从源码构建](deployment.md)。已有部署请先[备份](deployment.md#数据与配置备份)，保留原目录、项目名和 `.env`。

## 2. 生成登录凭据

**Bash / Zsh**

```bash
umask 077
if [ ! -e .env ]; then
    db_password=$(openssl rand -hex 32) &&
        access_token=$(openssl rand -hex 32) &&
        admin_password=$(openssl rand -hex 32) &&
        printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\nPARTNER_ADMIN_USERNAME=admin\nPARTNER_ADMIN_PASSWORD=%s\n' "$db_password" "$access_token" "$admin_password" > .env
    unset db_password access_token admin_password
fi
```

**Fish**

```fish
umask 077
if not test -e .env
    set -l db_password (openssl rand -hex 32)
    and set -l access_token (openssl rand -hex 32)
    and set -l admin_password (openssl rand -hex 32)
    and printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\nPARTNER_ADMIN_USERNAME=admin\nPARTNER_ADMIN_PASSWORD=%s\n' "$db_password" "$access_token" "$admin_password" > .env
end
```

命令会保留已有的 `.env`。用本地编辑器打开它，确认下列四项都已填写。请勿上传或分享这个文件。

| 变量 | 用在哪里 |
| --- | --- |
| `POSTGRES_PASSWORD` | 数据库密码，应用会自动读取 |
| `PARTNER_ACCESS_TOKEN` | 连接聊天网页和移动客户端，请妥善保管 |
| `PARTNER_ADMIN_USERNAME` | 管理后台账号，示例使用 `admin` |
| `PARTNER_ADMIN_PASSWORD` | 管理后台的独立随机密码 |

## 3. 启动并检查

**Bash / Zsh · Fish**

```sh
docker compose up -d
docker compose ps
curl --retry 15 --retry-connrefused --retry-delay 2 -fsS http://127.0.0.1:8000/api/health
```

看到 `"status":"ok"` 后，在部署主机上打开 [管理后台](http://127.0.0.1:8000/admin/)。首次启动需要等待数据库就绪。

**无需另装 Nginx。** 以上步骤默认仅供本机访问。要通过公网域名连接，可[配置 DNS 并启用内置 Caddy](gateway.md#公网域名-https)，或[复用已有的 Nginx](gateway.md#使用外部域名网关)。

## 4. 登录管理后台

新安装时，在部署目录的 `.env` 中查看 `PARTNER_ADMIN_USERNAME` 和 `PARTNER_ADMIN_PASSWORD`，用这两项登录管理后台。第 2 步已自动生成密码。

**从旧版升级**时，若没有配置管理员，请在原 `.env` 中加入以下两项。把空引号替换为单引号包住的 8 至 128 个字符的独立密码。也可以[只保存密码哈希，或使用 YAML](deployment.md#设置管理员账号)。

```dotenv
PARTNER_ADMIN_USERNAME=admin
PARTNER_ADMIN_PASSWORD=''
```

确认镜像版 Compose 文件已包含管理员环境变量。使用旧版安装文件时，先按[镜像升级步骤](#更新已安装的镜像)更新文件。仅修改了 `.env` 时，执行以下命令让新凭据生效。

**Bash / Zsh · Fish**

```sh
docker compose up -d --force-recreate partner
```

![管理后台的账号和密码登录页，包含显示密码按钮及忘记密码说明](images/setup/login.png)

在另一台设备上访问时，按场景选择[局域网](gateway.md#局域网访问)、[只有公网 IP](gateway.md#只有公网-ip) 或[公网域名](gateway.md#公网域名-https)。已经启动网关的用户可以直接看[后台配置图解](gateway-admin.md)。个人访问令牌和模型供应商密钥都不能代替管理员密码。

## 5. 找到首次配置入口

首次打开「功能概览」时，显示「未分配」是正常的。先依次完成左侧三个入口，其他功能以后按需开启。

![新安装的功能概览，模型服务下有服务与密钥、模型库和功能模型三个配置入口](images/setup/navigation.png)

| 顺序 | 需要准备 |
| --- | --- |
| 服务与密钥 | 供应商的服务地址和 API Key |
| 模型库 | 账号已开通的模型 ID |
| 功能模型 | 为「日常对话」选模型 |

**[模型接入 · 手动配置或导入火山方舟 →](admin-configuration.md)**

验证通过后，打开 [聊天网页](http://127.0.0.1:8000/) 用 `.env` 中的 `PARTNER_ACCESS_TOKEN` 登录，发送第一条消息。详见 [Web 客户端](web-client.md)。看看[怎样接着上次的话题聊](companion.md)。手机可[直接下载 Android APK](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.10/partner-android.apk)，参照[连接说明](android-client.md)登录。鸿蒙设备见[申请签名和打包图解](harmony-client.md)。

## 更新已安装的镜像

在原部署目录[备份数据和配置](deployment.md#数据与配置备份)，保留 `.env`、项目名及数据卷。使用旧版令牌登录后台的用户请先补齐管理账号。下载新文件到单独的路径，核对原来的端口、挂载及网关配置。如在 `.env` 中设置了 `PARTNER_IMAGE`，同步改为 `ghcr.io/lemon956/ai-partner:0.8.19`。

**Bash / Zsh · Fish**

```sh
curl -fL https://lemon956.github.io/ai-partner/compose.yaml -o compose-0.8.19.yaml
docker compose -f compose-0.8.19.yaml config --quiet
docker compose -f compose-0.8.19.yaml pull partner
docker compose -f compose-0.8.19.yaml up -d
```

确认服务正常后，后续管理请继续使用新版文件和原项目名。自定义过安装文件的部署，请先合并自己的配置再启动。

## 已有源码部署如何换成镜像

如果当前使用仓库根目录的默认 Compose 项目和数据卷，先[备份](deployment.md#数据与配置备份)。在**原项目根目录**保留 `.env`，执行以下命令。若曾使用 `-p` 指定项目名，请继续传入原来的项目名。

**Bash / Zsh · Fish**

```sh
docker compose --project-directory . -f deploy/compose.ghcr.yaml pull partner
docker compose --project-directory . -f deploy/compose.ghcr.yaml up -d
```

以后仍用这份镜像版文件管理容器。自定义过端口、挂载、网关或可选服务的部署，切换前应对比两份配置。

## 核对镜像版本

在 GitHub 镜像页看「Recent tagged image versions」下的数字版本。「OS / Arch」可查看支持的系统和架构。按上面的 Compose 步骤安装时，部署文件已指定镜像版本，无需复制截图里的 `sha-…` 命令。

![栖伴的 GHCR 镜像页，数字版本标签和提交标签列在一起](images/setup/github-registry.png)

截图来源为[栖伴 GitHub Container Registry 镜像页](https://github.com/lemon956/ai-partner/pkgs/container/ai-partner)。

## 常见问题

- **能单独拉取吗？** 可以。`docker pull ghcr.io/lemon956/ai-partner:0.8.19` 支持 Linux AMD64 和 ARM64，无需登录 GitHub。仅拉取应用镜像不会启动数据库。
- **怎么判断正在用哪个版本？** 执行 `docker compose config --images`。应用一行应显示 `ghcr.io/lemon956/ai-partner:0.8.19` 或你指定的镜像。
- **无法启动？** 查看 `docker compose logs --tail 80 partner db`。如果日志里出现 `npm ci` 或 `go mod download`，请核对是否使用了源码版 Compose。
- **已有离线包？** 执行 `docker load -i partner-linux-amd64-0.8.19.tar.gz`，将输出中的镜像名填到 `.env` 的 `PARTNER_IMAGE`。数据库和可选浏览器仍需各自的镜像。
- **怎么更新？** 先备份，保留原项目目录和 `.env`，下载新版镜像部署文件。检查 `PARTNER_IMAGE` 覆盖项，执行 `docker compose pull partner` 和 `docker compose up -d`。暂停用 `docker compose stop`，保留数据卷。
