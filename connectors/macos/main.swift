import Foundation
// 读取通用连接器传来的命令。系统授权和事件处理可能异步返回，保持主循环运行直到返回结果。
// Build with the shared EventKit implementation; keep the adapter alive while permission UI is pending.
let payload = String(data: FileHandle.standardInput.readDataToEndOfFile(), encoding: .utf8) ?? "{}"
PartnerCalendarNative.invoke(payload) { result in
 print(result)
 fflush(stdout)
 exit(0)
}
RunLoop.main.run()
