# 用途验证、多模态回复与移动布局回归 · 2026-12-11

本轮实现配置概览直接验证用途、用途变更后重新验证、模型决定聊天回复形式，以及移动Web布局和交互提示调整。用途验证与模型接口诊断独立保存。普通聊天可通过独立图片/TTS用途生成附件，也可接收驱动直接返回的完整媒体；PC与移动历史都能显示图片和语音。

## 执行结果

| 检查 | 结果与范围 |
| --- | --- |
| Go完整回归 | 252个顶层测试、含子测试436个通过，0失败；3个显式跳过见下文 |
| Go race专项 | 14个顶层、含子测试36个通过，0失败；交互式fixture按默认条件跳过 |
| 独立浏览器fixture | `TestPurposeBrowserFixture`单独启用并完成，真实API、隔离PG、合成上游 |
| 管理端 / 客户端测试 | 39 / 65项通过 |
| 构建与静态检查 | 管理端、PC Web、移动Web构建及Go vet、CGO=0二进制构建通过 |
| 浏览器 | 原生AX与截图操作；360×800、390×844、768×1024及桌面默认视口 |
| 本轮用例 | 新增PURPOSE-01～06、REPLY-01～04、MOBILEUI-01～05，共15条，均在注明范围内通过 |

完整回归跳过两项需要显式启动的交互fixture：人物生平专项和本轮用途专项；本轮后者已单独启动并完成。另有 `TestGatewayCaddyAcceptsAllGeneratedModes` 因本机未提供Caddy执行环境跳过，本轮未改网关生成逻辑，不把该项记为通过。

全部模型请求指向本地合成上游，没有调用真实云模型，没有修改真实密钥、正式配置或正式数据，也未自动构建/部署Docker镜像。测试创建的临时schema、配置、服务和浏览器页已清理，视口覆盖已复原。

## 用途验证

| 用例 | 实际检查 |
| --- | --- |
| PURPOSE-01 | 模型接口测试成功后用途仍待验证；概览内点击聊天/记忆验证后，仅对应用途通过，显示时间、范围和步骤；用途记录不写入模型诊断表。 |
| PURPOSE-02 | 无变更保存保留结果；聊天调用方式变更后回概览为待验证；A→B→A不会复活旧成功，独立记忆用途保持原结果。 |
| PURPOSE-03 | 同用途并发验证409；执行中保存新绑定使旧任务stale且不落成功；携带旧指纹409。 |
| PURPOSE-04 | 12个独立用途与聚合电话样例均执行；电话vad_http及streaming两条服务端ASR→聊天→TTS链路均取得结果；会话、消息、记忆、提醒、工具执行记录和消息音频表保持零。 |
| PURPOSE-05 | 概览识别用途无录音时按钮禁用；API缺失/伪造样例422；实时识别只有握手时不通过，非空定稿及有效PCM才通过。 |
| PURPOSE-06 | 错误业务答案标失败；超过24小时待验证；匿名401、未知用途422；实际输出预算及摘要/工具继承依赖进入用途指纹。 |

样例使用实际提示和解析逻辑，包括记忆来源/置信度、摘要预算/约束字段、只读时钟、向量维度和相关候选顺序。它们检查固定样例与业务契约，不替代完整记忆写入/遗忘/RAG验收或模型质量评测。异步协议任务与用量仍可正常记录；“不写入真实聊天或记忆”不表示系统不记录任何诊断数据。

用途配置实际修改后要求重验；未验证本身不强制阻止正常聊天。实时电话的验证范围是服务端组合，设备麦克风、扬声器和权限需要另验。

## 多模态回复

| 用例 | 实际检查 |
| --- | --- |
| REPLY-01 | 模型规划收到近期上下文和可用形式；合法组合保留，未知/重复形式、空图片描述、坏JSON或取消回退文字；没有媒体用途时不增加规划调用。 |
| REPLY-02 | 工具关闭、普通chat模式仍按模型计划调用独立图片和TTS；SSE先保存后通知，历史与鉴权下载正确；流过滤器末尾字符没有从合成文字中丢失；仅图计划不调用聊天补文，仅语音保留转写且不发主文字delta。 |
| REPLY-03 | 通用JSON直接返回图片与完整音频，允许没有文字；消息完成，音频按实际MP3 MIME和原始字节返回，private/no-store，完成后拒绝迟到覆盖。 |
| REPLY-04 | 拒绝坏base64、伪造音频、图片MIME不符、空/超限音频；结构化文字调用拒绝媒体；客户端音频事件不重放，MIME、空/超限/HTML及切换连接检查通过。 |

