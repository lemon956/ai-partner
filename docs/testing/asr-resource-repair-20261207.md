# 录音识别授权问题定位与修复 · 2026-12-07

## 结论

截图中的失败已在实际服务复现：`volc.asr.flash` 配合 `volc.bigasr.auc_turbo` 被火山返回 HTTP 403 / 45000030。使用当前服务已保存的同一密钥引用，改用 `volc.asr.standard`、`async_poll` 和 `volc.seedasr.auc` 后，公开 WAV 样本识别成功。问题是接口/资源与账号授权范围不匹配，不能归因于文件选择器、未选文件或密钥未保存。

火山官方说明旧同步录音接口已从控制台下线，存量用户可继续使用，新接入需联系技术支持；文件识别 2.0 使用提交/查询接口及音频 URL。项目保留旧驱动供有授权的账号选择，不在运行时自动更换协议或资源。

## 实际服务验证

环境：`http://localhost:8000` 的现有 Docker 服务，管理 API 使用本机已有凭据，Chrome 网页复核。音频是 Microsoft 官方公开样本 `whatstheweatherlike.wav`，未上传用户录音。未变更云端权限、购买资源、读取或输出语音密钥值。

| 检查 | 实际结果 |
| --- | --- |
| 原配置复现 | 管理接口 422，上游 HTTP 403 / 45000030；日志 `20261207125225F47CB7E5192610812E29` |
| 临时未绑定模型核对 2.0 | 任务 `1397f4e851555bcb426234eedcc5f801` 成功，返回 `What's the weather like?`；随后移除本轮临时模型 |
| 保存实际修复 | 模型 `volc-asr` 操作 `stt` 改为异步协议及 `volc.seedasr.auc`，目录 revision 18；原连接、密钥引用和用途绑定保持不变 |
| 实际配置复测 | 任务 `0ade29f05df0f2cac07c70cfbb601317` 成功，返回 `What's the weather like?` |
| 网页复核 | 刷新后打开修正的模型，确认异步协议、资源与 URL 测试入口；网页查询上述实际任务显示“已完成”和正文 |
| 其他配置保护 | 排除本次模型与目录 revision 后，修复前后的完整目录相等 |
| 本地上传边界 | 合成 WAV 经真实管理 API 返回 422：“此调用使用 URL 输入；请配置服务方可访问的暂存根地址，或直接提交音频 URL。” |

修复前目录备份在本机 `/tmp/partner-asr-catalog-before-20261207.json`，权限 0600，不纳入版本库。测试仅新增诊断任务与检查记录，没有新增聊天或记忆。Go 日志位于 `.build/asr-repair-db-tests-20261207.jsonl`；脱敏摘要见 [执行证据](evidence/asr-resource-repair-20261207.json)。

## 代码与回归

- 新增明确声明操作的异步文件识别可选预设，协议、资源、URL 输入配套；首次选择火山方案的新部署使用此文件模型。
- 同步预设标注存量授权限制。后台展示兼容配置说明，说明和错误解释仍在可编辑的数据声明中；没有增加供应商强制白名单。
- 已应用过首次预设的部署保留自己的选择，升级不会自动覆盖。本机目录由本次修复明确保存。
- 新增回归检查首次绑定、鉴权、提交/查询路径、URL 输入与结果解析。既有用例继续验证自定义资源/路径及授权失败不重试、不切换。

结果：后端完整回归 177 个顶层测试通过，含子测试共 254 通过，0 失败；1 个 Caddy 校验因缺少可执行文件跳过。数据库用例使用隔离 PostgreSQL。后台 26 测试通过，TypeScript 与生产构建通过，`go vet ./...` 通过。新增源代码尚未重建进当前 Docker 镜像；实际模型配置修改已生效，无须重启。

## 尚未完成的本地上传闭环

**音频 URL 识别已实测通过，不代表局域网录音上传已通过。** 当前没有配置 `media.public_base_url`，火山无法直接读取本机上传内容。上传需要一个火山可访问、路由到本服务的 HTTP(S) 根地址，公网 HTTPS 通常更适合此场景。它可以与用户打开聊天页面的局域网地址不同。

后台：模型与操作 → 当前录音模型 → `stt` → 媒体暂存根地址。配置真实入口后，服务生成 `/api/model-media/{随机标识}` 临时链接，无须用户手动上传到第三方网站。不能填写只有局域网可达的地址；本机信任自签 CA 也不等于云端信任。

无此入口时，可在异步测试区使用已存在且服务方能读取的音频 URL。严格禁止云端拉取本地媒体的部署，需要另选支持直接上传的兼容服务，或新增并明确选择文件输入到流式 ASR 的驱动；本次没有隐式切换，也未完成这种链路的验收。

## 官方依据

- [文件识别接入必读：版本与存量接口](https://docs.volcengine.com/docs/doubao-voice/access-must-read-1?lang=zh)
- [录音文件识别 2.0 任务提交](https://docs.volcengine.com/docs/doubao-voice/task-submission-http-1?lang=zh)
- [原同步录音接口的资源和请求格式](https://docs.volcengine.com/docs/doubao-voice/large-model-recording-file-lite-recognition-api?lang=zh)
- [Microsoft 官方测试音频](https://github.com/Azure-Samples/cognitive-services-speech-sdk/blob/master/samples/python/console/whatstheweatherlike.wav)
