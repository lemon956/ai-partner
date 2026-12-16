# 手机原生工具与分享验收

2026-12-12；Android / Go 0.7.0，版本码 700，数据库迁移 19。此报告覆盖时钟、地图、联系人、拨号器、系统设置、分享接收，以及权限和通话中的承载界面。

## 检查结果

| 检查 | 结果 | 证据 |
| --- | --- | --- |
| Android Release 构建、全部单元／模拟系统测试 | 94 项通过，0 失败／错误／跳过 | [构建](evidence/native-device-actions-20261212/android-build.log)、[汇总](evidence/native-device-actions-20261212/summary.json) |
| Android Lint | 0 错误，12 项既有警告：明文局域网支持、布局编辑器构造器、既有手势可访问性及文字资源化 | [Lint](evidence/native-device-actions-20261212/android-lint.txt) |
| 原生动作 | 六种标准动作、23 个设置入口、参数校验、先领取后启动、重复点击、设置首页回退、执行中撤权、过期／其他设备拒绝、进程恢复只补回执 | [8 项测试](evidence/native-device-actions-20261212/TEST-io.partner.companion.NativeDeviceActionTest.xml) |
| 单次联系人与草稿 | 只查询所选 URI；回执不含姓名／号码；明确添加草稿才进入可发送内容，原草稿保留 | 同上 |
| 分享接收 | 7 项：文字审核、图片本机添加、草稿／待接收恢复、不重复接收、隐私拒绝不读源文件、取消清理、非法 URI／类型／数量拒绝、部分上传重试复用、关闭分享访问中断上传且不追加草稿 | [分享测试](evidence/native-device-actions-20261212/TEST-io.partner.companion.ShareInboxTest.xml) |
| 原生界面 | 小屏 320×640、1.5 倍字号下操作区可滚动、卡片去重、权限引导独立、挂断可见；其他聊天、日历、媒体、暗色和导航回归 | [31 项界面测试](evidence/native-device-actions-20261212/TEST-io.partner.companion.UiLayoutTest.xml) |
| Go 全包回归 | 278 个顶层测试通过；含子测试共 480 条通过事件；3 项 opt-in 跳过，0 失败 | [完整 JSON 日志](evidence/native-device-actions-20261212/backend-tests.jsonl) |
| Go 数据库集成 | 隔离 PostgreSQL 17 + pgvector，UTF8 数据库，独立 schema；包含迁移、真实设备登录凭据、跨设备／登录拒绝、并发领取、有效期、令牌、幂等和诚实状态；测试实例已关闭 | 同上及[关闭日志](evidence/native-device-actions-20261212/postgres-stop.log) |
| Go race | 本轮 `TestNativeAction` 系列通过 | [race 日志](evidence/native-device-actions-20261212/backend-race.log) |
| 后台单元测试 | 42 项通过 | [测试日志](evidence/native-device-actions-20261212/admin-tests.log) |
| PC 和管理后台生产构建 | 均通过 | [PC](evidence/native-device-actions-20261212/client-build.log)、[后台](evidence/native-device-actions-20261212/admin-build.log) |
| APK 和权限 | 0.7.0／700，签名校验通过，与 0.6.2 相同证书；无整库通讯录、直接拨打电话、定位、写设置、查询全部应用权限 | [签名](evidence/native-device-actions-20261212/apk-signature.txt)、[元数据](evidence/native-device-actions-20261212/apk-badging.txt)、[权限](evidence/native-device-actions-20261212/apk-permissions.txt) |

三个跳过项为 `TestArkBiographyBrowserFixture`、`TestPurposeBrowserFixture`（未启用相应独立浏览器 fixture）及 `TestGatewayCaddyAcceptsAllGeneratedModes`（未提供官方 Caddy 校验环境）。本轮没有把历史后台浏览器验收计入新执行数字，也未调用真实收费模型或修改正式服务。

## 渲染证据

使用 Robolectric 原生图形和合成内容，不读取个人通讯录、日历或会话。

- [聊天操作卡片](evidence/native-device-actions-20261212/native-action-card.png)：具体时间、打开／取消，授权不触发执行。
- [分享图片](evidence/native-device-actions-20261212/share-review-image.png)、[分享文字](evidence/native-device-actions-20261212/share-review-text.png)：待添加内容、手动添加草稿、保留原输入。
- [隐私设置](evidence/native-device-actions-20261212/privacy-settings.png)：沿用统一权限中心。
- [通话小屏大字号](evidence/native-device-actions-20261212/call-native-actions-compact.png)：操作区滚动、挂断固定可见，装饰空间不足时隐藏。

## 复现

**Bash / Zsh · Fish**

```sh
bash scripts/build-native-android.sh --offline
env PARTNER_TEST_DATABASE_URL='postgresql://测试用户@测试地址/独立UTF8测试库' go test -C backend ./... -count=1
env PARTNER_TEST_DATABASE_URL='postgresql://测试用户@测试地址/独立UTF8测试库' go test -C backend -race ./internal/companion -run TestNativeAction -count=1
npm --prefix admin test
npm --prefix admin run build
npm --prefix frontend run build
```

离线 Android 构建需要已缓存的依赖；首次构建去掉 `--offline`。数据库必须是独立 PostgreSQL / pgvector 测试库，不能使用生产库。本次仅在项目 `.build` 下运行隔离实例并在结束时关闭。

## 安装与升级

安装包：`.build/android-native/partner-0.7.0-release.apk`。SHA256：`5e2ed5241c38c5ccfb77777a25a956fefd039aaff8b231478507ed2503054e80`。

签名证书 SHA256：`97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce`，与既有 0.6.2 相同，可覆盖安装。先按原方式更新后端、PC 和后台：

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build
```

启动自动执行迁移 19；随后安装新 APK，无需新服务密钥。隐私开关在“我的 → 隐私设置”，支持情况在“我的 → 应用设置 → 功能状态”。使用示例及设置范围见[能力说明](../native-device-capabilities.md)。本会话没有操作正式 Compose 容器。

## 真机待验收

模拟测试证明协议、系统动作参数、界面与失败恢复，不能证明各厂商应用已经实际创建闹钟、拨出电话或修改设置。本次没有连接真机，也没有对真实联系人、地图、闹钟或系统设置进行操作；模型语义规划使用受控替身，不保证任意模型会正确解释每一句请求。

| 场景 | 手机实际核对 |
| --- | --- |
| 闹钟／倒计时 | 卡片参数正确；系统时钟实际出现对应条目并按预期响铃；“打开界面”不显示为“创建完成” |
| 地图／拨号器 | 正确地点、正确号码；点击呼叫前不拨出 |
| 联系人 | 只能选本次记录；取消不追加草稿；明确加入后才可发送 |
| 系统设置 | 首页可打开；分类不可直达时回退有说明；开关不会自动改变 |
| 分享 | 浏览器、相册、音频／视频应用分享；冷启动／已打开／进程恢复；不自动发送且原草稿保留 |
| 实时通话 | 多卡片时仍可挂断；打开系统应用前结束本次通话并释放收音 |
| 卓易通 / 鸿蒙 7 | 分别核对 Intent／Provider 是兼容环境自身应用，还是转发到鸿蒙原生应用；不能用 Android 解析成功代替鸿蒙桥接验收 |

接口与状态设计见[设计说明](../design/native-device-actions.md)。
