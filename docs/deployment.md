# 源码部署与备份

只想运行栖伴时，请用[公开镜像部署](quickstart.md)，无需编译。本文介绍如何用仓库根目录的 Compose 文件构建源码，以及如何备份和维护部署。网页由 Go 服务提供，不需要另外启动前端服务；Node.js 仅在镜像构建阶段使用，宿主机无需安装 Go、Node.js 或 npm。

Compose 分别编译 PC Web（React）、独立管理后台（React）与 Go 后端，最终镜像包含两份网页产物。移动客户端单独构建，见 [Android 文档](android-client.md)和[鸿蒙文档](harmony-client.md)。

本文命令以 Linux 和 **fish** 为例，均在项目根目录执行。Docker 命令使用 `sudo`；已配置 rootless Docker 或当前用户已有服务访问权限时，可以去掉 `sudo`，但应始终使用同一个 Docker 上下文。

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

```fish
docker compose version
sudo docker info
```

第一条应显示 Compose 版本，第二条应能连接 Docker 服务。Linux 系统级 Docker 尚未启动时执行：

```fish
sudo systemctl start docker
```

rootless Docker 使用自己的用户服务，无需执行上面的系统服务命令。Compose 缺失的处理见后文故障排查。

### 创建部署配置

进入项目根目录，本机路径为：

```fish
cd ai-partner
```

首次创建 `.env`，已有文件会保留：

```fish
if not test -f .env
    cp .env.example .env
end
chmod 600 .env
```

用编辑器打开 `.env`，至少设置以下两项，替换示例值：

```dotenv
POSTGRES_PASSWORD=替换为独立的强数据库密码
PARTNER_ACCESS_TOKEN=替换为独立的随机个人访问令牌
```

可运行两次 `openssl rand -hex 32` 分别生成密码和令牌。上面的 `KEY=value` 是 **写入文件的内容**，无需在 fish 中执行，也不要 `source .env`。访问令牌用于首次连接和独立管理登录，与模型API Key分开。客户端会话与管理会话分别保存；普通客户端凭据不能访问后台配置API。

如果官方依赖源下载超时，可在 `.env` 加入以下构建配置；已有相同键时修改原行：

```dotenv
PARTNER_NPM_REGISTRY=https://registry.npmmirror.com
PARTNER_GOPROXY=https://goproxy.cn,direct
```

这两项仅控制构建阶段的依赖下载，不改变基础镜像仓库，也不改变运行时的模型服务地址。

### 构建并启动

先校验配置，再部署；`and` 保证校验失败时不会继续执行：

```fish
sudo docker compose config --quiet
and sudo docker compose up -d --build
```

Compose 会构建前端、编译 Go 后端、生成运行镜像，先等待数据库健康，再启动应用。Go 后端启动时自动执行数据库迁移，首次部署无需手动建表。

默认容器部署无需复制 `config/partner.example.yaml` 到宿主机的 `config/partner.yaml`。应用首次启动会在配置卷中创建实际配置；模型尚未配置时，仍可先打开管理后台。

### 确认启动结果

```fish
sudo docker compose ps
sudo docker compose logs --tail=100 partner
curl --fail --silent --show-error http://127.0.0.1:8000/api/health
```

应看到数据库为 `healthy`、应用为运行状态，健康接口包含 `"status":"ok"` 和 `"auth_required":true`。健康检查验证应用和数据库连通性，模型连接需要在后台单独测试。

打开聊天网页，输入 `.env` 中的 `PARTNER_ACCESS_TOKEN` 完成客户端登录；配置模型时另开 `/admin/`，用同一管理访问令牌完成独立管理登录。普通客户端只提供本机行为设置。

## 首次配置模型与功能

在管理后台先使用或建立「协议兼容配置」，再配置「服务连接与密钥」「模型与操作」「用途绑定」。直接复用内置兼容方案可从服务连接开始；每页只保存自身范围，新增预设附带模型与连接一起保存，其他草稿保留。根地址包含实际服务的版本前缀，具体路径由兼容配置或模型操作维护。概念与完整步骤见[框架说明](framework.md)和[后台配置](admin-configuration.md)。

