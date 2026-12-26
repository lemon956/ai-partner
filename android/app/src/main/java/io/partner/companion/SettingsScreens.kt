package io.partner.companion

import android.content.res.ColorStateList
import android.text.InputType
import android.view.View
import android.widget.*
import java.net.URI

// 连接表单支持完整地址和分开输入的主机端口，重绘表单前先保留用户已填的内容。
fun MainActivity.showConnectionForm(baseAddress:String="") {
    setToolbar(if(baseAddress.isEmpty())"添加服务" else "编辑服务")
    val saved=store.saved(baseAddress)
    val nickname=field(body,"服务名称（选填）",store.services().find {it.base==baseAddress}?.label.orEmpty()).apply {hint="例如 家里的电脑"}
    val uri=runCatching { URI(saved.base) }.getOrNull()
    var mode=if(uri?.scheme=="https")2 else 0
    var hostText=uri?.host.orEmpty();var portText=if(uri?.port!=null&&uri.port>0)uri.port.toString() else if(uri?.scheme=="http")"80" else "8000";var pathText=uri?.path.orEmpty();var httpsText=if(mode==2)saved.base else "https://"
    val modes=listOf("局域网","IP＋端口","HTTPS");val tabs=row();body.addView(tabs,LinearLayout.LayoutParams(-1,-2).apply { topMargin=dp(20);bottomMargin=dp(12) })
    val panel=column();body.addView(panel)
    var host:EditText?=null;var port:EditText?=null;var full:EditText?=null;var prefix:EditText?=null
    fun capture() { if(mode==2)httpsText=full?.text?.toString() ?: httpsText else { hostText=host?.text?.toString() ?: hostText;portText=port?.text?.toString() ?: portText;pathText=prefix?.text?.toString() ?: pathText } }
    fun render() {
        tabs.removeAllViews();panel.removeAllViews()
        modes.forEachIndexed { index,title -> tabs.addView(chip(title,index==mode) { capture();mode=index;render() },LinearLayout.LayoutParams(0,dp(48),1f).apply { rightMargin=dp(8) }) }
        if(mode==2) { full=field(panel,"HTTPS服务地址",httpsText);panel.addView(caption("使用与服务器证书匹配的域名或IP。")) }
        else {
            host=field(panel,if(mode==0)"电脑的局域网IP或主机名" else "后端IP地址",hostText).apply { hint="请输入服务所在主机的地址";inputType=InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI }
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
    val connect=primaryButton(if(saved.base.isBlank())"验证并连接" else "保存服务") {}
    if(saved.base.isNotBlank())body.addView(caption("仅修改名称时，留空令牌即可。修改地址会另存为新服务，需要重新验证。"))
    connect.setOnClickListener {
        runCatching { address() }.onSuccess { base ->
            if(base==saved.base && token.text.isBlank()){
                store.renameService(base,nickname.text.toString())
                navigate("connection")
                return@onSuccess
            }
            val candidate=Connection(base,token.text.toString().trim(),saved.revision)
            connect.isEnabled=false;connect.text="正在连接…";token.isEnabled=false;(0 until tabs.childCount).forEach { tabs.getChildAt(it).isEnabled=false }
            task({ api.objectValue(candidate,"/auth/session","POST",obj("mode" to "device")) },completed={connect.isEnabled=true;connect.text="验证并连接";token.isEnabled=true;(0 until tabs.childCount).forEach { tabs.getChildAt(it).isEnabled=true }}) { result ->
                store.remember(base,result.getString("token"),result.getString("expires_at"),nickname.text.toString())
                token.setText("")
                finishServiceChange()
            }
        }.onFailure { feedback.text=it.message;feedback.setTextColor(Palette.danger) }
    };body.addView(connect)
}

// 客户端偏好只影响当前设备的显示和交互，切换后无需修改后端模型配置。
fun MainActivity.showPreferences() {
    pageVersion++;body.removeAllViews();setToolbar("更多")
    card {
        listRow(this,"记忆",glyph="memory"){navigate("memory")};divider(this)
        listRow(this,"日程",glyph="calendar"){agendaTab="calendar";navigate("agenda")}
    }
    sectionTitle("偏好与权限")
    card {
        listRow(this,"应用设置","外观、聊天显示、地图与日历","more"){navigate("app_settings")};divider(this)
        listRow(this,"通话设置","声纹、插话与字幕","phone"){navigate("call_settings")};divider(this)
        listRow(this,"隐私设置",glyph="person"){navigate("privacy")}
    }
    body.addView(caption("栖伴 · ${BuildConfig.VERSION_NAME}").apply { gravity=android.view.Gravity.CENTER;setPadding(0,dp(16),0,dp(12)) })
}
fun MainActivity.showAppSettings(){
    pageVersion++;body.removeAllViews();setToolbar("应用设置")
    sectionTitle("外观 · 仅本机")
    val choices=row()
    listOf("炭黑" to "charcoal","晴空与草地" to "sky").forEach { (title,id) ->
        val selected=store.skyTheme==(id=="sky")
        val control=chip(title,selected) {
            if(!selected) {
                store.preferences.edit().putString("appearance.theme",id).apply()
                applyAppearance()
            }
        }.apply {
            val sample=rounded(when(id) {
                "sky" -> if(Palette.dark) 0xFF9FCFFB.toInt() else 0xFF2367A6.toInt()
                else -> if(Palette.dark) 0xFFE6E8EC.toInt() else 0xFF222629.toInt()
            },8)
            sample.setBounds(0,0,dp(14),dp(14))
            setCompoundDrawables(sample,null,null,null)
            compoundDrawablePadding=dp(8)
            minimumHeight=dp(48)
        }
        choices.addView(control,LinearLayout.LayoutParams(0,-2,1f))
    }
    body.addView(choices,LinearLayout.LayoutParams(-1,-2))
    if(store.skyTheme)preferenceToggle(body,"云景与草地背景","appearance.scenery",::applyAppearance)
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
fun MainActivity.preferenceToggle(parent:LinearLayout,title:String,key:String,changed:()->Unit={}) {
    val group=row().apply { minimumHeight=dp(62);setPadding(dp(6),dp(4),dp(6),dp(4)) };group.addView(label(title,16),LinearLayout.LayoutParams(0,-2,1f))
    group.addView(AppSwitch(this).apply {
        contentDescription=title;isChecked=store.enabled(key);showText=false;minimumHeight=dp(48)
        setOnCheckedChangeListener { _,value -> store.preferences.edit().putBoolean(key,value).apply();changed() }
    },LinearLayout.LayoutParams(dp(56),dp(48)));parent.addView(group)
}

fun MainActivity.showFeatureStatus() { task({ api.objectValue(it,"/capabilities?platform=native") }) { result ->sheet("当前功能状态") { _ ->val support=NativeActionIntents.support(this@showFeatureStatus);addView(label("本机原生功能",18,true));if(store.preferences.getString("actions.backend","")!=store.current().base)addView(caption("后端尚未提供手机操作协议，请先更新服务。"));NativeActionIntents.permissions.forEach {(name,permission)->addView(label(when(name){"device.create_alarm"->"系统闹钟";"device.start_timer"->"系统倒计时";else->privacy.access(permission).title},16,true));addView(caption(if(!support.optBoolean(name))"当前环境没有可用入口" else if(!privacy.allowed(permission))"隐私设置中已关闭" else "本机提供入口，等待你在聊天中发起操作"))};addView(caption("系统设置共23个入口，包含首页及22个分类。卓易通中的入口是否映射到鸿蒙原生应用需在系统中核对。"));addView(label("模型与后端功能",18,true));val states=result.optJSONObject("statuses");states?.keys()?.forEach { key ->val value=states.optJSONObject(key);addView(label(key,16,true));addView(caption("${value?.optString("state")} · ${value?.optString("reason")}")) } } } }
