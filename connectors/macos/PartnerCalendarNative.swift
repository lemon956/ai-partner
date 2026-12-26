import Foundation
import EventKit

// 通过 EventKit 访问当前用户授权的日历，串行队列用于协调对共享事件存储的访问。
public class PartnerCalendarNative {
 private static let store = EKEventStore()
 private static let queue = DispatchQueue(label: "partner.calendar")
 private static func reply(_ ok: Bool, _ value: Any) -> String {
  let object: [String: Any] = ok ? ["ok": true, "result": value] : ["ok": false, "error": String(describing: value)]
  return String(data: (try? JSONSerialization.data(withJSONObject: object)) ?? Data(), encoding: .utf8) ?? "{}"
 }
 // 解析连接器的命令并处理系统授权，授权回调结束后再执行具体日历操作。
 public static func invoke(_ payload: String, _ done: @escaping (String) -> Void) {
  guard let raw=payload.data(using:.utf8), let p=(try? JSONSerialization.jsonObject(with:raw)) as? [String:Any] else {done(reply(false,"请求无效"));return}
  let execute = { queue.async {
   do {let result=try perform(p);DispatchQueue.main.async{done(reply(true,result))}}
   catch {DispatchQueue.main.async{done(reply(false,error.localizedDescription))}}
  }}
  if p["action"] as? String == "authorize" {
   let callback: (Bool, Error?) -> Void = {granted,error in
    if granted {execute()} else {DispatchQueue.main.async{done(reply(false,"日历授权被拒绝，请在系统设置中允许完整日历访问"))}}
   }
   if #available(iOS 17.0, macOS 14.0, *) {store.requestFullAccessToEvents(completion:callback)}
   else {store.requestAccess(to:.event,completion:callback)}
  } else {execute()}
 }
 private static func fail(_ text:String) -> NSError {NSError(domain:"PartnerCalendar",code:1,userInfo:[NSLocalizedDescriptionKey:text])}
 private static func date(_ value:Any?) throws -> Date {
  guard let text=value as? String else {throw fail("日期为空")}
  let f=ISO8601DateFormatter();if let d=f.date(from:text){return d}
  f.formatOptions=[.withInternetDateTime,.withFractionalSeconds];guard let d=f.date(from:text) else {throw fail("日期格式无效")};return d
 }
 // 为同步事件生成可识别的标记，用于后续定位和重复写入检查。
 private static func marker(_ notes:String) -> String {
  guard let range=notes.range(of:"\\[partner:[A-Za-z0-9_-]+\\]",options:.regularExpression) else {return ""}
  return String(notes[range].dropFirst().dropLast())
 }
 private static func perform(_ p:[String:Any]) throws -> Any {
  let status=EKEventStore.authorizationStatus(for:.event)
  if #available(iOS 17.0, macOS 14.0, *) {guard status == .fullAccess else {throw fail("没有完整日历权限")}}
  else {guard status == .authorized else {throw fail("没有日历权限")}}
  store.refreshSourcesIfNecessary()
  let calendars=store.calendars(for:.event)
  let action=p["action"] as? String ?? ""
  if action=="authorize" {return calendars.map{["id":$0.calendarIdentifier,"name":$0.title,"writable":$0.allowsContentModifications] as [String:Any]}}
  guard let cid=p["calendar_id"] as? String,let calendar=calendars.first(where:{$0.calendarIdentifier==cid}) else {throw fail("日历已不存在或授权已改变")}
  if action=="list" {
   let from=try date(p["from"]),to=try date(p["to"])
   let events=store.events(matching:store.predicateForEvents(withStart:from,end:to,calendars:[calendar]))
   guard events.count<=2000 else {throw fail("同步窗口超过 2000 个日程")}
   let f=ISO8601DateFormatter()
   return events.filter{!$0.hasRecurrenceRules}.map{e -> [String:Any] in
    let notes=e.notes ?? "";let m=marker(notes)
    return ["external_id":e.eventIdentifier ?? "", "marker":m,"title":e.title ?? "无标题日程","description":String(notes.replacingOccurrences(of:"\\n?\\[partner:[A-Za-z0-9_-]+\\]",with:"",options:.regularExpression).prefix(4000)),"starts_at":f.string(from:e.startDate),"ends_at":f.string(from:e.endDate),"timezone":e.timeZone?.identifier ?? TimeZone.current.identifier,"location":e.location ?? ""]
   }
  }
  guard calendar.allowsContentModifications else {throw fail("目标日历为只读")}
  guard let value=p["event"] as? [String:Any],let mark=p["marker"] as? String else {throw fail("缺少日程信息")}
  var event:EKEvent? = nil
  if let eid=value["external_id"] as? String,!eid.isEmpty {event=store.event(withIdentifier:eid)}
  // Bounded lookup by marker handles a lost server acknowledgement after a successful native write.
  if event==nil {
   let from=try date(value["starts_at"]).addingTimeInterval(-180*86400)
   let to=try date(value["ends_at"]).addingTimeInterval(180*86400)
   event=store.events(matching:store.predicateForEvents(withStart:from,end:to,calendars:[calendar])).first{($0.notes ?? "").contains("[\(mark)]")}
  }
  if let e=event {guard e.calendar.calendarIdentifier==cid else {throw fail("日程不属于目标日历")};guard !e.hasRecurrenceRules else {throw fail("暂不支持直接修改系统重复日程，请在日历应用中处理重复范围")}}
  if action=="delete" {if let e=event {try store.remove(e,span:.thisEvent,commit:true)};return ["external_id":value["external_id"] as? String ?? ""]}
  guard action=="upsert" else {throw fail("未知操作")}
  let e=event ?? EKEvent(eventStore:store);e.calendar=calendar;e.title=value["title"] as? String ?? "日程"
  e.notes=(value["description"] as? String ?? "")+"\n[\(mark)]";e.location=value["location"] as? String
  e.startDate=try date(value["starts_at"]);e.endDate=try date(value["ends_at"]);e.timeZone=TimeZone(identifier:value["timezone"] as? String ?? "UTC")
  if let minutes=value["remind_before_minutes"] as? Int {e.alarms=[EKAlarm(relativeOffset:Double(-60*minutes))]}
  try store.save(e,span:.thisEvent,commit:true)
  guard let id=e.eventIdentifier else {throw fail("日历保存后未返回标识")};return ["external_id":id]
 }
}
