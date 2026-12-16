# 栖伴 · Partner

[项目网站](https://lemon956.github.io/ai-partner/) · [快速开始](docs/quickstart.md) · [管理后台](docs/admin-configuration.md) · [工作原理](docs/principles.md) · [镜像与网站维护](docs/publishing.md)

**使用预构建镜像**　下载 [compose.yaml](https://lemon956.github.io/ai-partner/compose.yaml)，按[首次部署指南](docs/quickstart.md)创建 `.env` 后运行 `docker compose up -d`。应用镜像 `ghcr.io/lemon956/ai-partner:0.8.17` 包含聊天网页、独立管理后台与 Go 服务，数据库单独运行。

个人单用户陪伴助手，**PC Web 使用 React / TypeScript，Android 使用 Kotlin，HarmonyOS 使用 ArkTS 和 ArkUI**。各端独立实现界面和导航，共用 **Go + PostgreSQL + pgvector**。前后端通过 HTTP / SSE 通信；后端统一管理人格、模型连接、长期记忆及后台任务。

文档已按整体框架整理：[文档导航](docs/README.md) → [框架概念与配置边界](docs/framework.md) → [系统架构](docs/architecture.md)。框架区分模型能力、调用方式、驱动、兼容配置、服务连接、模型操作、用途绑定和业务执行器，覆盖文字/图片、记忆与检索、语音、工具、日历提醒、身份和部署。

首次部署与日常启动见 [部署与启动文档](docs/deployment.md)，包含 Docker Compose 一键部署、fish 命令、模型初始化、配置文件管理、更新备份与常见故障排查。

网关支持 `.env` 配置、挂载自定义 Caddyfile 和接入外部 Caddy/Nginx，见 [网关配置与示例](docs/gateway.md)。

火山模型的强记忆方案、首次自动应用规则、独立语音 Key 与验证状态见 [火山模型配置](docs/volcengine.md)。

显式协议适配器、调用流程、类型化模型、录音转文字异步任务及新版 YAML 示例见[协议配置指南](docs/model-protocols.md)。各能力的可选服务预设与密钥说明见 [外部服务配置](docs/services.md)。支持硅基流动、Groq Whisper、Azure Speech、ElevenLabs TTS、Gemini 对话与看图，以及 Tavily 搜索；预设按需添加，功能用途分别绑定。

新增原生语音任务、Realtime 转写、Bedrock Converse 及 OAuth2/SigV4/HMAC 配置见[原生协议示例](config/native-protocols.example.yaml)与[验证报告](docs/testing/protocol-expansion-20261209.md)。这些新增协议尚未进行真实账号验收；整体市场协议覆盖仍有缺项，见[覆盖审计](docs/protocol-coverage-audit-20261209.md)。

原生 gRPC / Protobuf 可配置描述符、RPC 方法、Metadata、消息及事件映射，支持单次、服务端流和实时 ASR/TTS 双向流；见[接入说明](docs/grpc-models.md)与[配置示例](config/grpc.example.yaml)。

0.8.17 增加[Agent 链路追踪](docs/agent-tracing.md)。在「管理后台 → 工具与用量 → 链路追踪」查看单次请求的执行时间线、模型重试与用量、工具渠道和异步回执。首次启动会自动升级 PostgreSQL 架构至 28。

0.8.16 支持在聊天和通话里[追问工具来源](docs/web-search.md#在对话中核对来源)。助手可依据实际记录说明当时用了哪个搜索服务、是否切换过渠道、有没有打开原文。

0.8.15 增加[联网与浏览器](docs/web-search.md)。支持无密钥浏览器搜索、HTTP 正文提取、动态渲染和可选截图。可复用本机 Chrome、独立无头浏览器容器或远程 CDP，搜索 API 和 MCP 均可选。

0.8.14 在普通聊天中统一规划[声音、图片与视频生成](docs/chat-media.md#消息朗读与音频生成)。声音创作使用独立的音频生成模型，语音回复保留消息朗读。可在后台开启[本地 MCP 工具](docs/mcp-presets.md)，包括计算器、时区与日期、Playwright 网页读取。

0.8.7 修复 [通话内授权与闹钟确认](docs/privacy-and-companions.md#实时通话内授权和闹钟)。从 0.8.6 升级请同时更新 Go 服务和原生客户端。数据库仍为迁移 22。

0.8.6 新增[记忆范围、共同经历、使用策略与遗忘](docs/memory.md)。原生 Android 和鸿蒙共用[每个机器人一条聊天、权限与个人统计](docs/privacy-and-companions.md)。先备份数据库，执行 `sudo docker compose up -d --build` 更新 Go 后端和 Web。启动自动执行迁移 22，旧记忆保留个人共享范围。随后覆盖安装对应客户端。

[原生鸿蒙客户端](docs/harmony-client.md)位于 `harmony/`，支持 HarmonyOS 5.0.2 / API 14 起的 ARM64 手机和平板。先更新 Go 后端以接受鸿蒙设备权限上下文，使用 `bash scripts/build-native-harmony.sh` 构建，真机调试需华为签名。系统日历直接通过 Calendar Kit 同步。

Android 原生客户端提供文字与双向图片聊天、语音消息、实时通话、记忆管理、日程提醒和系统日历。0.7.0 新增系统闹钟、倒计时、地图、单次联系人、拨号器、系统设置（首页及22个分类）与分享接收，详见[手机原生能力](docs/native-device-capabilities.md)和[验证报告](docs/testing/native-device-actions-20261212.md)。构建安装见 [Android 客户端](docs/android-client.md)。原 uni-app x 工程和移动网页已退役，目前没有原生 iOS 安装包。桌面日历连接器继续保留，见 [日历连接器](docs/calendar-connectors.md)。

Android 0.8.2 的[聊天地图](docs/android-client.md#聊天地图)提供 5 个免密钥图层、天地图街道与影像、自建 XYZ 图源。缩略图与全屏共用本机选择，可跳转到手机地图应用。国内部署见[地图服务设置](docs/map-sources.md)。沿用设备动作协议 2。

0.8.0 增加机器人管理／人物档案绑定、最近机器人恢复、系统分享选择目标后直接发送、文件预览、一次定位授权和 Android 离线本人声纹；聊天不再显示工具流水。先更新后端（迁移20），再覆盖安装 APK；声纹无需外部密钥。见[设计与使用](docs/design/companion-sharing-voiceprint.md)及[验证报告](docs/testing/companion-sharing-voiceprint-20261213.md)。

双向流式语音通话的模型分配、启用步骤和平台验证范围见 [流式语音说明](docs/realtime-voice.md)。

原生 Android **0.4.0** 重设计聊天、通话、记忆和日程，增加深色、系统大字号与平板自适应，保留草稿和多模态内容。见 [UI 设计](docs/design/android-native-ui-20261211.md)与[测试报告/截图](docs/testing/android-native-ui-20261211.md)。

原生Android 0.3.0增加独立通话记录、5秒静默开场、微信式按住说话与可播放语音/转写气泡、分类功能面板和图表用量页，需Go后端0.4.0。能力受限时会[核对配置并给出接入方案](docs/capability-diagnosis.md)，客户端设置与独立后台保持分离。

后台按照协议兼容配置、服务连接与密钥、模型与操作、用途绑定组织，常用与高级选项分开；各页独立保存，版本变化保留草稿。使用方法见[后台配置指南](docs/admin-configuration.md)。

火山方舟支持[API Key 探测与多选导入模型](docs/ark-model-discovery.md)，目录可见与调用授权分别处理，不自动修改用途。后台[人物生平库](docs/companion-biographies.md)支持一次 AI 生成 1–3 份、结构化编辑审核、最多保存 20 份及单版本启用，生效版本用于聊天和通话。

原生 Android 0.4.1 新增语音条长按菜单、全屏缩放图片、吸底拍照/相册/文件面板、视频理解与异步生成，见[媒体说明](docs/chat-media.md)。通话默认采用[识别确认后插话](docs/voice-interruption.md)，保留快速和手动模式。

## 当前能力

- 流式聊天、停止生成、历史记录、失败/断开后的部分回复保存。
- 独立模型目录：PostgreSQL 维护兼容声明、服务连接、模型操作和用途绑定。十一种模型能力按输入/输出区分；记忆提取、摘要、工具规划等十四种用途分别选择模型操作，支持用途参数覆盖。
- 模型手动配置：集中维护服务连接与模型清单，再为聊天、记忆、图片和语音分别选择模型。
- 自动记忆：每 3–5 轮完成交流批量整理，默认 4 轮；每条文字在后台判断语义，持续采用偏好、保存、修正与遗忘要求可立即更新，不依赖“请记住”等固定关键词。无需逐轮勾选或逐条确认，支持来源、置信度、有效时间与历史版本。
- PostgreSQL 事务保证消息与任务一起提交；后台任务使用行锁与 SKIP LOCKED 领取，重启恢复未完成任务。
- 短期记忆包含近期原文、滚动摘要与会话状态。长期召回结合关键词、可选向量检索和重排，时间曲线只影响召回优先级；配置嵌入模型后后台自动回填向量，按连接、模型与版本隔离。
- 双向图片：上传 PNG/JPEG（每张 2 MiB、每轮 4 张），接收对话模型图片输出，或选择独立生图模型生成/附图编辑；助手图片每张最多 12 MiB，随消息持久化并可预览。
- STT：浏览器录音（单次最多 2 分钟）或上传录音（最多 20 MiB），识别结果进入输入框，可编辑后发送。TTS：已完成的文字回复可按需播报，支持 MP3/WAV，每次最多 4000 字符。需配置服务支持的音色标识。
- 连续语音：双向流式 ASR 实时字幕、原有聊天记忆与工具、增量 TTS 音频播放和插话打断。实时识别／合成可独立选模型，另保留分段 HTTP 模式、手动转写草稿与单条朗读。

PC 入口为 `/`（聊天）、`/agenda`（日程工作台）、`/memories`（记忆）、`/usage`（只读用量）、`/settings`（本机设置）；独立管理后台为 `/admin/`；移动端使用独立 Android 安装包，旧 `/client/` 返回 410 退役说明。PC 使用侧栏、多栏工作区、表格与通话文字面板；移动端使用底部导航、单列分组设置和全屏通话。两端不互相嵌套主界面，也不根据屏幕宽度自动替换客户端。技术职责、独立构建与目录说明见 [架构文档](docs/architecture.md#pc-与移动端的边界)。

## 配置管理

打开独立入口 `/admin/` 并完成管理登录。普通Web侧栏和移动App只提供客户端设置，服务配置集中在 `admin/` 独立前端工程。后台包含角色与互动、模型库、实时语音、记忆策略、工具与提醒、系统与文件，支持保存配置、测试模型连接、查看配置来源和待重启项、重载文件以及下载脱敏 YAML。

**人格、记忆策略、工具、运行参数和密钥使用 `config/partner.yaml`；模型目录使用 PostgreSQL。** 文件配置校验后原子保存并切换内存快照。模型库在首次启动时从旧 YAML 自动迁入；已有数据库模型不会被旧文件或重启覆盖。直接改文件中的模型目录后，先重载文件，再到目录页点击「从 YAML 导入模型目录」。模型及用途绑定整批校验、事务保存，并检查版本冲突；导出 YAML 包含当前模型库，密钥始终脱敏。

API 连接保存地址与密钥引用，一个 API 可供多个模型使用；模型声明实际能力和上下文上限；用途只引用匹配模型，可覆盖温度与输出参数。停用或删除正在使用的资源需要先替换绑定，不自动切换其他模型。密钥值仍保存在受保护的 YAML 或环境变量中，不写进模型表。

### 手动配置模型

自定义接口时按“协议兼容配置 → 服务连接与密钥 → 模型与操作 → 用途绑定”配置。使用内置兼容方案可从服务连接开始；每个模型操作明确声明能力与调用方式，业务用途选择已保存模型的具体操作。可在[模型路由](docs/model-routers.md)开启全局调度，直接使用已启用的模型库。功能模型支持固定、首选后降级或按用途调整策略，已有绑定默认保留。

文件配置优先级：非空环境变量 > YAML 文件 > 内置默认值。`.env` 作为环境变量载入，已有进程环境优先；修改环境变量或 .env 需要重启进程。部署环境覆盖的系统项和密钥会在后台标明。希望从后台管理某项时，不要同时在环境变量中固定它。

| 配置类别 | 生效方式 |
| --- | --- |
| 人格、称呼和模型密钥 | 文件保存或重载后用于下一次请求 |
| 兼容配置、连接、模型操作、用途绑定 | 保存模型库或显式从文件导入后用于下一次请求 |
| 记忆整理开关、召回数量、近期消息预算 | 保存或重载后生效 |
| 监听地址、数据库连接、前端目录、来源限制、访问令牌 | 保存到文件，重启后生效 |

手工编辑文件后，在「配置文件」点击「同步文件并保留草稿」。文件有语法或字段错误时保留当前有效配置。后台使用配置版本检查并在保存前检测外部文件修改，无关字段自动合并，相同字段冲突需明确处理；同步时保留未保存的草稿与密钥。后台保存会统一格式化 YAML，不保留原文件注释。

模型密钥可以在后台填写，也可写入 YAML 的 secrets 字典或通过 PARTNER_MODEL_ 前缀的环境变量提供。后台只返回密钥状态，不回显原值；空输入表示保留原值，清除操作才删除文件中的值。非空环境密钥覆盖文件值，不能从后台修改。配置文件以 0600 权限写入且已加入忽略清单；文件本身保存明文密钥，应与数据库备份分开妥善管理。下载 YAML 和导出个人数据均不包含密钥。

示例见 [config/partner.example.yaml](config/partner.example.yaml)。STT/TTS 已接入，分配对应模型后可用；嵌入模型支持自动向量回填和记忆语义检索，重排为可选能力。

## 本地开发

需要 Go 1.26+、Node.js 22.12+（或 20.19+）、npm，以及 PostgreSQL 17+ / pgvector。容器启动还需要可用的 Docker Compose 和正在运行的 Docker 服务。主服务无需 Python 或 C 编译环境；可选 GNOME 日历连接器需要 Python GI。

先运行 `docker compose version` 确认 Compose 可用。如果执行 `docker compose up -d db` 出现 `unknown shorthand flag: 'd' in -d` 或 `docker: unknown command: docker compose`，先检查 Compose 是否安装；命令中的 `-d` 位置是正确的。

Fedora 使用系统仓库的 Moby / docker-cli 时，安装包名称为 `docker-compose`：

```bash
sudo dnf install docker-compose
sudo systemctl start docker
docker compose version
```

如果使用 Docker 官方仓库的 docker-ce，Compose 包名称通常为 `docker-compose-plugin`。按当前 Docker 的安装来源选择组件，见 [Fedora Compose 安装说明](https://developer.fedoraproject.org/tools/docker/compose.html) 和 [Docker 官方说明](https://docs.docker.com/compose/install/linux/)。

下面的 Docker 命令需要当前用户拥有 Docker 服务访问权限；没有权限时，用 `sudo docker compose ...` 执行。已经配置的 rootless Docker 无需启动系统级服务。可用 `docker info` 检查当前上下文能否访问服务。

```bash
# 仅首次创建；已有配置不要覆盖。
cp -n .env.example .env
cp -n config/partner.example.yaml config/partner.yaml
# 编辑 .env，设置数据库密码。
docker compose up -d db
go -C backend mod download
npm --prefix frontend install
node scripts/dev.mjs
```

使用 Podman 时，`podman compose` 还需要独立的 Compose provider；只有 Podman 引擎并不足够。可先检查 `podman compose version`，再使用 `podman compose up -d db`；Fedora 也可安装 `podman-compose` 作为 provider。已有数据库可以直接填写连接信息，先由有权限的角色安装扩展：

```sql
CREATE EXTENSION IF NOT EXISTS vector;
```

应用数据库角色还需要建表、索引及业务读写权限。首次启动会运行嵌入在 Go 二进制中的版本化 SQL 迁移。

开发入口为 http://127.0.0.1:5173 ，前端把 `/api` 代理至 http://127.0.0.1:8000 。启动脚本先构建 Go 后端，再同时运行前后端；Ctrl+C 会停止两个服务。前端支持热更新，后端源码修改后重新启动脚本。

### 环境配置

- `PARTNER_CONFIG_FILE`：统一配置文件路径，默认 `config/partner.yaml`。
- `PARTNER_DATABASE_URL`：可选的 PostgreSQL 连接覆盖值。URL 不含密码时，优先使用标准 PostgreSQL 配置中的密码（如 PGPASSWORD），否则使用 POSTGRES_PASSWORD；连接配置不返回前端。
- `POSTGRES_PASSWORD`：Compose 数据库密码，亦供本地后端使用。
- `PARTNER_ADDR`：可选的监听地址覆盖值，默认由 YAML 决定（127.0.0.1:8000）。
- `PARTNER_FRONTEND_DIR`：构建产物目录，默认 `frontend/dist`。
- `PARTNER_ACCESS_TOKEN`：个人访问令牌。非回环监听或使用反向代理时须设置。
- `PARTNER_MODEL_API_KEY`：可选的模型密钥覆盖值。留空时可以从后台填写并写入配置文件。其他连接可引用 PARTNER_MODEL_ 前缀名称。
- `PARTNER_ALLOWED_ORIGINS`：允许跨域的前端来源，以逗号分隔。同源访问自动允许。

`.env` 由 Go 主程序读取，已有进程环境变量优先。远程数据库应配置合适的 TLS 参数；示例中的 sslmode=disable 适用于本机开发。

打开管理后台，先使用或建立兼容配置，再维护服务连接、模型操作和用途。完整响应、流式响应、双向流、异步任务是调用方式；文字对话、图片理解/生成、语音转写/合成、文本向量化和候选重排是能力。运营商接口格式可以复用已安装驱动，字段差异通过兼容声明配置；新传输/编码仍需扩展驱动。详见[协议接入](docs/model-protocols.md)及[配置示例](config/protocol-compatibilities.example.yaml)。

模型密钥留在后端，自托管服务可声明无需鉴权；模型 ID 是否必填由兼容配置决定。记忆提取和工具规划是文字能力的用途，真实写入和执行由后端负责。模型调用测试按操作发送真实请求，静音/握手探测、实际样本与业务闭环分别验收。

## 构建和部署

可选托管网关支持在后台配置并发布 HTTP、局域网 HTTPS 或域名 HTTPS。首次运行 `sudo docker compose --profile gateway up -d --build partner gateway`，后续在“访问与网关”中操作；端口映射和 DNS 由服务器部署环境维护。详见 [网关配置](docs/server-access.md)。

```bash
make build
.bin/partner
```

打开 http://127.0.0.1:8000 即可访问 Go 后端提供的同源前端。也可分别部署前端与后端，由反向代理转发 `/api`；流式响应应关闭代理缓冲。

完整容器部署前在 `.env` 设置个人访问令牌：

```bash
docker compose up --build -d
```

Go 服务监听容器内的 0.0.0.0:8000，主机端口默认只映射回环。未设置令牌时，应用会拒绝非回环监听。镜像以非 root 用户运行，运行时不依赖 Python、CGO 或编译器。

PostgreSQL 数据保存在 `partner-postgres` 卷中，管理后台的 YAML 配置保存在 `partner-config` 卷中。挂载配置时请挂载整个目录，确保运行用户可创建和原子替换文件；单文件只读挂载仅适合自行管理的部署。修改初始化密码环境变量不会修改已存在数据库角色的密码；已有数据库需要使用其实际凭据。

当前部署为单后端实例：活动对话互斥与取消信号在进程内维护。前端关闭不停止后端；数据库与后台任务独立运行。

### 拉取基础镜像时连接重置

已有部署的数据库运行正常且本机有开发依赖时，可[离线更新应用容器](docs/deployment.md#离线更新应用容器)。使用 `python3 scripts/prepare_offline.py` 在本机编译，再通过 Compose 的离线配置从 `scratch` 打包，保留已有数据与配置卷。

如果失败位置是 `load metadata for ...` 或 Docker Hub 的 `/v2/.../manifests/...`，说明 Docker 尚未拉到基础镜像，此时 NPM_REGISTRY 还未参与。`PARTNER_NPM_REGISTRY` 只控制构建阶段的 npm 下载，不改变 Docker 镜像仓库访问。

Docker Engine 拉镜像使用守护进程的网络与代理配置；终端或浏览器可联网不能证明它能访问镜像仓库。使用代理时应按 [Docker 守护进程代理说明](https://docs.docker.com/engine/daemon/proxy/) 配置系统服务；`build.args.HTTP_PROXY` 只作用于构建命令，不修复 Docker 守护进程拉取 FROM 镜像时的连接。

本机 sing-box 使用 `/usr/local/bin/sing-box -D /var/lib/sing-box -c /etc/sing-box/config.jsonc run`，原配置只有 TUN/direct 入站。针对这台主机提供可选修复脚本：

```bash
# 只检查：合并后应保留所有原入站/出站，只新增一个本机 mixed 入口。
python3 scripts/configure_docker_proxy.py --check

# 应用：会重启 sing-box 和 Docker 系统服务。
sudo python3 scripts/configure_docker_proxy.py
sudo docker compose up -d --build
```

脚本通过独立 JSON 和 systemd drop-in 增加 `127.0.0.1:18763` 的 [mixed 入站](https://sing-box.sagernet.org/configuration/inbound/mixed/)，并让系统 Docker 使用该 HTTP 代理。原始 `/etc/sing-box/config.jsonc` 不写入、不复制到项目，也不改变现有节点与 DNS 配置。应用时先验证 Docker Hub 授权和默认 Node、Go 镜像元数据，再重启 Docker。应用失败会尝试恢复附加文件和服务状态。已存在的不同内容配置或 daemon.json 代理会停止应用并提示核对。脚本仅适用于以上已确认路径的 Linux/systemd 主机，其他主机应自行适配，不应直接运行此本机修复脚本。

也可以在 `.env` 指定可访问仓库中的完整镜像引用：`PARTNER_NODE_IMAGE`、`PARTNER_GO_IMAGE`、`PARTNER_RUNTIME_IMAGE`、`PARTNER_DB_IMAGE`。默认分别为 `docker.io/library/node:24-alpine`、`docker.io/library/golang:1.26-alpine`、`scratch`、`pgvector/pgvector:pg17`；可使用 tag 或摘要，替换镜像需保持相同工具链和运行环境。默认 `scratch` 运行层无需从镜像仓库拉取，包含从 Go 构建阶段复制的 CA 证书，并以 UID/GID 65532 运行；时区数据库编入程序。若自行覆盖为 GCR 镜像，Docker Hub 加速配置不会自动覆盖其地址。

### 容器构建时 npm 下载超时

如果 `RUN npm ci` 下载 `registry.npmjs.org` 的包出现 `ETIMEDOUT`，说明构建环境到 npm 下载源的请求超时。宿主机修改 npm 配置不会自动传入 Docker 构建。可在项目 `.env` 增加或修改以下一项，再重新部署：

```dotenv
PARTNER_NPM_REGISTRY=https://registry.npmmirror.com
```

```bash
sudo docker compose up -d --build
```

也可仅为本次构建指定源：

```bash
sudo docker compose build --build-arg NPM_REGISTRY=https://registry.npmmirror.com partner
sudo docker compose up -d
```

默认仍使用官方源；可填写其他可访问的 npm 镜像地址。[npmmirror](https://npmmirror.com/) 提供只读 npm 镜像。构建通过 [npm 的 registry host 替换机制](https://docs.npmjs.com/cli/v11/using-npm/config/#replace-registry-host) 重定向锁文件中的官方包下载地址，保留锁定版本、完整性校验与 TLS 校验，不需要删除或重写 package-lock.json。网络请求最多重试 4 次，每次请求超时上限 5 分钟。

前端阶段失败后其他并行构建阶段可能显示 `CANCELED`，不代表 Go 编译失败。`current commit information was not captured` 只是构建提交元信息的警告，不是 npm 超时原因。

### 容器构建时 Go 模块下载超时

如果失败位置是 `RUN go mod download`，且日志显示请求 `proxy.golang.org` 超时，说明 Go 构建容器中的模块下载没有连通。Docker 守护进程的代理配置用于拉取镜像，并不会自动成为 RUN 命令的代理。项目通过独立构建参数配置 Go 模块源；在 `.env` 设置：

```dotenv
PARTNER_GOPROXY=https://goproxy.cn,direct
PARTNER_NPM_REGISTRY=https://registry.npmmirror.com
```

```bash
sudo docker compose up -d --build
```

以上两项分别控制 Go 与 npm 依赖下载，适用于此前两个官方源都超时的情况。Dockerfile 的 GOPROXY 仅保留在 Go 构建阶段，默认仍为 `https://proxy.golang.org,direct`。已有 go.mod/go.sum 和 npm 锁文件不需要改动；Go 校验数据库保持启用。[Goproxy.cn](https://goproxy.cn/) 支持代理 sum.golang.org 的校验请求。

仅对本次构建指定来源时，可执行：

```bash
sudo docker compose build --build-arg GOPROXY=https://goproxy.cn,direct --build-arg NPM_REGISTRY=https://registry.npmmirror.com partner
sudo docker compose up -d
```

宿主机的 `go env -w GOPROXY=...` 不会自动影响 Docker 构建。按照 [Go 模块规则](https://go.dev/ref/mod#environment-variables)，逗号分隔的 `direct` 只在源返回 404/410 时回退，网络超时不会触发回退；需要选择构建环境实际可达的模块源。当前端或后端任一构建失败时，另一阶段可能显示 CANCELED，应以 ERROR 阶段定位。

## 记忆和数据

普通召回使用 active（有效）记忆，历史查询可检索被替代版本。忘记或修正记忆会关闭来源消息的后续提取，阻止旧任务重新生成旧信息；修正同时删除旧向量。删除对话会通过外键级联删除其来源记忆、向量和任务，保留手动添加的其他记忆。

图片原件包含在消息 JSONB 中，并随对话删除和导出；单次模型上下文最多包含最近 4 张图片，更早图片省略时添加提示。录音上传产生的临时文件在请求结束清理，合成音频不写入数据库；手动转写结果在用户发送后入会话；实时语音会自动提交识别文字，沿用同一会话和记忆策略。浏览器录音需要 HTTPS 或 localhost 与麦克风权限，远程模型服务会收到本次调用所需的文字、图片或音频。

记忆页提供 JSON 导出，业务数据采用一致性数据库快照，并附加当前配置快照；密钥不参与导出。当前尚无 JSON 导入接口。正式备份需同时保留 PostgreSQL 数据和受保护的配置文件。数据库使用 pg_dump / pg_restore，例如：

```bash
mkdir -p .backups
docker compose exec -T db pg_dump -U partner -d partner -Fc > .backups/partner.dump
```

## 验证

详细测试用例见 [测试思维导图与执行说明](docs/testing/README.md)，提供可导入的 `.mm` 导图、逐项步骤/预期和历史证据索引；用例设计不等于已经执行通过。

```bash
go test ./backend/...
npm --prefix frontend run build
```

没有测试数据库配置时，Go 测试会明确跳过数据库集成项。要完整验证，使用独立测试数据库：

```bash
export PARTNER_TEST_DATABASE_URL='postgresql://test_user:test_password@127.0.0.1:5432/partner_test?sslmode=disable'
make integration-test
```

集成测试连接真实 PostgreSQL / pgvector，为每项测试建立独立的 partner_test_ 前缀 schema 并在结束时删除。测试角色须具有创建 schema 和安装扩展的权限；请勿使用生产数据库。测试覆盖 SSE、自动与显式记忆、周期摘要、pgvector 数据与级联删除、纠错/遗忘竞态、并发取消、客户端断开、任务恢复、认证与密钥隔离，以及配置文件加载/原子保存、版本冲突、失败重载、密钥脱敏、环境覆盖、生效边界和后台配置 API，以及模型库迁移、版本冲突、独立任务通道、时间衰减与向量版本隔离。

记忆的实际流程、召回规则和边界见 [记忆系统](docs/memory.md)。在「管理后台 → 陪伴设置 → 记忆实验室」点击「一键测试全部题库」，可离线运行六套 900 题，查看分项图、历史对比并导出报告。展开「模型对照与抽样」可选向量、重排、真实记忆提取和端到端回答盲评，先预估费用再确认。详见[评测说明](docs/memory-lab.md)与[离线回归报告](docs/testing/memory-exam-p01-20261215.md)。

架构与 API 契约见 [docs/architecture.md](docs/architecture.md)。

搜索、日历、定时与事件提醒的使用及执行边界见 [docs/tools-and-reminders.md](docs/tools-and-reminders.md)。

登录首次验证后保持 30 天，同源聊天沿用普通设备会话，管理后台使用独立管理会话；退出当前设备会撤销服务端会话并清空页面状态。聊天页电话按钮直接打开当前会话的通话界面，保留手动录音、转写和单条消息播报。设置页面和登录保留说明见 [客户端文档](docs/client.md)。


## 陪伴、事件跟进与费用统计

默认自然聊天，语义上明确提出问题、求助或行动要求时再回答、建议或执行，不匹配固定回复模板。管理后台新增「功能状态」「用量与费用」；价格与阈值也可通过 `settings.usage` 配置，示例见 [配置文件](config/partner.example.yaml)。统计从升级后开始，Token缺失显示未知，费用为价格快照的估算，不代表供应商账单或免费额度。

「角色与称呼」中可选开启生活事件主动跟进；「日程与提醒 → 生活事件」查看进展并停止跟进。自动通知仅使用免费的站内消息和已配置的标准Web Push，不自动调用第三方Webhook。手机后台送达、断网和设备本地提醒的区别见 [工具与提醒](docs/tools-and-reminders.md)。

数据库迁移包含第8版用量与事件记录、第9版管理会话权限，启动时事务应用。更新代码后正常重新构建启动：`sudo docker compose up -d --build`。源码与构建验证不替代正式部署；原生 Android 的签名安装步骤见[客户端文档](docs/android-client.md)。

新增模拟时钟验收不需要等待多天：隔离 PostgreSQL 中推进事件发生、改期、到期、取消和跨月预算周期；模型与推送使用受控替身。数据库用例包括 `TestCompanionVirtualDaysLifecycle`、`TestUsageReportsPricesAndMonthlyThreshold`、`TestCapabilityStatusDoesNotClaimUnverifiedAvailability` 与播放进度/价格快照测试。执行 `env PARTNER_TEST_DATABASE_URL='postgresql://测试用户@测试地址/独立测试库' go test -race ./backend/...`，不会自动调用真实模型；真实语义理解与真机后台送达仍需单独验收。


## Kotlin原生Android与独立管理后台

Android源码在 `android/`，使用Android原生View、AudioRecord/AudioTrack和Calendar Provider，直接连接Go。聊天、历史、双向图片、消息语音、流式及HTTP兼容通话、记忆、生活事件、日程提醒、系统日历、原生通知与只读费用均由原生代码实现。连接页支持局域网、IP＋端口、HTTPS；设置仅影响本机行为。

服务配置集中在独立 `admin/` 工程与 `/admin/` 页面；管理和普通客户端会话分别授权。Compose构建PC Web和管理后台；Android 安装包使用 Gradle，鸿蒙使用 Hvigor。移动端独立构建。

```fish
python3 scripts/generate-android-signing.py
bash scripts/build-native-android.sh
```

需要JDK17或21、Android SDK Platform35及Build Tools35.0.0。签名在本机免费生成，私钥与密码保存在被Git和Docker排除的 `.signing/`，不会覆盖现有签名。APK在 `.build/android-native/partner-release.apk`。完整步骤、连接、权限与真机验收边界见[原生Android说明](docs/android-client.md)和[工程README](android/README.md)。

### 系统日历提醒（0.5.0）

独立提醒已移除；定时安排统一使用已授权设备的系统日历，默认开始时提醒。升级将停用旧用户提醒并保留历史，需要保留的安排重新创建为日程；还需在新版 Android 或鸿蒙客户端连接目标日历。卓易通取决于实际暴露的系统日历接口，不保证鸿蒙原生映射。详见[执行规则与升级](docs/tools-and-reminders.md)及[连接器范围](docs/calendar-connectors.md)。
