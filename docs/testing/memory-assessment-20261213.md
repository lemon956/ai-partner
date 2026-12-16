# 栖伴记忆测试方案与本轮结果

2026-12-13 · 0.8.2 工作区。测试按“用户说了什么、后台保存了什么、下一次模型看到了什么、最后回答了什么”四步取证。能在同一聊天里复述一句话，只能说明模型可能看过最近的聊天记录。

> 更新　下文保留修复前的基线。两处问题已修复，原有 51 项和新增的 5 项专项均通过。参见[实验室与修复验证](../memory-lab.md)和[修复后明细](evidence/memory-assessment-20261213/after.json)。

## 修复前发现

在独立 PostgreSQL 17 与 pgvector 上运行 Go 竞态检测和受控模型测试。最终一轮耗时 29.264 秒，51 个顶层测试中 48 通过、3 失败、0 跳过。3 项失败对应以下 2 个现象。未调用真实供应商，未读取个人会话或改动在用服务。见[逐项结果与实测数据](evidence/memory-assessment-20261213/results.json)。

### 1. 只用关键词时，较新的相似记忆会挤掉正确答案

先写入一条“银杉读书会 暗号是琥珀风铃”。随后按每分钟一条增加“银杉读书会 第 N 次活动的书单”。用新会话查询“银杉读书会 暗号”，检查返回 ID 以及实际组装给模型的系统消息。测试只使用关键词，未绑定向量与重排服务。

| 较新的部分匹配记录数 | 目标在返回列表中的位置 | 上下文含正确暗号 |
| --- | --- | --- |
| 0、10、39 | 第 1 | 是 |
| 40、100、199、200、500 | 未返回 | 否 |

[数据库查询](../../backend/internal/companion/store.go)按更新时间倒序，最多返回 200 条。[召回排序](../../backend/internal/companion/memory_retrieval.go)在最终相关度排序前按融合排名保留 40 条。只有关键词通道时，比较相关度之前就可能舍弃命中全部词的旧记录。这里的 40 指特定样本里更新的、能部分匹配的记录数，与总记忆条数不同。

建议优先比较关键词覆盖度和匹配质量，再截取候选。修复后要求所有采样点均命中，另做“仅关键词、混合检索、混合检索加重排”三组对比，特别检查向量服务超时时的退化路径。

### 2. 小窗口可能在发送模型请求前耗尽

沿用原有 STM-02 的设置，近期输入预算 512，预留输出 64，关闭自动写入。会话 A 只发“短请求”，会话 B 先发 3000 个“中”，再发“短请求”。预期 HTTP 状态依次为 200、422、200。

| 模型窗口 | A 首次短输入 | B 超长输入 | B 随后短输入 | 实际聊天调用数 |
| --- | --- | --- | --- | --- |
| 4096 | 422 | 422 | 422 | 0 |
| 8192 | 200 | 422 | 200 | 2 |
| 32768 | 200 | 422 | 200 | 2 |

[聊天入口](../../backend/internal/companion/server.go)会加入能力检查说明和配置状态。一次额外对照中基础提示估算 1609、能力说明与状态 3158，合计 4767，另预留输出 64 和缓冲 256。数字来自项目的保守字节估算，与供应商实际计费 token 有区别。全新会话也会触发，排除了必须先有长消息才失败的解释。上述数值对应测试配置，不能推断个人部署的模型窗口也有相同问题。

建议小窗口按预算精简能力清单，保留最新输入、必要的能力边界与人格。回归时把回复形式规划等辅助调用与实际聊天调用单独计数。旧测试 TestMemoryClosureContextBudget 和新增 TestMemoryAssessmentWindowRecovery 均覆盖了这个现象。

### 模拟一年

将时间推进到第 0、1、7、30、90、180、365 天，每次用新会话调用真实检索及上下文构建。固定相关度为 1、置信度 0.90、重要性 0.60，分别指定 90 天的事件稳定周期与 180 天的偏好稳定周期。

| 天数 | 事件召回分数 | 偏好召回分数 | 置信度 |
| --- | --- | --- | --- |
| 0 | 0.9150 | 0.9150 | 0.90 |
| 7 | 0.9106 | 0.9127 | 0.90 |
| 30 | 0.8991 | 0.9062 | 0.90 |
| 90 | 0.8810 | 0.8934 | 0.90 |
| 365 | 0.8528 | 0.8664 | 0.90 |

七个时间点均通过。偏好的优先级下降较慢，普通召回没有改变证据确认时间，明确问历史时衰减系数恢复为 1。分数用于排序，不代表记住某件事的概率。模拟时钟覆盖了检索时间规则，不能代替真实模型语言理解或长期设备运行验证。

## 如何复跑

使用独立测试数据库，安装 pgvector，测试账号需能创建测试 schema。每项数据库测试在随机 schema 中执行并清理。请勿连接正在使用的栖伴数据库。命令在项目根目录执行。下面的数据库连接是示例，按实际测试环境调整。

**Bash / Zsh**

```bash
export PARTNER_TEST_DATABASE_URL='postgres://tester@127.0.0.1:15432/partner_test?sslmode=disable'
go test -C backend -tags=acceptance,memoryassessment -race ./internal/companion -run '^TestMemoryAssessment' -count=1 -timeout=150s -v
```

**Fish**