| 角色 | 所需能力 | 用途与配置要求 |
| --- | --- | --- |
| 文字对话 | `chat` | 日常文字交流，开始使用前需配置 |
| 记忆整理 | `chat` | 自动从用户原话提取或更新记忆，须支持约定 JSON；可与文字对话共用模型 |
| 短期会话摘要 | `chat` | 维护滚动摘要与话题、目标、未解决问题；默认跟随记忆模型 |
| 图片理解 | `vision` | 含图片的上下文使用此连接，当前支持 PNG/JPEG |
| 语音识别 | `stt` | 录音或音频文件转文字，用户确认发送后进入对话 |
| 语音合成 | `tts` | 点击回复进行播报，须填写服务支持的音色，输出 MP3 或 WAV |
| 向量嵌入 | `embedding` | 配置后后台自动生成和回填向量，参与混合召回 |
| 结果重排 | `rerank` | 可选，通过 `/rerank` 兼容服务重新评估候选相关性 |

一个 API 可以维护多个模型，一个模型可声明多种能力并被多个用途复用；温度和输出上限可按用途覆盖。图片、STT、TTS 等可选角色未分配时保持关闭。当前适配 `/chat/completions`、`/audio/transcriptions`、`/audio/speech`、`/embeddings` 和 `/rerank` 兼容接口，另内置火山双向流式 ASR 与流式 TTS 适配器，其他厂商协议可新增适配器。

保存配置后分别执行模型接口测试和配置概览的用途验证，再发送一条文字消息验证流式回复。模型STT测试未选择录音时用静音样例检查协议；识别用途验证要求人声录音，两类结果独立。局域网HTTP网页禁止录音；安全本机回环HTTP（localhost、127.0.0.1、[::1]）与可信HTTPS仍检查麦克风权限及浏览器能力。上传已有录音仍保留。通话默认采用独立流式ASR/TTS，另保留分段HTTP兼容模式；原移动 Web 已退役。实时语音的模型与密钥配置、WebSocket 反向代理要求见 [流式语音说明](realtime-voice.md)。

长期记忆默认每 4 轮自动整理，可配置 3–5 轮。每条合格文字会额外调用记忆模型判断语义，持续采用偏好、保存、修正或遗忘要求可立即处理，不依赖固定关键词；普通判断不显示保存提示，实际更新显示任务结果。无需逐轮勾选或逐条确认。具体流程见 [记忆系统](memory.md)。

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

`.env` 中只有 Compose `environment` 已声明的值才会进入应用容器。当前传入的是数据库连接、数据库密码、访问令牌和 `PARTNER_MODEL_API_KEY`；其他 `PARTNER_MODEL_*` 密钥若要通过环境变量提供，需要同时补充 Compose 的 `environment`。直接在后台保存密钥更方便。

### 配置生效规则

文件配置优先级为：**非空进程环境变量 > YAML > 默认值**。后台会标明环境覆盖项；希望从后台管理某项时，应取消对应环境覆盖。

| 修改内容 | 如何生效 |
| --- | --- |
| 后台保存人格、密钥、记忆策略 | 下一次请求使用新配置 |
| 保存模型库，或从 YAML 显式导入模型 | 事务保存，下一次请求使用新模型和用途绑定 |
| 手工修改实际 YAML 中的业务配置 | 在「系统与文件」点击「从文件重载」，或重启应用 |
| YAML 中的监听地址、数据库连接等系统项 | 保存后重启应用；环境覆盖项仍以环境为准 |
| `.env` 中的访问令牌、模型密钥等容器环境 | 执行 `sudo docker compose up -d --force-recreate partner` |
| npm 源、Go 模块源、基础镜像或应用源码 | 执行 `sudo docker compose up -d --build` |

