package io.partner.companion

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.res.ColorStateList
import android.text.InputType
import android.view.View
import android.widget.*
import java.net.URI

fun MainActivity.showConnection() {
    setToolbar("连接服务");body.addView(caption("把这个小小的空间，连到你的个人后端。"))
    val saved=store.current();val uri=runCatching { URI(saved.base) }.getOrNull()
    var mode=if(uri?.scheme=="https")2 else 0
    var hostText=uri?.host.orEmpty();var portText=if(uri?.port!=null&&uri.port>0)uri.port.toString() else "8000";var pathText=uri?.path.orEmpty();var httpsText=if(mode==2)saved.base else "https://"
    val modes=listOf("局域网","IP＋端口","HTTPS");val tabs=row();body.addView(tabs,LinearLayout.LayoutParams(-1,-2).apply { topMargin=dp(20);bottomMargin=dp(12) })
    val panel=column();body.addView(panel)
    var host:EditText?=null;var port:EditText?=null;var full:EditText?=null;var prefix:EditText?=null
    fun capture() { if(mode==2)httpsText=full?.text?.toString() ?: httpsText else { hostText=host?.text?.toString() ?: hostText;portText=port?.text?.toString() ?: portText;pathText=prefix?.text?.toString() ?: pathText } }
    fun render() {
        tabs.removeAllViews();panel.removeAllViews()
        modes.forEachIndexed { index,title -> tabs.addView(chip(title,index==mode) { capture();mode=index;render() },LinearLayout.LayoutParams(0,dp(48),1f).apply { rightMargin=dp(8) }) }
        if(mode==2) { full=field(panel,"HTTPS服务地址",httpsText);panel.addView(caption("使用与服务器证书匹配的域名或IP。")) }
        else {
            host=field(panel,if(mode==0)"电脑的局域网IP或主机名" else "后端IP地址",hostText).apply { hint="例如 192.168.1.15";inputType=InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI }
            port=field(panel,"端口",portText).apply { inputType=InputType.TYPE_CLASS_NUMBER }
            val advanced=column();prefix=field(advanced,"反向代理路径",pathText).apply { hint="通常留空，例如 /partner" };advanced.visibility=if(pathText.isEmpty())View.GONE else View.VISIBLE
            panel.addView(button("更多连接选项") { advanced.visibility=if(advanced.visibility==View.VISIBLE)View.GONE else View.VISIBLE });panel.addView(advanced)
            panel.addView(caption("手机上的127.0.0.1是手机自己。HTTP连接没有传输加密。"))
        }
    }
    fun address():String = if(mode==2)ServerAddress.normalize(full!!.text.toString()).also { require(it.startsWith("https://")) { "请使用HTTPS地址" } } else ServerAddress.normalize(ServerAddress.fromHost(host!!.text.toString(),port!!.text.toString())+prefix!!.text.toString().trim())
    render()
    val feedback=caption("");body.addView(feedback)
    body.addView(button("测试网络连接") { runCatching { address() }.onSuccess { base -> feedback.text="正在检查连接…";task({ runCatching { api.objectValue(Connection(base,"",-1),"/health") } }) { result ->
        result.onSuccess { health -> feedback.text=if(health.optString("status")=="ok")"网络可达，服务运行正常。" else "网络已连通，服务暂时未就绪。";feedback.setTextColor(Palette.accentText) }.onFailure { feedback.text=friendly(it as? Exception ?: Exception(it));feedback.setTextColor(Palette.danger) }
    } }.onFailure { feedback.text=it.message;feedback.setTextColor(Palette.danger) } })
    val token=field(body,if(saved.token.isEmpty())"首次验证的个人访问令牌" else "访问令牌（已有登录可留空）").apply { inputType=InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD;importantForAutofill=View.IMPORTANT_FOR_AUTOFILL_NO_EXCLUDE_DESCENDANTS;hint=if(saved.token.isEmpty())"只需首次验证时填写" else "需要更换登录时再填写" }
    body.addView(caption("输入的根令牌不会保存在App；验证后由设备凭据保持登录。"))
    val connect=primaryButton("验证并连接") {}
    connect.setOnClickListener {
        runCatching { address() }.onSuccess { base ->
            val candidate=Connection(base,token.text.toString().trim().ifEmpty { if(saved.base==base)saved.token else "" },saved.revision)
            connect.isEnabled=false;connect.text="正在连接…";token.isEnabled=false;(0 until tabs.childCount).forEach { tabs.getChildAt(it).isEnabled=false }
            task({ api.objectValue(candidate,"/auth/session","POST",obj("mode" to "device")) },completed={connect.isEnabled=true;connect.text="验证并连接";token.isEnabled=true;(0 until tabs.childCount).forEach { tabs.getChildAt(it).isEnabled=true }}) { result ->
                pendingVoice=null;nativeActions.discardContact();stopGeneration();stopCall();media.stopAll();calendar.stop();notices.stop();api.cancelAll()
                store.remember(base,result.getString("token"),result.getString("expires_at"));token.setText("");restoreRecentChat=true;companionID="default";activeCompanionName="";companions.clear();selected="";messages.clear();toolEvents.clear();images.clear();if(saved.base.isNotEmpty()&&saved.base!=base)draft=""
                settings=org.json.JSONObject();capabilities=org.json.JSONObject();companionID="default";activeCompanionName="";companionDrafts.clear();permissionRequests.clear();permissionActions.clear();calendar.start();notices.start();BackgroundSync.schedule(this@showConnection);toast("已连接个人后端");navigate("chat")
            }
        }.onFailure { feedback.text=it.message;feedback.setTextColor(Palette.danger) }
    };body.addView(connect)
    if(saved.base.isNotEmpty()) {
        sectionTitle("当前连接")
        body.addView(label(saved.base,15));listRow(body,"服务管理入口","在浏览器中管理模型和服务器配置。","link") { (getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText("管理后台",saved.base+"/admin/"));toast("已复制管理后台地址") }
        listRow(body,"退出这台设备",glyph="close") { confirm("退出这台设备？","会撤销当前设备的登录，服务地址仍保留。") { task({ api.json(it,"/auth/session","DELETE") }) { pendingVoice=null;stopGeneration();stopCall();api.cancelAll();store.disconnect();calendar.stop();notices.stop();BackgroundSync.cancel(this@showConnection);selected="";messages.clear();toolEvents.clear();navigate("connection") } } }
    }
}

