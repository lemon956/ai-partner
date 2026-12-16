# Web 未完成项：测试方法与需要提供的条件

更新：2026-12-04。最新结果见[容器持久化与数据库恢复验证](web-ops-report-20261204.md)。实际镜像自检、现有镜像重建容器的保留检查、数据库中断503及原会话恢复已由用户终端执行通过；两端Web修复产物已由测试容器提供，主脚本哈希与已回归构建一致。当前验收以 Web 为主；原生移动 App 的安装、权限、收放音与生命周期后续单独验收。已记录现有设备为 HarmonyOS 7.x、iPhone 13、华为 4.x，均可 USB 连接；本轮无需连接设备，也不需要准备移动签名账号。

## 现在需要的最小条件

| 项目 | 如何测试 | 需要你提供什么 |
| --- | --- | --- |
| 容器构建、启动、持久化、升级与恢复 | 已执行现有镜像重建应用容器、配置/模型表/记忆/会话保留、数据库停止/启动和503恢复。继续补完整业务数据集、任务恢复、旧版升级、备份恢复 | 后续需要对应旧镜像/备份与有Docker权限的终端；已完成的自检和上述子步骤无需重复执行。无需提供sudo密码 |
| PC Web 麦克风、实时通话和拒绝授权 | 在本机 `http://localhost:端口` / `http://127.0.0.1:端口`，或无证书警告的 HTTPS 页面，使用真实 Chrome/Edge 验证进入通话、权限、字幕、打断、挂断和资源释放 | 用户已确认 PC 麦克风可用。更新代码后，本机可直接免证书测试；仍需实际授权和语音模型配置。跨设备收音才需可信 HTTPS；无需发私钥，不强制需要域名 |
| 图片/录音文件选择 | 用户决定本轮免测文件选择器及依赖流程，按验收接受；接口既有验证保留 | 无需再提供选择器条件或安排人工选择。相关8条记为用户豁免，不计实测通过 |
| 真实断网恢复 | 本批活动SSE物理切TCP、续聊和历史恢复已验证；继续补全部API持续离线/恢复 | 活动连接切断不等同页面全离线；仍需页面级离线条件，不在选择器豁免范围 |
| 长时间资源与恢复测试 | 独立服务持续运行，固定合成上游、负载及采样，记录内存/连接/文件/延迟趋势 | 可持续在线的测试机和测试时间窗口；默认用模拟上游。进程空闲跨日存活不算24小时压力测试 |
| 真实模型语义、识别与音质 | 已完成8项真实强记忆/向量合成小样本；继续扩展固定样本，测试落库链和语音 | 语音仍需独立测试环境中的流式ASR/TTS配置、短录音及标准文字；密钥保留后台或配置文件，不发到聊天。纯音或静音只检验协议 |

本机安全回环地址的 HTTP 已允许录音，无需为本机测试安装 CA。局域网 HTTP 仍只测试文字、图片、上传已有录音和 TTS；跨设备网页收音需可信 HTTPS。移动 Web 实时通话继续关闭。

容器重建与数据库中断子步骤使用[固定测试栈验证脚本](../../scripts/verify_web_test_ops.py)，已有4项模拟保护测试和2026-12-04用户执行的实际Docker结果，见[最新报告](web-ops-report-20261204.md)。脚本明确不执行新镜像构建，也没有覆盖两端故障页面、进行中任务、通知去重或异机恢复；这些步骤仍分别保留待验。

## 已准备的独立 Web 测试部署

新增 [专用 Compose](../../deploy/testing/compose.yaml) 和 [配置生成器](../../scripts/prepare_web_test_env.py)。它们使用 `.env.web-test`，默认 HTTP `18080`、HTTPS `18443`、数据库回环端口 `15432`；数据卷属于独立项目 `partner-web-test`，不引用正式配置卷或正式数据库卷，也不自动注入正式模型密钥。

在项目根目录运行下面的命令。

**Bash / Zsh · Fish**

```sh
python3 scripts/prepare_web_test_env.py
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml up -d --build
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml ps
curl --fail http://127.0.0.1:18080/api/health
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml run --rm --no-deps partner /app/partner --check-runtime
```

以上 Docker 命令分别补测完整镜像构建/启动、容器健康和实际运行层自检。自检应为 `status=ok`、`uid=65532`；这不替代真实供应商的 DNS/TLS 调用测试。随后可执行下方重启命令，重新检查 health，并确认本轮测试对话、配置仍保留，用于验证容器重启后的持久化：

**Bash / Zsh · Fish**

```sh
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml restart partner db
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml ps
curl --fail --retry 15 --retry-connrefused --retry-delay 2 http://127.0.0.1:18080/api/health
```

生成器默认只在文件不存在时写入，权限为 `0600`，重复运行保留已有值且不打印凭据。显式使用下文 `--download-source` 时只修改两项公开下载源，保留已有密码、令牌和其他配置。测试访问令牌是文件中的 `PARTNER_TEST_ACCESS_TOKEN`：在本机编辑器查看并用于测试页面首次登录，不用把整个文件发给我。

### 测试镜像下载 Go/npm 依赖超时

`--env-file .env.web-test` 使用独立配置，**不会自动继承正式 `.env` 中的 `PARTNER_GOPROXY` / `PARTNER_NPM_REGISTRY`**。测试栈对应的变量名称为 `PARTNER_TEST_GOPROXY` / `PARTNER_TEST_NPM_REGISTRY`。宿主机可下载也不等于构建容器的网络可用。

