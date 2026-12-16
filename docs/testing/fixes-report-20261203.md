# 首轮缺陷修复与 Web 回归报告

日期：2026-12-03，Asia/Shanghai。依据：[首轮报告](round1-report-20261202.md)。本次按要求聚焦 Web，不执行原生移动安装包和真机专项。

后续同日更新：用户确认本机回环地址免 HTTPS 录音，相关规则、首次登录媒体入口修复及上传再次重试见[补充报告](web-loopback-upload-report-20261203.md)。下文保留前一批次执行时的规则与结果。

## 修复结果

| 问题 | 修改 | 回归结果 |
| --- | --- | --- |
| F-01 向量校验 | 通用和方舟适配器共同检查请求维度、返回维度/数量、有限数值与非零范数；在进入诊断/RAG前拒绝不可用向量 | 首轮零向量/请求3维返回2维复现均通过；新增适配器回归通过 |
| F-02 模型诊断无输出 | API返回模型标识、能力、范围、文字、原始图片、可播音频、向量及排名。PC与移动Web均显示结果；支持自选文字、图片、录音、多条向量输入与候选 | 原有6个缺失结果的断言通过；两套Web逐能力检查显示通过。文件选择器完整UI链仍受阻，未冒充通过 |
| F-03 429不明确 | 文字和通用能力HTTP429明确提示限流/额度及重试方向 | Go适配器回归通过；PC实际429显示新提示、消息未完成，下一轮成功 |
| F-04 Content-Type契约 | 非空JSON请求需显式JSON MIME；支持 `application/json`、charset和供应商`+json`；不支持类型415。录音multipart独立处理，空请求动作兼容 | 12组API复测全部通过；新增跨普通/聊天/日历入口测试、合法MIME及401边界通过 |
| OBS-01 录音帮助文案 | 明确HTTP含localhost禁收音、移动Web实时关闭、上传/TTS仍可用 | 移动Web连接页实际核对通过 |
| WEB-CONSOLE-01 回归新增发现 | 聊天页离开时不再无条件 `showTabBar`；仅通话实际隐藏后在合适页面恢复 | 已修改并重新构建；导航复测见本轮浏览器记录 |

模型诊断只使用已保存配置，不写入聊天/记忆。图片/音频样本有类型和大小校验；超限或伪装样本不调用上游。测试响应禁止缓存，结果大小有上限。PC可取消测试，离开结果页释放播放；移动Web释放播放与临时缓存。

普通STT无自选录音时明确标记 `silent_probe`，仅说明协议检查；实时ASR标记 `protocol_only` 和已验证阶段，不宣称完成识别或收音。流式TTS返回24kHz单声道PCM封装的WAV供播放。没有把本机合成语音/图片的协议成功当作真实供应商准确率或音质评估。

## 本轮执行

| 检查 | 结果 | 原始证据 |
| --- | --- | --- |
| Go全套，含acceptance，真实隔离PG，race | **118个顶层通过，0失败，0跳过**；188个叶子通过 | [汇总](evidence/fixes-20261203/go-summary.json)、[JSONL](evidence/fixes-20261203/go-tests.jsonl) |
| 首轮8个失败叶子 | 全部通过；包含2个向量边界与6类诊断输出 | 同上，TestRound1EmbeddingValidation/ModelProbeDiagnostics |
| 新增模型诊断/MIME/错误/流式WAV | 4个顶层测试及子场景通过；自选样本、错误样本不出站、无业务写入、JSON/401边界、可播WAV | [测试代码](../../backend/internal/companion/model_diagnostics_test.go) |
| 客户端自动化 | **45通过、0失败、0跳过** | [TAP](evidence/fixes-20261203/client-tests.tap) |
| Go vet | 退出0 | [日志](evidence/fixes-20261203/go-vet.log) |
| PC与移动Web生产构建 | 均成功 | [PC](evidence/fixes-20261203/frontend-build.log)、[Web](evidence/fixes-20261203/mobile-build.log) |
| HTTP业务/管理复测 | **12组通过、0失败** | [结果](evidence/fixes-20261203/api-checks.json) |
| 实际网页回归 | PC和移动Web文字、看图、图片、STT正文、TTS、向量、排名显示；PC429恢复；帮助文案 | [浏览器记录](evidence/fixes-20261203/browser-observations.json) |
| 独立测试Compose | 配置解析通过；实际Docker仍无权限 | [部署前置条件](web-test-prerequisites.md)、[环境](evidence/fixes-20261203/environment.json) |
| 文档和隔离配置核对 | 192条导图/XML数量、HTML脚本语法及文档链接有效；测试项目卷/端口隔离，配置0600且重复生成不覆盖 | [核对记录](evidence/fixes-20261203/report-validation.json) |

第一次全套回归中，旧认证故障夹具没有填写JSON Content-Type，被新的严格规则拒绝；补上合法请求头后重跑，全套通过。保留[初次汇总](evidence/fixes-20261203/before-json-fixture-header-go-summary.json)。没有放宽MIME规则或删除原有失败断言使测试变绿。

PC TTS实际检查到 `readyState=4`、`duration=1`、`paused=false`、`error=null`；移动Web点击播放后出现停止按钮并自然恢复。音频是合成静音WAV，未宣称听觉质量通过。图片是合成1×1 PNG，两端浏览器都实际解码成功。PC自选3条向量输入后显示3条/3维并可展开完整值。

文件选择器本轮再次使测试连接中断，恢复后没有图片已选择的证据，因此保留上传界面链未完成状态。接口层自选PNG/WAV、坏样本与大小校验已通过；这不替代PC/移动Web文件选择器测试。没有本轮独立截图文件，网页证据为实际AX/DOM观察记录。

## 用例状态与后续条件

已确认问题的针对性回归通过，不等于扩大范围后的整条用例都完成。首轮8条失败记录保留；MODEL-09生图诊断已完成两套Web的原用例步骤，记通过；另外7条保留部分完成，列出仍缺的参数/界面步骤。导图最新累计为51通过、0失败、110部分完成、31受阻，不直接把全部未测步骤改为通过。

本次没有重跑整份192条用例，也没有继承首轮其他通过项为“本轮重新执行”。原生App按要求延期；容器、可信HTTPS实收音、文件选择/断网及长期稳定性仍各有前置条件，完整清单与可直接使用的独立部署命令见[Web测试前置条件](web-test-prerequisites.md)。

本轮没有改正式 `.env`、正式业务配置、CA信任库或正式数据库。隔离服务退出和schema清理见[清理记录](evidence/fixes-20261203/cleanup.json)。

## 使现有服务使用修复代码

本轮测试使用独立服务，不会自动更新你当前Docker中运行的旧镜像。代码回归完成后，在原部署项目目录执行：

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build partner
```

若先做独立验收，使用 `deploy/testing/compose.yaml` 的命令；两种部署分别使用各自的配置和数据卷。没有删除数据卷或执行数据库破坏性迁移。
