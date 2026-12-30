# 源码部署与备份

只想运行栖伴时，请用[公开镜像部署](quickstart.md)，无需编译。本文介绍如何用仓库根目录的 Compose 文件构建源码，以及如何备份和维护部署。网页由 Go 服务提供，不需要另外启动前端服务；Node.js 仅在镜像构建阶段使用，宿主机无需安装 Go、Node.js 或 npm。

Compose 分别编译 PC Web（React）、独立管理后台（React）与 Go 后端，最终镜像包含两份网页产物。移动客户端单独构建，见 [Android 文档](android-client.md)和[鸿蒙文档](harmony-client.md)。

在项目根目录执行下列命令。执行前请确认当前用户可以访问同一个 Docker 服务。

## 部署结构与访问地址

```text
浏览器 → 127.0.0.1:8000 → partner 容器
                         ├─ 网页静态资源
                         ├─ Go HTTP API 与 SSE
                         ├─ 模型服务调用与记忆任务
                         └─ db:5432 → PostgreSQL 与 pgvector
```

| 用途 | 默认地址 |
| --- | --- |
| PC 聊天 | <http://127.0.0.1:8000> |
| 独立管理后台 | <http://127.0.0.1:8000/admin/> |
| PC客户端设置 | <http://127.0.0.1:8000/settings> |
| 只读用量统计 | <http://127.0.0.1:8000/usage> |
| PC 日程工作台 | <http://127.0.0.1:8000/agenda> |
| PC 记忆管理 | <http://127.0.0.1:8000/memories> |
| 健康检查 | <http://127.0.0.1:8000/api/health> |
| 宿主机访问数据库 | `127.0.0.1:5432`，用户名和数据库名均为 `partner` |

默认只向宿主机回环地址映射端口。当前应用按单用户、单后端实例部署。

## 首次容器部署

### 检查 Docker 与 Compose

**Bash / Zsh · Fish**

```sh
docker compose version
docker info
```

