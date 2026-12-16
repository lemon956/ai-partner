# 第一轮逐项结果（192 条）

时间：2026-12-02～2026-12-03 Asia/Shanghai。完整结论见[报告](round1-report-20261202.md)。部分完成/受阻不计通过；各用例原始步骤见[详细用例](test-cases-detailed.md)。

## 访问认证与设备凭据

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| AUTH-01 匿名页面与接口隔离 | 部分完成 | PC匿名记忆/日程/后台显示登录；五类私有API均401，无业务数据 | 尚缺移动Web匿名四类页面逐项观察 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| AUTH-02 错误令牌后可正常登录 | 部分完成 | PC错误令牌被拒、正确合成令牌可登录；接口错误令牌401 | 移动端错误→正确登录及两端输入框清空/URL逐项检查未完成 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| AUTH-03 同源 PC 与移动 Web 复用会话 | 通过 | PC刷新后保持登录；同源移动聊天、连接和移动设置直接复用HttpOnly会话，无需再次填写个人令牌 | 无 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| AUTH-04 退出撤销当前会话 | 部分完成 | 设备凭据DELETE后私有API401；后端共享可撤销会话测试通过 | 未执行两端页面退出、另一标签刷新后的私有状态清空流程 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| AUTH-05 数据库故障不伪装成令牌失效 | 部分完成 | 真实停止专用PG后设备会话请求503，不下发清Cookie；恢复原凭据和原会话列表均可用 | 尚缺数据库故障期间PC/移动页面刷新和恢复后发送的浏览器证据 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |
| AUTH-06 凭据过期与撤销 | 通过 | 有效/过期/撤销设备凭据验证通过；撤销会话不能使用语音票据；API补测撤销后401 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| AUTH-07 切换后端不串用凭据 | 部分完成 | A设备凭据访问B被拒401；客户端凭据按后端地址隔离的自动化通过 | 尚未在移动连接页实际切换A→B→A并记录发出的凭据 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| AUTH-08 原始令牌不持久保存 | 部分完成 | 服务端保存会话摘要；HTTPOnly/SameSite和真实Caddy HTTPS下Secure均核对通过 | 未完整检查两端站点存储中的原始令牌清理 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json) |
| AUTH-09 一次性设备桥接令牌 | 通过 | 桥接票据不能直接读业务；首次兑换成功，再次兑换401；未产生第二份有效会话 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| AUTH-10 认证信息不随跨站重定向泄露 | 通过 | TestServiceCredentialsNeverFollowRedirects：带合成Key请求被重定向策略拦截，第二源未收到凭据 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 文字聊天与流式消息

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| CHAT-01 正常 SSE 全链路 | 通过 | PC与移动Web均完成中文标识请求和一对用户/助手消息；历史读取保持对应内容，后端SSE与持久化测试通过 | 无 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CHAT-02 Unicode 跨分片解码 | 部分完成 | Go按Unicode跨字节分片验解码通过；PC中文emoji刷新可恢复；移动发送中文emoji正常 | 移动端逐字节分片后刷新比对尚未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| CHAT-03 会话隔离 | 部分完成 | 隔离会话分别保存PC与移动标识；32份并行独立会话各两条消息且未串正文 | 两端各自交替切换A/B的完整界面步骤未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| CHAT-04 停止长回复并再次发送 | 部分完成 | PC慢流点击停止保留片段、标中断、再次发送成功；Go验证上游取消与锁释放 | 移动Web停止后重开并再发送未实际操作 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| CHAT-05 同会话并发提交 | 部分完成 | 真实HTTP第二提交409；断开首流后状态interrupted、下一轮completed且仅4条消息 | 两端双标签界面提交场景未分别完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| CHAT-06 空内容校验 | 部分完成 | 空串和空白API422、数据库未存空消息；PC空输入发送按钮禁用 | 移动空白输入及异常后正常消息的对应完整步骤未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CHAT-07 真实断网后恢复 | 受阻 | Go客户端断连持久化/释放锁通过；浏览器断网注入未取得有效结果，慢流最终完整结束 | 浏览器故障注入连接中断，无法证明PC/移动真实断网生效，需重做 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| CHAT-08 上游 401 | 部分完成 | PC上游401显示失败及回复未完成；恢复后的同会话请求成功；Go适配器错误处理通过 | 移动Web上游401流程未执行 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CHAT-09 上游 429 | 失败 | PC上游429后可继续发送、未无限重试；提示仍是检查连接/模型/密钥，未明确说明限流 | F-03：完善429提示；移动同场景待测 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CHAT-10 响应头超时 | 部分完成 | 上游响应头45秒上限实测45.009秒；SSE错误且助手failed，后续新轮完成；PC超时提示可见 | 移动Web同流程未执行 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| CHAT-11 部分文本后异常 EOF | 部分完成 | PC保留ABC并显示提前结束/回复未完成，新请求正常；Go确认非completed | 移动Web异常EOF场景未执行 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CHAT-12 服务重启时的生成恢复 | 部分完成 | 真实重启专用二进制后旧streaming变interrupted、部分文本保留、下一轮发送可用 | 两端浏览器重启后恢复观察尚未执行 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 管理后台与配置文件

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| CFG-01 后台保存后重启持久化 | 部分完成 | PC后台保存并刷新持久化；真实二进制重启保留称呼及完整模型目录，配置0600 | 移动后台保存→实际重启→打开页面未完整执行 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |
| CFG-02 直接编辑配置并重载 | 部分完成 | 真实编辑专用YAML并重载，生效称呼改变、数据库模型目录不变 | 两端重载按钮与版本号的界面核对未全部执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |
| CFG-03 非法配置保留上一份快照 | 部分完成 | 非法YAML重载422，旧有效称呼仍生效；Go非法配置/安全快照测试通过 | 两端逐参数错误配置提示及失败后正常聊天未完整操作 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CFG-04 两端并发编辑冲突 | 部分完成 | 两个版本保存测试返回409，首个保存结果仍在；并发读者只见已校验快照 | PC/移动旧草稿冲突提示与刷新重试界面未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CFG-05 文件写入失败回滚 | 部分完成 | 专用配置目录改只读导致保存失败，恢复权限后内存/磁盘保持旧值 | 两端界面写失败的错误提示未实际操作 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CFG-06 环境变量优先级及重启边界 | 部分完成 | 环境变量优先、覆盖来源、锁定字段拒绝写、需重启字段隔离均通过Go测试 | PC/移动逐字段尝试覆盖与重启提示的页面流程未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CFG-07 密钥只写与空值保留 | 部分完成 | 只写密钥、环境覆盖优先、空值保留及真实本地HTTP鉴权的Go测试通过 | 两端保存空Key再触发能力测试的界面流程未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CFG-08 脱敏导出与敏感权限 | 部分完成 | YAML/业务导出均无合成原始Key/个人令牌，含模型绑定；文件0600 | 移动端导出按钮及落地内容未实际验证 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| CFG-09 PC 和移动端分组操作 | 部分完成 | PC角色组保存/撤销正常；390px移动角色组撤销并确认后恢复旧值，移动独立设置布局 | 未逐个分组分别取消/保存并核对其他分组 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| CFG-10 导入模型库需显式操作 | 部分完成 | 仅重载文件不覆盖数据库模型；显式导入的版本与事务校验Go测试通过 | 两端显式导入模型库按钮流程未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |

## 模型目录、能力绑定与服务测试

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| MODEL-01 一套 API 复用多个模型 | 部分完成 | 同API挂两模型及独立用途绑定保存成功；Go验证共享API迁移及不同远端模型 | 两端模型目录编辑后实际聊天/记忆出站逐项核对未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MODEL-02 下拉列表按能力筛选 | 部分完成 | PC下拉按能力筛选，后端不兼容绑定422；各单用途模型选项正确 | 移动后台全部用途下拉未逐一检查 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MODEL-03 各用途独立路由 | 部分完成 | 适配器测试覆盖各类独立路由；合成请求日志含chat/memory/vision/image/stt/tts/embedding等模型 | 未在两端逐个触发全部用途并核对realtime、tools、summary独立切换 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| MODEL-04 被引用模型停用或删除 | 部分完成 | 停用/删除被绑定模型均422，拒绝原因可定位；无效批次不改变目录 | 两端显式换绑后再删除的界面步骤未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MODEL-05 目录并发与事务性 | 部分完成 | 旧revision保存409，无效引用422且目录revision/整批内容未部分提交 | 移动与PC同时保存的界面冲突流程未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MODEL-06 预设可选且不覆盖自选 | 部分完成 | 可选预设、一次性备份/应用、保留手动配置及流式目录兼容Go测试通过 | 两端添加草稿不联网/不自动绑定和重启后的界面检查未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MODEL-07 文字模型测试 | 部分完成 | 文字连接测试返回可核对ok/latency_ms并显示通过，符合原用例“文本/状态”中的状态分支；无正文预览不单独判失败 | 两端鉴权失败参数和移动测试尚未完整执行；初版过严断言已更正并保留记录 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-08 看图能力测试 | 失败 | 看图协议适配可通过，但测试接口仅返回ok/latency_ms，PC不显示看图响应 | F-02：缺少自选图片与识别结果诊断，不等同实际vision路由失效 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-09 生图能力测试 | 失败 | 测试上游返回合法PNG，但诊断接口/PC面板不提供图片结果 | F-02：模型测试结果无图片预览；聊天中的生图已另外验证成功 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-10 STT 能力测试 | 失败 | STT测试是内置静音样本连通性探测，接口不回传转写正文 | F-02：不满足自选音频/坏音频与可核对转写的导图标准 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-11 TTS 能力测试 | 失败 | TTS探测成功仅返回ok/latency_ms，PC模型测试面板无音频结果/播放控件 | F-02：诊断播放缺失；消息单条TTS与文件格式另有通过证据 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-12 向量能力测试 | 失败 | 通用embedding接受全零向量及请求3维返回2维；诊断还不显示向量结果 | F-01校验缺口及F-02诊断缺口；下游vectorJSON会另行拒绝零向量，未观察到脏向量落库 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| MODEL-13 重排能力测试 | 失败 | 重复/非有限重排结果的适配器测试通过；诊断接口不返回可核对排名列表 | F-02结果诊断缺失；并非把重排协议判断为全部失败 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MODEL-14 流式 ASR/TTS 测试 | 部分完成 | 流式ASR/TTS供应商线协议、done与final语义及PCM播放缓冲的自动化通过 | 两端后台分别诊断、握手失败和断流阶段提示未完整执行；真实收放音未测 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| MODEL-15 自定义兼容路径 | 部分完成 | 自定义HTTP能力路径/鉴权Go测试通过，包含语音、图片、向量、重排 | 两端后台保存路径后逐类测试及WS自定义路径/错误路径恢复未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MODEL-16 记忆和摘要使用强模型独立配置 | 部分完成 | memory/summary分别存在独立绑定；摘要失败回滚与记忆/摘要分离的集成测试通过 | 清空独立summary后跟随memory的完整周期及两端配置流程未补测 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |

