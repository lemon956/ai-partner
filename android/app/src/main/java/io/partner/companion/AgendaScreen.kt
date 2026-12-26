package io.partner.companion

import android.Manifest
import android.app.DatePickerDialog
import android.app.TimePickerDialog
import android.widget.EditText
import android.widget.LinearLayout
import org.json.JSONArray
import org.json.JSONObject
import java.time.*
import java.time.format.DateTimeFormatter
import java.util.UUID
import io.partner.companion.calendar.PartnerCalendarNative

fun displayDate(value:String):String = runCatching { Instant.parse(value).atZone(ZoneId.systemDefault()).format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm")) }.getOrDefault(if(value=="null"||value.isEmpty()) "时间未明确" else value)
// 组装日程、事件跟进等分类，系统日历同步状态与事件本身的起止时间分开呈现。
fun MainActivity.showAgenda(tab:String="calendar") {
    if(tab=="devices"){navigate("calendar_settings");return}
    val previousTab=agendaTab
    agendaTab=tab;pageVersion++;body.removeAllViews()
    val actions=when(tab){"calendar"->listOf("plus" to ("添加日程" to {if(store.current().token.isEmpty())navigate("connection")else editCalendar()}));else->emptyList()}
    setToolbar(if(tab=="life")"近况跟进" else "日程",listOf("more" to ("更多日程功能" to {choose("日程",listOf("近况跟进","日程说明")){index->when(index){0->showAgenda("life");else->showAgendaGuide()}}}))+actions)
    val tabs=row()
    listOf("calendar" to "日程","notifications" to "消息通知").forEach {(id,title)->
        tabs.addView(button(title){showAgenda(id)}.apply {background=ripple(if(id==tab)Palette.soft else android.graphics.Color.TRANSPARENT,12);isSelected=id==tab;setTextColor(if(id==tab)Palette.accentText else Palette.muted);textSize=16f},LinearLayout.LayoutParams(0,dp(48),1f).apply {rightMargin=dp(8)})
    }
    if(tab!="life")body.addView(tabs,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(8);bottomMargin=dp(8)})
    if(tab!in listOf("calendar","notifications"))sectionLabel(body,mapOf("life" to "近况跟进","notifications" to "通知","devices" to "日历同步")[tab] ?: "安排")
    if(foreground&&previousTab!=tab)AppMotion.page(scroll,secondary=tab=="life")
    if(needConnection())return
    if(tab=="calendar") {
        body.addView(caption("由目标系统日历负责到点提醒；等待同步不代表已写入。"))
        listRow(body,"系统日历",localCalendarSummary(),"calendar") {if(localCalendarTarget().isNotBlank())openSystemCalendar()else connectSystemCalendar()}
    }
    if(tab=="notifications")body.addView(caption("历史与其他应用消息。日程提醒只由系统日历显示，应用不另发到点通知。"))
    val path=when(tab){"calendar"->"/calendar/events";"notifications"->"/notifications";"life"->"/life-events";else->"/calendar/events"}
    val list=column();body.addView(list);list.addView(caption("正在加载安排…"))
    task({c->runCatching {api.array(c,path).objects()}}){result->list.removeAllViews();result.onSuccess {renderAgendaItems(list,tab,it)}.onFailure {emptyState("安排暂时无法加载","请检查连接后重试。","calendar",list,"重新加载"){showAgenda(tab)}}}
}
private fun agendaState(value:String)=mapOf("active" to "已安排","completed" to "已完成","cancelled" to "已取消","open" to "待跟进","resolved" to "已完成","local" to "旧版本地记录","pending" to "等待同步","synced" to "目标日历已写入","failed" to "同步未完成")[value] ?: value
private fun calendarState(item:JSONObject):String {
    if(item.optString("status")=="cancelled")return when(item.optString("sync_state")){"pending"->"等待系统日历删除";"failed"->"系统删除失败";else->"已取消"}
    return agendaState(item.optString("sync_state"))
}
// 各分类使用不同的空状态和条目操作，避免把跟进记录当作已经写入系统日历的日程。
fun MainActivity.renderAgendaItems(parent:LinearLayout,tab:String,items:List<JSONObject>) {
    if(items.isEmpty()) {
        emptyState(when(tab){"notifications"->"暂时没有新通知";"life"->"还没有待跟进的事";"calendar"->"留一点时间，给重要的事";else->"把想做的事，安排下来"},when(tab){"life"->"生活里的近况，可以在聊天中慢慢说。";"notifications"->"保留历史与其他应用消息；日程通知请在系统日历查看。";else->"点右上角添加，也可以在聊天中提出。"},if(tab=="notifications")"bell" else "calendar",parent)
        return
    }
    var lastDay=""
    items.forEach {item ->
        val title=if(tab=="life")item.optString("content")else item.optString("title")
        val at=when(tab){"calendar"->item.optString("starts_at");"notifications"->item.optString("created_at");"life"->item.optString("occurred_at");else->item.optString("next_run_at")}
        val time=runCatching {Instant.parse(at).atZone(ZoneId.systemDefault())}.getOrNull()
        val day=time?.toLocalDate()?.toString() ?: "待定"
        if(day!=lastDay) {
            val today=LocalDate.now()
            val prefix=when(time?.toLocalDate()){today->"今天";today.plusDays(1)->"明天";today.minusDays(1)->"昨天";else->time?.format(DateTimeFormatter.ofPattern("EEEE",java.util.Locale.SIMPLIFIED_CHINESE)) ?: "其他安排"}
            sectionLabel(parent,if(time==null)prefix else "$prefix  ·  ${time.format(DateTimeFormatter.ofPattern("M月d日"))}")
            lastDay=day
        }
        val lane=row().apply {gravity=android.view.Gravity.TOP;setPadding(dp(4),dp(12),dp(4),dp(16));background=ripple();isClickable=true;isFocusable=true;contentDescription=listOf(title,time?.format(DateTimeFormatter.ofPattern("HH:mm")),agendaState(item.optString("status"))).filterNotNull().joinToString("，");setOnClickListener {showAgendaDetail(tab,item)}}
        val stamp=column().apply {setPadding(0,dp(2),dp(12),0)}
        stamp.addView(label(time?.format(DateTimeFormatter.ofPattern("HH:mm")) ?: "待定",14,true).apply {setTextColor(Palette.accentText)})
        stamp.addView(android.view.View(this).apply {background=rounded(Palette.line,1)},LinearLayout.LayoutParams(dp(2),dp(40)).apply {leftMargin=dp(19);topMargin=dp(10)})
        lane.addView(stamp,LinearLayout.LayoutParams(dp(64),-2))
        val content=column();content.addView(label(title,17,true).apply {maxLines=3;ellipsize=android.text.TextUtils.TruncateAt.END})
        val text=when(tab){"calendar"->item.optString("location");"notifications"->item.optString("body");"life"->if(item.optBoolean("followup_enabled"))"允许跟进" else "已停止跟进";else->item.optString("body")}
        if(text.isNotBlank())content.addView(caption(text).apply {maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END})
        val state=if(tab=="notifications")if(item.optBoolean("read"))"已读" else "未读" else if(tab=="calendar")calendarState(item) else agendaState(item.optString("status"))
        if(state.isNotBlank())content.addView(badge(state,if(state=="已取消")Palette.inset else Palette.soft,if(state=="已取消")Palette.muted else Palette.accentText).apply {layoutParams=LinearLayout.LayoutParams(-2,-2).apply {topMargin=dp(8)}})
        
        lane.addView(content,LinearLayout.LayoutParams(0,-2,1f));parent.addView(lane,LinearLayout.LayoutParams(-1,-2))
    }
}
private fun MainActivity.showAgendaDetail(tab:String,item:JSONObject) {
    sheet(if(tab=="life")"生活中的一件事" else item.optString("title")) { dialog ->
        when(tab) {
            "calendar"->{
                addView(label("${displayDate(item.optString("starts_at"))}\n至 ${displayDate(item.optString("ends_at"))}",18));if(item.optString("description").isNotBlank())addView(label(item.optString("description"),16));if(item.optString("location").isNotBlank())addView(caption(item.optString("location")))
                addView(caption(calendarState(item)))
                if(item.optString("sync_state")=="synced"&&item.optString("external_id").isNotBlank())listRow(this,"在目标日历查看",glyph="calendar") {
                    val device=store.preferences.getString("calendar.device","").orEmpty()
                    val prefix="device:$device/"
                    if(device.isBlank()||!item.optString("target").startsWith(prefix))toast("请在此日程所属设备上查看")
                    else if(!privacy.allowed("calendar"))toast("请先在隐私设置中允许系统日历访问")
                    else runCatching {PartnerCalendarNative.execute(this@showAgendaDetail,obj("action" to "open","calendar_id" to item.getString("target").removePrefix(prefix),"external_id" to item.getString("external_id")))}.onFailure {alert("无法打开目标日历",it.message ?: "当前环境没有提供日历入口")}
                };if(item.optString("sync_error").isNotBlank())addView(caption(item.optString("sync_error")))
                if(item.optString("status")!="cancelled") { listRow(this,"修改日程",glyph="new") { dialog.dismiss();editCalendar(item) };listRow(this,"从系统日历取消",glyph="close") { dialog.dismiss();confirm("取消这段日程？",item.optString("title")) { task({ api.json(it,"/calendar/events/${item.getString("id")}","DELETE",obj("version" to item.getInt("version"))) }) { calendar.refresh();showAgenda(tab) } } } }
                if(item.optString("sync_state")=="failed")listRow(this,"重试系统日历同步",glyph="calendar") { dialog.dismiss();task({ api.json(it,"/calendar/events/${item.getString("id")}/retry","POST") }) { calendar.refresh();showAgenda(tab) } }
            }
            "notifications"->{
                addView(label(item.optString("body"),18));addView(caption(displayDate(item.optString("created_at"))))
                item.optJSONArray("deliveries")?.objects()?.forEach { addView(caption("${it.optString("channel")} · ${mapOf("pending" to "等待投递","sending" to "投递中","sent" to "服务已接收","failed" to "投递失败","cancelled" to "已取消")[it.optString("state")] ?: it.optString("state")}")) }
                if(!item.optBoolean("read"))listRow(this,"标记已读",glyph="check") { dialog.dismiss();task({ api.json(it,"/notifications/${item.getString("id")}/read","POST") }) { notices.refresh();showAgenda(tab) } }
                if(item.optString("origin")!="user")listRow(this,"重试失败投递",glyph="bell") { dialog.dismiss();task({ api.json(it,"/notifications/${item.getString("id")}/retry","POST") }) { notices.refresh();showAgenda(tab) } }
                if(item.optString("conversation_id").isNotBlank())listRow(this,"回到这段对话",glyph="chat") { dialog.dismiss();openConversation(item.getString("conversation_id")) }
            }
            "life"->{
                addView(label(item.optString("content"),20));addView(caption("${displayDate(item.optString("occurred_at"))} · ${agendaState(item.optString("status"))}"))
                fun update(state:String,enabled:Boolean) { dialog.dismiss();task({ api.json(it,"/life-events/${item.getString("id")}","PUT",obj("version" to item.getInt("version"),"status" to state,"followup_enabled" to enabled)) }) { showAgenda("life") } }
                listRow(this,"为这件事安排日程","写入已连接的系统日历，由系统日历提醒。","bell") {dialog.dismiss();editCalendar(seedTitle=item.optString("content").take(200))}
                if(item.optString("status")=="open")listRow(this,"这件事已完成",glyph="check") { update("resolved",item.optBoolean("followup_enabled")) }
                listRow(this,if(item.optBoolean("followup_enabled"))"停止跟进" else "允许跟进",glyph="memory") { update(item.getString("status"),!item.optBoolean("followup_enabled")) }
                if(item.optString("status")!="cancelled")listRow(this,"取消这件事",glyph="close") { update("cancelled",item.optBoolean("followup_enabled")) }
                if(item.optString("conversation_id").isNotBlank())listRow(this,"回到相关对话",glyph="chat") { dialog.dismiss();openConversation(item.getString("conversation_id")) }
            }
        }
    }
}
private fun MainActivity.dateTime(parent:LinearLayout,title:String,initial:String,zone:ZoneId):()->LocalDateTime {
    var value=runCatching { Instant.parse(initial).atZone(zone).toLocalDateTime() }.getOrDefault(LocalDateTime.now(zone).plusHours(1).withSecond(0).withNano(0))
    val button=button("") {};fun update(){button.text=title+"："+value.format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm"))};update()
    button.setOnClickListener { DatePickerDialog(this,{ _,y,m,d -> TimePickerDialog(this,{ _,h,min -> value=LocalDateTime.of(y,m+1,d,h,min);update() },value.hour,value.minute,true).show() },value.year,value.monthValue-1,value.dayOfMonth).show() }
    parent.addView(button)
    return { value }
}
// 在选定时区内解析用户输入的本地时间，提交给服务端时统一使用明确的时刻。
private fun MainActivity.resolveWallTime(c:Connection,value:LocalDateTime,zone:String):String = api.objectValue(c,"/time/resolve","POST",obj("date" to value.toLocalDate().toString(),"time" to value.format(DateTimeFormatter.ofPattern("HH:mm")),"timezone" to zone)).getString("at")
// 编辑已有日程时保留原事件标识和版本，保存目标由当前连接的可写日历决定。
fun MainActivity.editCalendar(item:JSONObject?=null,seedTitle:String="") {
    val zone=runCatching { ZoneId.of(item?.optString("timezone") ?: ZoneId.systemDefault().id) }.getOrDefault(ZoneId.systemDefault())
    val requestID=UUID.randomUUID().toString();var target=item?.optString("target")?.takeIf {it.startsWith("device:")} ?: localCalendarTarget()
    lateinit var dialog:android.app.AlertDialog
    dialog=form(if(item==null) "添加日程" else "修改日程") {
        val title=field(this,"标题",item?.optString("title") ?: seedTitle);val description=field(this,"说明",item?.optString("description") ?: "",true);val location=field(this,"地点",item?.optString("location") ?: "")
        val timezone=field(this,"时区（IANA）",zone.id)
        val start=dateTime(this,"开始",item?.optString("starts_at") ?: "",zone);val end=dateTime(this,"结束",item?.optString("ends_at") ?: Instant.now().plusSeconds(7200).toString(),zone)
        val localID=store.preferences.getString("calendar.device","").orEmpty()
        fun targetLabel(value:String):String {
            val local=localCalendarAccounts().firstOrNull {value=="device:$localID/${it.optString("id")}"}
            return if(local!=null)"本机 · ${local.optString("name")}" else if(value.isBlank())"选择保存位置" else "原日程保存位置"
        }
        if(store.preferences.getString("calendar.mode","")=="custom"||item!=null&&target!=localCalendarTarget()){
            val targetButton=button(targetLabel(target)) {}
            targetButton.setOnClickListener {task({api.array(it,"/devices").objects()}){devices->
                val options=calendarTargetOptions(devices,localID).filter { !it.local || privacy.allowed("calendar") }
                if(options.isEmpty()){alert("系统日历尚未连接","请在更多 → 应用设置 → 日历管理中检查连接。");return@task}
                choose("日程保存位置",options.map {it.label}){index->target=options[index].target;targetButton.text=options[index].label}
            }};addView(targetButton)
        }else addView(caption("保存到本机系统日历"))
        val minutes=field(this,"提前提醒（分钟，0表示开始时）",if(item?.has("remind_before_minutes")==true) item.optString("remind_before_minutes") else "0").apply { inputType=android.text.InputType.TYPE_CLASS_NUMBER }
        addView(primaryButton("保存日程") {
            if(!target.startsWith("device:")){alert("请选择系统日历","请先允许日历权限，等待本机系统日历连接完成后重试。");return@primaryButton}
            val alarmMinutes=minutes.text.toString().toIntOrNull()
            if(alarmMinutes==null||alarmMinutes !in 0..10080){alert("提醒时间无效","提前提醒为0至10080分钟。");return@primaryButton}
            val selectedStart=start();val selectedEnd=end();val zoneValue=timezone.text.toString().trim()
            val payload=obj("title" to title.text.toString(),"description" to description.text.toString(),"location" to location.text.toString(),"timezone" to zoneValue,"target" to target,"idempotency_key" to requestID,"version" to (item?.optInt("version") ?: 0))
            payload.put("remind_before_minutes",alarmMinutes)
            task({ payload.put("starts_at",resolveWallTime(it,selectedStart,zoneValue));payload.put("ends_at",resolveWallTime(it,selectedEnd,zoneValue));api.json(it,"/calendar/events"+(item?.let { "/"+it.getString("id") } ?: ""),if(item==null) "POST" else "PUT",payload) }) { dialog.dismiss();calendar.refresh();toast("已提交，等待目标日历回执");showAgenda("calendar") }
        })
    };dialog.show()
}
fun MainActivity.showLifeEvents() { showAgenda("life") }
fun MainActivity.showDevices(){navigate("calendar_settings")}

fun MainActivity.showAgendaGuide() {
    sheet("日程如何执行？") { _ ->
        listOf("日程" to "创建、修改和取消都同步到已授权的目标系统日历；默认开始时提醒。","同步状态" to "等待同步表示排队；目标日历写入并回读验证后才显示已写入。","系统提醒" to "由目标日历应用触发，声音和通知方式在系统日历中设置。","兼容环境" to "卓易通若暴露标准日历接口即可尝试连接；接口回执不能代替鸿蒙原生日历的实际查看验证。","历史记录" to "保留旧应用消息，不再提供独立提醒操作。").forEach {(title,copy)->addView(label(title,18,true));addView(caption(copy));divider(this)}
    }
}
