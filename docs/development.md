# 开发与测试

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
npm --prefix frontend ci
npm --prefix admin ci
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

打开管理后台，先使用或建立兼容配置，再维护服务连接、模型操作和用途。完整响应、流式响应、双向流、异步任务是调用方式；文字对话、图片理解/生成、语音转写/合成、文本向量化和候选重排是能力。运营商接口格式可以复用已安装驱动，字段差异通过兼容声明配置；新传输/编码仍需扩展驱动。详见[协议接入](model-protocols.md)及[配置示例](../config/protocol-compatibilities.example.yaml)。

模型密钥留在后端，自托管服务可声明无需鉴权；模型 ID 是否必填由兼容配置决定。记忆提取和工具规划是文字能力的用途，真实写入和执行由后端负责。模型调用测试按操作发送真实请求，静音/握手探测、实际样本与业务闭环分别验收。

## 验证

详细测试用例见 [测试思维导图与执行说明](testing/README.md)，提供可导入的 `.mm` 导图、逐项步骤/预期和历史证据索引；用例设计不等于已经执行通过。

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

记忆的实际流程、召回规则和边界见 [记忆系统](memory.md)。在「管理后台 → 陪伴设置 → 记忆实验室」点击「一键测试全部题库」，可离线运行六套 900 题，查看分项图、历史对比并导出报告。展开「模型对照与抽样」可选向量、重排、真实记忆提取和端到端回答盲评，先预估费用再确认。详见[评测说明](memory-lab.md)与[离线回归报告](testing/memory-exam-p01-20261215.md)。

架构与 API 契约见 [docs/architecture.md](architecture.md)。

搜索、日历、定时与事件提醒的使用及执行边界见 [docs/tools-and-reminders.md](tools-and-reminders.md)。

登录首次验证后保持 30 天，同源聊天沿用普通设备会话，管理后台使用独立管理会话；退出当前设备会撤销服务端会话并清空页面状态。聊天页电话按钮直接打开当前会话的通话界面，保留手动录音、转写和单条消息播报。设置页面和登录保留说明见 [客户端文档](client.md)。

## 模型路由的旧配置兼容

0.8.8 的独立路由曾为每个用途单独维护成员和版本。全局调度页面不再提供这套编辑器，旧数据与已发布的绑定保留。在「功能模型」将旧绑定切换为「跟随全局」并保存即可迁移该用途。旧成员不会自动复制到模型库。原有试算和记录接口继续可用，后台日常配置无需额外执行试算。

### 路由 YAML 与自动化测试

[全局调度示例](design/global-routing.example.yaml)与[独立路由示例](design/router-models.example.yaml)使用虚构服务。现有部署先导出目录，再合并 `settings.global_routing`、`settings.model_bindings` 及所需的模型和连接。首次初始化自动导入，已有数据库需要在「同步与文件导入」显式导入。导入会替换模型目录，勿用示例覆盖自己的配置。

```fish
npm --prefix admin test
npm --prefix admin run build
go test ./backend/internal/companion -run '^Test(GlobalRouting|Router)' -race -count=1
```

数据库集成测试需要 `PARTNER_TEST_DATABASE_URL` 指向独立 PostgreSQL 测试库。使用模拟服务，不需要真实聊天记录或供应商密钥。
