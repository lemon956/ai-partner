package io.partner.companion

import android.app.Activity
import android.app.Dialog
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.provider.AlarmClock
import android.provider.ContactsContract
import android.provider.Settings
import android.view.View
import android.widget.LinearLayout
import org.json.JSONArray
import org.json.JSONObject
import java.security.MessageDigest
import java.time.Instant

// 按设备动作生成受控的系统 Intent，先确认本机有应用能接收对应请求。
object NativeActionIntents {
    val permissions=mapOf("device.get_location" to "location","device.create_alarm" to "clock","device.start_timer" to "clock","device.open_map" to "maps","device.pick_contact" to "contacts","device.open_dialer" to "dialer","device.open_settings" to "system_settings")
    val settings=linkedMapOf("home" to ("系统设置" to Settings.ACTION_SETTINGS),"internet" to ("网络连接" to Settings.Panel.ACTION_INTERNET_CONNECTIVITY),"wifi" to ("Wi-Fi" to Settings.ACTION_WIFI_SETTINGS),"bluetooth" to ("蓝牙" to Settings.ACTION_BLUETOOTH_SETTINGS),"sound" to ("声音与音量" to Settings.Panel.ACTION_VOLUME),"display" to ("显示" to Settings.ACTION_DISPLAY_SETTINGS),"notifications" to ("通知管理" to Settings.ACTION_ALL_APPS_NOTIFICATION_SETTINGS),"app_notifications" to ("栖伴通知" to Settings.ACTION_APP_NOTIFICATION_SETTINGS),"app_permissions" to ("栖伴权限" to Settings.ACTION_APPLICATION_DETAILS_SETTINGS),"apps" to ("应用管理" to Settings.ACTION_APPLICATION_SETTINGS),"default_apps" to ("默认应用" to Settings.ACTION_MANAGE_DEFAULT_APPS_SETTINGS),"battery" to ("电池与省电" to Settings.ACTION_BATTERY_SAVER_SETTINGS),"location" to ("定位" to Settings.ACTION_LOCATION_SOURCE_SETTINGS),"date_time" to ("日期与时间" to Settings.ACTION_DATE_SETTINGS),"language" to ("语言" to Settings.ACTION_LOCALE_SETTINGS),"keyboard" to ("输入法" to Settings.ACTION_INPUT_METHOD_SETTINGS),"storage" to ("存储" to Settings.ACTION_INTERNAL_STORAGE_SETTINGS),"accessibility" to ("无障碍" to Settings.ACTION_ACCESSIBILITY_SETTINGS),"nfc" to ("NFC" to Settings.ACTION_NFC_SETTINGS),"security" to ("安全" to Settings.ACTION_SECURITY_SETTINGS),"privacy" to ("隐私" to Settings.ACTION_PRIVACY_SETTINGS),"accounts" to ("账户与同步" to Settings.ACTION_SYNC_SETTINGS),"device_info" to ("关于手机" to Settings.ACTION_DEVICE_INFO_SETTINGS))
    fun matchesClaim(preview:JSONObject,claim:JSONObject):Boolean {
        if(preview.optString("status")!="pending" || claim.optString("status")!="claimed")return false
        for(key in listOf("action_id","device_id","conversation_id","source_message_id","action","permission")) {
            if(preview.optString(key).isEmpty() || preview.opt(key)!=claim.opt(key))return false
        }
        val left=preview.optJSONObject("parameters")?:return false
        val right=claim.optJSONObject("parameters")?:return false
        if(left.length()!=right.length())return false
        return left.keys().asSequence().all { key->
            val before=left.opt(key);val after=right.opt(key)
            right.has(key) && (before==after || before is JSONArray && after is JSONArray && before.toString()==after.toString())
        }
    }
    fun candidates(context:Context,name:String,p:JSONObject):List<Intent> {
        val first=when(name){
            "device.get_location"->error("一次定位由 LocationManager 执行")
            "device.create_alarm"->{require(p.has("hour")&&p.has("minute")&&p.getInt("hour") in 0..23&&p.getInt("minute") in 0..59);require(p.optString("label").length<=120);val days=p.optJSONArray("weekdays")?:JSONArray();val values=(0 until days.length()).map {days.getInt(it)};require(values.size<=7&&values.distinct().size==values.size&&values.all {it in 1..7});Intent(AlarmClock.ACTION_SET_ALARM).putExtra(AlarmClock.EXTRA_HOUR,p.getInt("hour")).putExtra(AlarmClock.EXTRA_MINUTES,p.getInt("minute")).putExtra(AlarmClock.EXTRA_MESSAGE,p.optString("label")).putExtra(AlarmClock.EXTRA_SKIP_UI,false).also {if(values.isNotEmpty())it.putIntegerArrayListExtra(AlarmClock.EXTRA_DAYS,ArrayList(values))}}
            "device.start_timer"->{require(p.has("seconds")&&p.getInt("seconds") in 1..86400&&p.optString("label").length<=120);Intent(AlarmClock.ACTION_SET_TIMER).putExtra(AlarmClock.EXTRA_LENGTH,p.getInt("seconds")).putExtra(AlarmClock.EXTRA_MESSAGE,p.optString("label")).putExtra(AlarmClock.EXTRA_SKIP_UI,false)}
            "device.open_map"->{val query=p.getString("query").trim();require(query.length in 1..500);Intent(Intent.ACTION_VIEW,Uri.parse("geo:0,0?q="+Uri.encode(query)))}
            "device.pick_contact"->{require(p.optString("purpose") in listOf("chat","dial"));Intent(Intent.ACTION_PICK).setType(ContactsContract.CommonDataKinds.Phone.CONTENT_TYPE)}
            "device.open_dialer"->{val phone=p.getString("phone");require(phone.matches(Regex("^\\+?[0-9][0-9 ()-]{1,39}$"))&&phone.count {it in '0'..'9'}>=2);Intent(Intent.ACTION_DIAL,Uri.fromParts("tel",phone,null))}
            "device.open_settings"->{val section=p.getString("section");val spec=settings[section]?:error("未知设置分类");Intent(spec.second).also {if(section=="app_notifications")it.putExtra(Settings.EXTRA_APP_PACKAGE,context.packageName);if(section=="app_permissions")it.data=Uri.fromParts("package",context.packageName,null)}}
            else->error("未知手机操作")
        }
        if(name!="device.open_settings"||p.optString("section")=="home")return listOf(first)
        val middle=when(p.optString("section")){"internet"->Intent(Settings.ACTION_WIRELESS_SETTINGS);"sound"->Intent(Settings.ACTION_SOUND_SETTINGS);else->null}
        return listOfNotNull(first,middle,Intent(Settings.ACTION_SETTINGS))
    }
    fun support(context:Context):JSONObject=JSONObject().apply {
        val examples=mapOf("device.create_alarm" to obj("hour" to 7,"minute" to 0),"device.start_timer" to obj("seconds" to 60),"device.open_map" to obj("query" to "地点"),"device.pick_contact" to obj("purpose" to "chat"),"device.open_dialer" to obj("phone" to "10086"),"device.open_settings" to obj("section" to "home"))
        val manager=context.getSystemService(android.location.LocationManager::class.java);put("device.get_location",runCatching {manager.allProviders.any {it in listOf(android.location.LocationManager.FUSED_PROVIDER,android.location.LocationManager.GPS_PROVIDER,android.location.LocationManager.NETWORK_PROVIDER)}}.getOrDefault(false))
        examples.forEach {(name,parameters)->put(name,name=="device.open_map" || runCatching {candidates(context,name,parameters).any {it.resolveActivity(context.packageManager)!=null}}.getOrDefault(false))}
    }
    fun summary(action:JSONObject):String {val p=action.optJSONObject("parameters")?:JSONObject();return when(action.optString("action")){"device.get_location"->"获取本机一次位置，坐标与精度会提供给当前对话";"device.create_alarm"->"%02d:%02d".format(p.optInt("hour"),p.optInt("minute"))+p.optString("label").takeIf {it.isNotBlank()}?.let {" · $it"}.orEmpty()+if((p.optJSONArray("weekdays")?.length()?:0)>0)" · 按所选星期重复"else " · 下一次该时刻";"device.start_timer"->"${p.optInt("seconds")} 秒 · ${p.optString("label").ifBlank {"倒计时"}}";"device.open_map"->p.optString("query");"device.pick_contact"->if(p.optString("purpose")=="dial")"选择一个联系人后准备拨号"else "仅选择一位联系人，内容先保留在本机";"device.open_dialer"->p.optString("phone");"device.open_settings"->settings[p.optString("section")]?.first?:"系统设置";else->"手机操作"}}
}