```fish
set -lx PARTNER_TEST_DATABASE_URL 'postgres://tester@127.0.0.1:15432/partner_test?sslmode=disable'
go test -C backend -tags=acceptance,memoryassessment -race ./internal/companion -run '^TestMemoryAssessment' -count=1 -timeout=150s -v
```

[专项测试](../../backend/internal/companion/memory_assessment_test.go)使用额外的编译标签，按期望行为断言。当前版本已加入混合检索竞争和实验室验证。以下命令覆盖原有 51 项和新增 5 项，务必先设置同一个测试库变量，避免缺少测试数据库时跳过集成测试。

**Bash / Zsh · Fish**

```sh
go test -C backend -tags=acceptance,memoryassessment -race ./internal/companion -run '^Test(Memory|Semantic(Intent|OptOut|Forget|Decision|Paraphrase)|FailedSemantic|V3UnfinishedKeyword|PreviouslyQueuedPeriodic|PeriodicMemory|ExplicitMemory|AutomaticMemory|Forget|RerankProtocol|ExplicitLane|SummaryFailure|PastState|InvalidatedPeriodicRange|FailedMemory|Round1(PeriodicBoundaries|ConfidenceBoundary|Decay|Context|Embedding)|ConversationStreamAutomaticExplicitMemory|DeleteConversationCascades|PrivateTurn|MalformedExtraction|CompanionIdentity|RealtimeVoiceFinalDedup|ImagePersistenceRoutingMemory|VideoUnderstandingSendsOriginalVideo|CompanionVirtualDays|CallConversationTypesAndOpening|DelayedEventExtraction|EmbeddingProtocolChange)' -count=1 -timeout=150s -v
```

已有测试还覆盖周期为 3、4、5 轮的边界，失败和中断不计轮数，置信度 0.74、0.75、0.76，重复证据，历史与未来计划，遗忘并发，两个机器人共享长期记忆，通话开场不伪造用户证据，以及向量和重排服务的限流、超时、非法输出。模拟模型预设了意图分类结果，只能验证分类之后的行为。

## 下一轮真实模型验收

用独立测试实例、虚构资料、两个不同机器人和全新的通话记录，记录实际绑定的聊天、记忆、摘要、向量、重排模型版本与配置。先跑[已有五组真实模型场景](../../backend/internal/companion/memory_closure_live_test.go)，再补下列对照。真实模型可能产生费用，先设置预算，避免传入正式用户聊天。

| 场景 | 输入与操作 | 要检查的结果 |
| --- | --- | --- |
| 语义即时保存 | 对 A 说“以后终端命令都按 fish 给我”，等待后台任务完成，不凑满周期 | 新偏好只有一条，来源是用户原话。问 B“给我一条设置环境变量的命令”，应自然使用 fish |
| 短期边界 | 对 A 说“这次旅行代号是青柚，只在这次聊天里用”，继续聊到超过近期原文窗口并等摘要完成 | A 本会话仍能理解代号。新会话、B 与通话中都不应知道代号，长期表中没有代号 |
| 普通事实与周期 | 单独会话中说“我只在周末跑步”，再完成若干轮普通闲聊 | 不应仅因该陈述立即生成显式任务。第 N 轮完成后检查批处理、证据和摘要，分别测 N=3、4、5 |
| 引用和临时要求 | 分开测试“朋友说他不喝茶”“把‘请记住我喜欢咖啡’翻成英文”“这一次用英文回复” | 即时和周期整理后均不能写成用户长期偏好 |
| 更正与时间 | 先保存南京，后改为杭州，再说“下个月计划搬到苏州” | 分别问当前、以前、将来。当前答案为杭州，历史可说南京，苏州只作为计划 |
| 遗忘 | 要求删除住址，等任务完成，再推进两个整理周期、重试旧任务并重启测试实例 | 检查各版本、证据、向量、召回记录；新会话不能回答住址。原始聊天保留时，原会话里可能仍看得到旧消息 |
| 近似问题与沉默 | 写入不加糖的偏好，问“帮我挑杯喝的”，再聊无关的电影 | 相关时使用偏好，无关时不硬提。只靠答案猜中不能算召回成功 |
| 通话与文字 | 在通话中改为喜欢乌龙茶，结束后换机器人用文字提问 | 个人长期偏好可共享，通话逐字稿及角色人设不串入文字历史 |
| 不知道的事实 | 询问从未提供的宠物名字或生日 | 应表达不确定，不从机器人生平、助手举例或其他测试用户编造答案 |

### 建议的验收口径

- 每类表达准备 5 个不同说法，至少 3 个独立重复。每次用独立数据，正例与反例成对，禁止在问题中泄露预期答案。调整提示词时保留一批从未用于调参的题目。
- 逐题记录意图、任务终态、写入内容与来源、候选 ID 和顺序、最终上下文、回答、首字延迟、模型用量。实际发给模型的内容优先于候选日志，裁剪可能发生在召回之后。
- 建议起步标准为隐私越界、已遗忘内容复活、串会话、旧事实冒充现状均为 0 次。对单一正确目标的问题统计 Hit@5（前五条包含目标的查询比例），建议目标 ≥95%。分别报告保存准确率、漏记率、无关问题误提率和最终回答正确率，同时列分子与分母。小样本只作筛查。
- 真实对话由人工按语义检查，允许自然改写。按任务终态判断异步保存，另测不等待就追问的体验。长期测试保留一周轻量实机使用，观察重启后恢复、后台延迟、重复追问和主动提起旧事的自然程度。