fun MainActivity.showPreferences(summary:org.json.JSONObject?=null) {
    pageVersion++;body.removeAllViews();setToolbar("我的")
    personalHeader(summary)
    sectionTitle("偏好与权限")
    card {
        listRow(this,"应用设置","聊天显示、地图与日历","more"){navigate("app_settings")};divider(this)
        listRow(this,"通话设置","声纹、插话与字幕","phone"){navigate("call_settings")};divider(this)
        listRow(this,"隐私设置",glyph="person"){navigate("privacy")}
    }
    sectionTitle("服务与数据")
    card {
        listRow(this,"连接个人服务",glyph="server"){navigate("connection")};divider(this)
        listRow(this,"用量与费用",glyph="usage"){navigate("usage")};divider(this)
        listRow(this,"功能状态",glyph="check") { task({ api.objectValue(it,"/capabilities?platform=native") }) { result ->sheet("当前功能状态") { _ ->val support=NativeActionIntents.support(this@showPreferences);addView(label("本机原生功能",18,true));if(store.preferences.getString("actions.backend","")!=store.current().base)addView(caption("后端尚未提供手机操作协议，请先更新服务。"));NativeActionIntents.permissions.forEach {(name,permission)->addView(label(when(name){"device.create_alarm"->"系统闹钟";"device.start_timer"->"系统倒计时";else->privacy.access(permission).title},16,true));addView(caption(if(!support.optBoolean(name))"当前环境没有可用入口" else if(!privacy.allowed(permission))"隐私设置中已关闭" else "本机提供入口，等待你在聊天中发起操作"))};addView(caption("系统设置共23个入口，包含首页及22个分类。卓易通中的入口是否映射到鸿蒙原生应用需在系统中核对。"));addView(label("模型与后端功能",18,true));val states=result.optJSONObject("statuses");states?.keys()?.forEach { key ->val value=states.optJSONObject(key);addView(label(key,16,true));addView(caption("${value?.optString("state")} · ${value?.optString("reason")}")) } } } };divider(this)
        listRow(this,"导出个人数据",glyph="export") { media.exportPersonalData() }
    }
    body.addView(caption("栖伴 · ${BuildConfig.VERSION_NAME}").apply { gravity=android.view.Gravity.CENTER;setPadding(0,dp(16),0,dp(12)) })
}
fun MainActivity.showAppSettings(){
    pageVersion++;body.removeAllViews();setToolbar("应用设置")
    sectionTitle("本机偏好")
    card {
        listRow(this,"聊天文字大小",trailing="${store.fontSize()} sp") { choose("文字大小",listOf("14","16","18","20","22","24")) { i ->store.preferences.edit().putInt("fontSize",listOf(14,16,18,20,22,24)[i]).apply();showAppSettings() } };divider(this)
        preferenceToggle(this,"回复时自动滚动","autoScroll")
    }
    sectionTitle("语音通话")
    card { preferenceToggle(this,"接通提示音","callTones");divider(this);preferenceToggle(this,"显示实时字幕","liveCaptions");divider(this);preferenceToggle(this,"允许本机快速插话","bargeIn");addView(caption("通话行为也受你的服务端策略约束。")) }
    sectionTitle("系统集成")
    listRow(body,"地图来源",chatMaps.source.title,"pin"){chatMaps.chooseSource {showAppSettings()}}
    listRow(body,"日历管理","默认保存位置、多份日历及其他已授权设备。","calendar"){navigate("calendar_settings")}
}
fun MainActivity.preferenceToggle(parent:LinearLayout,title:String,key:String) {
    val group=row().apply { minimumHeight=dp(62);setPadding(dp(6),dp(4),dp(6),dp(4)) };group.addView(label(title,16),LinearLayout.LayoutParams(0,-2,1f))
    group.addView(AppSwitch(this).apply {
        contentDescription=title;isChecked=store.enabled(key);showText=false;minimumHeight=dp(48)
        setOnCheckedChangeListener { _,value -> store.preferences.edit().putBoolean(key,value).apply() }
    },LinearLayout.LayoutParams(dp(56),dp(48)));parent.addView(group)
}

