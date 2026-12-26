package io.partner.companion.calendar

import android.content.ContentProviderOperation
import android.content.ContentUris
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.os.Handler
import android.os.Looper
import android.provider.CalendarContract as CC
import org.json.JSONArray
import org.json.JSONObject
import java.time.Instant
import java.util.concurrent.Executors

// 通过 Android 系统日历提供方访问设备上的账户、事件与提醒，避免依赖某一厂商的日历界面。
/** Standard Calendar Provider, including an exposed compatibility bridge; never a vendor-private URI. */
object PartnerCalendarNative {
    private val worker=Executors.newSingleThreadExecutor()
    @JvmStatic fun invoke(context:Context,payload:String,done:(String)->Unit) {
        worker.execute {
            val reply=try {JSONObject().put("ok",true).put("result",execute(context,JSONObject(payload)))}
            catch(e:Exception){JSONObject().put("ok",false).put("error",if(e is SecurityException)"系统日历权限未授予或已撤销" else e.message?:"系统日历操作失败")}
            Handler(Looper.getMainLooper()).post {done(reply.toString())}
        }
    }
    // 从系统日历列表读取账户与可写性信息，后续操作使用系统分配的日历标识。
    private fun calendars(c:Context):JSONArray {
        val out=JSONArray()
        val columns=arrayOf(CC.Calendars._ID,CC.Calendars.CALENDAR_DISPLAY_NAME,CC.Calendars.CALENDAR_ACCESS_LEVEL,CC.Calendars.ACCOUNT_NAME,CC.Calendars.ACCOUNT_TYPE,CC.Calendars.MAX_REMINDERS,CC.Calendars.ALLOWED_REMINDERS,CC.Calendars.IS_PRIMARY)
        val query=try {c.contentResolver.query(CC.Calendars.CONTENT_URI,columns,"visible=1 AND deleted=0",null,null)}
        catch(e:Exception){
            if(e !is IllegalArgumentException&&e !is android.database.SQLException)throw e
            try {c.contentResolver.query(CC.Calendars.CONTENT_URI,columns.dropLast(1).toTypedArray(),"visible=1 AND deleted=0",null,null)}
            catch(second:Exception){if(second !is IllegalArgumentException&&second !is android.database.SQLException)throw second;c.contentResolver.query(CC.Calendars.CONTENT_URI,columns.take(3).toTypedArray(),"visible=1",null,null)}
        }
        require(query!=null){"当前运行环境没有提供系统日历接口；卓易通未暴露日历桥接时无法直接操作鸿蒙日历"}
        query.use {q->
            fun value(name:String):String {val i=q.getColumnIndex(name);return if(i>=0&&!q.isNull(i))q.getString(i) else ""}
            while(q.moveToNext()) {
                val allowed=value(CC.Calendars.ALLOWED_REMINDERS)
                val methods=allowed.split(',').mapNotNull {it.trim().toIntOrNull()}
                val max=value(CC.Calendars.MAX_REMINDERS).toIntOrNull()
                val supported=(max==null||max>0)&&(methods.isEmpty()||CC.Reminders.METHOD_ALERT in methods||CC.Reminders.METHOD_DEFAULT in methods)
                val method=if(methods.isEmpty()||CC.Reminders.METHOD_ALERT in methods)CC.Reminders.METHOD_ALERT else CC.Reminders.METHOD_DEFAULT
                val writable=q.getInt(q.getColumnIndexOrThrow(CC.Calendars.CALENDAR_ACCESS_LEVEL))>=CC.Calendars.CAL_ACCESS_CONTRIBUTOR
                val item=JSONObject().put("id",q.getLong(0).toString()).put("name",q.getString(1)?:"系统日历").put("writable",writable).put("supports_reminders",supported).put("reminder_method",method).put("account_name",value(CC.Calendars.ACCOUNT_NAME)).put("account_type",value(CC.Calendars.ACCOUNT_TYPE)).put("is_primary",value(CC.Calendars.IS_PRIMARY)=="1")
                out.put(item)
            }
        }
        return out
    }
    // 按动作类型执行日历操作。写入后的外部标识用于同步映射，后续修改和删除需要继续引用。
    fun execute(c:Context,p:JSONObject):Any {
        val action=p.getString("action")
        if(action=="open_calendar") {
            val home=Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_APP_CALENDAR).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            val time=Intent(Intent.ACTION_VIEW,CC.CONTENT_URI.buildUpon().appendPath("time").appendPath(System.currentTimeMillis().toString()).build()).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            if(runCatching {c.startActivity(home)}.isFailure)require(runCatching {c.startActivity(time)}.isSuccess){"当前环境未提供系统日历入口；卓易通未转发日历Intent时无法打开鸿蒙日历"}
            return JSONObject().put("opened",true)
        }
        if(action=="authorize")return calendars(c)
        val calendar=p.getString("calendar_id").toLong()
        val available=calendars(c)
        val selected=(0 until available.length()).map {available.getJSONObject(it)}.firstOrNull {it.getString("id")==calendar.toString()}
            ?:error("目标系统日历已不可访问，请重新连接")
        if(action=="list")return list(c,p,calendar)
        require(selected.getBoolean("writable")){"目标日历账户为只读，请选择本地或可写账户"}
        if(action=="open") {
            val id=p.getString("external_id").toLong()
            val intent=Intent(Intent.ACTION_VIEW,ContentUris.withAppendedId(CC.Events.CONTENT_URI,id)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            require(runCatching {c.startActivity(intent)}.isSuccess){"当前运行环境没有提供系统日历查看入口；无法确认卓易通是否映射到鸿蒙日历"}
            return JSONObject().put("opened",true)
        }
        val event=p.getJSONObject("event")
        val rawMarker=p.getString("marker")
        require(rawMarker.matches(Regex("partner:[A-Za-z0-9_-]{1,128}"))){"日程同步标识无效"}
        val marker="[$rawMarker]"
        var id:Long?=null
        (c.contentResolver.query(CC.Events.CONTENT_URI,arrayOf("_id","description","rrule"),"calendar_id=? AND deleted=0",arrayOf(calendar.toString()),null)?:error("无法读取目标系统日历，未执行写入")).use {q->
            while(q.moveToNext())if((q.getString(1)?:"").lineSequence().any {it==marker}) {require(q.isNull(2)||q.getString(2).isBlank()){"请在系统日历中处理重复日程系列"};id=q.getLong(0);break}
        }
        if(id==null&&event.optString("external_id").isNotEmpty()) {
            val candidate=event.getString("external_id").toLong()
            (c.contentResolver.query(CC.Events.CONTENT_URI,arrayOf("_id","rrule"),"_id=? AND calendar_id=? AND deleted=0",arrayOf(candidate.toString(),calendar.toString()),null)?:error("无法读取目标系统日程，未执行修改")).use {q->
                if(q.moveToFirst()){require(q.isNull(1)||q.getString(1).isBlank()){"请在系统日历中处理重复日程系列"};id=candidate}
            }
        }
        if(action=="delete") {
            if(id!=null){
                val ops=arrayListOf(ContentProviderOperation.newDelete(CC.Reminders.CONTENT_URI).withSelection("event_id=?",arrayOf(id.toString())).build(),ContentProviderOperation.newDelete(ContentUris.withAppendedId(CC.Events.CONTENT_URI,id!!)).build())
                c.contentResolver.applyBatch(CC.AUTHORITY,ops)
                (c.contentResolver.query(CC.Events.CONTENT_URI,arrayOf("_id"),"_id=? AND calendar_id=? AND deleted=0",arrayOf(id.toString(),calendar.toString()),null)?:error("无法读取系统日历删除结果")).use {require(!it.moveToFirst()){"系统日历尚未确认删除"}}
            }
            return JSONObject().put("external_id",id?.toString()?:"").put("verified",true)
        }
        require(action=="upsert"){"不支持该日历操作"}
        require(selected.getBoolean("supports_reminders")){"目标日历不支持系统提醒，请选择允许提醒的账户"}
        val minutes=event.optInt("remind_before_minutes",0)
        require(minutes in 0..10080){"提前提醒须为0至10080分钟"}
        val start=Instant.parse(event.getString("starts_at")).toEpochMilli();val end=Instant.parse(event.getString("ends_at")).toEpochMilli()
        require(end>start){"日程结束时间必须晚于开始时间"}
        val values=ContentValues().apply {
            put(CC.Events.CALENDAR_ID,calendar);put(CC.Events.TITLE,event.getString("title"));put(CC.Events.DESCRIPTION,event.optString("description").lineSequence().filterNot {it==marker}.joinToString("\n")+"\n"+marker)
            put(CC.Events.DTSTART,start);put(CC.Events.DTEND,end);put(CC.Events.EVENT_TIMEZONE,event.getString("timezone"));put(CC.Events.EVENT_LOCATION,event.optString("location"));put(CC.Events.HAS_ALARM,1)
        }
        val ops=ArrayList<ContentProviderOperation>()
        if(id==null)ops.add(ContentProviderOperation.newInsert(CC.Events.CONTENT_URI).withValues(values).build())
        else {
            ops.add(ContentProviderOperation.newUpdate(ContentUris.withAppendedId(CC.Events.CONTENT_URI,id!!)).withValues(values).withExpectedCount(1).build())
            ops.add(ContentProviderOperation.newDelete(CC.Reminders.CONTENT_URI).withSelection("event_id=?",arrayOf(id.toString())).build())
        }
        val reminder=ContentProviderOperation.newInsert(CC.Reminders.CONTENT_URI).withValue(CC.Reminders.MINUTES,minutes).withValue(CC.Reminders.METHOD,selected.getInt("reminder_method"))
        if(id==null)reminder.withValueBackReference(CC.Reminders.EVENT_ID,0) else reminder.withValue(CC.Reminders.EVENT_ID,id)
        ops.add(reminder.build())
        val result=c.contentResolver.applyBatch(CC.AUTHORITY,ops)
        if(id==null)id=ContentUris.parseId(result[0].uri?:error("系统未返回日程标识"))
        var verified=false
        c.contentResolver.query(CC.Events.CONTENT_URI,arrayOf("_id","dtstart","dtend","hasAlarm"),"_id=? AND calendar_id=? AND deleted=0",arrayOf(id.toString(),calendar.toString()),null)?.use {q->verified=q.moveToFirst()&&q.getLong(1)==start&&q.getLong(2)==end&&q.getInt(3)==1}
        require(verified){"系统日历写入未通过回读验证，请在目标日历核对后重试"}
        var alarm=false
        c.contentResolver.query(CC.Reminders.CONTENT_URI,arrayOf("minutes","method"),"event_id=?",arrayOf(id.toString()),null)?.use {q->while(q.moveToNext())if(q.getInt(0)==minutes&&q.getInt(1)==selected.getInt("reminder_method"))alarm=true}
        require(alarm){"日程已写入，但系统提醒未验证成功；请在目标日历核对提醒设置"}
        return JSONObject().put("external_id",id.toString()).put("verified",true).put("reminder_minutes",minutes).put("access","calendar_provider")
    }
    // 读取指定日历和时间范围内的事件供快照同步，系统显示名称不作为唯一标识。
    private fun list(c:Context,p:JSONObject,calendar:Long):JSONArray {
        val from=Instant.parse(p.getString("from")).toEpochMilli();val to=Instant.parse(p.getString("to")).toEpochMilli()
        val uri=CC.Instances.CONTENT_URI.buildUpon();ContentUris.appendId(uri,from);ContentUris.appendId(uri,to)
        val result=JSONArray()
        val cursor=c.contentResolver.query(uri.build(),arrayOf("event_id","title","description","begin","end","eventTimezone","eventLocation","rrule"),"calendar_id=?",arrayOf(calendar.toString()),"begin ASC")?:error("系统日历读取未完成")
        cursor.use {q->while(q.moveToNext()) {
            if(!q.isNull(7)&&q.getString(7).isNotEmpty())continue
            require(result.length()<2000){"日历窗口过大，请缩小范围"}
            val notes=q.getString(2)?:"";val marker=Regex("\\[(partner:[A-Za-z0-9_-]+)\\]").find(notes)?.groupValues?.get(1)?:""
            result.put(JSONObject().put("external_id",q.getLong(0).toString()).put("marker",marker).put("title",q.getString(1)?:"无标题日程").put("description",notes.replace(Regex("\\n?\\[partner:[A-Za-z0-9_-]+\\]"),"").take(4000)).put("starts_at",Instant.ofEpochMilli(q.getLong(3)).toString()).put("ends_at",Instant.ofEpochMilli(q.getLong(4)).toString()).put("timezone",q.getString(5)?:"UTC").put("location",q.getString(6)?:""))
        }}
        return result
    }
}