如果日志在 `RUN go mod download` 访问 `proxy.golang.org` 超时，可选择与本机正式部署相同的公开镜像源，然后重建（无需清空缓存或数据卷）：

**Bash / Zsh**

```bash
python3 scripts/prepare_web_test_env.py --download-source china
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml config --quiet &&
    sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml up -d --build
```

**Fish**

```fish
python3 scripts/prepare_web_test_env.py --download-source china
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml config --quiet
and sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml up -d --build
```

该选项只设置以下构建参数，不复制正式模型密钥、不重置已有测试凭据：

```dotenv
PARTNER_TEST_GOPROXY=https://goproxy.cn,direct
PARTNER_TEST_NPM_REGISTRY=https://registry.npmmirror.com
```

也可以在 `.env.web-test` 中直接填写你能访问的 Go/npm 下载源。需要恢复官方源时使用 `python3 scripts/prepare_web_test_env.py --download-source official`。这些源配置不修复镜像仓库拉取，也不改变应用运行时的模型服务地址。

若切换源后构建容器仍超时，需要继续检查构建网络/代理。Docker 守护进程用于拉镜像的代理，与 `RUN` 下载依赖的代理是两层配置；构建代理可通过 `docker compose ... build --build-arg HTTP_PROXY=... --build-arg HTTPS_PROXY=... partner` 显式传入，代理地址必须从构建环境可达。Linux 默认构建网络里的 `127.0.0.1` 指构建容器自身，不能直接套用宿主机仅监听回环地址的 sing-box 端口。[Docker 构建代理说明](https://docs.docker.com/build/building/variables/#proxy-arguments)

并行阶段的 `CANCELED` 是本次其他阶段失败后的取消，不能据此认定 npm 下载也失败。Go 的 `,direct` 仅在前一源返回 404/410 时回退，不会因网络超时自动改为直连；本次没有关闭 Go 模块校验或 TLS 校验。[Go 模块源规则](https://go.dev/ref/mod#goproxy-protocol)

### 页面访问与 HTTPS

HTTP 测试入口：`http://127.0.0.1:18080`；移动 Web 页面：`http://127.0.0.1:18080/client/`。首次没有模型密钥，模型需在这个**测试环境**的后台单独配置；不会自动继承正式服务的模型配置。

HTTPS 测试入口：`https://localhost:18443`。先从 HTTP 页的安全访问引导检查 CA/HTTPS 状态，并由你完成测试 CA 信任，之后浏览器不应有证书警告。需要测试其他电脑或局域网手机浏览器时，在 `.env.web-test` 中将 `PARTNER_TEST_HTTPS_HOST` 改为测试主机的可达 IP/主机名，并将 `PARTNER_TEST_BIND_ADDRESS` 改为相应局域网接口地址，再启动。当前默认只监听本机。

查看日志或停止测试项目：

**Bash / Zsh · Fish**

```sh
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml logs --no-color --tail 200 partner db https
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml down
```

`down` 保留测试数据卷。用户已成功构建启动该测试栈，本轮应用层结果见[继续验收报告](web-continuation-report-20261203.md)。工具进程仍无法直接操作Docker，镜像内UID/CA/TLS自检及容器重启/重建等不因网页可用而自动通过。端口被占用时改 `.env.web-test` 中对应测试端口即可。

## 首轮31条受阻用例的去向

| 用例 | 下一次执行方式 | 本轮范围/所需条件 |
| --- | --- | --- |
| MEDIA-02、09、12 | 连同其余5条文件选择器相关用例，按用户决定免测、验收接受 | 已记用户豁免，不要求继续重试 |
| CHAT-07 | 慢流期间页面真实离线后恢复、重新打开历史 | 仍需可用页面网络故障注入；没有随选择器一起豁免 |
| VOICE-01、05；ACCESS-07 | 本机安全回环 HTTP 或可信 HTTPS PC 浏览器中实际拨打、拒权/迟到授权、关闭页面检查轨道 | Web；PC 麦克风已确认可用，仍需实际权限操作与已配置的语音服务 |
| ACCESS-04；OPS-01～07；RT-09～12 | 专用 Compose 构建/重建、CA持久化、scratch UID/CA/DNS/TLS、数据卷升级和恢复 | Web部署；需可用 Docker。异机恢复还需要第二个独立测试主机/虚机和旧版本测试快照 |
| ACCESS-05 | 可控域名配置 DNS 和公有证书，在浏览器检查 SSE/WS | 仅采用公共域名部署方案时需要；提供测试域名和对应测试网关访问。局域网 CA 方案可以单独完成验收 |
| OPS-08 | 固定负载和采样的连续长期测试 | Web稳定性；需持续在线环境和时间窗口 |
| VOICE-17～20；CAL-01～04 | 签名安装包+真实设备，逐项验证系统权限、日历、音频和中断 | 按本次指示延期至原生移动专项。后续再补精确系统版本与签名/构建条件；华为4.x不自动视为满足当前原生鸿蒙5.0.2下限 |
| CAL-06 | macOS helper、Windows经典Outlook及不支持环境对照 | 桌面连接器专项；需对应测试系统和独立测试日历，不是修复本轮Web缺陷的前置条件 |
| OPS-10 | Web产物+三端签名包首装/覆盖安装 | Web构建本轮通过；原生包发布部分按本次指示延期 |

首轮另有103条“部分完成”，其中不少只缺另一端的操作、参数组合或业务链核对，并不需要你提供新环境。这些是待补的验收步骤，不能一概归为环境受阻。每条缺项保留在[导图](test-cases-interactive.html)及[首轮结果表](round1-case-results-20261202.md)。
