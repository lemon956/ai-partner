# 快速开始

栖伴是一套可以自己部署的个人 AI 助手。服务端镜像包含 Go 服务、聊天网页和管理后台。另一个容器运行带 pgvector 的 PostgreSQL。首次部署先接通文字聊天，再按需启用记忆、通话或搜索。

## 准备部署文件

准备 Docker、带 `configs.content` 支持的新版 Docker Compose v2，以及 OpenSSL。在一个**新的空目录**中下载 [Compose 文件](../deploy/compose.ghcr.yaml)，保存为 `compose.yaml`。在线安装需要当前版本的应用镜像已发布且你有拉取权限。尚未发布时可用下文的本地镜像，或按[源码部署指南](deployment.md)构建。

已有部署请先[备份数据与配置](deployment.md#数据与配置备份)。继续使用原项目目录、Compose 项目名和原有 `.env`。更换项目名会使用另一组数据卷。

## 创建访问令牌

在存放 `compose.yaml` 的目录运行以下命令。适用于 fish 和 Bash，仅首次创建，已有 `.env` 会保留。

```sh
umask 077
test -e .env || printf 'POSTGRES_PASSWORD=%s\nPARTNER_ACCESS_TOKEN=%s\n' "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" > .env
```

在本地编辑器中查看 `.env`，保存好 `PARTNER_ACCESS_TOKEN`。这是你的登录凭据。请勿把文件放到仓库或发给他人。

## 启动服务

```sh
docker compose up -d
docker compose ps
curl --retry 15 --retry-connrefused --retry-delay 2 -fsS http://127.0.0.1:8000/api/health
```

健康接口返回 `status` 为 `ok` 后，在部署主机的浏览器打开对应入口。

| 入口 | 地址 | 用途 |
| --- | --- | --- |
| 管理后台 | `http://127.0.0.1:8000/admin/` | 接入模型、设置机器人和检查用量 |
| 聊天网页 | `http://127.0.0.1:8000/` | 和已开启的机器人交流 |

两个入口分别登录，使用同一枚个人访问令牌。只在本机访问时保持默认监听地址。手机连接请查看[局域网接入](lan-https.md)，对外部署请查看[访问与网关](gateway.md)。

## 完成第一次对话

1. 打开管理后台的「服务与密钥」，添加供应商的服务地址与密钥。如果服务使用内置兼容格式，可以直接选择对应预设。
2. 在「模型库」中核对模型标识、支持的能力和连接。测试单个模型，确认账号有调用权限。
3. 在「功能模型」中把「日常对话」绑定到对应的聊天操作并保存。通过「功能概览」验证这一项。模型验证可能计费。
4. 在「机器人管理」中确认已开启的机器人，进入聊天网页发一条问候。想让它记住偏好，可以继续配置[长期记忆](memory.md)。

更多示例见[管理后台配置指南](admin-configuration.md)。真实对话可能会发送到你选定的外部服务，请先了解[工作原理和数据边界](principles.md)。

## 使用本地镜像

有导出的镜像包时，按实际文件名执行 `docker load -i partner-linux-amd64-0.8.17.tar.gz`，把导入结果中的镜像名写到 `.env` 的 `PARTNER_IMAGE`，例如 `PARTNER_IMAGE=localhost/partner:0.8.17`。再运行上面的启动命令。数据库和可选浏览器仍需各自的镜像。

## 更新与排错

- 查看启动日志可运行 `docker compose logs --tail 80 partner db`。出现 `denied` 或 `manifest unknown` 时，先核对镜像地址、标签、发布状态与访问权限。
- 更新前备份数据，下载新版本的 Compose，核对 `PARTNER_IMAGE` 覆盖项，执行 `docker compose pull partner` 和 `docker compose up -d`。服务启动时自动执行数据库迁移。
- 暂停服务用 `docker compose stop`。请保留数据卷，避免用 `down -v` 清除数据。
