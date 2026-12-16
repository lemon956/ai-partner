# 默认系统日历与导航验收

2026-12-12。Android 0.6.2／版本码 602。本次涉及原生客户端的日历默认行为、设置层级，以及后台／诊断中的显示名称；接口 ID、配置字段和数据库迁移保持不变。

## 检查结果

| 检查 | 结果 | 证据 |
| --- | --- | --- |
| 原生 Release 编译、签名、测试、Lint | 77 项测试全部通过，0 失败／错误／跳过；Lint 0 错误、12 警告 | [构建日志](evidence/native-calendar-navigation-20261212/android-build.log)、[汇总](evidence/native-calendar-navigation-20261212/summary.json) |
| 默认保存位置 | LOCAL 优先；主日历提示与稳定 ID 降级；排除只读、无提醒能力日历；无可用日历不创建假账户 | [默认选择测试](evidence/native-calendar-navigation-20261212/TEST-io.partner.companion.DefaultCalendarSelectionTest.xml) |
| 自动连接与高级管理 | 权限已允许后自动注册一份本机日历，不弹账户选择、不请求其他设备列表；手动多份配置保留；暂停后轮询不重连，显式重连恢复一份默认位置 | [交互测试](evidence/native-calendar-navigation-20261212/TEST-io.partner.companion.CalendarMotionTest.xml) |
| 厂商字段兼容 | 缺少 IS_PRIMARY 时保留账户、提醒信息；更多可选字段均不支持时退回最小投影 | [Provider 测试](evidence/native-calendar-navigation-20261212/TEST-io.partner.companion.SystemCalendarTest.xml) |
| 导航、消息和原有界面 | 设置返回层级、隐私返回来源、主导航归属、消息通知分类、原有媒体和通话行为回归通过 | [原生界面测试](evidence/native-calendar-navigation-20261212/TEST-io.partner.companion.UiLayoutTest.xml) |
| 后台单元测试 | 42 项通过 | [测试日志](evidence/native-calendar-navigation-20261212/admin-tests.log) |
| 后台浏览器 | 34 项检查通过：14 个导航名称与标题、跨页草稿保留、工具子分类、1024／412px 无页面横向溢出，无页面运行错误 | [浏览器检查](evidence/native-calendar-navigation-20261212/admin-browser-checks.json) |
| 网页生产构建 | 独立后台与 PC 客户端均通过 | [后台构建](evidence/native-calendar-navigation-20261212/admin-build.log)、[PC 构建](evidence/native-calendar-navigation-20261212/client-build.log) |
| Go 后端 | 全包编译及可运行测试通过，281 条测试及子测试通过事件，153 条跳过事件；本轮未配置 PostgreSQL 测试数据库，相关集成及其他 opt-in 测试未运行 | [Go JSON 日志](evidence/native-calendar-navigation-20261212/backend-tests.jsonl) |

Go 本轮改动为当前手机优先的规划提示与新导航名称相关的用户文案，不新增执行器或数据库结构。未用真实模型调用验证其行为；不能将提示规则描述为对任意模型输出的确定性保证。

## 渲染检查

原生界面使用 Robolectric 原生图形、合成账号与隔离 Calendar Provider；没有读取个人日历或真实会话。后台使用独立回环地址的合成服务，外部网络请求被阻止，未写正式配置。

- [我的](evidence/native-calendar-navigation-20261212/my.png)、[应用设置](evidence/native-calendar-navigation-20261212/app-settings.png)、[日历管理](evidence/native-calendar-navigation-20261212/calendar-local-connected.png)、[深色大字号](evidence/native-calendar-navigation-20261212/calendar-management-night-large.png)。
- [后台桌面](evidence/native-calendar-navigation-20261212/admin-desktop.png)、[功能模型](evidence/native-calendar-navigation-20261212/admin-model-roles.png)、[1024px 工具页](evidence/native-calendar-navigation-20261212/admin-tablet.png)、[窄屏](evidence/native-calendar-navigation-20261212/admin-narrow.png)。

## 升级

覆盖安装 `.build/android-native/partner-0.6.2-release.apk`。APK Signature Scheme v2 校验通过，证书与 0.6.1 一致，可以沿用既有本机数据与登录。SHA256：`fdf344c788d09a2c4343a59a887a6fe25ab9252e7e22e9fddf8053eaee895896`。

后台名称和手机日历优先提示需按原 Compose 流程更新 Go／后台：

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build
```

数据库不新增迁移，本会话未修改正式容器。日历权限继续通过“我的 → 隐私设置”控制；深层管理在“我的 → 应用设置 → 日历管理”。已有日历范围保持，恢复自动选择不会移动旧日程，修改旧日程仍需其所属日历已授权。

## 边界

未在用户的实际 Android／卓易通设备上操作。原生应用是否将日程写到鸿蒙系统日历仍取决于宿主桥接，接口返回不能代替手机日历中的实际核对。新建议的系统时钟、地图、联系人、分享接收等仅列入[原生能力方案](../native-device-capabilities.md)，没有作为已完成的工具对外展示。
