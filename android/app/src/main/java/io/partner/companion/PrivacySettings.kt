package io.partner.companion

import android.Manifest
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.content.res.ColorStateList
import android.net.Uri
import android.provider.Settings
import android.widget.LinearLayout
import android.widget.Switch
import org.json.JSONObject
import java.util.UUID

data class PrivacyRowBinding(val control:Switch,val status:android.widget.TextView)

data class PrivacyAccess(val id:String,val title:String,val purpose:String,val permissions:Array<String> = emptyArray())
// 应用内允许使用和系统实际授权是两层状态。真正调用设备能力前需要同时满足。
class DevicePrivacy(private val context:Context) {
    private val prefs=context.getSharedPreferences("partner-client",Context.MODE_PRIVATE)
    val deviceID:String get()=synchronized(identityLock){prefs.getString("privacy.device",null)?:UUID.randomUUID().toString().also {prefs.edit().putString("privacy.device",it).apply()}}
    fun access(id:String)=accesses.firstOrNull {it.id==id}?:error("未知隐私能力")
    fun systemGranted(id:String):Boolean {
        val a=access(id)
        if(id=="location")return context.checkSelfPermission(Manifest.permission.ACCESS_COARSE_LOCATION)==PackageManager.PERMISSION_GRANTED||context.checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION)==PackageManager.PERMISSION_GRANTED
        if(a.permissions.any {context.checkSelfPermission(it)!=PackageManager.PERMISSION_GRANTED})return false
        if(id=="notifications") {
            val manager=context.getSystemService(NotificationManager::class.java)
            if(!manager.areNotificationsEnabled()||manager.getNotificationChannel(ReminderDelivery.CHANNEL)?.importance==NotificationManager.IMPORTANCE_NONE)return false
        }
        return true
    }
    fun enabled(id:String):Boolean=prefs.getBoolean("privacy.allow.$id",if(id=="notifications")prefs.getBoolean("notifications",true) else access(id).permissions.isEmpty()||systemGranted(id))
    fun allowed(id:String)=enabled(id)&&systemGranted(id)
    fun set(id:String,value:Boolean){access(id);prefs.edit().putBoolean("privacy.allow.$id",value).apply();if(id=="notifications")prefs.edit().putBoolean("notifications",value).apply()}
    fun state(id:String)=if(!enabled(id))"disabled" else if(!systemGranted(id))"denied" else "granted"
    fun summary(id:String):String=when {allowed(id)->if(access(id).permissions.isEmpty())"已允许单次调用" else "已允许";!enabled(id)->"应用内已关闭";else->"系统尚未授权"}
    // 把当前设备的可用能力与权限状态整理为快照，随聊天或通话请求提供给后端。
    fun snapshot():JSONObject {
        val nativeReady=prefs.getString("actions.backend","")==prefs.getString("server",null)
        val permissions=JSONObject();accesses.filter {it.id!="voiceprint"&&(it.id!="location"||prefs.getInt("actions.version",0)>=2)&&(nativeReady||it.id in legacyIDs)}.forEach {permissions.put(it.id,obj("state" to state(it.id),"kind" to if(it.permissions.isEmpty())"selection" else "runtime"))}
        val currentCalendar=if(prefs.getString("calendar.backend",null)==prefs.getString("server",null))prefs.getString("calendar.device","").orEmpty() else ""
        return obj("platform" to "android","device_id" to deviceID,"calendar_device_id" to currentCalendar,"permissions" to permissions).apply {if(nativeReady)put("actions",NativeActionIntents.support(context).apply {if(prefs.getInt("actions.version",0)<2)remove("device.get_location")})}
    }
    companion object {
        private val identityLock=Any()
        private val legacyIDs=setOf("microphone","calendar","notifications","bluetooth","camera","photos","files")
        val accesses=listOf(
            PrivacyAccess("microphone","麦克风","用于语音消息与实时通话。",arrayOf(Manifest.permission.RECORD_AUDIO)),
            PrivacyAccess("calendar","系统日历","读取所选日历并同步日程与原生提醒。",arrayOf(Manifest.permission.READ_CALENDAR,Manifest.permission.WRITE_CALENDAR)),
            PrivacyAccess("notifications","本机通知","用于生活事件关心与费用提示。",arrayOf(Manifest.permission.POST_NOTIFICATIONS)),
            PrivacyAccess("bluetooth","蓝牙音频","用于通话时选择蓝牙音频设备。",arrayOf(Manifest.permission.BLUETOOTH_CONNECT)),
            PrivacyAccess("camera","调用系统相机","由系统相机完成拍照，只接收本次照片。"),
            PrivacyAccess("photos","选择照片","通过系统选择器访问你选中的照片。"),
            PrivacyAccess("files","选择文件","通过系统选择器访问你选中的文件。"),
            PrivacyAccess("location","当前位置","用于你明确要求的一次定位；允许大致位置，不持续跟踪。",arrayOf(Manifest.permission.ACCESS_COARSE_LOCATION,Manifest.permission.ACCESS_FINE_LOCATION)),
            PrivacyAccess("voiceprint","本人声纹","仅在本机校验通话插话，录入后才能启用；可在通话设置删除。"),
            PrivacyAccess("clock","系统时钟","允许助手准备闹钟与倒计时，在系统时钟中确认。"),
            PrivacyAccess("maps","地图","向所选地图服务请求可见区域的底图，地点名称由系统解析。跳转地图应用时才传递目标地点。"),
            PrivacyAccess("contacts","联系人选择","单次选择一位联系人，号码先保留在本机。"),
            PrivacyAccess("dialer","拨号器","只填写号码，由你点击系统呼叫按钮。"),
            PrivacyAccess("system_settings","系统设置","允许助手打开设置首页及分类，不修改开关。"),
            PrivacyAccess("share","分享接收","接收你主动分享的内容，审核后再加入聊天草稿。")
        )
        fun fromPermissions(names:Array<String>)=accesses.firstOrNull {a->a.permissions.isNotEmpty()&&names.all {it in a.permissions}}?.id
    }
}

