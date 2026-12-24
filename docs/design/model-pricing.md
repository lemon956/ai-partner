# 模型报价、额度与调用费用

栖伴按**实际服务连接、线上模型和操作**匹配计费规则。同一个 DeepSeek 模型经方舟调用时使用方舟账号的价格，经 DeepSeek 官网调用时使用直连价格。没有匹配到可信报价的调用继续记录用量，费用显示「—」。

## 配置步骤

1. 打开 **管理后台 → 服务与密钥**，编辑连接。默认按官方 HTTPS 地址识别平台。首次在「计费凭据」选择「单独配置」，填写后保存。同平台、同账号的其他连接可以选择「复用 · 服务名」，只共享后端凭据引用。每条连接独立控制是否查询额度。更新共享凭据会同时影响引用它的服务。
2. 打开 **模型库 → 编辑模型 → 价格与额度**。每个操作可以跟随服务，或仅统计用量。部署名和基础模型名不同时填写平台的计费标识。云服务可指定区域和输入、输出计量项。保存后生效。
3. 打开 **用量与预算 → 模型报价与额度**，点「同步报价与额度」检查已启用的连接。同步只查询元数据，不发起推理。按模型展开可见计费单位、适用档位、版本、采集时间和来源链接。
4. 在「最近 100 次调用明细」查看计量明细，核对命中档位、分项估算和供应商回执。在「预算与用量提醒」设置周期和阈值。在「模型报价与额度」核对平台可提供的账户数据。客户端只读查看用量和费用。

不提供手填价格、零价覆盖、自建服务或代理报价。以前的配置文件和数据库设置可以读取，旧 `usage.prices` 不再参与新调用，历史 `price_snapshot` 保留。管理接口拒绝提交手工价格。

## 内置计费来源

官方接口返回的报价会定期刷新。内置公开价随代码版本更新。模型标识按精确值匹配，未收录的版本不自动套用同系列价格。不同平台的用量、账户余额和服务清单没有统一的查询格式。