class NativeDeviceActions(private val host:MainActivity,private val launcher:(Intent,Int?)->Unit={intent,code->if(code==null)host.startActivity(intent)else host.startActivityForResult(intent,code)}) {
    private val prefs get()=host.store.preferences
    private val busy=mutableSetOf<String>()
    private val latest=mutableMapOf<String,JSONObject>()
    private val listeners=mutableSetOf<(JSONObject)->Unit>()
    fun listen(callback:(JSONObject)->Unit):()->Unit {listeners.add(callback);return {listeners.remove(callback)}}
    private var locationCancellation:android.os.CancellationSignal?=null
    private var locationFinish:((android.location.Location?)->Unit)?=null
    private var selectedContact:Pair<String,String>?=null
    private var contactDialogPending=false
    private var contactScope=""
    private fun scope(c:Connection)=MessageDigest.getInstance("SHA-256").digest((c.base+"\u0000"+c.token).toByteArray()).joinToString(""){"%02x".format(it)}
    private fun records()=runCatching {JSONArray(prefs.getString("actions.receipts","[]")).objects()}.getOrDefault(emptyList())
    @Synchronized private fun persist(record:JSONObject){val values=records().filter {it.optString("action_id")!=record.optString("action_id")}.takeLast(19)+record;prefs.edit().putString("actions.receipts",JSONArray(values).toString()).apply()}
    @Synchronized private fun remove(id:String){prefs.edit().putString("actions.receipts",JSONArray(records().filter {it.optString("action_id")!=id}).toString()).apply()}
    // Index by the originating user turn, never by the position of the last message.
    // 按会话和消息归集设备动作，将用户需要处理的入口绑定到发起该动作的对话轮次。
    internal fun byTurn(runs:List<JSONObject>):Map<String,List<JSONObject>> =
        runs.asSequence().filter {it.optString("state")=="succeeded"}
            .mapNotNull { run->
                val name=run.optString("name")
                val raw=run.optJSONObject("result")?:return@mapNotNull null
                if(name !in NativeActionIntents.permissions || raw.optString("action")!=name ||
                    raw.optString("device_id")!=host.privacy.deviceID || raw.optString("conversation_id")!=host.selected ||
                    raw.optString("permission")!=NativeActionIntents.permissions[name])return@mapNotNull null
                val cached=latest[raw.optString("action_id")]
                if(cached!=null && cached.optString("conversation_id")==host.selected &&
                    cached.optString("source_message_id")==raw.optString("source_message_id") &&
                    raw.optString("status") in listOf("pending","claimed"))cached else raw
            }.distinctBy {it.optString("action_id")}.groupBy {it.optString("source_message_id")}

