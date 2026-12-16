# Android 本机日历、隐私开关与动效验收

日期：2026-12-12。客户端 0.6.1 / 601；后端协议与数据库迁移保持 0.6.0 / 18。本轮仅改原生 Android UI、测试和说明，没有部署或修改正式服务，没有访问真实模型、私人会话或系统日历数据。

## 验证结果

- `bash scripts/build-native-android.sh --offline`：Release 编译、签名、全部 73 项 Android 单元／Robolectric 测试、Release Lint 通过；无失败、错误或跳过。
- Lint：0 错误、12 警告；保留公开 API 弃用等非阻断提示，没有关闭 Lint 检查。
- APK 包名保持 `io.partner.companion`，版本 0.6.1 / 601；APK Signature Scheme v2 校验通过，与 0.6.0 的签名证书一致。
- [构建日志](evidence/calendar-motion-20261212/android-build.log)、[测试与 Lint 汇总](evidence/calendar-motion-20261212/summary.json)、[新交互测试明细](evidence/calendar-motion-20261212/TEST-io.partner.companion.CalendarMotionTest.xml)、[原有原生界面回归](evidence/calendar-motion-20261212/TEST-io.partner.companion.UiLayoutTest.xml)。

## 交互检查

| 项目 | 验收内容 | 证据 |
| --- | --- | --- |
| 日历返回 | 本机日历有明确工具栏返回；其他设备返回本机设置；隐私授权返回进入时的页面；生活事件返回日程主分类 | `calendarSettingsHasToolbarAndSystemBackWithPrivacyReturningToItsSource` |
| 本机账户 | 从当前手机的隔离 Calendar Provider 选取可写账户；注册所选账户后才连接；新建日程的本机默认目标正确；不在本机连接入口请求设备列表 | `localSelectionRegistersOnlyThisPhonesWritableAccountAndRemoteDevicesStaySecondary` |
| 其他设备 | 明确进入二级页才请求已注册列表；排除当前手机，展示其他已授权设备及日历 | 同上；[其他设备渲染](evidence/calendar-motion-20261212/calendar-other-devices.png) |
| 隐私状态 | 保留同一 Switch、文本节点和滚动位置；关闭后停止访问，开启后仍取真实系统权限状态 | `privacyToggleKeepsItsRowFocusAndScrollInsteadOfRebuildingThePage`；原有 `PrivacyTest` |
| 明暗对比 | 浅色和深色分别检查轮廓／背景、滑块／轨道、开启轨道／背景；均大于 3:1 | `switchOutlineThumbAndStateMarksHaveVisibleContrastInBothThemes`；[计算数值](evidence/calendar-motion-20261212/switch-contrast.json) |
| 快速切换 | 连续进入设置和返回后透明度、位移全部归位；底部导航保留原 View；后台刷新不重复入场 | `rapidNavigationFinishesWithNoTranslationAndRootNavigationViewsKeepIdentity` |
| 关闭系统动画 | 页面、抽屉、面板立即到达最终状态并可关闭 | `systemDisabledAnimationsGiveImmediatePageSheetAndDrawerStates` |
| 面板生命周期 | 可在进入途中关闭；退出途中进入后台立即清理；尚未收到 onShow 的面板也在停止时关闭，延迟回调不会重新打开 | `sheetCanReverseDuringEntranceAndActivityStopClosesAnOngoingExit` |
| 拖动 | 标题把手跟手下移；取消后归位，足够距离下拉关闭；显式关闭与系统返回入口保留 | `sheetDragCancellationReturnsToPlaceAndLongPullDismisses` |
| 帧采样 | 进入／退出各阶段可区分；面板始终不透明；遮罩与面板位移按相同比例变化 | `actualNativeMotionFramesAreRenderedForSheetAndNavigationReview`；[属性阶段](evidence/calendar-motion-20261212/motion-phases.json) |
| 紧凑及大字号 | 320dp、1.3 倍系统字号、深色下返回触控可达；开关宽 56dp、高至少 48dp，不与文字重叠 | `localCalendarPageAndSwitchesRemainUsableWithLargeTextAndDarkTheme` |
| 原有功能 | 29 项界面回归及权限、日历事务回读、媒体操作、长按录音、协议等测试继续通过；回到最新回复不再通过焦点搜索决定滚动目标 | `UiLayoutTest` 等 8 个测试类 |

## 对比度

| 开关部件 | 浅色 | 深色 |
| --- | ---: | ---: |
| 关闭轮廓／页面 | 4.52:1 | 8.84:1 |
| 关闭滑块／轨道 | 4.27:1 | 6.71:1 |
| 开启滑块／轨道 | 7.74:1 | 7.57:1 |
| 开启轨道／页面 | 7.25:1 | 10.83:1 |

勾／横线与滑块使用对应轨道颜色，状态同时以图形和文字表示。计算针对不透明语义色，原生渲染另行检查边缘和实际位置。

## 渲染预览

采用合成手机名、账户和内容。静态布局渲染使用动画完成后的状态；动效帧通过实际 Android 属性动画采样 UI 线程路径，绕过离屏环境不具备的手机 RenderThread，不手绘模拟界面。GIF 为关键帧预览并加长首尾停留以便观察，不能用于判断手机帧率或精确播放时长。

- [本机已连接](evidence/calendar-motion-20261212/calendar-local-connected.png)、[尚未连接](evidence/calendar-motion-20261212/calendar-local-disconnected.png)、[深色大字号日历页](evidence/calendar-motion-20261212/calendar-local-night-large.png)。
- [浅色隐私开关](evidence/calendar-motion-20261212/privacy-motion-light.png)、[深色大字号隐私开关](evidence/calendar-motion-20261212/privacy-motion-night-large.png)。
- [吸底面板进入／退出](evidence/calendar-motion-20261212/sheet-motion.gif)、[页面进入](evidence/calendar-motion-20261212/page-motion.gif)。

## 更新与设备验收

覆盖安装 `.build/android-native/partner-0.6.1-release.apk`，沿用现有连接、账户和签名。已经升级到后端 0.6.0／迁移 18 时，本轮无需重建后端。权限统一在“我的 → 隐私设置”，日历账户在“日程 → 本机日历”。

实际 Android／卓易通设备尚未在本会话操作。需在设备检查系统返回手势、TalkBack、连续拖动的流畅度、系统字号和导航栏安全区。卓易通到鸿蒙日历的映射与实际通知能力仍由宿主桥接和系统日历决定；本轮 UI 调整不增加新的鸿蒙 Calendar Kit 通道，也不重新启用应用计时提醒。

归档安装包 SHA256：`c80c7d139543d6f09c6202b2859ce51d1afa79462ad8ab3fa1599ae4918ebeab`。证书和版本信息见[安装包验证](evidence/calendar-motion-20261212/apk-verification.json)。