private fun MainActivity.personalHeader(summary:org.json.JSONObject?) {
    val identity=row().apply { setPadding(dp(4),dp(12),dp(4),dp(20)) }
    val avatar=label("",27,true).apply {
        setPadding(0,0,0,0);gravity=android.view.Gravity.CENTER
        setTextColor(Palette.accentText);background=rounded(Palette.soft,32)
        importantForAccessibility=View.IMPORTANT_FOR_ACCESSIBILITY_NO
    }
    identity.addView(avatar,LinearLayout.LayoutParams(dp(64),dp(64)).apply {rightMargin=dp(16)})
    val title=label("",23,true).apply {maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END}
    val since=caption("个人空间")
    val info=column().apply {addView(title);addView(since)}
    identity.addView(info,LinearLayout.LayoutParams(0,-2,1f));body.addView(identity)
    fun renderName(raw:String) {
        val name=raw.trim().ifBlank {"栖伴用户"}
        title.text=name
        avatar.text=if(raw.isBlank())"我" else name.substring(0,name.offsetByCodePoints(0,1))
    }
    renderName(settings.optString("user_name"))
    val stats=row().apply {
        background=rounded(Palette.surface,24);gravity=android.view.Gravity.TOP
        setPadding(dp(4),dp(12),dp(4),dp(12));visibility=View.GONE
    }
    body.addView(stats,LinearLayout.LayoutParams(-1,-2))
    fun renderSummary(me:org.json.JSONObject?) {
        if(me!=null && me.has("messages")){
            renderName(me.optString("user_name"))
            val first=runCatching {java.time.Instant.parse(me.optString("first_chat_at")).atZone(java.time.ZoneId.systemDefault()).toLocalDate()}.getOrNull()
            if(first!=null)since.text="初次聊天  ${first.year}年${first.monthValue}月${first.dayOfMonth}日"
            listOf("messages" to "发出消息","memories" to "长期记忆","calls" to "接通电话").forEach {(key,text)->
                val group=column().apply {gravity=android.view.Gravity.CENTER_HORIZONTAL}
                group.addView(label(me.optString(key,"—"),22,true).apply {
                    gravity=android.view.Gravity.CENTER;maxLines=1
                    setAutoSizeTextTypeUniformWithConfiguration(14,22,1,android.util.TypedValue.COMPLEX_UNIT_SP)
                },LinearLayout.LayoutParams(-1,-2))
                group.addView(caption(text).apply {gravity=android.view.Gravity.CENTER})
                stats.addView(group,LinearLayout.LayoutParams(0,-2,1f))
            }
            stats.visibility=View.VISIBLE
        }
    }
    if(summary!=null)renderSummary(summary)
    else if(store.current().token.isNotEmpty())task({ c->runCatching {api.objectValue(c,"/me")}.getOrNull() }) {renderSummary(it)}
}