fun MainActivity.showPrivacySettings() {
    privacyRows.clear();setToolbar("隐私设置");body.addView(caption("权限状态以系统和本机开关共同决定。关闭后停止新的访问。"))
    fun group(title:String,items:List<PrivacyAccess>){sectionTitle(title);items.forEach {a->
        val lane=row().apply {minimumHeight=dp(84);setPadding(dp(4),dp(12),dp(4),dp(12))}
        val stateText=caption(privacy.summary(a.id))
        val text=column();text.addView(label(a.title,17,true));text.addView(stateText);text.addView(caption(a.purpose))
        lane.addView(text,LinearLayout.LayoutParams(0,-2,1f).apply {rightMargin=dp(16)})
        val control=AppSwitch(this).apply {
            contentDescription=a.title;isChecked=privacy.allowed(a.id);showText=false;minimumHeight=dp(48)
            setOnCheckedChangeListener {_,checked->if(refreshingPrivacyRows)return@setOnCheckedChangeListener;if(checked)requestPrivacyGrant(a.id){refreshPrivacyScreen()} else {disablePrivacyAccess(a.id);refreshPrivacyScreen()}}
        }
        privacyRows[a.id]=PrivacyRowBinding(control,stateText);lane.addView(control,LinearLayout.LayoutParams(dp(56),dp(48)))
        body.addView(lane);divider(body)
    }}
    group("系统授权",DevicePrivacy.accesses.filter {it.permissions.isNotEmpty()})
    group("相机与所选媒体",DevicePrivacy.accesses.filter {it.id in listOf("camera","photos","files")})
    group("手机原生功能",DevicePrivacy.accesses.filter {it.id in listOf("clock","maps","contacts","dialer","system_settings","share","voiceprint")})
    listRow(body,"系统授权管理","在系统设置中撤销应用权限。","link"){openPrivacySystemSettings()}
    body.addView(caption("照片与文件采用单次选择，不申请整库或全部存储权限。已经写入的系统日程继续由系统日历管理。通过卓易通运行时，授权范围取决于其桥接能力。"))
}
fun MainActivity.refreshPrivacyScreen(){
    if(page=="privacy"){
        refreshingPrivacyRows=true
        try {privacyRows.forEach {(id,row)->row.status.text=privacy.summary(id);if(row.control.isChecked!=privacy.allowed(id))row.control.isChecked=privacy.allowed(id)}}finally{refreshingPrivacyRows=false}
    }else if(page=="chat"){updateChrome();renderMessages()}
}
// 用户关闭能力时立即停止应用内使用，系统级权限由操作系统设置页管理。
fun MainActivity.disablePrivacyAccess(id:String) {
    store.preferences.edit().putBoolean("privacy.closed.$id",true).apply()
    privacy.set(id,false)
    call?.refreshContext()
    if(id=="maps")chatMaps.close()
    when(id){"microphone"->{voiceprintCalibrationCancel?.invoke();media.cancelRecording();stopCall();voiceInputMode=false};"calendar"->calendar.stop();"notifications"->getSystemService(NotificationManager::class.java).cancelAll();"bluetooth"->stopCall();"contacts"->nativeActions.discardContact();"share"->shareInbox.clear();"location"->nativeActions.cancelLocation();"voiceprint"->stopCall()}
}
fun MainActivity.openPrivacySystemSettings(id:String?=null){
    val intent=if(id=="notifications")Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE,packageName)else Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,Uri.parse("package:$packageName"))
    runCatching {startActivity(intent)}.onFailure {alert("无法打开系统设置","请在系统应用管理中找到栖伴；卓易通环境还需核对宿主授权。")}
}
fun MainActivity.requestPrivacyGrant(id:String,after:()->Unit={}) {
    if(permissionID!=null){toast("请先完成当前授权");return}
    val access=privacy.access(id)
    store.preferences.edit().remove("privacy.closed.$id").apply()
    privacy.set(id,true)
    if(privacy.systemGranted(id)){if(id=="calendar")calendar.start();call?.refreshContext();after();refreshPrivacyScreen();return}
    permissionID=id;permissionCallback=after
    val missing=access.permissions.filter {checkSelfPermission(it)!=PackageManager.PERMISSION_GRANTED}
    if(missing.isEmpty()){openPrivacySystemSettings(id);return}
    val permanentlyDenied=missing.any {store.preferences.getBoolean("privacy.asked.$it",false)&&!shouldShowRequestPermissionRationale(it)}
    if(permanentlyDenied){openPrivacySystemSettings(id);return}
    missing.forEach {store.preferences.edit().putBoolean("privacy.asked.$it",true).apply()}
    privacySystemPromptPending=true
    requestPermissions(missing.toTypedArray(),80)
}
fun MainActivity.finishPrivacyGrant() {
    val id=permissionID?:return;val after=permissionCallback;permissionID=null;permissionCallback=null
    val granted=privacy.systemGranted(id);privacy.set(id,granted)
    call?.refreshContext()
    if(granted){if(id=="calendar")calendar.start();if(foreground)after?.invoke()else pendingPrivacyAction=after}
    else {chatOperations.denied(id);toast("授权尚未完成，可在隐私设置中重试或打开系统授权管理")}
    refreshPrivacyScreen()
}
// 从系统设置返回时重新读取授权结果，不能假设打开设置页就已经获得权限。
fun MainActivity.refreshPrivacyOnResume(){
    if(permissionID!=null&&!privacySystemPromptPending)finishPrivacyGrant()
    if(!privacy.allowed("microphone")){media.cancelRecording();stopCall();voiceInputMode=false}
    if(!privacy.allowed("calendar"))calendar.stop()
    call?.refreshContext()
    val action=pendingPrivacyAction;pendingPrivacyAction=null;action?.invoke()
    if(page=="privacy")refreshPrivacyScreen()
}
// 需要权限的功能共用此入口，授权成功后再继续原操作，拒绝时通知调用方。
fun MainActivity.requirePrivacyAccess(id:String,reason:String,action:()->Unit) {
    if(privacy.allowed(id)){action();return}
    if(page=="chat"){
        val revision=store.current().revision;val conversation=selected
        if(privacy.access(id).permissions.isNotEmpty() && !privacy.systemGranted(id) && foreground) {
            requestPrivacyGrant(id){
                if(page=="chat" && selected==conversation && store.current().revision==revision)action()
            }
            return
        }
        permissionRequests[id]=obj("permission" to id,"reason" to reason,"device_id" to privacy.deviceID)
        permissionActions[id]={if(page=="chat"&&selected==conversation&&store.current().revision==revision)action()}
        renderMessages();return
    }
    sheet("需要${privacy.access(id).title}"){dialog->addView(caption(reason));addView(primaryButton("前往隐私设置"){dialog.dismiss();navigate("privacy")})}
}
fun MainActivity.renderPermissionRequests(parent:LinearLayout){
    permissionRequests.values.toList().forEach {request->
        val id=request.optString("permission");val access=DevicePrivacy.accesses.firstOrNull {it.id==id}?:return@forEach
        if(id in mapPermissions)return@forEach
        val allowed=privacy.allowed(id)
        val canContinue=allowed&&request.optString("conversation_id")==selected&&request.optString("source_message_id")==messages.lastOrNull {it.optString("role")=="user"}?.optString("id")
        val group=column().apply {setPadding(dp(16),dp(12),dp(16),dp(12));background=rounded(Palette.inset,20)}
        group.addView(label(if(allowed)"${access.title}已允许" else "需要${access.title}",16,true));group.addView(caption(request.optString("reason")))
        val actions=row()
        actions.addView(button(if(canContinue)"继续刚才的请求" else if(allowed)"已允许" else "授权访问"){
            if(canContinue&&!sending){permissionRequests.remove(id);sendMessage("chat",overrideText="权限已允许，请继续刚才的请求。")}
            else requestPrivacyGrant(id){val action=permissionActions.remove(id);if(action!=null){permissionRequests.remove(id);action()};refreshPrivacyScreen()}
        }.apply {isEnabled=!allowed||canContinue&&!sending})
        actions.addView(button("隐私设置"){navigate("privacy")},LinearLayout.LayoutParams(-2,dp(48)).apply {leftMargin=dp(8)});group.addView(actions)
        parent.addView(group,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12);bottomMargin=dp(12)})
    }
}
// 将工具发起的授权请求关联到聊天轮次，避免用户已经处理后又重复弹窗。
fun MainActivity.acceptPermissionTool(data:JSONObject){
    if(data.optString("name")!="device.request_permission"||data.optString("state")!="succeeded")return
    val result=data.optJSONObject("result")?:return
    if(result.optString("device_id")!=privacy.deviceID||result.optString("status")!="permission_required")return
    if(result.has("conversation_id")&&result.optString("conversation_id")!=selected)return
    if(result.has("source_message_id")&&result.optString("source_message_id")!=messages.lastOrNull {it.optString("role")=="user"}?.optString("id"))return
    if(DevicePrivacy.accesses.none {it.id==result.optString("permission")})return
    val id=result.getString("permission")
    val request=JSONObject(result.toString())
    if(id in mapPermissions){
        val created=runCatching {java.time.Instant.parse(data.getString("created_at"))}.getOrNull()?:return
        request.put("expires_at",created.plusSeconds(120).toString())
    }
    permissionRequests[id]=request
}

