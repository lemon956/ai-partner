# 多机器人、分享、定位与本人声纹验收

2026-12-13；Android / Go 0.8.0，版本码 800，数据库迁移 20。本报告逐项对应本轮 7 项需求。未操作正式 Compose 容器、个人日历或真实联系人，没有使用用户声纹。

## 需求结果

| 需求 | 实现与验证 |
| --- | --- |
| 当前位置系统授权 | 隐私中心与聊天授权入口；支持仅大致位置；一次定位、超时／撤权取消、结果范围与新鲜度校验。模拟系统确认只在收到位置后回传 `located`。 |
| 分享二级目标与预览 | 图片、音频、视频、普通文件预览；选择机器人／聊天后一次点击直接发送；不混入旧草稿；纯图片／附件发送、部分上传重试、取消、恢复及消息接收编号均覆盖。 |
| 后台同时启用多个机器人与绑定档案 | 独立机器人编号、启用、名称、交流风格、档案绑定；新审核档案不自动启用；禁用保留记录；未审核绑定与绑定中删除拒绝。后台浏览器实际检查了两个对象的独立配置、保存与刷新持久化。 |
| 默认最近机器人聊天 | 按服务与登录隔离记忆最近目标；没有本地目标时选最近可用聊天；切换后端重置匹配。模拟后端验证自动进入最近机器人。 |
| 顶部显示机器人名 | 读取当前机器人名称，改名后以配置为准，缺失身份显示“聊天”。回归验证显示“青岚”而非产品名。 |
| 排除旁人插话 | Android 本机离线声纹校准、加密特征、开关／阈值／删除；回复期间先匹配本人，再进入 ASR 文字确认。拒绝／无声／推理失败不放行；保留手动打断。真实模型用官方公开样例验证，真机多人场景单列待验收。 |
| 不显示工具执行记录 | 原生和 PC 聊天移除工具流水；必要的授权与需点击的系统动作保留。原生界面测试覆盖无工具流水。 |

## 自动检查

| 检查 | 结果 | 证据 |
| --- | --- | --- |
| Android 全部测试与 Release 构建 | 103 项通过，0 失败／错误／跳过，签名包已生成 | [构建日志](evidence/companion-sharing-voiceprint-20261213/android-build.log)、[汇总](evidence/companion-sharing-voiceprint-20261213/summary.json) |
| Android Lint | 0 错误，15 警告；12 项既有，新增 3 项为录入倒计时／错误文字未资源化 | [Lint](evidence/companion-sharing-voiceprint-20261213/android-lint.txt) |
| 分享专项 | 9 项通过，含无二次确认、目标正确、草稿保留、预览、部分重试与取消，以及320px／1.5倍字号发送可达 | [测试 XML](evidence/companion-sharing-voiceprint-20261213/TEST-io.partner.companion.ShareInboxTest.xml) |
| 设备动作与位置 | 9 项通过，含大致权限、一次取位、领取顺序、拒绝／过期、重启只补回执 | [测试 XML](evidence/companion-sharing-voiceprint-20261213/TEST-io.partner.companion.NativeDeviceActionTest.xml) |
| 声纹过滤逻辑 | 5 项通过：特征比较、分块缓冲、拒绝他人、静音／错误拒绝、清理未确认尾段 | [测试 XML](evidence/companion-sharing-voiceprint-20261213/TEST-io.partner.companion.SpeakerGuardTest.xml) |
| Go 全包／真实隔离数据库 | 282 个顶层测试通过；含子测试共 484 条通过事件，3 项 opt-in 跳过，0 失败 | [JSON 日志](evidence/companion-sharing-voiceprint-20261213/backend-tests.jsonl) |
| Go race | 本轮设备动作、定位、多机器人与分享系列通过 | [race](evidence/companion-sharing-voiceprint-20261213/backend-race.log) |
| 后台单元测试 | 44 项通过，含机器人保存范围及档案保存后独立草稿保留 | [测试日志](evidence/companion-sharing-voiceprint-20261213/admin-tests.log) |
| 管理后台／PC 生产构建 | 均通过 | [后台](evidence/companion-sharing-voiceprint-20261213/admin-build.log)、[PC](evidence/companion-sharing-voiceprint-20261213/client-build.log) |
| 签名／APK／动态依赖 | 800 / 0.8.0，沿用原签名；四种 ABI；移除的 C/C++ API 不在 JNI 依赖中；所需 JNI、ONNX Runtime、模型和许可证仍在 APK | [签名](evidence/companion-sharing-voiceprint-20261213/apk-signature.txt)、[元数据](evidence/companion-sharing-voiceprint-20261213/apk-badging.txt)、[ELF 依赖](evidence/companion-sharing-voiceprint-20261213/native-linkage.json) |
| APK 权限 | 新增粗略／精确前台定位；没有后台定位、整本联系人、直接呼叫、写系统设置或查询全部应用权限 | [权限](evidence/companion-sharing-voiceprint-20261213/apk-permissions.txt) |

