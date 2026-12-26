package io.partner.companion

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.provider.CalendarContract
import io.partner.companion.calendar.PartnerCalendarNative
import org.json.JSONArray
import org.json.JSONObject
import java.time.Instant
import java.util.UUID
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit

// 在系统返回的可用账户中选择默认目标，具体读写仍由原生日历提供方执行。
/** A stable default within the phone's Calendar Provider, not a vendor-specific global setting. */
fun defaultSystemCalendar(items:List<JSONObject>):JSONObject? = items.filter {it.optBoolean("writable")&&it.optBoolean("supports_reminders",true)}.sortedWith(compareBy<JSONObject>(
    {when {it.optString("account_type").equals(CalendarContract.ACCOUNT_TYPE_LOCAL,true)&&it.optBoolean("is_primary")->0;it.optString("account_type").equals(CalendarContract.ACCOUNT_TYPE_LOCAL,true)->1;it.optBoolean("is_primary")->2;else->3}},
    {it.optString("id").toLongOrNull()?:Long.MAX_VALUE},{it.optString("id")}
)).firstOrNull()

class CalendarSync(private val context:Context,private val store:SessionStore,private val api:ApiClient,private val onChanged:()->Unit={}) {
    private val worker=Executors.newSingleThreadScheduledExecutor()
    private var task:ScheduledFuture<*>?=null
    private var nextSnapshot=0L
    fun available():JSONArray {require(DevicePrivacy(context).allowed("calendar")){"请在更多 → 隐私设置中允许系统日历访问"};return PartnerCalendarNative.execute(context,obj("action" to "authorize")) as JSONArray}
    // 将允许访问的账户登记到当前个人服务，并保存设备与后端的对应关系。
    fun connect(c:Connection,calendars:JSONArray,mode:String="custom") {synchronized(pollLock){
        val current=available().objects().associateBy {it.getString("id")}
        val chosen=calendars.objects().map {selection->
            val item=current[selection.getString("id")]?:error("日历账户已变更，请重新选择")
            require(item.optBoolean("writable")&&item.optBoolean("supports_reminders",true)){"所选日历不可写或不支持提醒"}
            JSONObject(item.toString()).put("default",selection.optBoolean("default"))
        }
        require(chosen.isNotEmpty()){"请选择系统日历"}
        val id=store.preferences.getString("calendar.device",null)?:"android-"+UUID.randomUUID().toString()
        val registered=JSONArray(chosen.map {item->obj("id" to item.getString("id"),"name" to item.optString("name"),"writable" to true,"supports_reminders" to true,"default" to item.optBoolean("default"),"account_type" to item.optString("account_type"))})
        api.json(c,"/devices","POST",obj("id" to id,"name" to android.os.Build.MODEL,"platform" to "android","capabilities" to JSONArray(listOf("calendar.read","calendar.write","calendar.reminders","calendar.verified_write")),"calendars" to registered))
        check(store.current().revision==c.revision){"连接已切换，请重新选择日历"}
        store.preferences.edit().putString("calendar.device",id).putString("calendar.backend",c.base).putString("calendar.allowed",JSONArray(chosen).toString()).putString("calendar.mode",mode).remove("calendar.paused_backend").remove("calendar.error").apply()
        nextSnapshot=0;BackgroundSync.schedule(context)
    }}
    fun connectDefault(c:Connection,replace:Boolean=false):Boolean {synchronized(pollLock){
        if(!replace&&!store.preferences.getString("calendar.device","").isNullOrBlank()&&store.preferences.getString("calendar.backend","")==c.base&&runCatching {JSONArray(store.preferences.getString("calendar.allowed","[]")).length()>0}.getOrDefault(false))return false
        require(c.token.isNotBlank()){"请先连接个人后端"}
        val selected=defaultSystemCalendar(available().objects())?:error("没有可写且支持提醒的系统日历，请先在手机日历中建立可用日历；卓易通需要提供系统日历桥接")
        connect(c,JSONArray().put(JSONObject(selected.toString()).put("default",true)),"system")
        return true
    }}
    fun disconnect() {
        stop();val c=store.current();val id=store.preferences.getString("calendar.device","").orEmpty()
        store.preferences.edit().putString("calendar.paused_backend",c.base).remove("calendar.backend").remove("calendar.allowed").apply()
        if(id.isNotBlank()&&c.token.isNotBlank())worker.execute {synchronized(pollLock){if(store.current().revision==c.revision&&store.preferences.getString("calendar.paused_backend","")==c.base)runCatching {api.json(c,"/devices","POST",obj("id" to id,"name" to android.os.Build.MODEL,"platform" to "android","calendars" to JSONArray(),"capabilities" to JSONArray()))}}}
    }
    fun start(){stop();task=worker.scheduleWithFixedDelay({safePoll()},0,4,TimeUnit.SECONDS)}
    fun refresh(){if(!worker.isShutdown)worker.execute {safePoll()}}
    private fun safePoll(){runCatching {poll()}.onFailure {val error=it.message?.take(200);val changed=store.preferences.getString("calendar.error",null)!=error;store.preferences.edit().putString("calendar.error",error).apply();if(changed)onChanged()}}
    fun stop(){task?.cancel(false);task=null}
    fun close(){stop();worker.shutdown()}
    // 前台刷新与后台同步可能同时触发，通过同一把锁保证命令领取和执行按顺序进行。
    fun poll(){synchronized(pollLock){
        val c=store.current()
        if(!DevicePrivacy(context).allowed("calendar")||c.token.isEmpty()||store.preferences.getString("calendar.paused_backend","")==c.base)return
        if(connectDefault(c))onChanged()
        val device=store.preferences.getString("calendar.device","").orEmpty()
        if(device.isEmpty()||store.preferences.getString("calendar.backend","")!=c.base)return
        val allowed=runCatching {JSONArray(store.preferences.getString("calendar.allowed","[]"))}.getOrDefault(JSONArray())
        val ids=allowed.objects().map {it.getString("id")}.toSet()
        for(attempt in 0 until 8) {
            val claimed=api.json(c,"/devices/$device/commands/claim","POST")
            if(claimed !is JSONObject||!claimed.has("id"))break
            val args=claimed.getJSONObject("arguments");val ack=obj("lease_token" to claimed.getString("lease_token"))
            // 领取后到真正写入之间权限和连接都可能变化，因此再次核对服务版本、系统权限和目标白名单。
            try {
                check(store.current().revision==c.revision&&store.preferences.getString("calendar.backend","")==c.base){"连接已切换"}
                require(DevicePrivacy(context).allowed("calendar")&&context.checkSelfPermission(Manifest.permission.READ_CALENDAR)==PackageManager.PERMISSION_GRANTED&&context.checkSelfPermission(Manifest.permission.WRITE_CALENDAR)==PackageManager.PERMISSION_GRANTED){"系统日历权限未授予或已撤销"}
                require(args.optString("calendar_id") in ids){"命令目标不在已授权日历中"}
                require(claimed.getString("action") in listOf("upsert","delete")){"不支持该日历操作"}
                // 原生日历回读验证成功后才发送成功回执，异常时保留失败原因让聊天气泡显示真实结果。
                val result=PartnerCalendarNative.execute(context,JSONObject(args.toString()).put("action",claimed.getString("action"))) as JSONObject
                require(result.optBoolean("verified")){"目标日历没有确认写入结果"}
                ack.put("success",true).put("external_id",result.optString("external_id")).put("error","")
            }catch(e:Exception){ack.put("success",false).put("external_id","").put("error",e.message?.take(500)?:"系统日历操作失败")}
            api.json(c,"/devices/$device/commands/${claimed.getString("id")}/ack","POST",ack)
            onChanged()
        }
        // 命令回报后按独立节奏上传一段时间内的日历快照，用于发现用户在系统日历直接做的修改。
        if(context.checkSelfPermission(Manifest.permission.READ_CALENDAR)!=PackageManager.PERMISSION_GRANTED)return
        if(System.currentTimeMillis()<nextSnapshot)return
        val from=Instant.now().minusSeconds(30L*86400).toString();val to=Instant.now().plusSeconds(90L*86400).toString()
        allowed.objects().forEach {cal->
            check(store.current().revision==c.revision&&store.preferences.getString("calendar.backend","")==c.base){"连接已切换"}
            val captured=Instant.now().toString()
            val events=PartnerCalendarNative.execute(context,obj("action" to "list","calendar_id" to cal.getString("id"),"from" to from,"to" to to))
            api.json(c,"/devices/$device/calendar/snapshot","POST",obj("calendar_id" to cal.getString("id"),"from" to from,"to" to to,"captured_at" to captured,"complete" to true,"events" to events))
        }
        nextSnapshot=System.currentTimeMillis()+90000;store.preferences.edit().remove("calendar.error").apply()
    }}
    companion object {private val pollLock=Any()}
}
