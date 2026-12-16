# 系统日历独占日程提醒验证（0.5.0）

日期：2026-12-12。用户要求移除独立提醒，将定时安排统一交给系统日历；Android 按标准接口兼容不同厂商，卓易通仅在实际提供桥接时使用。

## 实现与升级

- Go：`reminder.*` 与 `subscription.create` 不再开放，旧提醒 CRUD 返回 410。新日程必须指定已授权设备日历，默认提醒分钟数为 0；不再创建关联应用计时任务。
- 数据库迁移 17：停用活动用户提醒、撤销未发送队列；保留历史。不自动猜测账户或补写设备日历；旧安排需要重新保存为系统日历日程。
- Android：移除独立提醒控件、AlarmManager 调度和准时闹钟权限；升级清理旧 PendingIntent。标准 Calendar Provider 枚举账户权限及提醒方法，batch 提交日程/闹铃后回读；稳定标记用于重试去重。账户允许 DEFAULT 提醒方法时不强制 ALERT。无法读取写入/删除结果不能报成功。
- Web：日程、日历连接、生活事件及历史消息分开；不再提供独立提醒编辑器。取消排队显示“等待系统日历删除”。关心与费用消息的浏览器订阅移到客户端设置，后台标明不承担日程提醒。
- 卓易通：使用它实际暴露的标准 Provider 和日历 Intent，增加系统日历查看入口。没有直接接入鸿蒙 Calendar Kit；公开资料不足以确认 APK 到宿主原生日历映射。

## 执行结果

| 范围 | 结果 | 证据 |
| --- | --- | --- |
| Go 全量 `go test ./... -count=1` + 隔离 PG | 456 个测试事件通过（含子用例）、0 失败，3 个按需专项跳过 | [汇总](evidence/system-calendar-only-20261212/verification.json)；本机构建日志 `.build/system-calendar-backend-final.log` |
| 最后一次取消账户能力调整 | 8 项针对性测试通过 | 同上；`.build/system-calendar-backend-targeted-final.log` |
| Android JVM/UI 测试 | 54 通过、0 失败/错误/跳过，其中系统 Provider 专项 8 项 | 同上；Android XML 和 `.build/system-calendar-android-build.log` |
| Android Release/Lint | 构建成功，0 errors、13 warnings | 同上；现有弃用、图标/布局等提示不视为真机验收 |
| 管理后台测试 | 42 通过 | `.build/system-calendar-admin-test.log` |
| Web / 后台生产构建 | 均通过 | `.build/system-calendar-web-build.log`、`.build/system-calendar-admin-build.log` |
| 浏览器业务流程 | 真实 Go API / 隔离 PG / 合成设备命令回执通过，页面无运行错误 | [逐项结果](evidence/system-calendar-only-20261212/browser-checks.json) |
| 签名 APK | versionCode 500 / 0.5.0，v2 验证通过，与 0.4.3 相同签名 | [公开签名验证](evidence/system-calendar-only-20261212/apk-signature.txt)、汇总 |

全量跳过项为两个显式启用的浏览器 fixture 和需要 Caddy 环境的网关专项；本轮另外启用 `TestPurposeBrowserFixture` 完成日程浏览器流程，结束请求后测试 PASS 并清理独立 schema。不同批次结果不相加为新增用例数，也不修改历史思维导图累计结果。

## 关键用例

| 编号 | 实际覆盖 |
| --- | --- |
| SYSCAL-01 | 拒绝空目标及旧 `partner` 本地目标；默认 0 分钟提醒；不生成应用提醒行 |
| SYSCAL-02 | 旧 API 410，旧创建工具不再暴露；拒绝不支持提醒的写入账户 |
| SYSCAL-03 | 规划先读当前时间再创建日程；回复保持待设备确认状态 |
| SYSCAL-04 | 迁移停用旧活动计时任务，历史行保留 |
| SYSCAL-05 | 旧本地日程可明确选择系统账户迁移，目标和设备命令一致 |
| SYSCAL-06 | 成功 upsert 回执必须包含原生 ID；无回执不显示成功；删除等待设备确认 |
| SYSCAL-07 | Android 原生日程+闹铃批量提交、改期无重复、删除幂等；闹铃插入失败回滚 |
| SYSCAL-08 | 只读/无提醒账户拒绝；DEFAULT-only 账户正确选择方法；可选列异常两种回退 |
| SYSCAL-09 | 闹铃回读失败明确报错，重试保留同一日程；Provider/事件查询为空不误报成功 |
| SYSCAL-10 | 浏览器创建、改名/提前时间、取消均产生设备命令，状态与回执对应 |
| SYSCAL-11 | 页面不调用旧 `/api/reminders`，无独立提醒入口，普通消息订阅位于客户端设置 |
| SYSCAL-12 | Android 无独立提醒控件，工具栏触控区至少 48dp；网页 1440/412 宽度无页面横向溢出，日程表窄屏可在区域内滚动 |

## 截图

- [Android 系统日历页](evidence/system-calendar-only-20261212/android-system-calendar.png)：合成列表状态，非真机截图。
- [PC 日程页](evidence/system-calendar-only-20261212/web-desktop.png)。
- [窄屏网页](evidence/system-calendar-only-20261212/web-narrow.png)：桌面网页缩窄后的可读性，不代表原生手机验收。

## 安装与现场验证

签名包在 `.build/android-native/partner-0.5.0-release.apk`，SHA256：`01ceb86a0d7385adb3874905b1c2e4b97756485ac3b16722f660266c4e7ef920`。沿用项目签名，可覆盖 0.4.3。

当前会话没有正式 Docker socket 权限，未重建正式容器。部署者正常执行 `sudo docker compose up -d --build`，然后覆盖安装 APK。App 日程页选择“连接系统日历”，授权读写并选择可写且支持提醒的账户；网页选择该设备账户。只有已同步到系统日历的安排才能在应用离线时由日历执行。

以下仍需真机验证，不把模拟 Provider 或接口回执计作完成：

1. 小米、OPPO、vivo、荣耀、三星等实际账户/系统日历：创建、改期、取消、日历通知设置、锁屏到点行为。
2. 用户的鸿蒙 7 + 卓易通：能否授权并枚举账户；“打开系统日历”实际打开哪个应用；保存后是否出现在鸿蒙原生日历；锁屏通知与取消是否生效。没有桥接时应明确不可用，不能伪造成功。
3. GNOME/Windows/macOS 的当前 helper 未在本轮重新做平台端验收，保留[原有平台验证边界](../calendar-connectors.md)。完整系统重复系列仍未实现，不能将循环要求静默转换为一次性日程。

本轮未读写用户真实手机/桌面日历，未使用付费模型或推送服务，未修改正式业务配置。日历应用仍需允许自身的系统通知；这与栖伴的其他应用消息通知权限分开。
