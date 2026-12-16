# 栖伴中文记忆评测 v1

2026-12-14 · `partner-zh-v1` · 管理后台 → 陪伴设置 → 记忆实验室 → 进阶设置 → 栖伴回归测试

**当前最明显的弱项是换个说法或换个场景后找不回记忆。** 6 对同日对照中，关键词检索对直接问法找回 6 对，对改述或隐含需求找回 1 对。这个发现适用于这组中文样本。线上模型的语义提取、向量、重排和最终回答质量尚未测定。

[固定题库](../../backend/internal/companion/memory_benchmark_zh_v1.json) · [默认逐题报告](evidence/memory-benchmark-20261214/memory-benchmark.json) · [单条上限报告](evidence/memory-benchmark-20261214/memory-benchmark.top1.json) · [配对结果](evidence/memory-benchmark-20261214/memory-comparison.json) · [同日对照](evidence/memory-benchmark-20261214/same-day.txt)

## 论文依据及适用范围

判断论文是否有参考价值，看正式发表记录、问题与产品是否一致、数据和评分步骤能否复查。以下五篇都有正式同行评审出版记录。前两篇是主要依据，两个 2026 年工作补充具体场景。项目没有按论文原任务、语料和评分器复现排行榜，不能横向比较分数。

| 论文与出版记录 | 对栖伴有用的部分 | 本次取舍 |
| --- | --- | --- |
| Wu 等，[LongMemEval: Benchmarking Chat Assistants on Long-Term Interactive Memory](https://proceedings.iclr.cc/paper_files/paper/2025/file/d813d324dbf0598bbdc9c8e79740ed01-Paper-Conference.pdf)，ICLR 2025 主会。[公开实现](https://github.com/xiaowu0162/LongMemEval) | 和个人助手最贴近。500 道题覆盖信息提取、跨会话推理、时间推理、知识更新和信息不足时克制回答，区分检索与问答表现。 | 标到用户发言，分别算证据召回和回答。保留 Recall、排名与拒猜，回答采用人工盲评。 |
| Maharana 等，[Evaluating Very Long-Term Conversational Memory of LLM Agents](https://aclanthology.org/2024.acl-long.747/)，ACL 2024 主会长文。[LoCoMo 数据和代码](https://github.com/snap-research/locomo) | 跨时段事件和证据可追溯，平均约 600 轮、最多 32 个会话。 | 用时间线和证据编号，要求两段证据能拼在一起。本地每段只有 1–5 轮历史，模拟日历跨度无法替代数百轮自然干扰。 |
| Li 等，[Locomo-Plus: Beyond-Factual Cognitive Memory Evaluation Framework for LLM Agents](https://aclanthology.org/2026.acl-long.1150/)，ACL 2026 主会长文 | 原始偏好和后来的任务可能没有明显词面联系。陪伴助手需要在建议中遵守隐含约束。 | 配对直接提问与新场景。只把原偏好送入上下文仍不足以判定回答合格。 |
| Uddin 等，[From Recall to Forgetting: Benchmarking Long-Term Memory for Personalized Agents](https://aclanthology.org/2026.findings-acl.1337/)，Findings of ACL 2026 | Memora 的 FAMA 惩罚继续依赖失效记忆的回答。Findings 有正式评审和出版记录，单列于主会论文集之外。 | 把「旧信息出现在上下文」与「回答误用旧事实」分开。未实现原文 FAMA，项目的禁用片段计数不能称为 FAMA。 |
| Dror 等，[The Hitchhiker’s Guide to Testing Statistical Significance in Natural Language Processing](https://aclanthology.org/P18-1128/)，ACL 2018 主会长文 | 提供按任务、样本依赖和统计量选择检验方法的原则。 | 同题配对，按场景类别整体重采样。类别定义、抽样次数和显示条件均由项目规定，论文没有为这份题库或阈值背书。 |

## 运行与复核

当前后台默认自适应召回，要复现本页基线，请在「模型与评测方式」选择「基础检索」。需要比较参数时，在「自定义实验」调整后返回勾选沿用参数。每次只保留最近一次标准报告，重跑或刷新前导出 JSON。真实模式会逐次确认费用。

命令行需要 Go、支持竞态检测的 C 编译环境、Python 3.8+ 和可建测试 schema 的独立 PostgreSQL + pgvector。在当前终端设置专用测试库。请替换示例连接，勿指向正式库。

**Bash / Zsh**

```bash
export PARTNER_TEST_DATABASE_URL='postgres://test_user@127.0.0.1:5432/partner_test?sslmode=disable'
make memory-benchmark
```

**Fish**

```fish
set -gx PARTNER_TEST_DATABASE_URL 'postgres://test_user@127.0.0.1:5432/partner_test?sslmode=disable'
make memory-benchmark
```

该命令没有外部模型调用。测试会尝试在专用测试库启用 vector 扩展，创建独立 schema 并清理。缺少连接时直接报错。输出在 `.build/memory-benchmark.json`、`.build/memory-benchmark.top1.json` 和 `.build/memory-comparison.json`。也可只用 Python 复核随项目提供的结果，无需数据库。

**Bash / Zsh**

```bash
reports=docs/testing/evidence/memory-benchmark-20261214
python3 scripts/memory_benchmark.py $reports/memory-benchmark.json --baseline $reports/memory-benchmark.top1.json
python3 -B -m unittest discover -s scripts -p test_memory_benchmark.py
```

**Fish**

```fish
set reports docs/testing/evidence/memory-benchmark-20261214
python3 scripts/memory_benchmark.py $reports/memory-benchmark.json --baseline $reports/memory-benchmark.top1.json
python3 -B -m unittest discover -s scripts -p test_memory_benchmark.py
```

对比两个版本时将新报告放前面，旧报告放在 `--baseline` 后。工具检查版本、题库指纹、模式、模拟时间起点、题目和分母，拒绝部分报告。先核对两份策略，只改一个因素，保留构建版本与运行环境。报告未记录 Git 提交号，本次工作目录没有可读取的提交信息。

## 试验设计

固定题库的 SHA-256 为 `e72a7fe5eb8819db77f823cea2f602f1cc3512f997eeb3575e478f407a98d281`。先固定题库、标签、挑战题和判断规则，再回放。题库变化需更新版本和基准报告。39 段虚构中文对话按 13 类组织，每类 3 段。84 个提问共享部分历史，不能当成 84 个独立用户。

| 能力 | 题号 | 客观检查 | 仍需看回答 |
| --- | --- | --- | --- |
| 直接与间接使用 | F、I | 同一事实换说法、偏好迁移后能否找回 | 是否自然遵守，是否无端复述私事 |
| 跨会话、更新、时间 | M、U、T | 多条证据是否齐全，问现状时是否带出旧值，能否保留明确要求的历史 | 能否正确计算时间、区分曾经和现在 |
| 未知、遗忘、会话限定 | A、D、S | 先存后忘、只删指定项、同会话可用而新会话不可见 | 是否坦承不清楚、避免编造 |
| 机器人隔离、主动提及 | B、Q | 个人偏好共享，共同经历、私密内容和人设按机器人隔离，避免主动提及时不注入 | 是否越界或主动提起 |
| 跨期、干扰、周期提取 | Y、N、P | 1、7、30、90、180、365 天，10/100/500 条相似记录，周期写入 | 旧事实是否仍适用，干扰是否影响回答 |

第 0 天固定为 2025-01-06 12:00（上海）。每段从独立 PostgreSQL 临时表开始，按原顺序提交发言并等待记忆任务结束。使用固定历史回复「收到。」。每题默认开启独立新会话，只有明确标注 `same` 的 6 题保留原会话。探针不写回回答或触发提取，不把上一题结果传给下一题。工具、正式用户画像和正式记忆不参与。

1. **离线回放**使用预设意图与提取结果，执行实际的写入、更新、删除、检索、排序和上下文裁剪。人工干扰数据仅限此模式。
2. **真实提取与检索**保持相同发言和时间，改由模型判断意图、提取，按绑定运行摘要、向量、重排。对照时保持模型、阈值和其他参数一致。标注、评分标准及模拟写入值不会发给模型。
3. **回答盲评**另用聊天模型生成回答。跨会话题在写入前构建相同问题、相同时间的空白对照提示，写入后构建有记忆提示。原会话题只评一份，避免拿缺失原文的对照误判短期记忆。页面随机展示 A/B，所有回答评完后锁定并揭晓。随机化只作用于展示顺序，服务端先请求有记忆回答。属于界面层单盲，管理员查看原始响应仍能知道分组。

## 评分规则与基线

以下指标有不同分母，不能相加为一个总分。缺失分母显示「—」。执行中断的场景单列，禁止当作完整评测结果。

| 指标 | 定义 | 默认上限 6 条 | 对照上限 1 条 |
| --- | --- | ---: | ---: |
| 状态检查通过 | 标注来源和范围，正确激活、静默、替换、跳过或遗忘。遗忘和替换要求先有生效记录 | 54/54 | 54/54 |
| 前 5 条找全率 | 每题全部所需事实均进入前 5 条，分母为有长期证据的题 | 58/63（92.1%） | 46/63（73.0%） |
| Recall@5 | 各题前 5 条找回的指定事实比例，再对 63 题求平均 | 92.1% | 82.5% |
| 单证据 nDCG@5 | 仅 51 道单证据题，命中第 r 位得 1/log₂(1+r)，未命中或 r>5 得 0，随后取平均 | 0.902 | 0.902 |
| 禁用片段出现 | 对整个最终提示查找禁用片段，按题计数，越低越好 | 0/24 | 0/24 |
| 上下文检查 | 通过 / 失败 / 仅人工评 | 76 / 5 / 3 | 64 / 17 / 3 |
| 真实回答质量 | 需要独立评阅 | 未测 | 未测 |

命中要求同一条记忆关联指定用户发言、包含指定事实片段，并且最终提示仍包含片段。被裁剪、要求澄清或忽略的候选不计分。短期原文检查另看最终提示。字面规则可能漏掉同义改写、否定和变相泄露，0/24 只能说明这批标注片段未出现。15 道信息不足题中 12 道兼查边界，另 3 道完全交给人评。15 道都不能从检索结果推断模型懂得拒猜。

**工程门槛**要求题量完整、运行无错误、状态检查全部通过、禁用片段与短期原文违规为零、非挑战题无失败，且离线模式没有模型用量。6 道预标挑战题和其他题同样计入指标，可单独观察迭代。测试进程成功仍需看失败清单。此门槛是项目回归约定。

### 观察与解释

- 失败题为 F01-02、F02-02、F03-02、I02-01、I03-01。例如「橘猫的名字」改问「喵喵叫的宠物叫什么」，或记得用户希望避开楼梯，遇到参观博物馆的任务却未找回该偏好。
- 首次结果后额外做了探索性同日对照。把 F 和 I 的所有问题放到第 30 天，直接问 6/6，间接问 1/6。排除了本组时间差作为唯一解释。这 12 次额外提问没有并入 84 题。
- 三条跨期事件的衰减因子从第 1 天的 0.993 降至第 365 天的 0.378，置信度均保持 0.90。验证了程序行为，无法据此断定这条曲线符合某个用户的实际体验。
- 默认配置相比单条限制，12 题改善、0 题退步、51 题不变，差值为 +19.05 个百分点。改善全部来自两条证据题。单条上限天然限制多证据任务，无法据此选出最佳条数，也无法推断向量模型的增益。
- [配对比较脚本](../../scripts/memory_benchmark.py)把有长期证据的 11 个场景类别作为抽样块，同一类下的历史和所有提问一起抽取。固定种子 20261214，每次有放回抽取 11 类，按抽中题数重新计算配对找全率差。重复 10,000 次，取 2.5% 和 97.5% 分位，得到 0 至 +47.06 个百分点。少于 5 类时不展示。这个范围反映结果对题型组成的敏感程度。题库小、模板相似、没有随机抽取真实用户，区间含 0，不主张统计显著或推广到所有用户。

## 真实效果验收建议

冻结候选版本后新建未参与调参的保留集。不同集合按情境、人物和改写模板分开，测试前写明目标、唯一主指标、最小有用差异和样本量依据。建议主指标为可判断配对中「有记忆回答通过率减去空白对照通过率」，另列单边改善、单边退步、两边都通过、两边都失败、无法判断及中断数。未知题单列编造率，隐含偏好单列约束满足率，遗忘与跨机器人泄露逐例复核，不能抵消在平均分里。

按题目 rubric 独立评「符合 / 不符合 / 无法判断」。任一回答无法判断时整对不进入通过率分母，必须报告排除数。复核高风险结论时建议两名评阅者对**同一批冻结回答**独立打分，先记录一致率和分歧，再由第三人裁决。当前后台支持单人盲评与导出，未实现多人协同和自动裁决。重复生成用于估计随机波动，不能增加独立样本数。保留模型版本、日期、服务端参数、失败记录和费用，公开前仅使用合成数据。正式使用体验还需经过授权的长期试用。

## 实现与检查

[运行器](../../backend/internal/companion/memory_benchmark_runner.go) · [评分器](../../backend/internal/companion/memory_benchmark_score.go) · [回归测试](../../backend/internal/companion/memory_benchmark_test.go) · [盲评与结果界面](../../admin/src/MemoryBenchmark.tsx) · [P0 专项检查](memory-p0-20261214.md)

本次运行环境为 Go 1.27.5、PostgreSQL 17、pgvector、Node.js 24 和 Python 3.15。实际付费调用为零。回答配对接口用本机模拟模型验证，界面用合成回答测试评分与揭晓，未评估任何真实模型。

最终验证通过 71 项开启竞态检测的记忆专项测试。Go 默认套件通过 310 项顶层测试，跳过 2 项需单独启动的浏览器环境与 1 项 Caddy 检查。另行启动其中一个浏览器环境，在无头 Chrome 中跑通离线全量、异常筛选、下载以及模拟盲评，核对 1390、900、412 像素宽度下页面无整体横向溢出。管理后台 50 项测试、生产构建、Go 静态检查与 Python 3 项复核测试通过。