确认 Compose 可用且能连接 Docker 服务。需要安装时参阅 [Docker Compose 安装指南](https://docs.docker.com/compose/install/)。

### 创建部署配置

首次创建 `.env`，已有文件会保留：

**Bash / Zsh**

```bash
if [ ! -f .env ]; then
    cp .env.example .env
fi
chmod 600 .env
```

**Fish**

```fish
if not test -f .env
    cp .env.example .env
end
chmod 600 .env
```

用编辑器打开 `.env`，填写数据库密码、客户端令牌和管理员账号。管理员密码需要 8 至 128 个字符，填写在单引号中。也可以改用[密码哈希或 YAML](#设置管理员账号)。

```dotenv
POSTGRES_PASSWORD=替换为独立的强数据库密码
PARTNER_ACCESS_TOKEN=替换为独立的随机个人访问令牌
PARTNER_ADMIN_USERNAME=admin
PARTNER_ADMIN_PASSWORD=''
```

可运行两次 `openssl rand -hex 32` 分别生成密码和令牌。上面的 `KEY=value` 是 **写入文件的内容**，请勿直接在终端中执行，也不要 `source .env`。个人访问令牌用于聊天网页和移动客户端。管理后台使用独立账号和密码。两种凭据都要与供应商的模型 API Key 分开。

如果官方依赖源下载超时，可在 `.env` 加入以下构建配置；已有相同键时修改原行：

```dotenv
PARTNER_NPM_REGISTRY=https://registry.npmmirror.com
PARTNER_GOPROXY=https://goproxy.cn,direct
```

这两项仅控制构建阶段的依赖下载，不改变基础镜像仓库，也不改变运行时的模型服务地址。

### 构建并启动

先校验配置。只有校验成功，才会继续构建和启动服务。

**Bash / Zsh**

```bash
docker compose config --quiet &&
    docker compose up -d --build
```

**Fish**

```fish
docker compose config --quiet
and docker compose up -d --build
```

Compose 会构建前端、编译 Go 后端、生成运行镜像，先等待数据库健康，再启动应用。Go 后端启动时自动执行数据库迁移，首次部署无需手动建表。

默认容器部署无需复制 `config/partner.example.yaml` 到宿主机的 `config/partner.yaml`。应用首次启动会在配置卷中创建实际配置；模型尚未配置时，仍可先打开管理后台。

### 确认启动结果

**Bash / Zsh · Fish**

```sh
docker compose ps
docker compose logs --tail=100 partner
curl --fail --silent --show-error http://127.0.0.1:8000/api/health
```

应看到数据库为 `healthy`、应用为运行状态，健康接口包含 `"status":"ok"` 和 `"auth_required":true`。健康检查验证应用和数据库连通性，模型连接需要在后台单独测试。

打开聊天网页，输入 `.env` 中的 `PARTNER_ACCESS_TOKEN` 完成客户端登录。升级后台登录方式不需要更换此令牌，也不需要重新安装手机应用。

## 设置管理员账号

管理后台只保留一个账号。服务启动时读取配置，无需手动创建账号。网页不能注册管理员。登录地址为 [本机管理后台](http://127.0.0.1:8000/admin/)。

### 使用部署目录的 .env

设置 `PARTNER_ADMIN_USERNAME`，再填写下表中的一项。密码不能与账号或客户端令牌相同。

| 配置 | 填写内容 |
| --- | --- |
| `PARTNER_ADMIN_PASSWORD` | 使用单引号包住的独立密码。明文会留在文件和容器环境中 |
| `PARTNER_ADMIN_PASSWORD_HASH` | Argon2id 哈希，适合不希望在文件和容器环境中保留明文的部署 |

若选择哈希，可用当前源码构建的应用镜像在部署目录单独生成。该命令不连接数据库，不会直接修改账号或配置文件。

**Bash / Zsh · Fish**

```sh
docker compose run --rm --no-deps partner /app/partner hash-admin-password
```

把输出的整行复制到 `.env`，保留单引号，清空 `PARTNER_ADMIN_PASSWORD`。登录时仍输入原密码。直接使用 Go 二进制时可运行 `./partner hash-admin-password`。

### 使用 partner.yaml

在实际生效的配置文件顶层添加 `admin`，与 `server`、`security` 同级。使用哈希时把 `password` 替换成 `password_hash`，只填上面生成的等号右侧的完整值。手写密码会以明文保存在该文件中。

```yaml
admin:
  username: admin
  password: ''
```

部署环境中任一管理员变量非空时，账号和密码都从环境读取，整组覆盖 YAML。只配置账号或同时填写密码和哈希会导致启动失败。默认容器读取配置卷中的 `/app/config/partner.yaml`。后台导出的 YAML 不含管理员配置。请单独备份受保护的原始文件。

### 改密与重启

- **改 .env**　执行 `docker compose up -d --force-recreate partner`。普通容器重启无法更新环境变量。
- **改 YAML**　执行 `docker compose restart partner`。直接运行二进制时重新启动服务。
- **升级源码**　更新后先填写配置，执行 `docker compose up -d --build partner`。旧版已创建的管理员在首次启用文件配置前仍可使用。
- **撤销管理权限**　启用文件配置后，清空所有管理员环境变量并移除 YAML 的 `admin` 段，重新创建应用容器。管理入口会关闭，不影响聊天客户端。
- **会话**　账号或密码改变后，原有管理会话和未使用的桥接票据失效。相同配置重启会保留会话、失败计数和冷却时间。
- **登录保护**　密码用 Argon2id 和随机盐生成哈希，保存在 PostgreSQL，导出的配置文件不包含它。连续失败 5 次后暂停登录 30 秒，继续失败会逐步延长至最多 15 分钟。冷却状态保存在数据库。管理会话有效期为 12 小时。
- **远程访问**　管理页面只在 HTTPS 或本机回环地址提供密码输入。外部代理须覆盖 `X-Forwarded-Proto` 并保留原始 Host。仅将后端端口开放给本机或可信内网代理。也可用 [SSH 端口转发](#远程访问)。

## 首次配置模型与功能

进入 [管理后台](http://127.0.0.1:8000/admin/)，按[图文指南](admin-configuration.md)保存连接、添加模型、绑定日常对话并测试。通过后打开聊天网页发送第一条消息。

## 配置文件与生效方式

### 区分宿主机文件与容器文件

| 配置或数据 | 默认容器部署 | 本地直接运行 |
| --- | --- | --- |
| 部署环境 | 宿主机 `.env`，由 Compose 读取已声明的变量 | 根目录 `.env`，由 Go 程序启动时读取 |
| 人格、记忆策略和密钥 | 配置卷内 `/app/config/partner.yaml` | `config/partner.yaml` |
| API、模型和用途绑定 | PostgreSQL 模型库 | 所连接 PostgreSQL 的模型库 |
| 数据库数据 | `partner-postgres` 命名卷 | 所连接的 PostgreSQL |
| 配置文件数据 | `partner-config` 命名卷 | 宿主机配置文件 |

实际卷名通常带 Compose 项目前缀，例如 `partner_partner-config`。保持项目目录名或显式项目名一致，避免换目录后误连到一组新卷。

默认 Compose **没有挂载宿主机的 `config/partner.yaml`**，Docker 构建也排除了该文件。修改它或重新构建镜像，都不会覆盖已有配置卷中的设置。后台的人格、策略与密钥保存到实际文件；模型页保存到 PostgreSQL。首次启动从 YAML 迁入模型库，之后文件不覆盖已有模型。手工修改模型后，先重载文件，再在模型库显式导入；导出 YAML 包含当前模型库。

`.env` 中只有 Compose `environment` 已声明的值才会进入应用容器。其中包括数据库连接、数据库密码、客户端访问令牌、管理员配置和部分模型密钥。额外的模型密钥需要同步更新 Compose 的 `environment`。直接在后台保存密钥更方便。

### 配置生效规则

文件配置优先级为：**非空进程环境变量 > YAML > 默认值**。后台会标明环境覆盖项；希望从后台管理某项时，应取消对应环境覆盖。

| 修改内容 | 如何生效 |
| --- | --- |
| 后台保存人格、密钥、记忆策略 | 下一次请求使用新配置 |
| 保存模型库，或从 YAML 显式导入模型 | 事务保存，下一次请求使用新模型和用途绑定 |
| 手工修改实际 YAML 中的业务配置 | 在「配置文件」点击「同步文件并保留草稿」，或重启应用 |
| YAML 中的监听地址、数据库连接等系统项 | 保存后重启应用；环境覆盖项仍以环境为准 |
| `.env` 中的访问令牌、模型密钥等容器环境 | 执行 `docker compose up -d --force-recreate partner` |
| npm 源、Go 模块源、基础镜像或应用源码 | 执行 `docker compose up -d --build` |

`docker compose restart` 沿用现有容器环境，不会更新修改后的环境变量，参见 [Compose restart 说明](https://docs.docker.com/reference/cli/docker/compose/restart/)。容器内监听地址、配置路径和前端目录由 Dockerfile 设置，不由宿主机 `.env` 中同名项自动控制。

### 直接编辑默认配置卷中的 YAML

不需要进入容器运行 shell。默认运行层为 `scratch`，只包含应用及运行必需文件，不包含 `sh`、编辑器等工具。可先复制实际配置到本机，期间暂停其他后台配置修改：

**Bash / Zsh**

```bash
mkdir -p .data/config-edit
chmod 700 .data/config-edit
docker compose cp partner:/app/config/partner.yaml .data/config-edit/partner.yaml
sudo chown "$(id -u):$(id -g)" .data/config-edit/partner.yaml
chmod 600 .data/config-edit/partner.yaml
cp .data/config-edit/partner.yaml .data/config-edit/partner.before.yaml
```

**Fish**

```fish
mkdir -p .data/config-edit
chmod 700 .data/config-edit
docker compose cp partner:/app/config/partner.yaml .data/config-edit/partner.yaml
sudo chown (id -u):(id -g) .data/config-edit/partner.yaml
chmod 600 .data/config-edit/partner.yaml
cp .data/config-edit/partner.yaml .data/config-edit/partner.before.yaml
```

以下复制命令适用于系统级 Docker。编辑 `.data/config-edit/partner.yaml` 后，使用同一 Docker 上下文保留容器用户所有权。使用 rootless Docker 时优先在后台编辑配置。

**Bash / Zsh**

```bash
sudo chown 65532:65532 .data/config-edit/partner.yaml &&
    sudo docker compose cp -a .data/config-edit/partner.yaml partner:/app/config/partner.yaml
```

**Fish**

```fish
sudo chown 65532:65532 .data/config-edit/partner.yaml
and sudo docker compose cp -a .data/config-edit/partner.yaml partner:/app/config/partner.yaml
```

`cp -a` 会保留源文件 UID/GID，见 [Compose cp 说明](https://docs.docker.com/reference/cli/docker/compose/cp/)。回到「管理后台 → 配置文件」，点击「同步文件并保留草稿」，确认校验通过；如果修改了模型，还需在「模型库 → 同步与文件导入」点击「从 YAML 导入模型目录」。文件有误时，正在运行的实例会保留原有效配置；修正文件后再重载，避免直接重启到错误配置。

若自行改为宿主机目录挂载，应挂载整个配置目录，并让容器用户 `65532:65532` 能读取、创建和原子替换文件。启用 SELinux 的宿主机还需正确的挂载标签。已有配置先从卷迁出；空目录或示例文件不能替代现有配置备份。

## 日常启动与更新

| 操作 | 命令（Bash / Zsh 和 Fish 通用） |
| --- | --- |
| 启动已有部署 | `docker compose up -d` |
| 查看状态 | `docker compose ps` |
| 持续查看应用日志 | `docker compose logs -f --tail=100 partner` |
| 查看数据库日志 | `docker compose logs --tail=100 db` |
| 重启应用 | `docker compose restart partner` |
| 停止应用与数据库 | `docker compose stop` |
| 删除容器与网络，保留命名卷 | `docker compose down` |
| 源码更新后重新构建部署 | `docker compose up -d --build` |

跟随日志时按 Ctrl+C 只退出日志查看。服务使用 `restart: unless-stopped`；Docker 服务启动后会按策略恢复容器，手动停止的容器需要再次启动。

更新前先备份数据库和配置，再更新源码并重新构建。重新构建不会清空命名卷，也不会用示例覆盖已保存的模型配置。应用启动会运行新增数据库迁移；回退旧程序前需要确认它是否兼容更新后的数据库。

`docker compose down -v` 会删除本项目的命名卷，包含数据库和后台配置，不能用于日常重启。数据库镜像保持 PostgreSQL 17 系列，跨大版本升级需要单独迁移数据。

## 数据与配置备份

备份应同时保留 PostgreSQL、实际 YAML 和 `.env`。网页 JSON 导出和后台脱敏 YAML 下载不含完整密钥，不能替代部署备份；当前也没有 JSON 导入接口。

以下操作适用于默认命名卷部署。短暂停止应用以避免备份期间继续写入，数据库保持运行。依次执行并检查结果：

**Bash / Zsh**

```bash
umask 077
partner_backup_dir=".backups/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$partner_backup_dir"
docker compose stop partner &&
    docker compose exec -T db pg_dump -U partner -d partner -Fc > "$partner_backup_dir/partner.dump" &&
    docker compose cp partner:/app/config/partner.yaml "$partner_backup_dir/partner.yaml" &&
    cp .env "$partner_backup_dir/.env"
```

**Fish**

```fish
umask 077
set -l partner_backup_dir .backups/(date +%Y%m%d-%H%M%S)
mkdir -p "$partner_backup_dir"
docker compose stop partner
and docker compose exec -T db pg_dump -U partner -d partner -Fc > "$partner_backup_dir/partner.dump"
and docker compose cp partner:/app/config/partner.yaml "$partner_backup_dir/partner.yaml"
and cp .env "$partner_backup_dir/.env"
```

无论备份成功与否，都应恢复应用运行；失败的备份先排查，不能视为完整备份：

**Bash / Zsh · Fish**

```sh
docker compose start partner
```

成功后，备份目录应包含 `partner.dump`、`partner.yaml` 和 `.env`。这两个配置文件可能含明文密钥，应保持备份目录私有并保存到另一存储位置。

恢复时使用全新空数据库：先恢复 `.env` 并启动 `db`，通过 `pg_restore` 导入 dump，再把 YAML 恢复到应用的配置卷并保留 `65532:65532`、`0600` 权限，最后启动应用并检查健康接口。已有数据环境应先另行备份，避免把恢复操作直接叠加到正在使用的数据库。

## 本地开发与直接运行

### 启动开发服务

需要 Go 1.26+、Node.js 24 与 npm，以及 PostgreSQL 17 / pgvector。数据库可以复用 Compose，前后端在宿主机运行：

**Bash / Zsh**

```bash
if [ ! -f .env ]; then
    cp .env.example .env
fi
if [ ! -f config/partner.yaml ]; then
    cp config/partner.example.yaml config/partner.yaml
fi
chmod 600 .env config/partner.yaml
```

**Fish**

```fish
if not test -f .env
    cp .env.example .env
end
if not test -f config/partner.yaml
    cp config/partner.example.yaml config/partner.yaml
end
chmod 600 .env config/partner.yaml
```

在 `.env` 设置数据库密码和访问令牌，再启动：

**Bash / Zsh · Fish**

```sh
docker compose up -d db
go -C backend mod download
npm --prefix frontend ci
npm --prefix admin ci
node scripts/dev.mjs
```

开发网页为 <http://127.0.0.1:5173>，后台为 <http://127.0.0.1:5173/admin>；Vite 将 `/api` 代理至 `127.0.0.1:8000`。Ctrl+C 停止开发前后端，数据库容器保持运行。前端支持热更新，后端源码修改后需要重启脚本。

从完整容器部署切换开发时，先执行 `docker compose stop partner` 释放 8000 端口。开发模式默认读取宿主机 YAML，不会自动复用容器配置卷。

若数据库端口改为 `PARTNER_DB_PORT=5433`，宿主机后端还需设置：

```dotenv
PARTNER_DATABASE_URL=postgresql://partner@127.0.0.1:5433/partner?sslmode=disable
```

完整容器部署仍通过内部地址 `db:5432` 访问数据库，不受宿主机映射端口影响。

### 构建后直接运行 Go 程序

在上述开发依赖已安装、数据库已启动的基础上执行，需要 Make：

**Bash / Zsh · Fish**

```sh
make build
.bin/partner
```

此时 Go 同时提供网页和 API，访问 <http://127.0.0.1:8000>，运行时不需要 Node.js。命令在前台运行，Ctrl+C 停止；长期后台部署优先使用 Compose。

## 局域网访问

Compose 默认将网页端口绑定到本机 `127.0.0.1`。需要让同一局域网内的手机或电脑访问时，在 `.env` 增加宿主机局域网 IPv4，将下面的占位符替换为实际地址：

```dotenv
PARTNER_HTTP_BIND_ADDRESS=<服务器局域网地址>
```

保留现有 `PARTNER_ACCESS_TOKEN`，然后在项目根目录更新应用容器：

**Bash / Zsh · Fish**

```sh
docker compose up -d partner
```

其他设备与服务器连接同一局域网后，打开 `http://<服务器局域网地址>:8000/`（PC 网页）；后台为 `/admin`。原生应用的后端根地址填写 `http://<服务器局域网地址>:8000`，实际连接还受平台明文网络策略限制，正式使用建议配置 HTTPS。

这个变量控制 Docker 对外发布的地址，与容器内 Go 的 `PARTNER_ADDR` 不同。指定局域网 IP 后，本机也使用该 IP 访问；网卡 IP 变化时需修改变量并重建容器。数据库仍使用本机回环映射。网页与 API 同源时无需添加额外 CORS 来源。

普通 HTTP 局域网网址可用于文字、图片和后台功能；浏览器实时通话需要 HTTPS 安全上下文，直接通过局域网 HTTP 打开不会获得麦克风能力。需要语音时使用受设备信任的 HTTPS 入口；HTTPS 页面也应连接同源的 HTTPS/WSS 后端。

从源码部署并复制 `.env.example` 时，默认启用 `https` Compose profile；证书由网关自动提供，用户在网页中下载或扫码安装。局域网 IP 与设备引导见 [局域网 HTTPS](lan-https.md)。

网关的监听地址、端口、转发目标及自定义 Caddyfile 可直接配置，外部 Caddy/Nginx 示例见 [网关配置](gateway.md)。原生 Android 不依赖浏览器收音能力，网页麦克风仍遵守浏览器安全上下文规则。

## 远程访问

在服务器部署时，`127.0.0.1` 指服务器自身。单人远程使用可保留现有端口映射，通过 SSH 转发：

**Bash / Zsh · Fish**

```sh
ssh -N -L 18000:127.0.0.1:8000 user@server
```

保持 SSH 连接，在自己电脑打开 <http://127.0.0.1:18000>，管理后台为同地址下的 `/admin/`，使用管理员账号和密码登录。

使用公网域名时，按[域名注册、DNS 解析与 HTTPS 配置](gateway.md#公网域名-https)启用内置 Caddy，转发到 `partner:8000`，无需另装 Nginx。服务器已有反向代理时，可[复用现有网关](gateway.md#使用外部域名网关)。宿主机上的代理转发到 `127.0.0.1:8000`，保留原始 Host，关闭 SSE 响应缓冲并设置足够的上游超时。

数据库端口保留回环映射，无需公开。管理页面和管理 API 需要同源。聊天客户端跨来源部署时，需在后端配置允许的完整来源地址，并重启应用。

## 服务重启与数据保留

更新时沿用同一个 Compose 项目名、PostgreSQL 数据库和配置卷。默认部署把数据库存在 `partner-postgres`，把配置文件存在 `partner-config`。升级前建议备份这两部分。不要在更新时执行 `docker compose down -v`，它会删除项目的数据卷。

管理后台会读取上次功能验证的结果、时间和步骤，以及最近一轮一键测试的进度。超过 24 小时会提示复测，配置变更后会区分旧结果和当前配置。模型接口测试与浏览器检查各自保留最近结果。模型路由会恢复已保存的统计和冷却截止时间。

重启会断开正在进行的通话。未完成的功能测试需要手动重新发起，系统不会自动重复调用模型。概览不保存测试录音、视频或生成的样例内容。

## 常见故障排查

### 离线更新应用容器

已有部署的数据库正在运行，且 Docker Hub 无法访问时，可在项目根目录使用以下命令。升级前请先[备份数据与配置](#数据与配置备份)。首次部署仍需准备数据库镜像，HTTPS 网关也需要自己的镜像。

**Bash / Zsh**

```bash
python3 scripts/prepare_offline.py &&
    docker compose -f compose.yaml -f deploy/compose.offline.yaml up -d --build --no-deps partner &&
    curl --retry 10 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8000/api/health
```

**Fish**

```fish
python3 scripts/prepare_offline.py
and docker compose -f compose.yaml -f deploy/compose.offline.yaml up -d --build --no-deps partner
and curl --retry 10 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8000/api/health
```

第一步使用与服务器架构相同的 Linux、Python 3、Go 1.26+、Node.js 24 和 npm。需已有 Go 模块缓存和两个前端的依赖。缺少依赖时可在联网环境先执行 `go -C backend mod download`、`npm --prefix frontend ci` 和 `npm --prefix admin ci`。构建目录 `.build/partner-offline/` 包含静态程序、两份网页、系统 CA 证书包、示例配置与独立 Dockerfile，不含项目 `.env` 或 `config/partner.yaml`。请使用可信构建机，源码变更后重新生成此目录。

已经准备好该目录时，直接执行第二、三步即可。Compose 使用内置 Docker 构建器从 `scratch` 复制本地产物，无需拉取 Node 或 Go 镜像。保留原项目名、端口、环境变量和命名卷，只更新 `partner`。如果使用自行配置的远程构建器或容器化构建器，需确保构建器本身可用。正常联网构建仍使用原来的 `compose.yaml`。

### 构建依赖下载失败

先看日志中标记为 `ERROR` 的步骤。拉取基础镜像失败时，请检查 Docker 服务对镜像仓库的访问权限和网络，或在 `.env` 指定可访问的兼容镜像。

| 变量 | 默认镜像 |
| --- | --- |
| `PARTNER_NODE_IMAGE` | `docker.io/library/node:24-alpine` |
| `PARTNER_GO_IMAGE` | `docker.io/library/golang:1.26-alpine` |
| `PARTNER_RUNTIME_IMAGE` | `scratch`（空运行层，无需下载） |
| `PARTNER_DB_IMAGE` | `pgvector/pgvector:pg17` |

如果失败步骤为 `npm ci` 或 `go mod download`，可在 `.env` 分别设置 `PARTNER_NPM_REGISTRY` 或 `PARTNER_GOPROXY`，使用可信的依赖源，再执行 `docker compose up -d --build`。

### 应用退出或网页无法访问

先检查状态和日志：

**Bash / Zsh · Fish**

```sh
docker compose ps -a
docker compose logs --tail=150 partner db
```

| 现象 | 处理方式 |
| --- | --- |
| 非回环监听要求访问令牌 | 在 `.env` 设置 `PARTNER_ACCESS_TOKEN`，再 `up -d --force-recreate partner` |
| 数据库密码认证失败 | 使用现有数据库角色的真实密码；修改 `.env` 不会改变已有数据库中的密码 |
| 8000 端口占用 | 停止另一个开发后端或占用服务；默认网页端口写在 Compose 中 |
| 5432 端口占用 | 设置 `PARTNER_DB_PORT`；宿主机开发同步修改数据库 URL |
| YAML 无法保存或重载 | 核对实际配置路径、目录写权限与文件 UID/GID；不要把默认配置改为单文件只读挂载 |
| 网页 401 | 使用当前生效的访问令牌；修改 `.env` 后先重建应用容器 |
| 网页可打开但不能对话 | 在后台填写文字模型、分配角色并测试，检查服务地址、模型和密钥 |
| 图片或语音入口未启用 | 为对应连接声明能力，并分配 vision、STT 或 TTS 角色 |
| 配置 embedding 后暂时没有语义召回 | 检查记忆更新开关、后台失败任务及嵌入接口；首次回填异步完成，新模型或版本需重新生成向量 |

架构说明见 [架构与接口](architecture.md)，现有能力与配置概览见 [项目说明](../README.md)。

## 移动客户端与系统日历

手机请安装 [Android 客户端](android-client.md)或[原生鸿蒙客户端](harmony-client.md)。桌面日历需在用户会话中安装[日历连接器](calendar-connectors.md)。手机和桌面各自向系统申请日历权限，日程到点后由写入的系统日历提醒。

## 联网与浏览器

可以使用[浏览器搜索与网页读取](web-search.md)。使用 Docker 时，可将 `browser` 追加到 `.env` 的 `COMPOSE_PROFILES`，例如 `https,browser`，再按常规构建。已更新主服务时只需 `docker compose --profile browser up -d browser`。仅 API 模式无需安装浏览器。

## 本地 MCP 工具

计算器、时区与日期直接由 Go 服务提供，默认关闭。在「管理后台 → 工具与通知 → MCP 工具」启用并保存。使用 Playwright 读取网页时，首次构建执行 `docker compose --profile playwright up -d --build`。已更新主服务的部署只需补充启动 `docker compose --profile playwright up -d playwright`。离线构建包只包含主服务，浏览器镜像需另行准备。详见[本地 MCP 配置和使用范围](mcp-presets.md)。

## 可选外部服务

所有模型能力保留通用兼容配置。管理后台可添加硅基流动、Groq Whisper、Azure Speech、ElevenLabs TTS、Gemini 对话与看图预设，再分别绑定用途；搜索支持通用 JSON、Tavily、SearXNG。密钥可在后台、YAML secrets 或 `.env` 中维护。协议、字段与文件示例见 [外部服务配置](services.md)。预设不会自动绑定用途或发起外部请求。

## 最小运行层检查

Go 后端使用 `CGO_ENABLED=0` 静态编译。默认 `scratch` 运行层复制官方 Go 构建镜像的公开 CA 证书，提供可写 `/tmp` 和 UID/GID 65532 用户；程序内置时区数据库，支持日历与提醒。更新继续使用现有数据与配置卷，不需要重新初始化数据库。

可先构建应用，再检查实际容器中的用户、CA、时区和临时目录：

**Bash / Zsh**

```bash
docker compose build partner &&
    docker compose run --rm --no-deps partner /app/partner --check-runtime &&
    docker compose up -d
```

**Fish**

```fish
docker compose build partner
and docker compose run --rm --no-deps partner /app/partner --check-runtime
and docker compose up -d
```

检查成功返回 `status: ok`。它不会读取 `.env`、连接数据库或调用模型。运行层仍支持 `PARTNER_RUNTIME_IMAGE` 覆盖；替换构建镜像时需要保留兼容工具链及 `/etc/ssl/certs/ca-certificates.crt`。
