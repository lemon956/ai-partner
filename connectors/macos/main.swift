import Foundation
// Build with the shared EventKit implementation; keep the adapter alive while permission UI is pending.
let payload = String(data: FileHandle.standardInput.readDataToEndOfFile(), encoding: .utf8) ?? "{}"
PartnerCalendarNative.invoke(payload) { result in
 print(result)
 fflush(stdout)
 exit(0)
}
RunLoop.main.run()