    internal fun renderTurn(parent:LinearLayout,source:String,actions:List<JSONObject>,current:Boolean){
        if(source.isBlank())return
        actions.forEach {a->
            val status=a.optString("status")
            val isMap=a.optString("permission") in mapPermissions
            if (isMap && status in listOf("located","opened") ||
                status in listOf("pending","claimed") && (!isMap || current)) renderAction(parent,a)
        }
        if(current)host.renderMapPermissions(parent,source,actions.map {it.optString("permission")})
    }
    fun renderAction(parent:LinearLayout,incoming:JSONObject,scene:Dialog?=null){
        val action=incoming
        val id=action.optString("action_id");if(id.isBlank())return
        val status=action.optString("status");val permission=action.optString("permission")
        if(permission in mapPermissions){
            if(status=="located" || status=="opened" && permission=="maps"){
                host.chatMaps.thumbnail(parent,action,scene)
                return
            }
            if(status=="failed" || status=="interrupted"){
                parent.addView(host.caption(if(permission=="location")"本次定位未成功" else "未能打开地图"))
                return
            }
            if(status !in listOf("pending","claimed"))return
            val expiry=runCatching {Instant.parse(action.getString("expires_at"))}.getOrNull()?:return
            val waiting=id in busy || status=="claimed"
            val allowed=host.privacy.allowed(permission)
            val location=permission=="location"
            val target=if(location)"向当前对话分享位置与精度" else NativeActionIntents.summary(action)
            val title=when {
                waiting->if(location)"正在获取位置…" else "正在打开地图…"
                !allowed->if(location)"授权定位" else "允许地图"
                location->"定位一次"
                else->"查看地图"
            }
            host.mapApproval(parent,title,target,expiry,waiting,scene!=null,{
                if(!host.privacy.allowed(permission))host.requestPrivacyGrant(permission){update(action)}
                else execute(action,scene)
            }){cancel(action)}
            return
        }
        val expired=runCatching {Instant.parse(action.getString("expires_at")).isBefore(Instant.now())}.getOrDefault(true)
        val group=host.column().apply {background=host.rounded(Palette.inset,20);setPadding(host.dp(16),host.dp(12),host.dp(16),host.dp(12));contentDescription="手机操作：${action.optString("title")}"}
        group.addView(host.label(action.optString("title"),17,true));group.addView(host.label(NativeActionIntents.summary(action),15))
        val description=when {status=="pending"&&expired->"这项操作已过期，请重新提出请求";status=="pending"->if(scene==null)"确认后将打开系统应用。"else "打开系统应用会结束当前通话。";status=="opened"&&action.optBoolean("fallback")->"本机无法直达该分类，已打开系统设置首页。";else->action.optString("detail")}
        group.addView(host.caption(description))
        if(status=="pending"&&!expired){val lane=host.row();val allowed=runCatching {host.privacy.allowed(permission)}.getOrDefault(false)
            val launchTitle=when(action.optString("action")){"device.create_alarm","device.start_timer"->"打开系统时钟";"device.pick_contact"->"选择联系人";"device.open_dialer"->"打开拨号器";else->"打开系统设置"}
            lateinit var launchButton:android.widget.Button
            launchButton=host.button(if(!allowed)"允许${host.privacy.access(permission).title}"else launchTitle){
                if(!host.privacy.allowed(permission))host.requestPrivacyGrant(permission){launchButton.text=if(host.privacy.allowed(permission))launchTitle else "允许${host.privacy.access(permission).title}";host.refreshPrivacyScreen()}else execute(action,scene)
            }.apply {isEnabled=id !in busy}
            lane.addView(launchButton,LinearLayout.LayoutParams(0,host.dp(48),1f))
            lane.addView(host.button("取消"){cancel(action)},LinearLayout.LayoutParams(-2,host.dp(48)).apply {leftMargin=host.dp(8)});group.addView(lane)
        }
        parent.addView(group,LinearLayout.LayoutParams(-1,-2).apply {topMargin=host.dp(12);bottomMargin=host.dp(8)})
    }
    private fun update(action:JSONObject){latest[action.optString("action_id")]=action;listeners.toList().forEach {it(action)};host.toolEvents.firstOrNull {it.optString("id")==action.optString("action_id")}?.put("result",action);if(host.foreground&&host.page=="chat")host.renderMessages()}
    private fun endpoint(a:JSONObject,suffix:String)="/conversations/${a.getString("conversation_id")}/device-actions/${a.getString("action_id")}/$suffix"
    private fun valid(c:Connection,action:JSONObject,scene:Dialog?)=host.foreground&&!host.isDestroyed&&host.store.current().revision==c.revision&&host.store.current().base==c.base&&if(scene==null)host.page=="chat"&&host.selected==action.optString("conversation_id")else host.callDialog===scene
    // 先取得当前操作的执行权，再调用系统能力。异步定位或联系人选择需要等系统结果返回。
    fun execute(action:JSONObject,scene:Dialog?=null){
        val id=action.optString("action_id");val name=action.optString("action");if(id in busy||action.optString("device_id")!=host.privacy.deviceID)return
        if(runCatching {Instant.parse(action.getString("expires_at")).isBefore(Instant.now())}.getOrDefault(true)){host.toast("这项操作已过期，请重新提出请求");return}
        if(records().any {it.optString("action_id")==id}){host.toast("这项操作已领取，请检查系统应用或等待回执同步");return}
        val c=host.store.current();if(!valid(c,action,scene))return
        val permission=NativeActionIntents.permissions[name]?:return
        if(!host.privacy.allowed(permission)){host.requestPrivacyGrant(permission);return}
        if(name=="device.pick_contact"&&records().any {it.optString("local_state")=="awaiting_contact"&&it.optString("scope")==scope(c)}){host.toast("请先完成当前联系人选择");return}
        busy.add(id);update(action)
        host.io.execute {try {
            val claim=host.api.objectValue(c,endpoint(action,"claim"),"POST",obj("client_context" to host.privacy.snapshot()))
            val a=claim.getJSONObject("action")
            val matches=NativeActionIntents.matchesClaim(action,a)
            val record=obj("action_id" to id,"action" to (if(matches)a else action),"claim_token" to claim.getString("claim_token"),"base" to c.base,"scope" to scope(c),"local_state" to "interrupted","status" to "interrupted","created_at" to Instant.now().toString())
            persist(record)
            host.main.post {
                busy.remove(id)
                if(!matches) {
                    host.toast("操作内容已变化，未执行，请重新请求")
                    record.put("status","failed");sendReceipt(c,record);return@post
                }
                if(!valid(c,a,scene)||!host.privacy.allowed(permission)){sendReceipt(c,record);return@post}
                if(name=="device.get_location"){locate(c,a,record,scene);return@post}
                if(name=="device.open_map"){
                    val opened=runCatching {MapPlace.fromAction(a)?.let {host.chatMaps.show(it,scene)}==true}.getOrDefault(false)
                    record.put("status",if(opened)"opened" else "failed").put("local_state","receipt")
                    persist(record);update(a);sendReceipt(c,record)
                    return@post
                }
                val parameters=a.optJSONObject("parameters")?:JSONObject()
                val intents=runCatching {NativeActionIntents.candidates(host,name,parameters)}.getOrElse {record.put("status","failed");sendReceipt(c,record);return@post}
                record.put("local_state",if(name=="device.pick_contact")"awaiting_contact"else "launching");persist(record)
                if(scene!=null)host.stopCall()
                var opened=false;var fallback=false
                for((index,intent) in intents.withIndex())try {launcher(intent,if(name=="device.pick_contact")210 else null);opened=true;fallback=intent.action==Settings.ACTION_SETTINGS&&parameters.optString("section")!="home";break}catch(_:android.content.ActivityNotFoundException){}catch(_:SecurityException){}
                if(opened&&name=="device.pick_contact"){update(a);return@post}
                record.put("status",if(opened)"opened"else "failed").put("fallback",fallback).put("local_state","receipt");persist(record);sendReceipt(c,record)
            }
        }catch(e:Exception){host.main.post {busy.remove(id);host.toast(host.friendly(e));if(host.foreground&&host.page=="chat"&&host.selected==action.optString("conversation_id"))host.loadMessages()}}}
    }
    // 按系统实际返回内容上报回执，打开应用、得到位置和选中联系人分别使用不同的状态。
    private fun sendReceipt(c:Connection,record:JSONObject){
        val a=record.getJSONObject("action");if(host.io.isShutdown){persist(record);return};host.io.execute {try {
            val reply=host.api.objectValue(c,endpoint(a,"receipt"),"POST",obj("client_context" to host.privacy.snapshot(),"claim_token" to record.optString("claim_token"),"status" to record.optString("status"),"fallback" to record.optBoolean("fallback"),"location" to record.optJSONObject("location")))
            remove(record.getString("action_id"));host.main.post {if(host.store.current().revision==c.revision&&host.store.current().base==c.base)update(reply)}
        }catch(e:Exception){if(e is ApiException&&e.status in listOf(403,404,409)){remove(record.optString("action_id"))};host.main.post {if(host.foreground)host.toast("手机操作回执暂未同步："+host.friendly(e))}}}
    }
    private fun cancel(a:JSONObject){
        val id=a.getString("action_id")
        if(id in busy)return
        val c=host.store.current()
        host.task({host.api.objectValue(it,endpoint(a,"receipt"),"POST",obj("client_context" to host.privacy.snapshot(),"status" to "cancelled"))}){
            if(host.store.current().revision==c.revision)update(it)
        }
    }
    fun cancelLocation(){locationCancellation?.cancel();locationFinish?.invoke(null)}
    // 获取定位期间要处理授权变更、取消和超时，完成后释放本轮位置监听。
    private fun locate(c:Connection,a:JSONObject,record:JSONObject,scene:Dialog?){
        if(locationFinish!=null){record.put("status","failed");sendReceipt(c,record);return}
        val manager=host.getSystemService(android.location.LocationManager::class.java)
        var finished=false
        val timeout=Runnable {locationFinish?.invoke(null)}
        val finish:(android.location.Location?)->Unit={location->
            if(!finished){finished=true;host.main.removeCallbacks(timeout);locationCancellation?.cancel();locationCancellation=null;locationFinish=null
                val fresh=location!=null&&android.os.SystemClock.elapsedRealtimeNanos()-location.elapsedRealtimeNanos in 0..120_000_000_000L
                if(fresh&&host.foreground&&host.privacy.allowed("location")&&host.store.current().revision==c.revision&&(scene==null||host.callDialog===scene)){record.put("status","located").put("location",obj("latitude" to location!!.latitude,"longitude" to location.longitude,"accuracy_meters" to location.accuracy.toDouble(),"measured_at" to Instant.ofEpochMilli(location.time).toString()))}
                else {record.put("status",if(host.privacy.allowed("location"))"failed" else "interrupted");host.toast("未能获取本次位置，请检查系统定位与权限")}
                record.put("local_state","receipt");persist(record);sendReceipt(c,record)
            }
        }
        locationFinish=finish;locationCancellation=android.os.CancellationSignal();update(a)
        try {
            val fine=host.checkSelfPermission(android.Manifest.permission.ACCESS_FINE_LOCATION)==android.content.pm.PackageManager.PERMISSION_GRANTED
            val provider=listOfNotNull(android.location.LocationManager.FUSED_PROVIDER,android.location.LocationManager.NETWORK_PROVIDER,if(fine)android.location.LocationManager.GPS_PROVIDER else null).firstOrNull {manager.isProviderEnabled(it)}
            if(provider==null){finish(null);return}
            host.main.postDelayed(timeout,20_000)
            manager.getCurrentLocation(provider,locationCancellation,host.mainExecutor){finish(it)}
        }catch(_:Exception){finish(null)}
    }
    fun resume(){val c=host.store.current();records().filter {it.optString("base")==c.base&&it.optString("scope")==scope(c)}.forEach {record->if(record.optString("local_state")!="awaiting_contact")sendReceipt(c,record)};if(contactDialogPending){contactDialogPending=false;showSelectedContact()}}
    fun result(code:Int,result:Int,data:Intent?):Boolean {
        if(code!=210)return false
        val c=host.store.current();val record=records().firstOrNull {it.optString("local_state")=="awaiting_contact"&&it.optString("base")==c.base&&it.optString("scope")==scope(c)}?:return true
        var status=if(result==Activity.RESULT_OK)"failed"else "cancelled"
        if(result==Activity.RESULT_OK&&host.privacy.allowed("contacts"))try {
            val uri=data?.data?:error("未返回联系人");require(uri.scheme=="content")
            host.contentResolver.query(uri,arrayOf(ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME,ContactsContract.CommonDataKinds.Phone.NUMBER),null,null,null)?.use {cursor->if(cursor.moveToFirst()){val name=cursor.getString(0).orEmpty().take(120);val phone=cursor.getString(1).orEmpty().take(40);NativeActionIntents.candidates(host,"device.open_dialer",obj("phone" to phone));selectedContact=name to phone;contactScope=scope(c);status="selected";contactDialogPending=true}}?:error("联系人无法读取")
        }catch(_:Exception){status="failed";host.toast("无法读取所选电话号码，请重新选择")}
        record.put("status",status).put("local_state","receipt");persist(record);sendReceipt(c,record);return true
    }
    private fun showSelectedContact(){val contact=selectedContact?:return;if(!host.privacy.allowed("contacts")||contactScope!=scope(host.store.current())){selectedContact=null;return}
        host.sheet("已选择联系人"){dialog->addView(host.label(contact.first.ifBlank {"联系人"},18,true));addView(host.label(contact.second,18));addView(host.caption("号码仅保留在本机，由你决定下一步。"))
            addView(host.primaryButton("打开拨号器"){if(!host.privacy.allowed("dialer")){host.requestPrivacyGrant("dialer");return@primaryButton};runCatching {host.startActivity(NativeActionIntents.candidates(host,"device.open_dialer",obj("phone" to contact.second)).first());dialog.dismiss()}.onFailure {host.toast("没有可用的拨号应用")}})
            addView(host.button("加入聊天草稿"){host.draft=host.composer?.text?.toString()?:host.draft;host.draft=listOf(host.draft,"联系人：${contact.first} ${contact.second}").filter {it.isNotBlank()}.joinToString("\n");dialog.dismiss();host.composer=null;host.navigate("chat");host.composer?.setText(host.draft);NativeDraftStore.save(host);selectedContact=null})
        }
    }
    fun discardContact(){selectedContact=null;contactDialogPending=false}
}