`docker compose restart` 沿用现有容器环境，不会更新修改后的环境变量，参见 [Compose restart 说明](https://docs.docker.com/reference/cli/docker/compose/restart/)。容器内监听地址、配置路径和前端目录由 Dockerfile 设置，不由宿主机 `.env` 中同名项自动控制。

### 直接编辑默认配置卷中的 YAML

不需要进入容器运行 shell。默认运行层为 `scratch`，只包含应用及运行必需文件，不包含 `sh`、编辑器等工具。可先复制实际配置到本机，期间暂停其他后台配置修改：

```fish
mkdir -p .data/config-edit
chmod 700 .data/config-edit
sudo docker compose cp partner:/app/config/partner.yaml .data/config-edit/partner.yaml
sudo chown (id -u):(id -g) .data/config-edit/partner.yaml
chmod 600 .data/config-edit/partner.yaml
cp .data/config-edit/partner.yaml .data/config-edit/partner.before.yaml
```

用编辑器修改 `.data/config-edit/partner.yaml`，然后保留应用用户所需的所有权复制回去：

```fish
sudo chown 65532:65532 .data/config-edit/partner.yaml
and sudo docker compose cp -a .data/config-edit/partner.yaml partner:/app/config/partner.yaml
```

`cp -a` 会保留源文件 UID/GID，见 [Compose cp 说明](https://docs.docker.com/reference/cli/docker/compose/cp/)。回到「管理后台 → 系统与文件」，点击「从文件重载」，确认校验通过；如果修改了模型，还需在「模型库」点击「从 YAML 导入模型」。文件有误时，正在运行的实例会保留原有效配置；修正文件后再重载，避免直接重启到错误配置。

若自行改为宿主机目录挂载，应挂载整个配置目录，并让容器用户 `65532:65532` 能读取、创建和原子替换文件。启用 SELinux 的宿主机还需正确的挂载标签。已有配置先从卷迁出；空目录或示例文件不能替代现有配置备份。

## 日常启动与更新

| 操作 | 命令 |
| --- | --- |
| 启动已有部署 | `sudo docker compose up -d` |
| 查看状态 | `sudo docker compose ps` |
| 持续查看应用日志 | `sudo docker compose logs -f --tail=100 partner` |
| 查看数据库日志 | `sudo docker compose logs --tail=100 db` |
| 重启应用 | `sudo docker compose restart partner` |
| 停止应用与数据库 | `sudo docker compose stop` |
| 删除容器与网络，保留命名卷 | `sudo docker compose down` |
| 源码更新后重新构建部署 | `sudo docker compose up -d --build` |

跟随日志时按 Ctrl+C 只退出日志查看。服务使用 `restart: unless-stopped`；Docker 服务启动后会按策略恢复容器，手动停止的容器需要再次启动。

更新前先备份数据库和配置，再更新源码并重新构建。重新构建不会清空命名卷，也不会用示例覆盖已保存的模型配置。应用启动会运行新增数据库迁移；回退旧程序前需要确认它是否兼容更新后的数据库。

`docker compose down -v` 会删除本项目的命名卷，包含数据库和后台配置，不能用于日常重启。数据库镜像保持 PostgreSQL 17 系列，跨大版本升级需要单独迁移数据。0.8.9 启动时自动迁移至版本 27，升级前应同时备份 PostgreSQL 和配置卷。旧版 pending 记忆不会自动变成有效事实。

## 数据与配置备份

备份应同时保留 PostgreSQL、实际 YAML 和 `.env`。网页 JSON 导出和后台脱敏 YAML 下载不含完整密钥，不能替代部署备份；当前也没有 JSON 导入接口。

以下操作适用于默认命名卷部署。短暂停止应用以避免备份期间继续写入，数据库保持运行。依次执行并检查结果：

```fish
umask 077
set -l partner_backup_dir .backups/(date +%Y%m%d-%H%M%S)
mkdir -p "$partner_backup_dir"
sudo docker compose stop partner
and sudo docker compose exec -T db pg_dump -U partner -d partner -Fc > "$partner_backup_dir/partner.dump"
and sudo docker compose cp -a partner:/app/config/partner.yaml "$partner_backup_dir/partner.yaml"
and cp .env "$partner_backup_dir/.env"
```

无论备份成功与否，都应恢复应用运行；失败的备份先排查，不能视为完整备份：

```fish
sudo docker compose start partner
```

成功后，备份目录应包含 `partner.dump`、`partner.yaml` 和 `.env`。`-a` 保留 YAML 的容器用户所有权；这两个配置文件可能含明文密钥，应保持备份目录私有并保存到另一存储位置。

恢复时使用全新空数据库：先恢复 `.env` 并启动 `db`，通过 `pg_restore` 导入 dump，再把 YAML 恢复到应用的配置卷并保留 `65532:65532`、`0600` 权限，最后启动应用并检查健康接口。已有数据环境应先另行备份，避免把恢复操作直接叠加到正在使用的数据库。

## 本地开发与直接运行

### 启动开发服务

需要 Go 1.26+、Node.js 24 与 npm，以及 PostgreSQL 17 / pgvector。数据库可以复用 Compose，前后端在宿主机运行：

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

```fish
sudo docker compose up -d db
go -C backend mod download
npm --prefix frontend ci
node scripts/dev.mjs
```

开发网页为 <http://127.0.0.1:5173>，后台为 <http://127.0.0.1:5173/admin>；Vite 将 `/api` 代理至 `127.0.0.1:8000`。Ctrl+C 停止开发前后端，数据库容器保持运行。前端支持热更新，后端源码修改后需要重启脚本。

从完整容器部署切换开发时，先执行 `sudo docker compose stop partner` 释放 8000 端口。开发模式默认读取宿主机 YAML，不会自动复用容器配置卷。

若数据库端口改为 `PARTNER_DB_PORT=5433`，宿主机后端还需设置：

```dotenv
PARTNER_DATABASE_URL=postgresql://partner@127.0.0.1:5433/partner?sslmode=disable
```

完整容器部署仍通过内部地址 `db:5432` 访问数据库，不受宿主机映射端口影响。

### 构建后直接运行 Go 程序

在上述开发依赖已安装、数据库已启动的基础上执行，需要 Make：

```fish
make build
.bin/partner
```

此时 Go 同时提供网页和 API，访问 <http://127.0.0.1:8000>，运行时不需要 Node.js。命令在前台运行，Ctrl+C 停止；长期后台部署优先使用 Compose。

## 局域网访问

Compose 默认将网页端口绑定到本机 `127.0.0.1`。需要让同一局域网内的手机或电脑访问时，在 `.env` 增加宿主机实际的局域网 IPv4，例如：

```dotenv
PARTNER_HTTP_BIND_ADDRESS=192.168.1.15
```

保留现有 `PARTNER_ACCESS_TOKEN`，然后在项目根目录重新构建并创建应用容器：

```fish
sudo docker compose up -d --build partner
```

其他设备与服务器连接同一局域网后，打开 `http://192.168.1.15:8000/`（PC 网页）；后台为 `/admin`。原生应用的后端根地址填写 `http://192.168.1.15:8000`，实际连接还受平台明文网络策略限制，正式使用建议配置 HTTPS。

这个变量控制 Docker 对外发布的地址，与容器内 Go 的 `PARTNER_ADDR` 不同。指定局域网 IP 后，本机也使用该 IP 访问；网卡 IP 变化时需修改变量并重建容器。数据库仍使用本机回环映射。网页与 API 同源时无需添加额外 CORS 来源。

普通 HTTP 局域网网址可用于文字、图片和后台功能；浏览器实时通话需要 HTTPS 安全上下文，直接通过局域网 HTTP 打开不会获得麦克风能力。需要语音时使用受设备信任的 HTTPS 入口；HTTPS 页面也应连接同源的 HTTPS/WSS 后端。

项目提供 `https` Compose profile，新模板默认启用；证书由网关自动提供，用户在网页中下载或扫码安装。局域网 IP 与设备引导见 [局域网 HTTPS](lan-https.md)。

网关的监听地址、端口、转发目标及自定义 Caddyfile 可直接配置，外部 Caddy/Nginx 示例见 [网关配置](gateway.md)。原生 Android 不依赖浏览器收音能力，网页麦克风仍遵守浏览器安全上下文规则。

## 远程访问

在服务器部署时，`127.0.0.1` 指服务器自身。单人远程使用可保留现有端口映射，通过 SSH 转发：

```fish
ssh -N -L 18000:127.0.0.1:8000 user@server
```

保持 SSH 连接，在自己电脑打开 <http://127.0.0.1:18000>，管理后台为同地址下的 `/admin`，仍需个人访问令牌。

若使用域名，配置 HTTPS 反向代理到 `127.0.0.1:8000`，让网页与 API 使用同一来源；转发原始 Host，关闭 SSE 响应缓冲并设置足够的上游超时。数据库端口保留回环映射，无需公开。前后端跨来源部署时，需在后端配置允许的完整来源地址，并重启应用。

## 常见故障排查

### Compose 无法识别命令

出现 `unknown shorthand flag: 'd' in -d` 或无法识别 `docker compose` 时，先检查 `docker compose version`。`up -d db` 中参数位置正确，应先修复 Compose 安装。

本机使用 Fedora 系统仓库的 Moby / docker-cli，对应组件为：

```fish
sudo dnf install docker-compose
sudo systemctl start docker
docker compose version
```

其他 Docker 安装来源应使用配套 Compose 组件，避免混装。

### 离线更新应用容器

已有部署的数据库正在运行，且 Docker Hub 无法访问时，可在项目根目录使用以下命令。升级前请先[备份数据与配置](#数据与配置备份)。首次部署仍需准备数据库镜像，HTTPS 网关也需要自己的镜像。

```fish
python3 scripts/prepare_offline.py
and sudo docker compose -f compose.yaml -f deploy/compose.offline.yaml up -d --build --no-deps partner
and curl --retry 10 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8000/api/health
```

第一步使用与服务器架构相同的 Linux、Python 3、Go 1.26+、Node.js 24 和 npm。需已有 Go 模块缓存和两个前端的依赖。缺少依赖时可在联网环境先执行 `go -C backend mod download`、`npm --prefix frontend ci` 和 `npm --prefix admin ci`。构建目录 `.build/partner-offline/` 包含静态程序、两份网页、系统 CA 证书包、示例配置与独立 Dockerfile，不含项目 `.env` 或 `config/partner.yaml`。请使用可信构建机，源码变更后重新生成此目录。

已经准备好该目录时，直接执行第二、三步即可。Compose 使用内置 Docker 构建器从 `scratch` 复制本地产物，无需拉取 Node 或 Go 镜像。保留原项目名、端口、环境变量和命名卷，只更新 `partner`。如果使用自行配置的远程构建器或容器化构建器，需确保构建器本身可用。正常联网构建仍使用原来的 `compose.yaml`。

### 基础镜像元数据连接重置

当前默认运行层已改为 `scratch`，不再依赖 GCR。若仍显示 `gcr.io/distroless/static-debian12:nonroot`，检查 `.env`、Compose 附加文件或命令行是否仍覆盖 `PARTNER_RUNTIME_IMAGE` / `RUNTIME_IMAGE`；删除该覆盖或设置 `PARTNER_RUNTIME_IMAGE=scratch`，然后重新构建。

失败位置为 `load metadata for ...` 或 Docker Hub manifest 时，可先[离线更新应用容器](#离线更新应用容器)，或修复 Docker 守护进程到对应仓库的连接。这一步尚未执行 npm 或 Go 下载，修改它们的源无效。

终端代理不会自动成为 Docker 守护进程代理；构建 `RUN` 命令的网络代理也需要单独处理，参见 [Docker 守护进程代理配置](https://docs.docker.com/engine/daemon/proxy/)。`198.18.*` 目标地址可能来自代理的 Fake-IP，需结合 sing-box 路由检查，不能只凭该地址判断代理软件。

仓库提供本机 sing-box 修复脚本，仅适用于 `/usr/local/bin/sing-box`、`/etc/sing-box/config.jsonc` 和系统级 Docker 的既有部署。需要 Python 3，先检查：

```fish
python3 scripts/configure_docker_proxy.py --check
```

确认适用后应用；此操作会增加回环 mixed 代理入口，并重启 sing-box 和 Docker 系统服务：

```fish
sudo python3 scripts/configure_docker_proxy.py
and sudo docker compose up -d --build
```

脚本使用独立附加文件与 systemd drop-in，保留原 sing-box 配置。它在重启 Docker 前验证 Docker Hub 中默认 Node 和 Go 镜像的元数据，失败时尝试恢复附加配置和服务。其他机器不要直接套用本机路径模板。

也可在 `.env` 使用可访问仓库中的兼容镜像引用：

| 变量 | 默认镜像 |
| --- | --- |
| `PARTNER_NODE_IMAGE` | `docker.io/library/node:24-alpine` |
| `PARTNER_GO_IMAGE` | `docker.io/library/golang:1.26-alpine` |
| `PARTNER_RUNTIME_IMAGE` | `scratch`（空运行层，无需下载） |
| `PARTNER_DB_IMAGE` | `pgvector/pgvector:pg17` |

### npm 或 Go 模块下载超时

| 失败位置 | `.env` 配置 |
| --- | --- |
| `RUN npm ci`、`registry.npmjs.org` 超时 | `PARTNER_NPM_REGISTRY=https://registry.npmmirror.com` |
| `RUN go mod download`、`proxy.golang.org` 超时 | `PARTNER_GOPROXY=https://goproxy.cn,direct` |

保存后重新执行：

```fish
sudo docker compose up -d --build
```

宿主机的 npm 配置或 `go env -w GOPROXY=...` 不会自动传入镜像构建。无需删除锁文件或关闭校验。Go 的逗号回退仅在代理返回 404/410 时生效，网络超时不会触发 `direct`，应选择构建环境实际可达的源。

独立 Web 验收栈使用 `.env.web-test` 和 `PARTNER_TEST_GOPROXY` / `PARTNER_TEST_NPM_REGISTRY`，不继承正式 `.env` 中以上两项。可以执行 `python3 scripts/prepare_web_test_env.py --download-source china`，只更新测试下载源并保留已有密码和令牌；随后用测试 Compose 重建，详见[测试构建下载故障处理](testing/web-test-prerequisites.md#测试镜像下载-gonpm-依赖超时)。

并行阶段出现 `CANCELED` 常是另一阶段失败的结果，应定位标记为 `ERROR` 的阶段。`current commit information was not captured` 是提交元信息警告，不能据此判断 npm 或 Go 下载失败。

### 应用退出或网页无法访问

先检查状态和日志：

```fish
sudo docker compose ps -a
sudo docker compose logs --tail=150 partner db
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

## 新客户端、工具与本地日历

当前 Dockerfile 构建 `frontend/` PC 主站和 `admin/` 管理后台，分别存放在 `/app/frontend/dist` 和 `/app/admin/dist`，由 Go 挂载到 `/` 与 `/admin/`。PC 日程、配置和通话均有桌面界面，不跳转移动端。保持原有命令即可：

```fish
sudo docker compose up -d --build
```

容器构建不再下载移动编译 SDK。Docker 镜像拉取、npm 和 Go 模块是不同的网络阶段，应按日志中的失败步骤处理；现有代理、镜像和 GOPROXY 配置继续生效。

部署后在 `/admin/` 的「工具与通知」配置联网策略及通知，模型库可单独绑定工具规划模型。PC `/agenda` 与 Android 日程页分别提供日程、提醒、通知回执和设备查看；移动端原生包还可授权本机日历。后台修改不要求重新构建前端；监听地址等运行配置仍需要重启。

GNOME、macOS、Windows 的系统日历连接器在用户桌面会话中单独运行，不能放入无桌面会话的 Go 容器冒充系统日历。安装步骤见 [日历连接器](calendar-connectors.md)。手机包构建见 [Android](android-client.md)，原生包不由 `docker compose` 生成。

## 联网与浏览器

从 0.8.15 起可使用[浏览器搜索与网页读取](web-search.md)。使用 Docker 时，可将 `browser` 追加到 `.env` 的 `COMPOSE_PROFILES`，例如 `https,browser`，再按常规构建。已更新主服务时只需 `sudo docker compose --profile browser up -d browser`。仅 API 模式无需安装浏览器。

## 本地 MCP 工具

计算器、时区与日期直接由 Go 服务提供，默认关闭。在「管理后台 → 工具与通知 → MCP 工具」启用并保存。使用 Playwright 读取网页时，首次构建执行 `sudo docker compose --profile playwright up -d --build`。已更新主服务的部署只需补充启动 `sudo docker compose --profile playwright up -d playwright`。离线构建包只包含主服务，浏览器镜像需另行准备。详见[本地 MCP 配置和使用范围](mcp-presets.md)。

## 可选外部服务

所有模型能力保留通用兼容配置。管理后台可添加硅基流动、Groq Whisper、Azure Speech、ElevenLabs TTS、Gemini 对话与看图预设，再分别绑定用途；搜索支持通用 JSON、Tavily、SearXNG。密钥可在后台、YAML secrets 或 `.env` 中维护。协议、字段与文件示例见 [外部服务配置](services.md)。预设不会自动绑定用途或发起外部请求。


### 最小运行层检查

Go 后端使用 `CGO_ENABLED=0` 静态编译。默认 `scratch` 运行层复制官方 Go 构建镜像的公开 CA 证书，提供可写 `/tmp` 和 UID/GID 65532 用户；程序内置时区数据库，支持日历与提醒。更新继续使用现有数据与配置卷，不需要重新初始化数据库。

可先构建应用，再检查实际容器中的用户、CA、时区和临时目录：

```fish
sudo docker compose build partner
and sudo docker compose run --rm --no-deps partner /app/partner --check-runtime
and sudo docker compose up -d
```

检查成功返回 `status: ok`。它不会读取 `.env`、连接数据库或调用模型。运行层仍支持 `PARTNER_RUNTIME_IMAGE` 覆盖；替换构建镜像时需要保留兼容工具链及 `/etc/ssl/certs/ca-certificates.crt`。

本机检查脚本、逐项预期、实际结果和未完成的容器用例见 [运行层测试用例与报告](testing/runtime-scratch-20261201.md)。本机自检不能替代实际容器验证。

参考：[Docker scratch](https://docs.docker.com/build/building/base-images/)、[Go 内置时区数据库](https://pkg.go.dev/time/tzdata)。


## 独立管理与Android连接

PC 聊天与管理后台分别使用 `frontend/dist`、`admin/dist`。`PARTNER_ADMIN_DIR` / `server.admin_dir` 控制后台静态目录，修改运行目录需重启。Docker镜像已包含两个网页产物；常规 `sudo docker compose up -d --build` 会一并更新并应用最新数据库迁移。

升级后已有普通登录不授予管理权限，需要在独立后台完成管理登录。退出聊天不会退出管理后台，退出管理后台也不会撤销Android设备凭据。初次管理令牌仍受现有环境变量或受保护YAML管理。

Android App在「连接与设置」分别提供局域网、IP＋端口和HTTPS。网络测试只访问健康接口，不改变当前连接。HTTP模式支持原生收音和WS实时通话；有效证书HTTPS使用标准校验。后台模型配置、Android打包及原生验收边界见[Android客户端说明](android-client.md)。

## 0.4.0后端与原生Android 0.4.0升级

在项目根目录执行：

```fish
sudo docker compose up -d --build partner
```

更新包含独立通话、能力自检、语音消息音频存储及第10、11版迁移。使用原有数据库、配置和数据卷，普通文字历史不被猜测拆分。随后安装新Android APK；构建APK不会重启或更新Go容器。

语音气泡使用消息STT绑定，实时通话使用单独的流式ASR/TTS绑定。管理员仍需在后台启用自动工具并按需配置搜索服务；软件更新不等于已经开通外部搜索。部署后GET`/api/health`应显示0.4.0；已登录的`/api/capabilities`中`voice.audio_messages`和`conversations.independent_calls`应为true。

操作与验收边界见[原生Android说明](android-client.md)和[本轮验收报告](testing/companion-features-20261205.md)。

后台入口、各页保存范围、Tavily填写与版本冲突恢复步骤，见[后台配置指南](admin-configuration.md)。

## 0.5.0 日程执行升级

独立提醒已移除，日程必须写入已授权系统日历并设置原生提醒。按正常流程重新构建 Go/Web 后，覆盖安装新版 APK，在“日程 → 本机日历”选择账户。迁移 17 停用旧活动用户提醒和未发送队列，Android 清理旧应用闹钟；历史保留，不自动写入设备，需要保留的旧提醒重新创建为日程。详见[系统日历方案](tools-and-reminders.md)及[验证边界](testing/system-calendar-only-20261212.md)。

## 0.6.0 隐私与机器人升级

正常更新 Go/Web 并覆盖安装 0.6.0 APK，启动自动增加会话角色归属与生平快照（迁移18）。旧会话归属原助手并保留；后台已审核角色可在客户端分别聊天，共享个人长期记忆。新增机器人可“审核并添加”，无需切换默认。移动权限在“我的 → 隐私设置”控制，聊天只展示需本人点击的授权入口；使用与验证边界见[隐私与机器人](privacy-and-companions.md)。

## 0.6.1 Android 日历与动效更新

覆盖安装同签名的 0.6.1 APK，保留本机连接及已有日历账户。日程页的入口调整为“本机日历”，各层级提供返回；其他已注册设备放入二级页。隐私开关和原生交互动效一并更新。本轮后端协议、配置与数据库迁移保持 0.6.0／18，无需为该客户端更新重建已升级的 Go 服务。详见[Android 客户端](android-client.md#日历导航与交互动效061)。

## 0.6.2 默认系统日历与导航

按既有部署命令更新 Go／后台，覆盖安装 Android 0.6.2；本次没有新数据库迁移。日历权限仍在“我的 → 隐私设置”授予，默认自动连接本机一份日历；多份和其他设备管理移至“我的 → 应用设置 → 日历管理”。服务端规划优先本轮手机的默认日历，后台导航与错误提示采用新名称。见[导航与默认行为](design/native-calendar-navigation-20261212.md)。

## 0.7.0 手机原生工具与分享

先运行 `sudo docker compose up -d --build` 更新 Go／PC Web／管理后台，确认健康检查，再覆盖安装同签名 Android 0.7.0。后端自动运行迁移 19，新增设备动作表，不清空原聊天、记忆与配置；无需新增 API Key。旧后端未声明设备动作协议时，新客户端不开放相关工具。

聊天中的时钟、地图、联系人、拨号器和设置操作需用户点击卡片；设置提供首页及 22 个分类快捷入口。权限开关统一在“我的 → 隐私设置”。系统分享进入审核与草稿，不自动发送。日程提醒继续通过系统日历，闹钟／倒计时交由系统时钟。卓易通是否将标准 Android 接口转发到鸿蒙原生应用仍需真机验收。见[手机原生能力](native-device-capabilities.md)与[测试报告](testing/native-device-actions-20261212.md)。

## 0.8.0 多机器人、分享直达与本人声纹

按既有命令 `sudo docker compose up -d --build` 更新 Go／PC／后台，启动自动运行迁移 20，增加一次定位结果、通用文件和消息接收编号。随后覆盖安装同签名 Android 0.8.0。旧数据与密钥保留，不需要声纹云服务或新增 API Key；声纹验证在 Android 本机运行。

后台先审核人物档案，再到“机器人管理”绑定并启用。旧的默认／已审核角色按原编号保留为可配置机器人；显式保存后以 `settings.robots` 的启用与绑定为准，退休 `biographies.active_id` 的单一生效语义。客户端默认加载最近聊天，分享选择接收机器人后直接发送。详见[0.8.0 设计与升级](design/companion-sharing-voiceprint.md)。