全包跳过项为两个独立浏览器 fixture 与官方 Caddy 校验环境未启用：`TestArkBiographyBrowserFixture`、`TestPurposeBrowserFixture`、`TestGatewayCaddyAcceptsAllGeneratedModes`。本轮另行启动了合成后台浏览器验收服务，已观察到两个机器人独立修改并持久化；浏览器会话随后中断、fixture 超时退出，1024／412px 检查未完成，不计为通过的 Go 测试。见[浏览器观察记录](evidence/companion-sharing-voiceprint-20261213/browser-observations.json)。

数据库检查使用项目专属 PostgreSQL 17 / pgvector、UTF8 库及逐例独立 schema；结束已关闭隔离实例，见[关闭日志](evidence/companion-sharing-voiceprint-20261213/postgres-stop.log)。模型与系统动作在业务测试中用受控替身，不调用真实收费模型。

## 真实离线模型检查

使用与 APK 相同的 CAMPPlus 模型，配套同版本 Linux JNI，仅处理上游公开测试文件，不使用私人录音。参考样本与同一说话人另一段完整样本为 0.817521，1.2 秒短段为 0.682952，另一说话人 1.2 秒片段为 0.103844；默认阈值 0.60 在这组样例中正确区分。特征维度 192。

这不是准确率评估，也没有证明每种麦克风、声场、相似声线或混声下都能通过。见[执行结果](evidence/companion-sharing-voiceprint-20261213/voiceprint-smoke.log)、[原生库输出](evidence/companion-sharing-voiceprint-20261213/voiceprint-native.log)。上游依据：[sherpa-onnx 说话人识别](https://k2-fsa.github.io/sherpa/onnx/speaker-identification/index.html)、[3D-Speaker](https://github.com/modelscope/3D-Speaker)。

Linux x86_64 可在完成 Android 依赖准备后复现：

**Bash / Zsh · Fish**

```sh
python3 scripts/verify-voiceprint.py --offline
```

首次运行去掉 `--offline`，下载固定摘要的官方 JNI／公开样例。声纹 APK 构建使用 `python3 scripts/prepare-voiceprint.py`；一键构建脚本会自动执行。没有增加后端 Python／GPU／声纹云服务。

## 界面证据

- [分享文字与目标](evidence/companion-sharing-voiceprint-20261213/share-target-text.png)、[图片预览](evidence/companion-sharing-voiceprint-20261213/share-target-image.png)、[音频预览](evidence/companion-sharing-voiceprint-20261213/share-target-audio.png)、[默认文件](evidence/companion-sharing-voiceprint-20261213/share-target-generic-file.png)。
- [机器人名与无工具流水](evidence/companion-sharing-voiceprint-20261213/robot-chat-name.png)、[通话与声纹设置](evidence/companion-sharing-voiceprint-20261213/voiceprint-settings.png)、[隐私设置](evidence/companion-sharing-voiceprint-20261213/privacy-settings.png)。

原生截图采用 Robolectric、合成图片和账号。320px、系统大字号、暗色、通话和既有媒体等原测试一并回归，不能等同于手机截图。

## 安装与升级

APK：`.build/android-native/partner-0.8.0-release.apk`，约 72.34 MiB，包含离线模型及四种 ABI。通过剔除未用接口库并压缩原生库，从初次通用包约 170 MiB 缩小。SHA256：`3d6f4894b036f75dea355eb57427c62d289b8934402df3c6627320be12862c55`。

签名证书 SHA256：`97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce`，与 0.7.0 一致，覆盖安装保留原数据。

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build
```

先更新后端／PC／后台（迁移20），再安装 APK。位置在“我的 → 隐私设置”授权；声纹在“我的 → 通话设置”由本人录入约8秒，录入前不会自动有可用声纹。没有操作正式服务或替用户录入。

## 真机待验收

- Android 系统粗略／精确定位弹窗、室内／GPS 可用性、撤权与手机实际位置精度。
- 各分享来源的 URI 与音频／视频解码、外部文件打开，以及断网／后台恢复。
- 本人录入、他人插话、短语、多人混说、外放回声、耳机／蓝牙及推理耗时。
- 卓易通在鸿蒙 7 上的 Android Keystore、JNI、麦克风、定位 Provider 与宿主授权；不能以标准 Android 模拟结果保证其桥接行为。
- PC 网页未增加声纹模块，继续已有确认／手动插话策略。

设计、配置与数据边界见[0.8.0 说明](../design/companion-sharing-voiceprint.md)。
