# 本地日历连接器

移动端包括 Android 14 / API 34 起的 Kotlin 客户端与 HarmonyOS 5.0.2 / API 14 起的 ArkTS 客户端。Linux 以 GNOME 为目标。

| 平台 | 实现 | 当前验证情况 |
| --- | --- | --- |
| Android | Kotlin Calendar Provider，运行时读取/写入权限、账户提醒能力检查、batch提交及回读 | 可写账户和支持的提醒方式由系统日历提供 |
| iOS | 未来可独立接入 EventKit | 旧工程已移除，当前未实现 |
| HarmonyOS | [Calendar Kit](harmony-client.md)，本机授权、设备注册、命令回执、日历快照 | 已编译，实际可见账户、提醒触发和锁屏行为待签名真机验收 |
| GNOME | Go 连接器 + Python GI/Evolution Data Server | 隔离 D-Bus 日历已验证创建、去重、读、改、删 |
| macOS | Go 连接器 + Swift EventKit helper | 源码和构建脚本已加入，待 macOS 编译与权限验证 |
| Windows | Go 连接器 + 经典 Outlook COM | 源码已加入，待 Windows 验证；不覆盖新 Outlook 或所有第三方日历 |
| Web | 相同后端 API + 对应系统连接器 | 浏览器本身没有通用的 OS 日历权限；不使用导入文件 |

Harmony 普通公开权限能访问的日历范围由系统版本控制；较新系统可能只允许应用拥有的日历，不能承诺读取所有系统或其他 App 的日历。见 [CalendarKit 接口定义](https://github.com/openharmony/interface_sdk-js/blob/master/api/@ohos.calendarManager.d.ts)。iOS 的完整访问策略见 [Apple EventKit 文档](https://developer.apple.com/documentation/eventkit/accessing-calendar-using-eventkit-and-eventkitui)。Windows 路径依赖经典 Outlook 的本地对象模型，不能将其描述为 Windows 通用日历授权。

## GNOME

需要已登录的 GNOME 用户会话、Evolution Data Server 和 Python GI，不要以 root 运行连接器。Fedora 通常需要 `python3-gobject`、`evolution-data-server`，Ubuntu 通常需要 `python3-gi`、`gir1.2-ecal-2.0`、`gir1.2-edataserver-1.2`、`gir1.2-ical-3.0`。缺少可写日历时，先在 GNOME 日历中建立一个本地日历。

在仓库根目录执行以下命令，按提示输入个人访问令牌。

**Bash / Zsh**

```bash
mkdir -p .bin
go build -buildvcs=false -o .bin/partner-calendar-connector ./backend/cmd/partner-calendar-connector
printf '个人访问令牌 ' >&2
read -rs PARTNER_ACCESS_TOKEN
printf '\n' >&2
export PARTNER_ACCESS_TOKEN
.bin/partner-calendar-connector --server https://你的服务地址 --name 'GNOME 日历' --helper /usr/bin/python3 --helper-arg "$PWD/connectors/gnome/calendar.py"
```

**Fish**

```fish
mkdir -p .bin
go build -buildvcs=false -o .bin/partner-calendar-connector ./backend/cmd/partner-calendar-connector
read -s -P '个人访问令牌 ' -x PARTNER_ACCESS_TOKEN
.bin/partner-calendar-connector --server https://你的服务地址 --name 'GNOME 日历' --helper /usr/bin/python3 --helper-arg "$PWD/connectors/gnome/calendar.py"
```

然后在 Web「系统日历日程 → 日历连接」或 Android「更多 → 应用设置 → 日历管理 → 其他已授权设备」刷新查看。创建日程时选择该设备下的日历。源代码路径含空格时可使用带引号的绝对路径参数。设备身份保存在用户配置目录的 `partner/`，文件不含令牌；另一服务使用独立的 `--state /绝对路径/device.json`。令牌从环境读取，连接器不会将它传给日历 helper。

连接器每 4 秒领取一条设备命令，每 90 秒读取日历窗口。`--once` 只处理一轮并退出，适合诊断。进程需要保持运行；可按现有桌面会话的启动方式加入用户自启动。没有新增本地监听端口，也不需要将浏览器跨域连接到 localhost。

开发时可运行 `sh scripts/test-gnome-calendar.sh`：测试创建独立 D-Bus 会话和临时 XDG 目录，不读取当前用户的日历。

## macOS

在装有 Xcode 命令行工具的 Mac 上运行 `sh connectors/macos/build.sh`，生成带日历用途描述的 `.app` helper。首次连接时允许系统日历访问，然后将 `--helper` 指向：

```text
/仓库绝对路径/connectors/macos/build/PartnerCalendar.app/Contents/MacOS/partner-calendar-helper
```

同样编译 Go 连接器，在该用户会话运行。构建脚本使用本地临时签名便于开发；分发需要自己的签名和公证流程。本 Linux 环境未编译或验证 macOS 权限弹窗。

## Windows

需要已配置日历的经典 Outlook 和 PowerShell，在 Windows 编译 Go 连接器。`--helper powershell.exe`，依次传 `--helper-arg -NoProfile --helper-arg -File --helper-arg C:\仓库\connectors\windows\calendar.ps1`。令牌用系统环境配置；脚本执行策略按本机设置处理，不建议全局关闭执行策略。

写权限以 Outlook 实际返回为准；共享或只读文件夹可能拒绝写入，此时后端保留失败状态。新 Outlook 未提供这条 COM 接入路径，可改接授权后的云日历 MCP 服务。本环境没有 Windows/Outlook，未做平台验收。

## 同步语义

点击授权会把可访问日历的有限窗口同步到个人后端；日历标题和事件内容可用于助手查询，请只连接希望助手读取的日历。当前 Android 授权后默认自动连接本机的一份系统日历；在“更多 → 应用设置 → 日历管理”可调整多份同步、默认保存位置或暂停同步；桌面端列出 EDS／Outlook 对该用户开放的日历，尚未提供单个账户排除 UI。

系统重复系列的完整展开与编辑范围待实现；GNOME、经典 Outlook 暂跳过重复系列，移动端不应依赖重复系列读取或编辑。单次日程支持创建、更新、删除和时间关联；日历原生提醒根据平台能力设置。连接器在线不代表桌面通知守护进程已开启，系统是否展示还由系统日历、通知设置和节能策略决定。

## 0.5.0 系统日历提醒

新建与修改日程必须选择可写且支持提醒的设备日历，默认开始时提醒。后端不再生成关联的应用计时任务。Android 已验证日程和闹铃回读；GNOME/Windows/macOS helper 目前使用各自系统 API 确认，不能继承 Android 的验证范围。日程已在系统保存后，应用离线不影响该日历的本地闹铃；取消与修改未同步时，系统仍可能执行旧安排。

鸿蒙设备请使用[原生客户端](harmony-client.md)授权日历。旧独立提醒停用与重建说明见[工具与系统日历](tools-and-reminders.md#050-升级)。
