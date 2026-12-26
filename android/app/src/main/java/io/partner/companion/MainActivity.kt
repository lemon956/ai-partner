package io.partner.companion

import android.Manifest
import android.app.Activity
import android.app.AlertDialog
import android.app.Dialog
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.*
import okhttp3.Call
import org.json.JSONObject
import java.util.concurrent.Executors

// 原生应用入口负责协调页面、会话与系统回调。各页面通过 MainActivity 扩展函数复用当前连接和视图状态。
class MainActivity : Activity() {
    val api = ApiClient()
    lateinit var store: SessionStore
    val io = Executors.newFixedThreadPool(6)
    val main = Handler(Looper.getMainLooper())
    lateinit var body: LinearLayout
    lateinit var scroll: ScrollView
    lateinit var root: LinearLayout
    lateinit var topBar:LinearLayout
    lateinit var composerDock:LinearLayout
    var chatScrollY=0
    var followChat=true
    val chatOperations = ChatOperations(this)
    var chatLoadVersion=0L
    var latestButton:Button?=null
    var wideLayout=false
    var historyDialog:Dialog?=null
    var imageMode=false
    var voiceInputMode=false
    var pendingVoice:JSONObject?=null
    var sendingVoice=false
    var preserveDraftForTurn=false
    val expandedTranscripts=mutableSetOf<String>()
    var serviceEditorBase=""
    var page = "connection"
    var pageVersion = 0
    var selected = ""
 var companionID="default"
 var activeCompanionName=""
 val companions=mutableListOf<JSONObject>()
 var restoreRecentChat=true
 val companionDrafts=mutableMapOf<String,JSONObject>()
    var draft = ""
    val images = mutableListOf<JSONObject>()
    val pendingFiles = mutableListOf<JSONObject>()
    val messages = mutableListOf<JSONObject>()
    val toolEvents = mutableListOf<JSONObject>()
    val messageTexts = mutableMapOf<String,TextView>()
    var settings = JSONObject()
    var userAvatar=""
    var capabilities = JSONObject()
    var stream: Call? = null
    var sending = false
    @Volatile var chatGeneration = 0L
    var assistant = ""
    var composer: EditText? = null
    var messageList: LinearLayout? = null
    var voiceprintCalibrationCancel:(()->Unit)?=null
    var callConnecting=false
    var call: VoiceSession? = null
    var callDialog: Dialog? = null
    var portraitPreview:CallPortrait?=null
    var callCleanup:(()->Unit)?=null
    lateinit var nativeActions: NativeDeviceActions
    internal val chatMaps by lazy {ChatMaps(this)}
    lateinit var shareInbox:ShareInbox
    lateinit var media: NativeMedia
    lateinit var calendar: CalendarSync
    lateinit var notices: NoticePoller
    var agendaTab="calendar"
    var privacyReturnDestination="preferences"
    val openSheets=mutableSetOf<MotionSheet>()
    val privacyRows=mutableMapOf<String,PrivacyRowBinding>()
    var refreshingPrivacyRows=false
    val privacy by lazy {DevicePrivacy(this)}
 var permissionCallback:(()->Unit)?=null
 var permissionID:String?=null
 var promptedTurn:String=""
 var privacySystemPromptPending=false
 var pendingPrivacyAction:(()->Unit)?=null
 val permissionRequests=linkedMapOf<String,JSONObject>()
 val permissionActions=mutableMapOf<String,()->Unit>()
    var foreground = false

