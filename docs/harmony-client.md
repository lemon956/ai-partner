# 鸿蒙客户端签名与打包

栖伴的原生鸿蒙工程在 `harmony/`，支持 **HarmonyOS 5.0.2（API 14）及以上**的 ARM64 手机和平板。首次在自己手机上运行，建议选 A，无需上架。

| 目标 | 选择 | 完成后得到 |
| --- | --- | --- |
| 在手机上试用 | [A · 自动签名](#自动签名) | DevEco Studio 安装并启动应用 |
| 自己管理调试证书和设备 | [B · 手动签名](#手动签名) | 已签名的调试 HAP |
| 准备提交应用市场 | [C · 正式发布](#正式发布) | 用发布证书签名的 APP 包 |

下文使用华为公开文档的界面截图。图中的包名、密钥别名和文件路径属于华为示例，请使用自己的工程信息。

## 打开工程

1. 准备[华为开发者账号](https://developer.huawei.com/consumer/cn/)、[DevEco Studio](https://developer.huawei.com/consumer/cn/deveco-studio/) 和 Python 3。安装工程目标 SDK 5.1.0（API 18）。
2. 下载并解压[项目源码](https://github.com/lemon956/ai-partner/archive/refs/heads/main.zip)。在含有 `scripts/`、`harmony/` 的仓库根目录执行以下命令，准备并校验离线声纹模型。

**Bash / Zsh · Fish**

```sh
python3 scripts/prepare-voiceprint.py --harmony
```

3. 在 DevEco Studio 里选择 **Open → harmony/**，等待工程同步和依赖安装完成。运行配置选 `entry`。
4. 在手机上开启开发者模式和 USB 调试，用数据线连接电脑，在手机上确认调试授权。确认设备出现在 IDE 的运行目标列表。

## 自动签名

在 DevEco Studio 打开 **File → Project Structure → Project → Signing Configs → default**。勾选 **Automatically generate signature**，登录开发者账号并按提示授权，点击 **Apply → OK**。

![DevEco Studio 的 Signing Configs 页面，勾选 Automatically generate signature](images/setup/harmony-auto.png)

截图来源为[华为开发者联盟 · 自动签名](https://developer.huawei.com/consumer/cn/doc/doccenter-deveco-studio/ide-signing-auto)。

在工具栏选择已连接的真机，点击 **Run**。手机上打开栖伴后，前往[安装后检查](#安装后检查)。如果账号无法关联工程包名，请核对自己有权使用的应用标识。

## 手动签名

这条路径使用仓库脚本和华为开发者中心。请在一台电脑上完成密钥生成和签名。准备 JDK 17、OpenSSL、Bash 和[华为命令行工具](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V5/ide-commandline-get-V5/)。按终端类型选择命令，将示例路径替换为实际安装目录。后续构建和签名请在同一终端执行。

**Bash / Zsh**

```bash
export JAVA_HOME="/path/to/jdk-17"
export HARMONY_CLI="/path/to/command-line-tools"
export DEVECO_SDK_HOME="$HARMONY_CLI/sdk"
export PATH="$JAVA_HOME/bin:$HARMONY_CLI/bin:$DEVECO_SDK_HOME/default/openharmony/toolchains:$PATH"
```

**Fish**

```fish
set -gx JAVA_HOME "/path/to/jdk-17"
set -gx HARMONY_CLI "/path/to/command-line-tools"
set -gx DEVECO_SDK_HOME "$HARMONY_CLI/sdk"
set -gx PATH "$JAVA_HOME/bin" "$HARMONY_CLI/bin" "$DEVECO_SDK_HOME/default/openharmony/toolchains" $PATH
```

### B1　生成证书请求

在仓库根目录执行以下命令。首次生成调试密钥，已存在时会检查原文件。

**Bash / Zsh · Fish**

```sh
python3 scripts/generate-harmony-signing.py
```

打开 `.signing/harmony/`。请加密备份 `partner.p12` 和 `partner.password`。申请证书只需选中 **`partner.csr`**，不要发送整个目录。

### B2　申请调试证书

登录[华为开发者中心](https://developer.huawei.com/consumer/cn/)，进入 **开发者管理 → ID、证书和 Profile → 证书 → 新增证书**。选择 **调试证书**。图中的 `HarmonyOS.csr` 换成上一步生成的 `partner.csr`，提交后下载证书。

![华为开发者中心新增证书窗口，选择调试证书并上传 CSR 文件](images/setup/harmony-certificate.png)

截图来源为[华为开发者联盟 · 申请调试证书](https://developer.huawei.com/consumer/cn/doc/doccenter-getting-started/agc-help-debug-cert-0000002283256797)。

下载证书后把 `.cer` 放入 `.signing/harmony/`，保留生成这份 CSR 时使用的密钥。

### B3　注册设备并申请调试 Profile

1. 在开发者中心或 [AppGallery Connect](https://developer.huawei.com/consumer/cn/service/josp/agc/index.html) 选择或创建自己的 HarmonyOS 应用。核对包名与 `harmony/AppScope/app.json5` 中的 `bundleName` 完全一致。工程默认值为 `io.partner.companion`。若该标识已被占用，使用自己有权申请的唯一包名，同步修改工程后再构建。
2. 只连接一台已授权的真机。在终端运行下列命令。第一行检查连接，第二行读取用于登记的 **UDID**。请勿将输出放到公开日志中。

**Bash / Zsh · Fish**

```sh
hdc list targets
hdc shell bm get --udid
```

3. 在「开发者管理 → ID、证书和 Profile → 设备」添加手机，填写设备名称、类型和刚才取得的 UDID。

![华为开发者中心的设备登记表单，依次填写名称、类型和 UDID](images/setup/harmony-device.png)

截图来源为[华为开发者联盟 · 注册设备](https://developer.huawei.com/consumer/cn/doc/doccenter-getting-started/agc-help-add-device-0000002283189937)。

4. 在「Profile → 添加」中选应用、填写 Profile 名称，类型选「调试」。关联 B2 申请的证书和本次登记的手机，提交并下载 `.p7b`。

![添加 Profile 时选择应用、调试类型、证书与设备](images/setup/harmony-profile.png)

截图来源为[华为开发者联盟 · 申请调试 Profile](https://developer.huawei.com/consumer/cn/doc/doccenter-getting-started/agc-help-debug-profile-0000002248181278)。

将 `.p7b` 放回 `.signing/harmony/`。该目录内只保留一份 `.cer` 和一份 `.p7b`，旧文件另行备份。换手机后请更新设备列表、重新下载 Profile 并签名。参阅[注册调试设备](https://developer.huawei.com/consumer/cn/doc/App/agc-help-add-device-0000001946142249/)和[申请调试 Profile](https://developer.huawei.com/consumer/cn/doc/doccenter-getting-started/agc-help-debug-profile-0000002248181278)。

### B4　构建、签名和安装

在仓库根目录执行以下命令。构建脚本会安装依赖并检查 HAP 的最低 API、权限、架构和声纹模型。签名脚本会检查包名、证书、Profile 和签名结果。

**Bash / Zsh · Fish**

```sh
env HARMONY_MODE=debug bash scripts/build-native-harmony.sh
python3 scripts/sign-native-harmony.py
```

脚本直接读取上一步准备的文件。若改用 DevEco Studio 手动签名，请在「Signing Configs」关闭自动签名，选择对应的密钥库、Profile 和证书。

![DevEco Studio 的手动签名面板，配置密钥库、别名、Profile 与证书](images/setup/harmony-build.png)

截图来源为[华为开发者联盟 · 手动签名](https://developer.huawei.com/consumer/cn/doc/doccenter-deveco-studio/ide-signing-manual)。

使用脚本时，看到「签名和验签通过」后，在 `.build/harmony-native/` 查找 `partner-<版本>-harmony-debug-signed.hap`。以下命令会重新签名、检查设备、安装并启动。

**Bash / Zsh · Fish**

```sh
python3 scripts/sign-native-harmony.py --install
```

**调试 HAP 内含设备登记信息，请勿上传到公开仓库或 Releases。** 未指定 `HARMONY_MODE=debug` 时，构建脚本默认生成未签名的 release HAP，不能用调试脚本直接安装。

## 正式发布

面向应用市场时，在 AppGallery Connect 创建应用并核对包名，使用独立的发布密钥和发布 Profile。

1. 在 DevEco Studio 选择 **Build → Generate Key and CSR**，创建独立的发布密钥库和 CSR，保存好密钥别名与口令。

![DevEco Studio 生成密钥和 CSR 的第一步，输入文件名并选择保存位置](images/setup/harmony-csr.png)

截图来源为[华为开发者联盟 · 生成密钥和证书请求文件](https://developer.huawei.com/consumer/cn/doc/doccenter-deveco-studio/ide-signing-manual)。

2. 在开发者中心申请 **发布证书**，上传发布 CSR。为目标应用和这份证书申请 **发布 Profile**，下载对应的 `.cer` 和 `.p7b`。
3. 在「Signing Configs → default」关闭自动签名，选择发布密钥库，填写别名和口令，选中发布证书与发布 Profile。下图用来定位字段，发布时请核对所有文件属于发布环境。

![DevEco Studio 发布指南中的签名配置，底部为 Profile 和证书路径](images/setup/harmony-release.png)

截图来源为[华为开发者联盟 · 发布应用](https://developer.huawei.com/consumer/cn/doc/doccenter-deveco-studio/ide-publish-app)。

4. 选择发布构建，执行 **Build → Build Hap(s)/APP(s) → Build APP(s)**。在构建输出中找到签名的 `.app`，核对包名和版本后按[华为发布应用指南](https://developer.huawei.com/consumer/cn/doc/doccenter-deveco-studio/ide-publish-app)提交。不要提交含有口令和签名路径的本地 IDE 配置。

## 安装后检查

- 打开栖伴，输入手机可访问的[服务根地址](deployment.md#局域网访问)与个人访问令牌。测试连接后进入聊天，确认能收到回复。
- 页面提示设备未登记时，核对手机 UDID 和调试 Profile。提示包名或证书不匹配时，检查 `bundleName`、证书和密钥是否为同一套。覆盖安装前先确认原应用的签名。
- 开发者可用 `bash scripts/test-native-harmony.sh` 运行离线测试，需要 Node.js 和 TypeScript。麦克风、系统日历写入、分享和锁屏提醒需在目标设备上分别验证。

## 实时通话连接

在「更多 → 隐私设置」允许麦克风。拨号后检查连接、字幕、收音、播报和挂断。聊天正常但电话连接失败时，检查反向代理是否保留 Host 和端口、转发 WebSocket 升级请求及 `X-Partner-Voice-Ticket`。请勿记录或分享票据。

## 功能与平台差异

| 使用入口 | 鸿蒙实现与边界 |
| --- | --- |
| 聊天 | 自动进入最近的机器人。左侧抽屉切换机器人或查看通话记录，右上角拨号。同一机器人的文字、语音消息与分享内容始终进入同一条聊天。通话和字幕独立保存。 |
| [消息和分享](chat-media.md) | SSE 流式回复、停止生成、文字朗读、草稿缓存、语音气泡、图片缩放、视频创作和任务取消。助手消息在左侧，自己的消息在右侧。双方使用相同的语音条，点击播放或停止，长按可转文字或收起文字。缺少时长时，客户端在语音条可见后读取原音频的元数据，不会自动播放。读取失败仍可点按播放。加号分拍照、相册、文件与创作。[系统分享](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V5/share-interface-description-V5/)先预览，选择机器人后直接发送。单轮最多四个文件，文件内容能否被理解取决于后端模型。 |
| 录音与实时通话 | 按住录音，上滑取消，最长 60 秒，使用 16 kHz 单声道 WAV。电话会话独立存档。支持 WebSocket 流式识别、字幕、24 kHz 播放与回执，也支持后台选择的分段 HTTP 模式。通话有接通提示、静音、免提、打断和静默开场。离开前台结束通话。 |
| 更多 → 通话设置 | 录入 8 秒本人声音，在本机提取和保存特征，可关闭、重新校准或删除。声纹用于机器人说话时的插话判断，不能保证排除所有旁人声音。正常语音交互仍会将音频发送给已连接的后端。 |
| 记忆 | 搜索、分类、编辑、置顶、确认、遗忘、查看来源和召回依据、修改重要性和稳定周期、重试整理任务。时间衰减只影响召回排序。 |
| 日程 | 默认连接一份本机日历。读取所选账户过去 30 天至未来 90 天的非重复日程，快照会上传到指定后端。按设备领取写入命令，核对写入时间、标题、标记和提醒后回执。重复事件请在系统日历中维护。账户可见性和写权限由 [Calendar Kit](https://developer.huawei.com/consumer/en/doc/harmonyos-references/js-apis-calendarmanager/) 与系统决定。 |
| 更多 → 应用设置 → 日历管理 | 管理多份日历、设为默认、查看登记设备。关闭全部日历访问请到隐私设置。关闭同步不会删除已有系统日程。 |
| 日程提醒、闹钟和其他通知 | 日程到点由目标系统日历提醒。明确请求的闹钟和倒计时需要点卡片确认，通过系统代理提醒服务执行，在应用设置中取消，不会写成系统时钟应用内可编辑的闹钟。关心与费用通知按授权推送，日程页有通知记录与生活事件。 |
| 后台运行 | 前台轮询日历命令与非日程消息，后台请求 Work Scheduler 周期补同步，实际执行时机由系统调度。手机离线或应用被停止时，新安排可能尚未写入。请以系统日历回读结果为准。 |
| 抽屉左下角 → 个人主页 | 点头像或昵称编辑个人资料，切换服务、查看用量与费用。详见[个人主页](privacy-and-companions.md#个人主页)。 |
| 抽屉右下角 → 更多 | 进入记忆、日程和各项设置。应用设置中的外观只对本机生效。启用 `PARTNER_CALL_AVATAR=1` 的调试构建可在通话设置预览[3D 通话形象](call-avatar.md)。 |
| 更多 → 隐私设置 | 前台聊天仅为本机当前一轮发起授权请求。定位时先确认「分享一次」，缺少系统权限时再弹出系统授权框。授权成功后直接显示地图，坐标和精度会发送至已连接的栖伴服务。历史消息不会自动申请权限。隐私设置中明确关闭的权限需手动开启。同步日历另行确认。联系人留在本机。 |
| 地图和设备 | 位置审批、缩略图、全屏平移缩放、地图应用跳转。包含五个公共图层、两个天地图图层及自建 XYZ。公共图源有网络和使用条款限制，见[图源说明](map-sources.md)。第三方底图会收到可见区域瓦片请求。系统设置分类直达、联系人、拨号、音频设备选择和地图唤起受本机支持情况约束。 |
| 用量与费用 | 按时间筛选，按模型、供应商、会话、用途或日期分组。查看调用次数、Token、费用小计、每日趋势和已同步的余额与额度。多币种费用分别显示，预算阈值和计费来源在后台管理。 |
| 功能状态与导出 | 查看当前配置诊断与修复步骤，进入独立管理后台，或选择文件位置导出个人数据。 |
