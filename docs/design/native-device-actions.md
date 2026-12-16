# 原生设备动作与分享接收

日期：2026-12-12；协议 `device_actions_version=1`；后端 / Android 0.7.0，迁移 19。

## 职责和流程

Go 负责语义规划、参数校验、动作存储、归属和回执；当前 Android 负责报告能力与隐私状态、展示卡片和调用标准系统接口。六个设备工具与日历、搜索等既有工具共用规划流程，关闭外部搜索/MCP 总开关不影响本机工具。模型只准备操作，不代替用户点击。

1. Android 从 `/api/capabilities` 检测协议，在 `client_context` 上报六项 `actions` 支持状态及相应访问开关。
2. 规划器仅看到本次客户端支持的设备工具，仍必须判定 `user_requested=true`。Go 检查具体参数和来源用户消息。
3. `tool_runs` 保存可展示结果；`client_actions` 保存两分钟有效的动作及私有领取状态。`succeeded` 仅表示卡片准备成功。
4. 用户点击后，客户端先以当前设备、当前登录领取动作，再复查服务、页面/通话、有效期及授权。成功领取后才调用系统应用。
5. 客户端回传真实状态。模型后续收到最近的执行回执，不能把“已打开”说成“已创建／已拨出”。

## 工具和参数

| 工具 | 参数 | 限制 |
| --- | --- | --- |
| `device.create_alarm` | `hour`, `minute`, 可选 `label`, `weekdays` | 手机本地时间 0–23 / 0–59；星期 1=周日到 7=周六，不重复；不支持指定日期的任意未来事件 |
| `device.start_timer` | `seconds`, 可选 `label` | 1–86400 秒 |
| `device.open_map` | `query` | 1–500 字；URI 编码后交给 `geo:` |
| `device.pick_contact` | `purpose=chat/dial` | 单次电话号码选择；不上传选中内容 |
| `device.open_dialer` | `phone` | 最多 40 个号码相关字符，只允许数字、前导加号、空格、括号、连字符 |
| `device.open_settings` | `section` | 固定 23 值：`home,internet,wifi,bluetooth,sound,display,notifications,app_notifications,app_permissions,apps,default_apps,battery,location,date_time,language,keyboard,storage,accessibility,nfc,security,privacy,accounts,device_info` |

时钟标签最多 120 字；未知字段或动作拒绝。不会接收任意 Intent、组件名、系统命令或跳过系统确认的参数。闹钟／倒计时设置 `EXTRA_SKIP_UI=false`，拨号使用 `ACTION_DIAL`。

## 领取和回执

- `POST /api/conversations/{id}/device-actions/{action}/claim`：请求 `client_context`；返回 `action` 和 `claim_token`。
- `POST /api/conversations/{id}/device-actions/{action}/receipt`：请求 `client_context,claim_token,status,fallback`；返回更新后的动作。未领取的取消不需要领取令牌。

设备编号不是认证凭据；动作同时绑定认证凭据摘要。不同登录即使伪造相同设备编号也不能领取。数据库行锁保证并发只领取一次；领取令牌只存摘要，不进入聊天工具结果。原始认证令牌不进入动作表。

| 状态 | 含义 |
| --- | --- |
| `pending` | 等待用户在当前手机点击 |
| `claimed` | 已领取，尚无执行回执，不能重复打开 |
| `opened` | 已打开系统界面，具体操作未确认完成 |
| `selected` | 已选择一位联系人；只表示选择完成，不表示内容已发送 |
| `cancelled` | 用户取消 |
| `failed` | 系统应用未能打开 |
| `interrupted` | 页面、连接或进程中断；不重新执行 |
| `expired` | 已过有效期，要求用户重新提出请求 |

不接受 `completed` 回执。相同令牌与相同终态的重试幂等；错误令牌、其他登录或设备返回 403，重复领取／过期／非法迁移返回 409。回退设置首页使用 `fallback=true`，普通网络／声音的兼容设置页不算首页回退。

本机在启动外部应用前保存领取记录。回执失败可在恢复时补发，最多保留 20 项；中断恢复不会再次执行系统操作。联系人回调只查询系统返回的单个 URI，仅在用户选择“加入聊天草稿”时进入可发送内容。

## 界面与本机数据

卡片包含动作名称、准确目标、状态和打开／取消按钮；应用内授权和执行不是同一次点击。通话中的权限引导与设备卡片分别维护，设备卡片按编号去重；操作区限制高度并滚动，挂断区保持独立。进入外部应用时先关闭录音／通话。

分享接收先保存私有缓存，再展示审核卡片，不触发聊天发送。长文字可打开完整查看；图片与文字无需上传即可加入草稿，其余文件添加时上传个人后端。上传可取消，部分成功重试不重复上传，切换会话／服务不把旧结果追加到新会话。

原生数据限制、升级与用户入口见[能力说明](../native-device-capabilities.md)。模拟验证与真机边界分开记录，不把 Intent 可以解析当成系统业务执行成功。
