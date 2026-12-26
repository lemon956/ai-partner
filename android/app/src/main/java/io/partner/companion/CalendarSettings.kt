package io.partner.companion

import android.widget.LinearLayout
import io.partner.companion.calendar.PartnerCalendarNative
import org.json.JSONArray
import org.json.JSONObject

fun MainActivity.localCalendarAccounts():List<JSONObject> {
    if(store.preferences.getString("calendar.backend","")!=store.current().base)return emptyList()
    return runCatching {JSONArray(store.preferences.getString("calendar.allowed","[]")).objects()}.getOrDefault(emptyList())
}
// 只有一个已授权日历时直接使用它。存在多个账户时读取明确的默认项，避免写错日历。
fun MainActivity.localCalendarTarget():String {
    if(!privacy.allowed("calendar"))return ""
    val id=store.preferences.getString("calendar.device","").orEmpty();val calendars=localCalendarAccounts()
    val selected=calendars.singleOrNull()?:calendars.singleOrNull {it.optBoolean("default")}
    return if(id.isNotBlank()&&selected!=null)"device:$id/${selected.getString("id")}" else ""
}
fun MainActivity.localCalendarSummary():String = when {
    !privacy.allowed("calendar")->"需要允许系统日历访问"
    store.preferences.getString("calendar.paused_backend","")==store.current().base&&store.current().base.isNotEmpty()->"同步已暂停"
    !store.preferences.getString("calendar.error",null).isNullOrBlank()->"同步暂未完成"
    localCalendarAccounts().isNotEmpty()->"已连接 · 由系统日历提醒"
    else->"授权后自动连接本机系统日历"
}
fun MainActivity.openSystemCalendar(){runCatching {PartnerCalendarNative.execute(this,obj("action" to "open_calendar"))}.onFailure {alert("无法打开系统日历",it.message?:"当前环境未提供日历入口")}}
fun MainActivity.refreshCalendarSurface(){if(page=="agenda")showAgenda(agendaTab)else if(page=="calendar_settings"){body.removeAllViews();showCalendarSettings()}}
// 首次连接优先处理本机授权和个人服务连接，日历账户的详细选择留在设置中。
fun MainActivity.connectSystemCalendar(replace:Boolean=false){
    if(!privacy.allowed("calendar")){navigate("privacy");return}
    if(store.current().token.isBlank()){navigate("connection");return}
    task({calendar.connectDefault(it,replace)}){calendar.start();toast("已连接系统日历");refreshCalendarSurface()}
}
fun MainActivity.showCalendarSettings(){
    setToolbar("日历管理")
    body.addView(caption("普通使用会自动连接本机系统日历；需要更换保存位置或管理多份日历时再调整。"))
    sectionTitle("系统日历")
    body.addView(label(localCalendarSummary(),18,true))
    store.preferences.getString("calendar.error",null)?.takeIf {it.isNotBlank()}?.let {body.addView(caption(it).apply {setTextColor(Palette.danger)})}
    val accounts=localCalendarAccounts();val current=accounts.singleOrNull {it.optBoolean("default")}?:accounts.singleOrNull()
    if(accounts.isEmpty())body.addView(primaryButton(if(privacy.allowed("calendar"))"连接系统日历" else "前往隐私设置"){connectSystemCalendar()})
    else {
        listRow(body,"默认保存位置",current?.optString("name")?:"尚未指定","calendar"){
            if(accounts.size==1)toast("当前只同步一份日历")else choose("默认保存位置",accounts.map {it.optString("name")}){index->
                val chosen=JSONArray(accounts.mapIndexed {i,item->JSONObject(item.toString()).put("default",i==index)})
                task({calendar.connect(it,chosen)}){toast("默认保存位置已更新");refreshCalendarSurface()}
            }
        }
        listRow(body,"恢复自动选择","优先使用本机可写日历；已有系统日程会保留。","calendar"){confirm("恢复自动选择？","新日程使用自动选择的本机保存位置。旧日程不会移动或删除；修改旧日程时可能需要重新连接其所属日历。 "){connectSystemCalendar(true)}}
    }
    listRow(body,"打开系统日历",glyph="calendar"){openSystemCalendar()}
    sectionTitle("高级管理")
    listRow(body,"同步多份日历",if(accounts.isEmpty())"手动选择允许同步的日历。" else "已选择 ${accounts.size} 份；仅同步你选中的内容。","calendar"){manageLocalCalendars()}
    listRow(body,"其他已授权设备","在各设备上自行授权后，连接同一后端。","server"){navigate("calendar_devices")}
    if(accounts.isNotEmpty())listRow(body,"暂停日历同步","已写入的日程继续由系统日历提醒。","close"){confirm("暂停日历同步？","暂停新建、改期和取消的同步，直到你再次连接；已有系统日程会保留。"){calendar.disconnect();refreshCalendarSurface()}}
    body.addView(caption("通过卓易通运行时，请在鸿蒙系统日历核对是否实际写入。"))
}
// 供需要分开管理工作与个人日历的用户手动调整允许同步的范围。
private fun MainActivity.manageLocalCalendars(){
    if(!privacy.allowed("calendar")){navigate("privacy");return}
    if(store.current().token.isBlank()){navigate("connection");return}
    task({runCatching {calendar.available().objects().filter {it.optBoolean("writable")&&it.optBoolean("supports_reminders",true)}}}){result->result.onSuccess {items->
        if(items.isEmpty()){alert("没有可用系统日历","请先在手机日历中建立可写日历。卓易通需要提供系统日历桥接。");return@onSuccess}
        val existing=localCalendarAccounts();val ids=existing.map {it.optString("id")}.toSet();val checks=BooleanArray(items.size){items[it].optString("id") in ids}
        val names=items.map {it.optString("name")+it.optString("account_name").takeIf {v->v.isNotBlank()}?.let {v->" · $v"}.orEmpty()}
        val dialog=android.app.AlertDialog.Builder(this).setTitle("同步的系统日历").setMultiChoiceItems(names.toTypedArray(),checks){dialog,which,checked->checks[which]=checked;(dialog as android.app.AlertDialog).getButton(android.app.AlertDialog.BUTTON_POSITIVE).isEnabled=checks.any {it}}.setNegativeButton("取消",null).setPositiveButton("保存同步范围",null).create()
        dialog.setOnShowListener {
            dialog.getButton(android.app.AlertDialog.BUTTON_POSITIVE).apply {isEnabled=checks.any {it};setOnClickListener {
                val chosen=items.filterIndexed {i,_->checks[i]};if(chosen.isEmpty())return@setOnClickListener
                val defaultID=existing.firstOrNull {it.optBoolean("default")&&it.optString("id") in chosen.map {v->v.optString("id")}}?.optString("id")?:chosen.first().getString("id")
                val selection=JSONArray(chosen.map {JSONObject(it.toString()).put("default",it.optString("id")==defaultID)})
                isEnabled=false;task({calendar.connect(it,selection)},completed={if(dialog.isShowing)isEnabled=true}){dialog.dismiss();calendar.start();toast("日历同步范围已保存");refreshCalendarSurface()}
            }}
        };dialog.show()
    }.onFailure {alert("无法读取系统日历",friendly(it as? Exception?:Exception(it)))}}
}
fun MainActivity.showOtherCalendarDevices(){
    setToolbar("其他已授权设备")
    body.addView(caption("这些设备已主动连接同一后端；权限需要在各自设备上授予。"))
    if(needConnection())return
    val list=column();body.addView(list);list.addView(caption("正在读取设备…"))
    val localID=store.preferences.getString("calendar.device","").orEmpty()
    task({runCatching {api.array(it,"/devices").objects().filter {v->v.optString("id")!=localID}}}){result->
        list.removeAllViews();result.onSuccess {devices->
            if(devices.isEmpty())emptyState("没有其他已授权设备","其他手机或桌面连接器授权连接后会出现在这里。","server",list)
            devices.forEach {device->listRow(list,device.optString("name"),"最近同步 "+displayDate(device.optString("last_seen_at")),"calendar"){sheet(device.optString("name")){_->
                device.optJSONArray("calendars")?.objects()?.forEach {addView(label(it.optString("name"),17));addView(caption(if(it.optBoolean("writable")&&it.optBoolean("supports_reminders",true))"可写入并提醒" else "不可用作提醒日历"))}
            }}}
        }.onFailure {emptyState("设备暂时无法加载","请检查后端连接。","server",list,"重新加载"){body.removeAllViews();showOtherCalendarDevices()}}
    }
}

data class CalendarTargetOption(val target:String,val label:String,val local:Boolean)
fun calendarTargetOptions(devices:List<JSONObject>,localID:String):List<CalendarTargetOption> = devices.flatMap {device->
    device.optJSONArray("calendars")?.objects().orEmpty().filter {it.optBoolean("writable")&&it.optBoolean("supports_reminders",true)}.map {calendar->
        val local=device.optString("id")==localID
        CalendarTargetOption("device:${device.getString("id")}/${calendar.getString("id")}","${if(local)"本机" else device.optString("name")} · ${calendar.optString("name")}",local)
    }
}
