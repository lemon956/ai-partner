# 本机录音例外与网页上传重试

日期：2026-12-03，Asia/Shanghai。承接[修复回归报告](fixes-report-20261203.md)，当前仅验证 Web；原生移动端继续延期。

## 实现与实际结果

| 项目 | 修改与证据 | 结论 |
| --- | --- | --- |
| 本机录音免 HTTPS | 共用录音规则允许安全上下文中的 HTTP `localhost`、`127.0.0.1`、`[::1]`；局域网 HTTP、伪装域名、不安全上下文仍拒绝；PC、移动 Web 消息录音和引导页同步规则 | 自动化边界通过。PC 网页的 127.0.0.1 消息录音按钮已启用；localhost 引导检查按钮启用。真实收音未执行 |
| 首次登录媒体按钮禁用，WEB-MEDIA-01 | 原 PC 页面只读旧 `*_profile_id`，而新配置已用 `model_bindings`。在未初始化模型表的隔离服务可复现；访问管理页初始化后才恢复。改为绑定优先，旧字段仅作兼容，显式空绑定不回退 | 新隔离 B 服务首次登录后，未刷新、未打开管理页，图片、录音、上传录音按钮均启用；错误日志为空。接口核对旧 STT 字段仍为空而绑定有效，确认没有靠初始化后台绕过问题 |
| 网页文件选择重试 | 换用 Chrome，新标签登录隔离 A，确认上传按钮启用后，用标准 filechooser 流程选择合成 red.png/blue.png | 仍受阻。调用声明 25 秒超时，实际等待约 1646 秒后测试连接失败，随后 Chrome 连接不可用。未得到预览、移除、提交或录音转写完成证据，不判通过，也不据此认定浏览器不支持上传 |
| 移动 Web 实时通话 | 继续关闭，回环例外只影响网页收音条件判断 | 未开放移动 Web 实时通话；未构建或测试原生安装包 |

本机免证书只对浏览器所在设备的回环地址有效。同一台电脑通过 `192.168.x.x` 打开页面仍属于局域网 HTTP，不能享受回环例外。麦克风授权、AudioWorklet、模型绑定与密钥仍需满足；用户已确认 PC 麦克风可用，本轮不把它写作缺少设备。

## 回归与原始证据

| 检查 | 本轮结果 | 证据 |
| --- | --- | --- |
| 客户端及共用浏览器逻辑 | **49 通过，0 失败、0 跳过**；包括回环地址安全边界、迟到权限资源释放、新旧模型绑定兼容 | [TAP](evidence/web-loopback-upload-20261203/client-tests.tap) |
| Go，含 acceptance，race，真实隔离 PG | **118 个顶层通过，0 失败、0 跳过**；188 个叶子通过 | [汇总](evidence/web-loopback-upload-20261203/go-summary.json)、[JSONL](evidence/web-loopback-upload-20261203/go-tests.jsonl) |
| PC、移动 Web 构建 | 均成功，PC 已包含本轮媒体绑定修复 | [PC](evidence/web-loopback-upload-20261203/frontend-build.log)、[移动 Web](evidence/web-loopback-upload-20261203/mobile-build.log) |
| 实际浏览器 | 回环地址入口和首次登录媒体入口通过；上传完整链仍受阻 | [观察记录](evidence/web-loopback-upload-20261203/browser-observations.json)、[隔离状态](evidence/web-loopback-upload-20261203/fixture-state.json) |
| 清理 | 两个测试 schema 无残留、两处本轮测试服务退出、临时 PG 停止；正式数据与服务未改 | [记录](evidence/web-loopback-upload-20261203/cleanup.json)、[服务日志](evidence/web-loopback-upload-20261203/browser-fixture.log) |

网页证据是实际 AX/DOM 观察，没有本轮独立截图文件。没有把按钮启用等同于实际录制成功，也没有把接口成功等同于文件选择器整条界面链通过。Chrome 连接中断后无法确认主动关闭该测试标签，已在观察记录注明；没有标记其为需保留的交付页。另两处本轮 IAB 测试标签已关闭。

## Docker 需要补测什么

当前工具连接 Docker socket 被拒绝，sudo 受执行环境的 no-new-privileges 限制；不是未安装 Docker，也没有完成实际容器构建/运行验收。

在项目根目录运行独立测试栈（Fish 可直接执行），用于补齐镜像构建、容器启动、HTTP 健康与实际镜像运行层自检：

**Bash / Zsh · Fish**

```sh
python3 scripts/prepare_web_test_env.py
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml up -d --build
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml ps
curl --fail http://127.0.0.1:18080/api/health
sudo docker compose --env-file .env.web-test -f deploy/testing/compose.yaml run --rm --no-deps partner /app/partner --check-runtime
```

健康检查应成功，自检应显示 `status=ok` 和 `uid=65532`；自检不能代替容器内真实 DNS/TLS 上游请求验收。使用浏览器打开 `http://localhost:18080` 可免证书测试本机收音；测试环境首次需用 `.env.web-test` 中独立令牌登录并配置测试模型，不会自动继承正式模型密钥。

重启持久化、日志与 HTTPS 跨设备验证步骤见[前置条件和部署操作](web-test-prerequisites.md)。正式服务要加载本轮代码仍需在原部署目录执行 `sudo docker compose up -d --build partner`，本轮没有替你重建正式容器。

## 导图状态

保留原 192 条用例及其历史；更新 VOICE-03、ACCESS-06、MEDIA-12 的回环/LAN 区分与本轮记录。旧策略和旧结果保留在定义历史、执行历史或原报告中。上传相关用例保持未完成，没有因本轮重试而改成通过；本报告不表示重新执行了全部 192 条。

## 后续：测试构建下载源修复

同日用户运行独立测试 Compose 时，`RUN go mod download` 访问 `proxy.golang.org` 超时。核对本机发现：正式 `.env` 有 `PARTNER_GOPROXY` / `PARTNER_NPM_REGISTRY`，独立 `.env.web-test` 没有对应 `PARTNER_TEST_*`，因而采用官方默认源。之前给出的启动命令没有补充这层独立配置。

配置准备脚本新增 `--download-source china|official`；显式切换只修改测试 Go/npm 两项公开构建源，保留已有测试密码、令牌及其他配置。已将本机测试源改为 `https://goproxy.cn,direct` 和 `https://registry.npmmirror.com`。5项脚本回归、实际Compose参数解析与凭据保留检查通过。宿主机可下载相关公共依赖；尚未在工具环境执行容器构建，不能据此宣称构建容器网络已经通过。[验证记录](evidence/web-test-downloads-20261203/verification.json)、[脚本测试](evidence/web-test-downloads-20261203/prepare-env-tests.log)、[操作命令](web-test-prerequisites.md#测试镜像下载-gonpm-依赖超时)。

文件选择器澄清：上轮调用包含等待选择器、点击上传和设置测试文件；整段调用中断，未返回足以定位具体子步骤的中间结果。不能认定文件已选择或后端上传请求已失败。恢复时Chrome连接不可用；它是测试控制通道受阻的证据，不能据此认定浏览器不支持标准文件上传。本次没有再次触发这条长时间失败的调用。