// Only a fresh, device-bound tool event may present an OS permission dialog.
// Never open system settings or grant a local-only preference from a model tool.
fun MainActivity.promptLiveTool(data:JSONObject, conversation:String, source:String, after:()->Unit={}) {
    if(page!="chat" || !foreground || isDestroyed || isFinishing || permissionID!=null ||
        conversation.isBlank() || source.isBlank() || source==promptedTurn || data.optString("state")!="succeeded")return
    val result=data.optJSONObject("result")?:return
    if(result.optString("device_id")!=privacy.deviceID || result.optString("conversation_id")!=conversation ||
        result.optString("source_message_id")!=source)return
    val id=result.optString("permission")
    when(data.optString("name")){
        "device.request_permission"->if(result.optString("status")!="permission_required")return
        "device.get_location"->if(id!="location" || result.optString("action")!="device.get_location" ||
            result.optString("status")!="pending" || result.optString("action_id").isBlank() ||
            !runCatching {java.time.Instant.parse(result.getString("expires_at")).isAfter(java.time.Instant.now())}.getOrDefault(false))return
        else->return
    }
    val permissions=DevicePrivacy.accesses.firstOrNull {it.id==id}?.permissions?:return
    if(permissions.isEmpty() || privacy.systemGranted(id) || store.preferences.getBoolean("privacy.closed.$id",false))return
    val missing=permissions.filter {checkSelfPermission(it)!=PackageManager.PERMISSION_GRANTED}
    if(missing.isEmpty() || missing.any {store.preferences.getBoolean("privacy.asked.$it",false)&&!shouldShowRequestPermissionRationale(it)})return
    promptedTurn=source
    requestPrivacyGrant(id,after)
}