普通聊天的形式规划为独立模型调用，计入 `reply_planning` 用量；图片、语音仍使用各自用途绑定。适配器原生媒体只对已实现的驱动格式生效，不能由配置勾选推导出所有运营商都支持。没有新增视频或任意文件生成。

浏览器样例图是1像素协议测试图，因此截图中图片区域呈白色；音频为静音WAV，仅证明进入播放状态和历史可读。原生MP3响应测试仅核对协议结构/MIME，不作为解码音质证据。真实模型的意图分类、图像效果、语音质量、延迟和费用未在本轮评估。

## 移动布局与交互

| 用例 | 浏览器观察 |
| --- | --- |
| MOBILEUI-01 | 390宽聊天的输入、常用操作和底部导航未见重叠；“更多”包含指定图片、上传录音、删除和说明，可取消回消息页。 |
| MOBILEUI-02 | 360宽设置页卡片、字段、开关和权限区间距清晰，无重复保存状态块。 |
| MOBILEUI-03 | 768宽记忆页搜索与按钮同行，卡片及空态分隔正常，未见横向溢出。 |
| MOBILEUI-04 | 360宽提醒/日程切换有明确选中边框与底色；390宽连接帮助默认收起，可展开完整说明，HTTP未加密提示保留。 |
| MOBILEUI-05 | 移动聊天收到图片、音频和文字；点击音频显示停止播放，刷新仍有附件；PC打开同一历史有图片预览和语音入口；另外验证仅图片和仅语音消息，两端语音转写可展开，刷新后默认折叠。 |

间距使用8px基础、12px卡片分隔、16px内边距，平板外边距放宽；参考[Material布局与间距](https://m2.material.io/design/layout/understanding-layout.html)。等待以三点表示，移除重复成功/记忆整理进度文字，保留失败、权限、录音计时、安全及可取消状态；精简和减少动态效果遵循[Apple动效指引](https://developer.apple.com/design/human-interface-guidelines/motion)。

原生Android/iOS/HarmonyOS、系统软键盘、权限弹窗、实际系统“减少动态效果”偏好的仿真未执行；CSS已提供减少动态效果规则，但不把代码存在写作设备验收通过。用户此前延期的原生专项保持延期。

![移动端日程布局](evidence/purpose-mobile-20261211/mobile-agenda-360.jpg)

补测截图：[移动仅语音](evidence/purpose-mobile-20261211/mobile-audio-only.jpg)、[移动仅图片](evidence/purpose-mobile-20261211/mobile-image-only.jpg)、[PC仅语音](evidence/purpose-mobile-20261211/pc-audio-only.jpg)。

其他截图： [390宽聊天](evidence/purpose-mobile-20261211/mobile-chat-390.jpg)、[360宽设置](evidence/purpose-mobile-20261211/mobile-settings-360.jpg)、[390宽连接](evidence/purpose-mobile-20261211/mobile-connection-390.jpg)、[768宽记忆](evidence/purpose-mobile-20261211/mobile-memories-768.jpg)、[用途概览](evidence/purpose-mobile-20261211/overview-final.jpg)、[PC多模态历史](evidence/purpose-mobile-20261211/pc-multimodal.jpg)。

## 证据与复现

[结构化证据](evidence/purpose-multimodal-mobile-20261211.json)包含测试计数、限制、源文件及构建产物哈希；[原始完整Go日志](evidence/purpose-mobile-20261211/purpose-media-all-20261211.jsonl)、[race日志](evidence/purpose-mobile-20261211/purpose-media-race-20261211.jsonl)、[浏览器fixture日志](evidence/purpose-mobile-20261211/purpose-media-browser-20261211.jsonl)及截图均已归档。初次布局和组合回复验收后，另启最终源码fixture补测仅图/仅语音显示。两次fixture日志分别保留；最终完整回归、race和构建已包含全部补充。

在专用测试数据库设置 `PARTNER_TEST_DATABASE_URL` 后，可在backend目录运行 `go test -buildvcs=false ./... -count=1`；启用 `PARTNER_PURPOSE_BROWSER=1`、仅运行 `TestPurposeBrowserFixture` 会启动真实构建页面与合成模型。fixture输出的临时根地址包含 `/admin/`、`/client/` 和PC根页面；验收结束向该临时服务的 `/__fixture_stop` POST停止，自动清理其schema。请勿将正式数据库作为测试URL。

详细步骤已同步[交互导图](test-cases-interactive.html)、[FreeMind导图](test-cases.mm)及[用例源文件](test-cases.json)。累计300条用例、185通过是多批次合计；本轮未重跑历史全部导图用例，自动化测试数量与导图用例数量分别统计。