| 官方连接 | 价格来源和当前覆盖范围 | 需要的凭据和账户数据 |
|---|---|---|
| 火山方舟 `ark` | [ListModelPrices](https://docs.volcengine.com/docs/ark/list-model-prices-api?lang=zh) 批量查询按量推理。识别输入、输出、缓存命中、输入与输出联合窗口、区域、优惠生效区间及可识别的按张计费项 | 独立 AK/SK。开启额度查询后使用 [GetModelActivation](https://docs.volcengine.com/docs/ark/get-model-activation-api?lang=zh) 查看初始额度、消耗与资源包回收。只申请这两个读取操作 |
| 豆包语音 `doubao` | [语音价目](https://docs.volcengine.com/docs/doubao-voice/billing-instructions?lang=zh)中选定的流式识别、录音识别和语音合成，按时长或字符估算 | 不需要查询密钥。未核算并发包、套餐和渠道折扣 |
| OpenRouter `openrouter` | [模型报价](https://openrouter.ai/docs/api/api-reference/models/list-all-models-and-their-properties)返回的 USD 起价。调用返回 `usage.cost` 时保留回执与报价估算 | 报价无需密钥。[Credits](https://openrouter.ai/docs/api/api-reference/credits/get-remaining-credits) 默认复用模型 Key，权限不足可单独配置 |
| DeepSeek `deepseek` | [官方价目](https://api-docs.deepseek.com/zh-cn/quick_start/pricing/)中 Flash、V4 Flash 和 V4 Pro 的高峰、空闲、缓存读和输出价 | [余额接口](https://api-docs.deepseek.com/zh-cn/api/get-user-balance/)默认复用模型 Key，可另配。分开显示赠金、充值余额、总余额 |
| 百炼 `bailian` | [官方计价](https://help.aliyun.com/zh/model-studio/model-pricing)中国内 qwen-plus、qwen-plus-latest、qwen-plus-2025-12-01 的思考和非思考档位 | 无需密钥。[赠送额度](https://help.aliyun.com/zh/model-studio/new-free-quota)在平台控制台核实 |
| 腾讯云 TokenHub `tokenhub` | [按量价格](https://cloud.tencent.com/document/product/1823/130055)中 hy3、hy4、hy4-preview、hy4-flash | 无需密钥。未计 Token Plan 积分 |
| OpenAI `openai` | [标准价](https://developers.openai.com/api/docs/pricing)中 GPT-5.4 mini/nano、4.1、4.1 mini、4o mini、text-embedding-3 small/large 等 | 公开价无需密钥。可单独配置 Admin Key 获取[本月 UTC 组织账单](https://developers.openai.com/api/reference/resources/admin/subresources/organization/subresources/usage/methods/costs)，包括组织其他应用的消费 |
| Claude `claude` | [标准价](https://platform.claude.com/docs/en/about-claude/pricing)中 Sonnet 4、4.5、4.6 和 Haiku 4.5，含缓存读取、5 分钟和 1 小时写入 | 无需密钥 |
| Gemini `gemini` | [付费价](https://ai.google.dev/gemini-api/docs/pricing)中 2.5 Pro 长上下文及 2.5 Flash 非音频输入 | 无需密钥。账户是否属于免费档需要到平台核对 |
| Azure `azure` | [Retail Prices](https://learn.microsoft.com/en-us/rest/api/cost-management/retail-prices/azure-retail-prices) 按区域和两个 Meter ID 查询 | 公开零售价无需密钥 |
| Google Cloud `gcp` | [Cloud Billing SKU](https://docs.cloud.google.com/billing/docs/reference/rest/v1/services.skus/list) 按服务 ID、区域及两个 SKU ID 查询 | 单独配置 Cloud Billing API Key |

对 OpenAI、Claude、Gemini、DeepSeek 和百炼，模型操作可单独开启 [Models.dev 社区目录](https://github.com/anomalyco/models.dev)。仅在官方内置规则缺失时使用。下载整个公开目录，在本地精确匹配平台与模型 ID，不传账号、密钥、模型名和对话内容。仅接受可识别的 USD 单档费率，标注非官方。

## 配置文件

以下为服务连接与模型配置的局部字段。完整示例见 [partner.example.yaml](../../config/partner.example.yaml)。已经导入数据库的部署需要在管理后台同步模型库，避免覆盖后台已保存的其他改动。

```yaml
# settings.endpoints 中的对应条目
base_url: https://ark.cn-beijing.volces.com/api/v3
api_key_env: PARTNER_MODEL_ARK_KEY
billing:
  provider: ark
  access_ref: PARTNER_BILLING_ARK_AK
  key_ref: PARTNER_BILLING_ARK_SK
  quota: true
```

```yaml
# settings.profiles 中的对应条目。* 表示默认，另可指定操作 ID
billing_targets:
  "*":
    listing: doubao-seed-2-0-pro
```

方舟版本后缀为六位日期时自动尝试基础名。`ep-` 部署别名需要指定基础模型。DeepSeek 或 OpenRouter 只需设置 `billing: {provider: deepseek, quota: true}` 或 `billing: {provider: openrouter, quota: true}`。指定 `key_ref` 后仅用独立凭据，未配置成功时不回退至其他账号。OpenAI 组织费用使用 `costs: true` 和独立的 `key_ref`。所有独立凭据引用以 `PARTNER_BILLING_` 开头。通过后端密钥设置或环境变量提供值。

## 调用计量与保留时间

在管理后台的「用量与预算」展开「最近 100 次调用明细」查看单次计量。统计汇总覆盖所选时间段内的全部记录。

- 文本调用保留服务商返回的输入、输出和缓存 Token。字符数单独记录，不用字符数替代缺失的 Token。
- 语音识别记录上传或流式输入的时长，语音合成记录合成字符数和输出时长。生成音频优先采用服务商返回的计费时长，按文件时长估算时会标注来源。请求耗时不参与媒体时长计价。
- 图片记录输入、输出张数及能解析的尺寸。视频把请求参数和实际时长、尺寸、帧率、音轨信息分开记录。计量明细不另外存储对话正文或媒体文件。
- 异步任务在提交时保存报价，完成时更新同一条记录。已有记录缺少的实际用量无法凭空补齐，无法算出费用时显示「—」。
- 保留时间与客户端最长查询范围一致，按调用开始时间滚动计算近 90 天（90 × 24 小时）。服务启动时和此后每小时分批清理早于边界的调用记录及其价格快照。清理间隔内，查询也会排除过期记录。聊天、记忆和附件不受该清理任务影响。

## 计算和追溯

用量统计只汇总调用时已记录的金额。缺少计价依据的调用保留次数和已知用量，不按现在的价格补算。不同币种分别显示。

- **方舟报价**。优先使用价格列表，再尝试开通详情的分档计费项。两处均无法匹配时，仅对已核实版本的 Seed Character、文本 Embedding Vision、DeepSeek V4.1 Flash、Seedream 5.5 和 Seed Audio 1.5 使用[方舟公开价格](https://docs.volcengine.com/docs/ark/model-pricing?lang=zh)。分时规则不明时，Flash 的公开参考价按高峰价估算。指定了自定义计费标识或区域时，不使用这个兜底。
- **豆包语音**。试用资源包请在[豆包语音控制台的开通管理](https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh)核对。栖伴不会套用方舟免费 Token，也不会将无法查询的额度显示成零。

- **调用锁价**。调用开始时获取本地报价集合，结束时使用该次用量选档。流式多帧用量采用累计值，重复帧不重复收费。每次调用 ID 只入库一次。快照保存在 `model_usage.price_snapshot`，缺失计量数据、匹配不唯一或未命中有效期时保存原因。
- **阶梯和时段**。百炼 128K 按 128,000 Token 处理。输入 128,001 时整次调用进入下一档。Gemini Pro 的分界是 200,000。方舟窗口当前按 K = 1,024 解析。DeepSeek 使用北京时间和已内置的[2026 年](https://www.gov.cn/zhengce/zhengceku/202511/content_7047091.htm)、[2027 年](https://www.gov.cn/zhengce/content/202611/content_7085101.htm)放假日期，日历未覆盖的工作日高峰时段保留未知。
- **费用口径**。输入总量中分别扣除缓存读取、写入，避免重复计价。金额按币种展示。调用统计优先使用平台确认费用，预算提醒按抵扣前估算，估算缺失时使用回执。成本路由和记忆实验室预估取当前适用档位的保守价格，不混算币种。
- **额度口径**。同一凭据、同一查询范围的额度只查询一次。平台返回的余额和可用额度独立展示，既不折算成其他模型的可用 Token，也不自动冲减估算费用。不同凭据可能指向同一账户，系统不把不同凭据的额度相加。
- **同步规则**。后台每分钟检查，远程报价默认每 24 小时更新。活跃连接每 15 分钟检查额度，闲置连接每天检查一次，组织账单每 6 小时检查一次。失败时保留最近数据并提示，超过 48 小时的远程报价停止用于计价。已到期的促销价格立即停止使用。手动同步仅处理已保存且启用的服务与模型。
- **适用边界**。当前只解析能够明确匹配的计费项，云 SKU 限单档 USD Token 计价。未自动计算累计用量跨档、合同折扣、批量折扣、复杂音视频规格或账号级实际抵扣。语音按字符计数或整秒估算。异步任务如果没有获得最终计费量，费用保持未知。报价只供用量管理参考，最终以供应商账单为准。

管理员通过 `GET /api/admin/pricing` 查看报价和授权状态，使用 `POST /api/admin/pricing/sync` 刷新。普通客户端使用 `GET /api/usage` 中的 `allowances` 和 `calls[].price_snapshot`。密钥只用于后端固定的官方接口，拒绝跨站跳转。离线测试见 [pricing_test.go](../../backend/internal/companion/pricing_test.go)。