    // 恢复本机偏好和会话，处理普通启动或其他应用发来的分享，避免在页面准备好之前操作控件。
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        wideLayout=resources.configuration.screenWidthDp>=600
        store = SessionStore(this)
        Palette.configure(resources.configuration,store.skyTheme)
        media = NativeMedia(this)
        nativeActions=NativeDeviceActions(this)
        shareInbox=ShareInbox(this)
        calendar = CalendarSync(this, store, api) {main.post {if(foreground){call?.refreshContext();if(page=="agenda"&&agendaTab=="calendar")showAgenda("calendar");if(page=="calendar_settings"){body.removeAllViews();showCalendarSettings()}}}}
        notices = NoticePoller(this, store, api)
        LegacyReminderCleanup.run(this,store.preferences)
        selected = state?.getString("conversation") ?: if(intent.getStringExtra("server")==null || intent.getStringExtra("server")==store.current().base) intent.getStringExtra("conversation").orEmpty() else ""
        draft = state?.getString("draft") ?: ""
        companionID=state?.getString("companion_id")?:"default"
        activeCompanionName=state?.getString("companion_name").orEmpty()
        privacyReturnDestination=state?.getString("privacy_return")?:"preferences"
        agendaTab=state?.getString("agenda_tab")?:"calendar"
        restoreRecentChat=state==null&&selected.isBlank()
        if(restoreRecentChat)RecentChat.read(this)?.let {selected=it.optString("conversation_id");companionID=it.optString("companion_id","default");activeCompanionName=it.optString("name")}
        NativeDraftStore.restore(this,state!=null||selected.isNotBlank())
        buildScaffold()
        onBackInvokedDispatcher.registerOnBackInvokedCallback(android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT) {handleBackNavigation()}
        navigate(state?.getString("page") ?: "chat")
        shareInbox.launchHandled=state?.getBoolean("share_handled")?:false
        if(ShareInbox.accepts(intent)&&!shareInbox.launchHandled)main.post {handleIncomingShare(intent)}
    }
    fun applyAppearance() {
        val position=scroll.scrollY
        Palette.configure(resources.configuration,store.skyTheme)
        buildScaffold()
        navigate("app_settings")
        scroll.post { if(page=="app_settings")scroll.scrollTo(0,position) }
    }
    // 页面共用工具栏、滚动容器和输入区，切换内容时按当前页面更新可见性和布局。
    private fun buildScaffold() {
        root = column().apply { setBackgroundColor(Palette.canvas) }
        if(store.showScenery)root.background=Scenery(this,false)
        root.setOnApplyWindowInsetsListener { view,insets ->
            val bars=insets.getInsets(android.view.WindowInsets.Type.systemBars() or android.view.WindowInsets.Type.ime())
            view.setPadding(bars.left,bars.top,bars.right,bars.bottom);insets
        }
        setContentView(root)
        topBar=row().apply { minimumHeight=dp(64);setPadding(dp(12),dp(6),dp(12),dp(6));contentDescription="页面工具栏" }
        root.addView(topBar,LinearLayout.LayoutParams(-1,-2))
        scroll = ChatViewport(this).apply { isFillViewport = true;isVerticalScrollBarEnabled=false;overScrollMode=View.OVER_SCROLL_IF_CONTENT_SCROLLS }
        body = column().apply { setPadding(dp(pageInset()),dp(8),dp(pageInset()),dp(20)) }
        scroll.addView(body)
        root.addView(scroll, LinearLayout.LayoutParams(-1,0,1f))
        composerDock=column().apply { setPadding(dp(if(wideLayout)pageInset() else 16),dp(8),dp(if(wideLayout)pageInset() else 16),dp(10));contentDescription="聊天输入区" }
        root.addView(composerDock,LinearLayout.LayoutParams(-1,-2))
        val appearances=android.view.WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS or android.view.WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS
        window.insetsController?.setSystemBarsAppearance(if(Palette.dark)0 else appearances,appearances)
        (scroll as ChatViewport).bind()
    }
    override fun onConfigurationChanged(config:android.content.res.Configuration) {
        super.onConfigurationChanged(config)
        val position=scroll.scrollY
        draft=composer?.text?.toString() ?: draft
        composer=null;latestButton=null
        Palette.configure(config,store.skyTheme);wideLayout=config.screenWidthDp>=600
        buildScaffold();navigate(page)
        if(page=="chat"&&!followChat)scroll.post {scroll.scrollTo(0,position)}
    }
    override fun onSaveInstanceState(out: Bundle) {
        NativeDraftStore.save(this);out.putBoolean("share_handled",shareInbox.launchHandled&&!shareInbox.receiving);out.putString("privacy_return",privacyReturnDestination);out.putString("agenda_tab",agendaTab);out.putString("companion_id",companionID);out.putString("companion_name",activeCompanionName);out.putString("conversation",selected); out.putString("draft",composer?.text?.toString() ?: draft); out.putString("page",page)
        super.onSaveInstanceState(out)
    }
    // 应用已在运行时，后续分享可能直接交给现有 Activity，需走与首次启动相同的接收流程。
    override fun onNewIntent(intent:Intent) { super.onNewIntent(intent);chatMaps.close();setIntent(intent);if(ShareInbox.accepts(intent)){handleIncomingShare(intent);return};val server=intent.getStringExtra("server");if(server!=null&&server!=store.current().base) { toast("此通知来自另一个后端，请先切换对应连接。");return };val id=intent.getStringExtra("conversation").orEmpty();if(id.isNotBlank())openConversation(id) else { navigate("agenda");showAgenda("notifications") } }
    private fun handleIncomingShare(value:Intent){if(callDialog!=null)stopCall();if(page!="chat")navigate("chat");shareInbox.receive(value)}
    override fun onResume() { super.onResume(); foreground=true; refreshPrivacyOnResume();nativeActions.resume();shareInbox.resume();if(privacy.allowed("calendar"))calendar.start(); notices.start();if(store.current().token.isNotEmpty())BackgroundSync.schedule(this);if(page=="chat" && selected.isNotEmpty() && !sending)loadMessages();if(page=="agenda")showAgenda(agendaTab);if(page=="calendar_settings"){body.removeAllViews();showCalendarSettings()} }
    // 进入后台时停止只服务于当前可见界面的工作，避免后台回调继续改动过期视图。
    override fun onStop() {
        chatOperations.stop()
        portraitPreview?.close();portraitPreview=null
        voiceprintCalibrationCancel?.invoke();NativeDraftStore.save(this);nativeActions.cancelLocation();foreground=false;openSheets.toList().forEach {it.dismiss()};AppMotion.reset(scroll);stopCall(); media.stopAll(); calendar.stop(); notices.stop(); stopGeneration()
        historyDialog?.dismiss();super.onStop()
    }
    override fun onDestroy() { chatMaps.close();main.removeCallbacksAndMessages(null); api.cancelAll(); calendar.close();notices.close();io.shutdown(); super.onDestroy() }
    // 系统文件选择、拍照和联系人选择都可能从外部页面返回，按请求来源分派到原处理模块。
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode,resultCode,data)
        if(!nativeActions.result(requestCode,resultCode,data))media.result(requestCode,resultCode,data)
    }
    override fun onRequestPermissionsResult(code:Int, permissions:Array<out String>, results:IntArray) {
        super.onRequestPermissionsResult(code,permissions,results)
        if(code==80){privacySystemPromptPending=false;finishPrivacyGrant()}
    }
    fun permission(names:Array<String>,action:()->Unit) {
        val id=DevicePrivacy.fromPermissions(names)?:return
        requirePrivacyAccess(id,"此操作需要允许访问${privacy.access(id).title}。",action)
    }
    // 切换页面时同步管理页面版本和资源生命周期。异步结果返回后需复核版本再更新界面。
    fun navigate(destination:String) {
        if(destination!="chat")chatMaps.close()
        if(destination!="call_settings")voiceprintCalibrationCancel?.invoke()
        val previous=page
        if(page=="privacy"&&destination!="privacy")privacyRows.clear()
        if(destination=="privacy"&&page!="privacy"&&foreground)privacyReturnDestination=if(page in listOf("chat","agenda","calendar_settings","calendar_devices","app_settings","preferences","profile"))page else "preferences"
        historyDialog?.dismiss()
        if(page=="chat") { NativeDraftStore.save(this);draft=composer?.text?.toString() ?: draft;chatScrollY=scroll.scrollY }
        if(destination!="chat") { stopCall(); media.cancelRecording() }
        scroll.background=null
        chatOperations.stop();page=destination; pageVersion++; composer=null; messageList=null; body.removeAllViews();body.gravity=Gravity.TOP;body.setPadding(dp(pageInset()),dp(8),dp(pageInset()),dp(20))
        composerDock.removeAllViews();composerDock.visibility=if(page=="chat")View.VISIBLE else View.GONE
        if(destination!="chat")getSystemService(android.view.inputmethod.InputMethodManager::class.java).hideSoftInputFromWindow(root.windowToken,0)
        updateChrome()
        when(destination) { "chat"->{ showChat();if(!store.enabled("autoScroll"))scroll.post { scroll.scrollTo(0,chatScrollY) } }; "memory"->showMemories(); "agenda"->showAgenda(agendaTab); "usage"->showUsage(); "preferences"->showPreferences();"profile"->showProfile();"app_settings"->showAppSettings(); "share_target"->shareInbox.showTargets();"call_settings"->showCallSettings();"privacy"->showPrivacySettings();"calendar_settings"->showCalendarSettings();"calendar_devices"->showOtherCalendarDevices();"service_editor"->showConnectionForm(serviceEditorBase);else->showConnection() }
        if(foreground&&previous!=destination)AppMotion.page(scroll,forward=!(destination=="chat"||destination=="preferences"&&previous!="chat"||previous=="calendar_devices"&&destination=="calendar_settings"||previous in listOf("privacy","calendar_settings","app_settings","connection","usage")&&destination !in listOf("privacy","calendar_devices")),secondary=previous in secondaryPages||destination in secondaryPages)
    }
    private val secondaryPages=setOf("service_editor","profile","preferences","memory","agenda","connection","usage","privacy","app_settings","calendar_settings","calendar_devices","share_target","call_settings")
    // 统一处理返回动作，先退出当前层级再考虑离开应用，和系统返回键保持一致。
    fun handleBackNavigation(){
        when {page=="share_target"->navigate("chat");page=="call_settings"->navigate("preferences");page=="calendar_devices"->navigate("calendar_settings");page=="calendar_settings"->navigate("app_settings");page=="app_settings"->navigate("preferences");page=="privacy"->navigate(privacyReturnDestination);page=="service_editor"->navigate("connection");page=="connection"||page=="usage"->navigate("profile");page=="agenda"&&agendaTab=="life"->showAgenda("calendar");page=="memory"||page=="agenda"->navigate("preferences");page!="chat"->navigate("chat");else->finish()}
    }
    fun <T> task(work:(Connection)->T, completed:(()->Unit)?=null, success:(T)->Unit = {}) {
        val c=store.current(); val version=pageVersion
        io.execute {
            try { val result=work(c); main.post { if(!isDestroyed && pageVersion==version && store.current().revision==c.revision) try { success(result) } catch(e:Exception) { alert("操作未完成",friendly(e)) } finally { completed?.invoke() } } }
            catch(e:Exception) { main.post { if(!isDestroyed && pageVersion==version && store.current().revision==c.revision) { completed?.invoke();alert("操作未完成",friendly(e)) } } }
        }
    }
    fun friendly(error:Exception):String = when(error) {
        is ApiException -> error.message ?: "请求失败"
        is javax.net.ssl.SSLException -> "HTTPS证书验证失败，请检查服务域名、证书及有效期。"
        is java.net.SocketTimeoutException -> "连接超时，请检查后端和网络。"
        is java.net.ConnectException -> "无法连接服务，请检查IP、端口和防火墙。"
        else -> error.message?.take(500) ?: "操作未完成，请重试。"
    }
    fun stopGeneration() { chatGeneration++;stream?.cancel(); stream=null; sending=false;preserveDraftForTurn=false;sendingVoice=false }
    fun openConversation(id:String) { stopGeneration();stopCall();media.stopAll();pendingVoice=null;permissionRequests.clear();permissionActions.clear();selected=id;draft="";images.clear();pendingFiles.clear();messages.clear();toolEvents.clear();composer=null;navigate("chat") }
    fun stopCall() { chatMaps.closeCall();callConnecting=false;val dialog=callDialog;callDialog=null;call?.stop();call=null;callCleanup?.invoke();callCleanup=null;dialog?.setOnDismissListener(null);dialog?.dismiss() }
    fun confirm(title:String, text:String, action:()->Unit) { AlertDialog.Builder(this).setTitle(title).setMessage(text).setNegativeButton("取消",null).setPositiveButton("确定") { _,_->action() }.show() }
    fun alert(title:String,text:String) { if(!isDestroyed) AlertDialog.Builder(this).setTitle(title).setMessage(text).setPositiveButton("知道了",null).show() }
    fun toast(text:String) = Toast.makeText(this,text,Toast.LENGTH_SHORT).show()
    fun pageInset():Int = if(wideLayout)maxOf(UiSpace.section,(resources.configuration.screenWidthDp-760)/2) else UiSpace.page
    fun messageWidth():Int = dp((resources.configuration.screenWidthDp-2*pageInset()).coerceAtLeast(200))
    fun dp(value:Int) = (value*resources.displayMetrics.density).toInt()
    fun column() = LinearLayout(this).apply { orientation=LinearLayout.VERTICAL }
    fun row() = LinearLayout(this).apply { orientation=LinearLayout.HORIZONTAL; gravity=Gravity.CENTER_VERTICAL }
    fun label(text:String,size:Int=16,bold:Boolean=false) = TextView(this).apply { this.text=text;textSize=size.toFloat();setTextColor(Palette.ink);setPadding(0,dp(4),0,dp(4));setTextIsSelectable(false);setLineSpacing(dp(if(size>=16)4 else 2).toFloat(),1f);if(bold)typeface=Typeface.create("sans-serif-medium",Typeface.NORMAL) }
    fun button(text:String,action:()->Unit) = Button(this).apply { this.text=text;isAllCaps=false;textSize=14f;minHeight=dp(48);minWidth=dp(64);minimumWidth=dp(64);setTextColor(Palette.accentText);background=ripple();stateListAnimator=null;setPadding(dp(16),0,dp(16),0);layoutParams=LinearLayout.LayoutParams(-2,dp(48));AppMotion.press(this);setOnClickListener { try { action() } catch(e:Exception) { alert("操作未完成",friendly(e)) } } }
    fun input(hint:String,text:String="",multiline:Boolean=false) = EditText(this).apply { this.hint=hint;setText(text);textSize=16f;setTextColor(Palette.ink);setHintTextColor(Palette.muted);setPadding(dp(16),dp(13),dp(16),dp(13));background=rounded(Palette.inset,16);if(multiline) { minLines=3;maxLines=8;gravity=Gravity.TOP;inputType=android.text.InputType.TYPE_CLASS_TEXT or android.text.InputType.TYPE_TEXT_FLAG_MULTI_LINE } else isSingleLine=true }
    fun shape(color:Int) = rounded(color,24)
    fun card(parent:LinearLayout=body,build:LinearLayout.()->Unit):LinearLayout = column().apply { background=rounded(Palette.surface,20);setPadding(dp(18),dp(16),dp(18),dp(16));parent.addView(this,LinearLayout.LayoutParams(-1,-2).apply { topMargin=dp(8);bottomMargin=dp(16) });build() }
    fun field(parent:LinearLayout,title:String,value:String="",multiline:Boolean=false):EditText { parent.addView(label(title,13)); return input(title,value,multiline).also { parent.addView(it,LinearLayout.LayoutParams(-1,-2)) } }
    fun form(title:String,build:LinearLayout.()->Unit):AlertDialog { val content=column().apply { setPadding(dp(22),dp(8),dp(22),dp(18));build() };return AlertDialog.Builder(this).setTitle(title).setView(ScrollView(this).apply { addView(content) }).setNegativeButton("关闭",null).create().apply { setOnShowListener { window?.setBackgroundDrawable(rounded(Palette.surface,28));getButton(AlertDialog.BUTTON_NEGATIVE)?.setTextColor(Palette.accent) } } }
    fun choose(title:String,items:List<String>,selected:(Int)->Unit) { AlertDialog.Builder(this).setTitle(title).setItems(items.toTypedArray()) { _,i->selected(i) }.setNegativeButton("取消",null).show() }
    fun needConnection():Boolean { if(store.current().token.isNotEmpty())return false;emptyState("连接你的个人空间","连接后，记忆与日程会在这里与你相伴。",actionTitle="连接服务") { navigate("connection") };return true }

    // 工具栏在聊天和子页面间复用，重建时同步更新标题、返回入口和可用操作。
    fun setToolbar(title:String,actions:List<Pair<String,Pair<String,()->Unit>>> = emptyList()) {
        topBar.removeAllViews()
        if(page in secondaryPages) {
            val target=when(page) {
                "calendar_settings" -> "应用设置"
                "calendar_devices" -> "日历管理"
                "privacy" -> when(privacyReturnDestination) {
                    "chat" -> "聊天"
                    "calendar_settings" -> "日历管理"
                    "calendar_devices" -> "已授权设备"
                    "agenda" -> "日程"
                    "profile" -> "个人主页"
                    "app_settings" -> "应用设置"
                    else -> "更多"
                }
                "agenda" -> if(agendaTab=="life") "日程" else "更多"
                "service_editor" -> "个人服务"
                "connection","usage" -> "个人主页"
                "profile","preferences","share_target" -> "聊天"
                else -> "更多"
            }
            topBar.addView(iconButton("back","返回$target"){handleBackNavigation()})
        }
        topBar.addView(label(title,if(page=="chat")19 else 23,true).apply { setPadding(dp(8),0,0,0);maxLines=1;ellipsize=android.text.TextUtils.TruncateAt.END },LinearLayout.LayoutParams(0,-2,1f))
        actions.forEach { (glyph,value) -> topBar.addView(iconButton(glyph,value.first,action=value.second),LinearLayout.LayoutParams(dp(48),dp(48)).apply {leftMargin=dp(8)}) }
    }
    fun updateChrome() {
        topBar.removeAllViews()
        if(page=="chat") {
            topBar.addView(iconButton("menu","打开侧边栏") { showHistoryDrawer() })
            val identity=column();identity.addView(label(companionDisplayName(),22,true).apply {maxLines=1;ellipsize=android.text.TextUtils.TruncateAt.END});if(sending)identity.addView(caption("对方正在输入中…").apply {contentDescription="对方正在输入中";textSize=12f;setPadding(0,0,0,0)});topBar.addView(identity,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=dp(8);rightMargin=dp(8)})
            topBar.addView(iconButton("phone","实时语音通话",
                if(Palette.dark||Palette.sky) Palette.soft else Color.TRANSPARENT,
                if(Palette.dark||Palette.sky) Palette.accentText else Palette.accent
            ) { startVoiceCall() }.apply { isEnabled=!sending&&!callConnecting;alpha=if(sending||callConnecting).4f else 1f })
        } else setToolbar(when(page){"memory"->"我们的记忆";"agenda"->"日程";"preferences"->"更多";"profile"->"个人主页";"connection"->"连接服务";"privacy"->"隐私设置";"app_settings"->"应用设置";"calendar_settings"->"日历管理";"calendar_devices"->"其他已授权设备";"share_target"->"发送给机器人";"call_settings"->"通话设置";else->"用量与费用"})
    }
}