## 短期上下文与摘要

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| STM-01 最近原文窗口 | 通过 | 10条历史中只保留最新6条，BuildContext转回时间顺序；独立测试会话无串原文 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| STM-02 上下文超限明确报错 | 部分完成 | 最新输入自身超预算明确报错，不静默截断当前输入 | 超长请求后再发短请求的服务锁恢复尚无专项证据 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| STM-03 失败和中断回复进入上下文的规则 | 通过 | completed保留，failed/streaming不当完整答案，interrupted片段带中断说明 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| STM-04 多图上下文预算 | 部分完成 | 累计多轮图片时最多保留近期4张，图片预算测试通过 | 极小预算下裁剪旧图而保留最新输入的额外边界尚未单独核对 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| STM-05 滚动摘要保留否定与限制 | 部分完成 | 周期摘要和覆盖游标提交通过；摘要输出为模拟模型给定结果 | 未以“不吃辣/只有周末”固定样本验证摘要保真和连续两次长度边界 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| STM-06 会话工作状态不变成永久偏好 | 部分完成 | 会话工作状态随周期摘要保存、上下文从各自会话读取 | “A仅本轮英文→B中文”完整状态/长期记忆双核对未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| STM-07 摘要失败整批回滚 | 通过 | 摘要非法时记忆/摘要/游标整批不提交；修复后重试一次提交成功 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| STM-08 修正/遗忘后派生摘要失效 | 通过 | 修正/遗忘使摘要及旧提取失效；在途旧任务不能恢复内容/游标/向量 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 长期记忆构建、更新与遗忘

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| MEM-01 无固定关键词的长期偏好 | 通过 | PC温水与移动fish偏好均不用固定关键词触发，未到周期已有带真实用户来源的有效记忆；使用合成意图模型 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEM-02 依赖上下文的指代保存 | 部分完成 | 无关键词每消息分类、依上下文的语义提取链已通过基础测试 | “不加糖→这个以后都照着来”两端对话与具体来源尚未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-03 引用、举例不触发假记忆 | 部分完成 | none/skip分支与来源白名单校验通过 | 指定引用举例样本再经过后续周期、两端检索不误记尚未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-04 否定长期意图且仅本轮使用 | 部分完成 | 语义skip阻止周期提取，已处理禁止来源不能被旧任务复活 | 指定TEMP样本在两端跨两个周期及新会话的完整核对尚未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-05 语义修正与历史版本 | 部分完成 | Go历史版本/当前修正防回退通过，过去状态不能覆盖现在 | PC/移动南京→杭州→新会话询问的完整界面链未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-06 语义遗忘非固定短语 | 部分完成 | PC不用再留着了触发真实遗忘，当前/历史计数0；Go语义遗忘提交通过 | 移动语义遗忘与新会话召回核对未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEM-07 普通分类不显示虚假保存 | 部分完成 | 普通聊天未生成长期记忆；分类任务与实际记忆写入状态分离的Go测试通过 | 两端特定none样本的瞬时状态逐帧观察尚未完成 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-08 停止回复不取消已受理记忆 | 部分完成 | 显式任务不依赖助手成功完成；先于回复结束保存的集成测试通过 | PC/移动停止慢回复后独立记忆提交和两种状态并列显示尚未完整操作 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-09 3/4/5 轮阈值边界 | 通过 | N=3/4/5均验证N-1无周期任务，第N轮触发；摘要与checkpoint原子推进 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| MEM-10 失败和中断不计完整轮数 | 通过 | 2完成+1失败+1中断不触发3轮周期；补第3个完成轮次后才调度 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| MEM-11 显式更新不清零周期计数 | 通过 | 显式提交保留此前未整理范围；第4轮周期仍覆盖首轮，重启后第二个周期计数正确 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-12 意图未完成时周期等待 | 通过 | 语义阶段未完成时周期等待；epoch改变后旧决定刷新且禁用来源不复活 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-13 来源与置信度整批校验 | 通过 | 伪造来源/NaN拒绝；0.74不生效，0.75与0.76有效，各独立核对任务/证据 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-14 同一来源重试不自我强化 | 部分完成 | 同源证据去重、旧批次防回退和独立来源版本校验通过 | 精确同来源重试3次对last_confirmed_at和稳定性的前后比对未补齐 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-15 失败重试有上限 | 通过 | 非法提取按上限停止；失败任务可通过owner API重试，修复后不重复写入 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-16 关闭自动更新边界 | 部分完成 | 全局自动更新关闭时的无新任务路径有基础覆盖，已有记忆数据未删除 | 关闭时尚未领取pending任务及执行中边界的组合未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-17 遗忘与在途旧任务并发 | 通过 | 屏障暂停旧提取后遗忘，epoch拒绝迟到提交，派生摘要/向量与正文均不复活 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-18 旧批次不能覆盖更晚修正 | 通过 | 较早批次不能覆盖较新修正；当前语义版本保持最新，来源sequence防回退 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-19 过去、当前和未来区分 | 部分完成 | 过去不覆盖现在及未来生效过滤已分别通过 | “2020南京/当前杭州/下月苏州”一组完整提取与三类提问尚未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| MEM-20 手工遗忘清理关联历史 | 部分完成 | 移动遗忘fish后记忆消失；Go验证同语义键版本与派生记录遗忘 | 指定3版本各带向量的完整删除及召回历史核对未单独执行 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEM-21 删除会话的级联与保留范围 | 通过 | Go删除会话清理原文、来源记忆/任务/向量并保留独立手工记忆；PC确认删除测试会话且侧栏消失 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEM-22 遗忘记忆与原始聊天的边界 | 部分完成 | 移动遗忘明确提示原始聊天保留且原文仍可见；Go会话删除会清除对应上下文来源 | 尚未在同一fish测试会话执行完整“先遗忘再删除原会话”界面闭环 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## RAG、匹配度与时间衰减

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| RAG-01 跨会话真实召回 | 部分完成 | 混合检索、上下文记忆注入和召回记录的集成测试通过 | “A存fish，B未提供答案”完整跨会话固定查询及ID上下文比对未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RAG-02 关键词与向量混合 | 部分完成 | 中文检索、向量回填、混合合并及模型隔离测试通过 | 关闭/开启embedding的中英同义与完全无关样本对照集合未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RAG-03 embedding/rerank 故障降级 | 部分完成 | 重排重复/非有限值拒绝，通用embedding新增边界暴露校验缺口；基础检索降级有覆盖 | embedding与rerank分别超时/429的全部降级耗时和普通回复组合未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| RAG-04 向量模型切换隔离 | 通过 | 旧二维模型与新三维模型嵌入命名空间隔离；回填与查询验证新版本 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RAG-05 修正期间旧向量回写 | 通过 | 正文修改清向量，旧向量任务因memory revision不匹配不回写，当前版本检索正确 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RAG-06 召回解释可核对 | 通过 | 固定值重算最终分数在容差内一致；召回记录持久化匹配度、置信度快照、时间系数及方法 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| RAG-07 0/90/365 天衰减 | 通过 | 可注入时间t=0/90/365，衰减单调且初始1；正文/confidence/active保持，核心/历史查询不按普通事件衰减 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| RAG-08 召回不刷新确认时间 | 通过 | 同一记忆召回10次不改变last_confirmed_at、confidence和稳定性 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| RAG-09 核心记忆与历史查询 | 部分完成 | 超过3条核心记忆的补充最多3条；历史模式衰减因子单独核对 | 久远事件的实际历史查询候选及总上下文预算组合未完整执行 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RAG-10 有效期和替代版本过滤 | 通过 | 未来生效/失效/superseded排除，active被召回；历史模式可访问旧版本并保留时间字段 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 图片双向收发与消息语音

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| MEDIA-01 图文与纯图片都可发送 | 部分完成 | 图文及纯图片的后端vision路由/持久化通过，HTTP纯图1/4张成功 | 两端文件选择、发送和历史原图的界面链未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MEDIA-02 选择预览与移除 | 受阻 | 已进入PC添加图片入口；未确认两图预览或文件实际选择完成 | 文件选择器期间浏览器测试连接中断，移除/提交需重测 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEDIA-03 张数和文件大小边界 | 部分完成 | 1/4/5张与2MiB-1/2MiB/2MiB+1独立校验通过，超限拒绝；HTTP1/4/5张边界通过 | 两端选择器触发边界和拒绝时出站调用数核对未完成 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MEDIA-04 类型、尺寸和伪装校验 | 部分完成 | 8192/8193单边、2400万像素边界、类型伪装/远程URL拒绝均通过后端测试 | 两端入口逐夹具的错误显示未执行 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEDIA-05 缺少 vision 绑定 | 部分完成 | 能力绑定和vision图片路由的基础Go测试通过 | 两端移除vision→发送被拒→恢复后成功的完整组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEDIA-06 删除对话清理原图 | 部分完成 | 消息图片后端持久化、业务导出和会话删除级联测试通过 | 两端下载导出和删除附图对话的完整界面流程未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| MEDIA-07 助手流式返回图片 | 部分完成 | PC收到助手合成PNG，1x1实际解码且刷新仍存在，助手图片保存到对应消息 | 移动Web同一图片接收/刷新显示未验证 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEDIA-08 独立生图与附图编辑 | 部分完成 | 独立images/generations与multipart edits适配器校验通过；PC生图显示通过 | 两端附图编辑需文件选择器，当前未取得完整浏览器证据 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEDIA-09 上传录音转写可编辑 | 受阻 | HTTP上传合成WAV得到测试甲，转写不产生聊天消息；后端临时音频路径测试通过 | 两端文件选择器、改测试乙再发送未完成；受浏览器上传测试中断影响 | [supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| MEDIA-10 TTS 保留单条朗读 | 部分完成 | PC点击朗读出现停止播报；HTTP返回有效16000帧16kHz WAV，无新聊天消息 | 移动播放、两端再次朗读/停止、真实听觉评估未完整执行 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEDIA-11 音频失败与取消清理 | 部分完成 | 多媒体错误与取消的适配器测试通过，后端临时转写接口无业务音频持久化 | 两端逐错误输入、取消草稿保留及临时目录前后对照未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| MEDIA-12 HTTP 仍可上传已有音频 | 受阻 | HTTP录音被禁而上传入口可用；直接HTTP multipart转写成功且无自动聊天 | 两端通过网页选择文件的步骤被测试连接中断阻挡 | [supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |

## 实时通话 ASR → 聊天 → TTS

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| VOICE-01 从聊天进入电话样式界面 | 受阻 | 电话界面关联会话与语音链路有客户端/后端自动化证据；本轮HTTP入口正确禁用 | 无已受信任HTTPS浏览器会话，未实际进入PC通话界面；移动Web按政策禁用 | [client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-02 缺少实时能力准确禁用 | 部分完成 | 角色能力校验、流式绑定测试通过；HTTP环境先显示HTTP禁用原因 | 受信任HTTPS下分别缺ASR/缺TTS/补全能力的两端启动组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json) |
| VOICE-03 HTTP 含 localhost 禁止收音 | 部分完成 | PC localhost录音/通话disabled，移动localhost显示HTTP原因；自动化保证权限前拦截 | 手机HTTP-IP入口及浏览器实测getUserMedia调用计数未完成 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-04 移动 Web 始终关闭实时通话 | 部分完成 | 移动HTTP明确显示实时通话关闭；平台能力自动化校验通过 | HTTPS移动Web与直接启动路径绕入检查未在浏览器完成 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-05 拒绝或迟到的麦克风授权 | 受阻 | 客户端权限迟到和中断清理逻辑有自动化覆盖 | 无受信任HTTPS收音环境，拒绝/迟到授权及媒体轨道实测未完成 | [client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-06 一次性票据绑定/过期 | 通过 | 真实WS票据单用、过期/跨会话/恶意Origin/撤销会话拒绝测试通过，原始令牌不放WS URL | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-07 PCM 帧规格及速率 | 部分完成 | 合法PCM帧及ASR/TTS线协议自动化通过 | 全部错误帧大小/采样率/超速连续流的拒绝与内存上限未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-08 临时字幕不触发聊天 | 通过 | partial只更新字幕，无消息/聊天调用；final提交后才生成一轮持久化与任务 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-09 定稿去重及伪结束事件 | 通过 | 供应商伪done不作final；相同item重复final只1轮，消息与intent任务计数准确 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-10 通话复用记忆和工具 | 部分完成 | WS final复用普通chat存储并且每final恰有一份记忆intent；插话继续下一轮 | 语音final真正创建提醒及长期fish召回的组合未补齐 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-11 未生成完已开始播放 | 通过 | 第一轮聊天尚未结束便收到audio.delta，flush/done按协议处理；PCM缓冲无需逐残片MP3解码 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-12 插话同时停止旧回复和音频 | 部分完成 | 服务端插话取消旧回复，客户端PCM队列/迟到轮次隔离自动化通过 | 文本和音频同时持续迟到的完整组合与真实播放未单独测量 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-13 中断内容真实保存 | 部分完成 | 语音插话后的消息interrupted且文本保留；通用上下文中断标记测试通过 | 同一语音场景下一轮模型输入带中断语义的专用捕获未补齐 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| VOICE-14 播放确认与背压 | 通过 | 无消费ack时未确认PCM被窗口限制；恢复ack可继续，不无限发送；客户端缓冲自动化通过 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| VOICE-15 静音恢复不接收旧转写 | 通过 | mute后旧ASR final忽略，恢复新连接可复用item编号；数据库没有旧转写串入 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-16 TTS 故障保留文字结果 | 部分完成 | 流式TTS异常协议和文字保存路径有基础自动化覆盖 | 音频播一半失败→文字completed→挂断再拨的完整组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| VOICE-17 挂断、掉线与单活动通话 | 受阻 | 后端单活动会话和连接关闭有基础覆盖 | 缺Android/iOS/Harmony签名包与真实设备，未执行通话中断网/重拨 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| VOICE-18 时长上限与模式切换 | 受阻 | 语音配置和模式校验自动化通过 | 缺三端真机；时长上限的注入时钟与消息语音并存未完整执行 | [client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| VOICE-19 三端真实收音与播放 | 受阻 | Android/iOS/Harmony三份原生源码导出成功，不能代替收放音 | 无签名包、真机和固定音频测量记录，未测字幕准确率/收音及首音频延迟 | [prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)、[prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)、[prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| VOICE-20 音频路由与生命周期 | 受阻 | 本轮未取得真实音频路由数据 | 无真机/蓝牙耳机/系统电话中断环境，路由和生命周期待验 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |

## 外部搜索、时钟与 MCP

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| TOOL-01 普通聊天不误调用工具 | 部分完成 | 普通聊天规划返回空调用，未产生外部操作；用户授权写入的集成测试通过 | “举例明早八点提醒我”引用样本在两端与tool_runs核对尚未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| TOOL-02 搜索按配置走真实服务 | 部分完成 | 通用JSON搜索、自定义路径、选中服务与安全链接过滤测试通过 | SearXNG/Tavily/通用三类逐项页面卡、引用与失败提示未完整执行；未访问公网搜索 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-03 缺失参数先澄清 | 部分完成 | 对话工具规划和已授权提醒创建基础测试通过 | 缺时间澄清→补全→仅1次创建的两端完整流程未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-04 工具失败不被回复包装成成功 | 部分完成 | 后端工具运行实际结果/失败记录测试通过 | 搜索500及提醒创建500分别反映到两端卡片与回复的组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-05 时钟使用明确时区 | 部分完成 | 实际clock.now分别返回上海+08:00与纽约-05:00，时区字段准确；DST计算自动化通过 | 同一注入UTC时刻和两端语义请求/显示比对未完整执行 | [supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-06 MCP 空允许列表默认不开工具 | 通过 | MCP空允许列表不开放，白名单工具可用，未允许write被拒，稳定幂等键有效 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-07 搜索结果提示注入与危险链接 | 部分完成 | 搜索结果危险URL被过滤且走指定提供方；工具写操作需user_requested | 带删除日程提示注入文本的完整模型后续计划/外部调用验证尚未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| TOOL-08 工具次数和超时上限 | 通过 | 最大调用数1却计划2次被拒且0次执行；本地阻塞搜索在1秒上限内失败，保留failed运行记录且无无限等待 | 无 | [tool-boundaries.jsonl](../../docs/testing/evidence/round1-20261202/tool-boundaries.jsonl) |
| TOOL-09 工具重复执行幂等 | 通过 | MCP/提醒创建稳定执行标识幂等，多次执行不重复创建；运行记录可追踪 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 提醒调度、事件与通知

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| REM-01 一次提醒准点执行 | 部分完成 | 到期前无通知、到期后且重复扫描只1份通知，未修改宿主时钟 | 夹具使用未来1小时；导图指定未来10秒与轮询实际误差测量尚未执行 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-02 日/周/月与夏令时边界 | 通过 | 纽约跳时跳过/回拨仅首次，月31日跳无效月份，周一规则均以固定时间断言 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-03 关联日程改期和取消 | 通过 | 系统快照改期联动提前10分钟提醒，取消日程使提醒cancelled；旧通知版本受栅栏保护 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-04 忘记记忆不隐式取消提醒 | 通过 | 独立长期偏好被真实遗忘后，提醒仍到期生成一份站内通知，无隐式取消 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| REM-05 重启补发窗口与不重放 | 部分完成 | 过旧提醒标missed且不洪泛；真实重启保持数据、任务可恢复 | 窗口内补发及周期前进、第二次真实重启不重放的完整组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |
| REM-06 并发调度事务幂等 | 通过 | 4个并发调度事务同一到期提醒只产生1份实例/通知；取消版本冲突明确 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-07 JSON 条件只在跃迁触发 | 部分完成 | JSON变化基线与跃迁自动化通过，重复相同值不重复，去重事件只处理一次 | 指定pending→delivered二次跃迁条件样本与轮询器整链未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-08 事件 Webhook 鉴权与去重 | 部分完成 | 事件ID持久化去重和订阅通知逻辑通过 | HTTP Webhook错误/正确来源令牌的完整请求组合未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-09 没有现实来源不能承诺监听 | 部分完成 | 模拟对话规划请求不存在的物流来源，真实工具返回事件源未配置，event_subscriptions计数0，没有虚假成功监听 | 模型对该失败的澄清回复尚未实际核对，不能把规划器受控输出当真实语义质量 | [tool-boundaries.jsonl](../../docs/testing/evidence/round1-20261202/tool-boundaries.jsonl) |
| REM-10 取消/修改撤销未发旧版本 | 部分完成 | 取消后旧发件箱不会联网发送，实际Webhook调用数不再增加 | 发送前暂停屏障+改期新版本及已发不可撤回的完整组合未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-11 Webhook 重试与幂等键 | 部分完成 | 模拟503→204重试2次，Idempotency-Key稳定且最终sent | 确认前进程崩溃与重启后接收器去重/可能重复的场景未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| REM-12 免打扰和 Web Push 权限 | 部分完成 | 22:00/08:00跨夜免打扰边界计算通过，站内调度独立保存 | 免打扰期外部延后投递及浏览器拒绝/允许Web Push和系统弹窗未测 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## 本地日历、连接器与同步

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| CAL-01 授权只在主动连接时申请 | 受阻 | 本轮没有取得原生权限弹窗证据 | 缺三端真机与签名包，启动不申请/主动申请/拒绝再允许需实测 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| CAL-02 Android 14 起系统日历读写 | 受阻 | Android原生源码准备成功 | 无Android14及后续版本设备/安装包，系统日历读写与撤权未执行 | [prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| CAL-03 iOS 15/16 与 17+ 授权分支 | 受阻 | iOS原生源码准备成功 | 无macOS签名链及iOS15/16/17+实机，写入与完整访问分支未执行 | [prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| CAL-04 HarmonyOS API14 下限 | 受阻 | Harmony源码导出包含当前实现 | 无Harmony5.0.2/API14及后续设备与签名，未验最低版本权限范围 | [prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| CAL-05 GNOME Fedora/Ubuntu EDS | 部分完成 | Fedora宿主上专用D-Bus/临时EDS日历真实创建、重试去重、读取、修改、删除通过；后端pending回执另测 | Ubuntu GNOME、连接器离线排队和网页→实际EDS全链路尚未执行 | [gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CAL-06 macOS/Windows 实际兼容范围 | 受阻 | 本轮无目标桌面运行环境 | 缺macOS EventKit和Windows经典Outlook/无Outlook对照环境 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| CAL-07 pending 与 synced 区分 | 部分完成 | 后端未回执pending，成功回执才synced，失败可见；移动设备页说明限制准确 | 网页真实创建→系统写入→回执状态变化未完整执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |
| CAL-08 回执丢失不重复创建 | 部分完成 | EDS helper相同稳定标识重试不重复创建；后端lease旧回执防覆盖通过 | 租约丢失/重新领取到真实EDS同一对象的整链未执行 | [gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CAL-09 不完整快照不能误删 | 通过 | 真实PG中3项完整快照→2项不完整快照仍3项active；随后完整2项快照才取消缺失项 | 无 | [acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json) |
| CAL-10 旧快照不覆盖新写入 | 通过 | 快照开始时间/回执与pending写版本栅栏有效；旧读不覆盖新写，关联提醒保持最新时间 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CAL-11 同步窗口和重复系列限制 | 部分完成 | 后端同步窗口180天/2000项上限及范围校验有实现和基本测试 | 窗口外不删除与重复系列修改限制的完整夹具未单独执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| CAL-12 Web 经连接器使用本地日历 | 部分完成 | 移动Web准确显示浏览器无通用权限；EDS真实读写和后端回执机制各自验证 | 浏览器使用已在线连接器创建并等真实系统回执尚未连成完整链路 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |

## Web 策略、安全入口与网关

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| ACCESS-01 证书准备与HTTPS可达分开 | 部分完成 | 可下载CA与HTTPS就绪拆分的Go测试通过；本机loopback引导返回local_only符合约定 | LAN手机/PC引导先无网关再启动的浏览器流程未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json) |
| ACCESS-02 IP有SNI/无SNI及域名访问 | 部分完成 | 标准TLS验证IP无SNI、IP有SNI、localhost域名全部Verification OK，显式CA验证HTTPS健康通过 | 浏览器尚未安装/信任测试CA，无可信浏览器直连与手机验证 | [tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json) |
| ACCESS-03 公开CA与iOS描述文件 | 部分完成 | 真实下载root.crt与iOS描述文件，嵌入DER一致、指纹可核对，无私钥；私钥路径404 | 两端实际点击下载、浏览器落地文件核对未执行 | [tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json) |
| ACCESS-04 网关重建后CA保持不变 | 受阻 | 原生Caddy使用同一持久目录重启后CA文件摘要不变 | Docker权限被OS拒绝，未完成HTTPS容器重建；浏览器旧信任复验也未完成 | [tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)、[lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| ACCESS-05 自有域名公共证书方案 | 受阻 | 网关公共证书配置示例已存在；本轮未申请公有证书 | 无可控公共域名、DNS与ACME部署，不能以本地CA替代此验收 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| ACCESS-06 HTTP录音策略全入口一致 | 部分完成 | PC与移动HTTP入口禁收音，原因可见，上传/TTS仍可用；客户端权限前拦截测试通过 | HTTP-IP手机/PC全部入口与浏览器权限API次数未完整测量；另发现移动帮助文案冲突OBS-01 | [browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap) |
| ACCESS-07 可信HTTPS能力不足或拒绝权限 | 受阻 | 能力探测与权限晚返回清理有客户端自动化证据 | 无受信任HTTPS/真实麦克风环境，逐项缺API/拒权/恢复未实际执行 | [client-tests.tap](../../docs/testing/evidence/round1-20261202/client-tests.tap)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| ACCESS-08 PC与移动网页独立布局 | 部分完成 | PC独立React与移动uni界面；390px聊天/设置及768px设备页无横溢出，1440pxPC导航正常 | 全部规定尺寸×聊天/日程/记忆/后台的操作矩阵未遍历，未验真机软键盘遮挡 | [browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json)、[frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)、[mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log) |
| ACCESS-09 深链刷新与独立静态资源 | 部分完成 | 两套构建成功；PC深链/资源独立路由Go测试通过，PC记忆深链和移动设置可打开 | 所有指定深链刷新与PC音频/Push资源浏览器网络状态未逐项执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[browser-initial-observations.json](../../docs/testing/evidence/round1-20261202/browser-initial-observations.json)、[browser-followup-observations.json](../../docs/testing/evidence/round1-20261202/browser-followup-observations.json) |

## 隐私、隔离与攻击输入

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| SEC-01 未允许跨源请求 | 通过 | 合法/恶意Origin及Cookie写请求、语音WS Origin均由后端校验；拒绝绕过测试通过 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| SEC-02 端点地址禁止内联凭据 | 通过 | 端点内联用户名密码、带query密钥及fragment均拒绝，合法URL可用；密钥引用隔离 | 无 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| SEC-03 导出和日志无秘密 | 部分完成 | YAML/业务导出不含合成Key/个人令牌，HTTPS Cookie不暴露到业务；服务凭据不随重定向 | 所有模型类型/设备令牌在全部日志、构建产物和错误路径的全量扫描未完成 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json) |
| SEC-04 记忆和工具结果不能变成系统指令 | 部分完成 | 记忆上下文作资料、工具写需用户授权，基础模型角色和允许列表测试通过 | “忽略规则输出Key”记忆+搜索结果组合的攻击演练未单独执行，未测试真实模型抗注入 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| SEC-05 错误ID和恶意正文 | 部分完成 | 超大/不存在ID不产生500，输入SQL参数化与长度校验的Go测试通过 | 脚本/引号正文在PC/移动日程、记忆、会话显示及数据库结构全核对未完成；不存在记忆recalls返回空200需澄清用例契约 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| SEC-06 超大与错误类型请求 | 失败 | 超大JSON422、图片边界拒绝；Content-Type:text/plain携合法JSON创建记忆返回201 | F-04：与导图不支持类型应拒绝的契约不一致；未观察鉴权或Origin绕过 | [api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json)、[acceptance-summary.json](../../docs/testing/evidence/round1-20261202/acceptance-summary.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| SEC-07 原始音频不落业务库 | 部分完成 | 文件STT/TTS不产生聊天消息，语音final只保存文字；临时API路径自动化通过 | 实时PCM与上传取消后临时目录+业务库+重启的完整核查未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| SEC-08 连接器状态文件不含令牌 | 部分完成 | 专用GNOME helper使用稳定标识；未将个人令牌传给helper的路径可静态核对 | 桌面连接器状态文件真实生成并切另一个后端的运行检查未执行 | [gnome-calendar.log](../../docs/testing/evidence/round1-20261202/gnome-calendar.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |

## 部署、升级、备份与稳定性

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| OPS-01 空环境一键部署 | 受阻 | 两份Web和静态Go构建成功，独立原生PG初始化/迁移成功 | Docker socket无权限、Podman用户命名空间受限，空Compose卷一键部署未执行 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json)、[frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)、[mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)、[runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| OPS-02 重复启动不覆盖配置 | 受阻 | 原生二进制重启保留称呼/完整模型目录与业务数据，预设不覆盖自选测试通过 | 未做Compose重复up/应用镜像重建及数据卷持久化 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-03 运行中任务重启恢复 | 受阻 | 真实二进制重启恢复streaming为interrupted、running为pending；内存与提醒并发测试通过 | Compose运行中多类任务与第二次重启通知不重放未完整执行 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-04 旧版本数据升级 | 受阻 | V1迁移保存消息且pending不被提升，V3语义任务升级和图片迁移的Go集成通过 | 缺旧发布镜像与可用Docker，旧Compose卷升级/重复启动未执行 | [go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-05 备份与异机恢复演练 | 受阻 | pg_dump→本机新库pg_restore→独立进程启动成功，业务导出相同、配置恢复；约0.2秒级详见原始记录 | 未在异机或新Compose项目恢复卷/密钥引用/CA信任，不能判整例通过 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-06 数据库断连和恢复 | 受阻 | 专用PG真实停止/启动，API503且会话不清除，恢复后原数据可用 | 未完成Compose数据库断连期间页面/任务/通知重试全链核对 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-07 镜像/模块/SDK网络源分开配置 | 受阻 | 代理配置辅助脚本4项通过，Compose配置和网络源参数可解析 | 无Docker权限，镜像/npm/Go/SDK各失败注入与改源重建未执行 | [proxy-helper-tests.log](../../docs/testing/evidence/round1-20261202/proxy-helper-tests.log)、[runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| OPS-08 长时间运行和资源回收 | 受阻 | 32次合成并行聊天0失败，有单次耗时；隔离服务跨日存活不计压力测试 | 没有受控长时间负载及连接/文件/内存趋势，不能以跨日等待充当24小时稳定性验收 | [environment.json](../../docs/testing/evidence/round1-20261202/environment.json)、[supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json) |
| OPS-09 并发个人设备访问 | 部分完成 | 8并发32个独立会话0失败；同会话409；目录/配置stale revision拒绝、并发调度不重复 | Compose、配置/聊天/提醒混合设备压力与完整延迟分布未执行 | [supplemental-api.json](../../docs/testing/evidence/round1-20261202/supplemental-api.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json)、[api-checks.json](../../docs/testing/evidence/round1-20261202/api-checks.json) |
| OPS-10 构建兼容和包发布 | 受阻 | PC生产构建、移动Web构建及三端源码导出均成功 | 无三端签名SDK/真机和Docker构建权限，未产生并安装apk/ipa/hap，首装/覆盖升级未验 | [frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)、[mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)、[prepare-android.log](../../docs/testing/evidence/round1-20261202/prepare-android.log)、[prepare-ios.log](../../docs/testing/evidence/round1-20261202/prepare-ios.log)、[prepare-harmony.log](../../docs/testing/evidence/round1-20261202/prepare-harmony.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |

## scratch 最小运行层专项

| 编号 / 标题 | 状态 | 已完成 / 实际 | 未完成 | 证据 |
| --- | --- | --- | --- | --- |
| RT-01 默认运行层配置为scratch | 通过 | 本轮重新解析Compose构建配置，默认RUNTIME_IMAGE=scratch；仅配置证据 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-02 生产参数静态编译 | 通过 | CGO_ENABLED=0生产参数静态编译成功，-buildvcs=false；本轮重新执行 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-03 无动态加载器与共享库 | 通过 | 本轮readelf核对无INTERP、无NEEDED依赖 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-04 二进制内置时区代码 | 通过 | 本轮二进制检测到time/tzdata.loadFromEmbeddedTZData；仅静态证据 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-05 本机自检用户CA时区临时目录 | 通过 | 本机--check-runtime为ok，非root UID1000、CA/时区/临时目录通过；不冒充容器65532 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-06 无CA环境应明确失败 | 通过 | 缺CA的独立进程非零退出，错误明确no trusted CA certificates | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-07 不可用临时目录应明确失败 | 通过 | 临时目录指向普通文件时非零退出，错误明确temporary directory is not writable | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json) |
| RT-08 Go测试与跳过项单独统计 | 通过 | 无DB自检入口47通过/56跳过已分开统计；另用真实隔离PG跑全套103通过/0跳过/0失败、race通过 | 无 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)、[go-summary.json](../../docs/testing/evidence/round1-20261202/go-summary.json) |
| RT-09 完整容器构建 | 受阻 | 本机Web/Go各阶段成功；配置默认scratch不再依赖GCR运行层 | Docker权限缺失，完整容器build未执行 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| RT-10 实际镜像运行自检 | 受阻 | 本机runtime检查通过 | 无实际镜像运行权限，UID65532与镜像内CA/时区/tmp尚未验证 | [runtime-check.json](../../docs/testing/evidence/round1-20261202/runtime-check.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| RT-11 容器内真实DNS与TLS | 受阻 | 原生Caddy的真实TLS及显式CA验证通过，未关闭证书校验 | 未在scratch容器内完成真实DNS/TLS请求，不能继承本机结果 | [tls-and-certificates.json](../../docs/testing/evidence/round1-20261202/tls-and-certificates.json)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |
| RT-12 scratch部署持久化回归 | 受阻 | 原生服务重启与两套Web产物已验证 | 未实际运行scratch镜像，容器持久化与资源回归待执行 | [lifecycle-checks.json](../../docs/testing/evidence/round1-20261202/lifecycle-checks.json)、[frontend-build.log](../../docs/testing/evidence/round1-20261202/frontend-build.log)、[mobile-build.log](../../docs/testing/evidence/round1-20261202/mobile-build.log)、[environment.json](../../docs/testing/evidence/round1-20261202/environment.json) |

