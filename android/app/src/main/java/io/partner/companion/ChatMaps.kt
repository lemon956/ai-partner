package io.partner.companion

import android.app.Dialog
import android.content.Intent
import android.text.TextUtils
import android.view.Gravity
import android.view.View
import android.view.WindowInsets
import android.widget.FrameLayout
import android.widget.LinearLayout
import org.json.JSONObject

internal class ChatMaps(private val host:MainActivity) {
    private val lookup=PlaceLookup(host,host.main)
    private var viewer:Dialog?=null
    private var callOwner:Dialog?=null
    internal var tiles:TileStore?=null
    val source:MapSource get()=MapSource.entries.firstOrNull {
        it.name==host.store.preferences.getString("maps.source","")
    }?:MapSource.STREET

    private var scopedStore:MapTileStore?=null
    private var scopedOptions:MapOptions?=null
    private var scopedConnection:Connection?=null

    private fun configured()=MapOptions.from(host.capabilities.optJSONObject("maps"))
    // A changed custom URL may be operated by a different party. Ask for a
    // new selection instead of silently sending tile coordinates there.
    // 根据当前个人服务启用的地图源和本机选择计算实际可用选项。
    private fun activeOptions():MapOptions{
        val opts=configured()
        return if(opts.xyzBase==host.store.preferences.getString("maps.xyzAddress",""))opts
            else opts.copy(xyzBase="")
    }
    private fun tileStore(options:MapOptions):TileStore {
        tiles?.let {return it}
        val connection=host.store.current()
        if(scopedConnection!=connection || scopedOptions!=options) {
            scopedOptions=options;scopedConnection=connection
            scopedStore=MapTileStore(MapTileStore.client(host),options,connection)
        }
        return requireNotNull(scopedStore)
    }
    fun chooseSource(changed:()->Unit){
        val options=configured()
        host.pickMapSource(source,options){selected->
            host.store.preferences.edit().apply {
                putString("maps.source",selected.name)
                if(selected==MapSource.XYZ)putString("maps.xyzAddress",options.xyzBase)
            }.apply()
            changed()
        }
    }
    fun close(){viewer?.dismiss();viewer=null;callOwner=null;lookup.clear()}
    fun closeCall(){if(callOwner!=null)close()}

    // 在消息气泡中创建地点缩略图，点击后复用同一个地点对象打开全屏地图。
    fun thumbnail(parent:LinearLayout,action:JSONObject,scene:Dialog?){
        val place=MapPlace.fromAction(action)
        if(place==null){parent.addView(host.caption("没有可用的位置数据"));return}
        if(!host.privacy.allowed("maps")){
            parent.addView(host.button(place.title+" · 地图已关闭"){
                host.confirm("显示地图","开启后，地图服务将收到可见区域的底图请求。地点名称交给系统解析。"){
                    host.requestPrivacyGrant("maps"){
                        if(scene!=null&&host.callDialog===scene)show(place,scene)
                    }
                }
            }.apply {background=host.ripple(Palette.soft,16);maxLines=2;ellipsize=TextUtils.TruncateAt.END},LinearLayout.LayoutParams(-2,-2))
            return
        }
        val card=host.column().apply {
            background=host.rounded(Palette.surface,16);clipToOutline=true
            foreground=host.ripple(radius=16)
            isClickable=true;isFocusable=true
        }
        val header=host.row().apply {setPadding(host.dp(14),host.dp(10),host.dp(12),host.dp(10))}
        val title=host.label(place.title,16,true).apply {setPadding(0,0,0,0);maxLines=2;ellipsize=TextUtils.TruncateAt.END}
        val detail=host.caption("").apply {setPadding(0,host.dp(2),0,0);maxLines=2;ellipsize=TextUtils.TruncateAt.END}
        header.addView(host.column().apply {addView(title);addView(detail)},LinearLayout.LayoutParams(0,-2,1f).apply {rightMargin=host.dp(8)})
        header.addView(host.icon("expand",Palette.muted,18))
        card.addView(header)
        var target=place
        fun bind(value:MapPlace){
            target=value;detail.text=value.detail
            detail.visibility=if(value.detail.isBlank())View.GONE else View.VISIBLE
            card.contentDescription="查看全屏地图，${value.title}，${value.detail}"
        }
        bind(place)
        val panel=MapPanel(place,false){bind(it)}
        card.addView(panel.frame,LinearLayout.LayoutParams(-1,host.dp(118)))
        card.addView(panel.attribution,LinearLayout.LayoutParams(-1,-2))
        card.setOnClickListener {show(target,scene)}
        val width=if(scene!=null && host.resources.configuration.screenWidthDp<340)-1 else minOf(host.messageWidth(),host.dp(288))
        parent.addView(card,LinearLayout.LayoutParams(width,-2).apply {topMargin=host.dp(8)})
    }

    private inner class MapPanel(val original:MapPlace,val full:Boolean,private val bind:(MapPlace)->Unit) {
        val frame=FrameLayout(host)
        private var options=activeOptions()
        val attribution=host.label("",11).apply {
            mapCredits(host,source,options)
            setTextColor(Palette.muted);gravity=Gravity.END
            setPadding(host.dp(8),host.dp(3),host.dp(10),host.dp(4))
        }
        val map=PlaceMapView(host,full,tileStore(options),source,::status,options)
        private val notice=host.label("",13).apply {
            visibility=View.GONE
            gravity=Gravity.CENTER;setTextColor(Palette.ink);background=host.rounded(Palette.surface,14)
            setPadding(host.dp(12),host.dp(6),host.dp(12),host.dp(6))
            accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE
        }
        init {
            frame.addView(map,FrameLayout.LayoutParams(-1,-1))
            frame.addView(notice,FrameLayout.LayoutParams(-2,-2,Gravity.CENTER).apply {setMargins(host.dp(8),0,host.dp(8),0)})
            if(original.point==null){
                status("正在查找地点…",false)
                map.onVisible=::resolve
            }else map.display(original)
        }
        // 将工具得到的位置整理成可展示的地点，异步地名查询完成后刷新对应条目。
        private fun resolve(){
            status("正在查找地点…",false)
            lookup.resolve(original) found@{place->
                if(!map.isAttachedToWindow || !host.privacy.allowed("maps"))return@found
                if(place==null)status(if(full)"未找到地点" else "未找到地点，点开用地图应用搜索",true)
                else {status("",false);bind(place);map.display(place)}
            }
        }
        private fun status(text:String,failed:Boolean){
            val retry=full&&failed
            val choose=retry && !options.available(map.source)
            notice.text=when {
                !retry || choose->text
                text=="底图加载失败" && map.source.serverStyle.isNotEmpty()->"天地图加载失败 · 重试\n请检查后端网络、密钥和配额"
                text=="底图加载失败"->"$text · 重试\n也可在右上角切换图源"
                else->"$text · 重试"
            }
            notice.visibility=if(text.isEmpty())View.GONE else View.VISIBLE
            notice.minHeight=if(retry)host.dp(48) else 0
            notice.setOnClickListener(if(retry)View.OnClickListener {
                if(choose)chooseSource {switch()}
                else if(map.camera==null)resolve() else {status("",false);map.retry()}
            }else null)
            notice.isClickable=retry;notice.isFocusable=retry
        }
        fun switch(){
            options=activeOptions()
            attribution.mapCredits(host,source,options)
            if(map.camera!=null || map.onVisible!=null)status("",false)
            map.changeSource(source,options,tileStore(options))
        }
    }

    fun show(original:MapPlace,scene:Dialog?=null):Boolean {
        if(!host.foreground || !host.privacy.allowed("maps") || (scene!=null&&host.callDialog!==scene))return false
        viewer?.dismiss()
        val dialog=Dialog(host,if(Palette.dark)android.R.style.Theme_Material_NoActionBar else android.R.style.Theme_Material_Light_NoActionBar)
        val content=host.column().apply {
            setBackgroundColor(Palette.surface)
            setOnApplyWindowInsetsListener {v,i->
                val b=i.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
                v.setPadding(b.left,b.top,b.right,b.bottom);i
            }
        }
        var target=original
        val title=host.label(original.title,17,true).apply {maxLines=2;ellipsize=TextUtils.TruncateAt.END}
        val subtitle=host.caption("").apply {maxLines=2;ellipsize=TextUtils.TruncateAt.END;setPadding(0,0,0,host.dp(4))}
        fun describe(place:MapPlace){
            target=place
            subtitle.text=place.detail.ifBlank {place.point?.coords?.replace(",",", ").orEmpty()}
            subtitle.visibility=if(subtitle.text.isBlank())View.GONE else View.VISIBLE
        }
        describe(original)
        val panel=MapPanel(original,true,::describe)
        val top=host.row().apply {setPadding(host.dp(4),host.dp(6),host.dp(4),host.dp(6))}
        top.addView(host.iconButton("back","返回对话"){dialog.dismiss()})
        val info=host.column().apply {
            addView(title);addView(subtitle)
            isFocusable=true;minimumHeight=host.dp(48);gravity=Gravity.CENTER_VERTICAL
            setOnClickListener { host.alert("地点详情",listOfNotNull(target.title,target.detail,target.point?.coords,panel.attribution.text.toString()).filter {it.isNotBlank()}.joinToString("\n")) }
        }
        top.addView(info,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=host.dp(4);rightMargin=host.dp(4)})
        val layers=host.iconButton("layers","切换地图来源"){chooseSource {panel.switch()}}
        top.addView(layers);content.addView(top)
        content.addView(panel.frame,LinearLayout.LayoutParams(-1,0,1f))
        content.addView(panel.attribution)
        val actions=host.row().apply {setPadding(host.dp(6),host.dp(6),host.dp(12),host.dp(12))}
        actions.addView(host.iconButton("focus","回到标记位置",Palette.inset){panel.map.recenter()})
        actions.addView(host.iconButton("minus","缩小地图",Palette.inset){panel.map.zoom(-1.0)})
        actions.addView(host.iconButton("plus","放大地图",Palette.inset){panel.map.zoom(1.0)})
        actions.addView(View(host),LinearLayout.LayoutParams(0,1,1f))
        val handoff=host.button("地图应用"){openApp(target,scene,dialog)}.apply {
            background=host.ripple(Palette.accent,24);setTextColor(Palette.onAccent)
            contentDescription=if(scene==null)"使用手机地图应用打开" else "结束通话并使用手机地图应用打开"
            setPadding(host.dp(14),0,host.dp(14),0)
            setCompoundDrawables(Glyph("direction",Palette.onAccent).apply {setBounds(0,0,host.dp(18),host.dp(18))},null,null,null)
            compoundDrawablePadding=host.dp(6)
            if(host.resources.configuration.fontScale>1.25f || host.resources.configuration.screenWidthDp<320){
                setCompoundDrawables(null,null,null,null)
                setPadding(host.dp(10),0,host.dp(10),0)
                if(host.resources.configuration.fontScale>1.7f || host.resources.configuration.screenWidthDp<310)text="打开"
            }
        }
        actions.addView(handoff,LinearLayout.LayoutParams(-2,-2).apply {leftMargin=host.dp(4)})
        content.addView(actions)
        dialog.setContentView(content)
        dialog.setOnDismissListener {
            if(viewer===dialog){
                viewer=null;callOwner=null
                if(host.foreground && host.page=="chat" && !host.isDestroyed)host.renderMessages()
            }
        }
        dialog.show();dialog.window?.setLayout(-1,-1)
        viewer=dialog;callOwner=scene
        return dialog.isShowing
    }

    // 用户选择跳转后交给已安装的地图应用，地图坐标和地点名称分别编码。
    private fun openApp(place:MapPlace,scene:Dialog?,dialog:Dialog) {
        if(!host.privacy.allowed("maps"))return
        val options=MapApps.choices(host.packageManager,place)
        fun launch(intent:Intent) {
            if(!host.foreground || !dialog.isShowing || !host.privacy.allowed("maps"))return
            try {
                host.startActivity(intent)
                if(scene!=null && host.callDialog===scene)host.stopCall()
            }catch(_:Exception){
                host.alert("无法打开地图应用","本机没有可用的地图入口，或卓易通未提供跨系统跳转。可继续在栖伴内查看地图。")
            }
        }
        fun pick(){
            when(options.size){
                0->launch(MapApps.geo(place)) // Some compatibility layers hide their registered handlers.
                1->launch(options.single().second)
                else->host.choose("用地图应用打开",options.map {it.first}){launch(options[it].second)}
            }
        }
        if(scene!=null)host.confirm("打开地图应用","切换到地图应用会结束本次通话。",::pick) else pick()
    }
}

internal val mapPermissions=setOf("maps","location")

// A single inline row, with independent touch targets for approval and dismissal.
// 授权入口只属于发起本次请求的气泡，处理完成后按真实动作状态更新。
internal fun MainActivity.mapApproval(parent:LinearLayout,title:String,summary:String,expires:java.time.Instant,
                                     waiting:Boolean,inCall:Boolean,accept:()->Unit,dismiss:()->Unit){
    val duration=runCatching {expires.toEpochMilli()-System.currentTimeMillis()}.getOrDefault(0)
    if(duration<=0)return
    val line=row().apply {
        contentDescription="位置请求"
        setPadding(dp(10),0,0,0)
        background=rounded(if(inCall)Palette.callSurface else Palette.inset,16)
    }
    val color=if(inCall)Palette.callInk else Palette.accentText
    line.addView(icon("pin",color,17))
    val text=caption(summary).apply {
        setTextColor(if(inCall)Palette.callInk else Palette.ink)
        setPadding(0,dp(6),0,dp(6))
    }
    line.addView(text,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=dp(8);rightMargin=dp(8)})
    val approve=button(title,accept).apply {
        setTextColor(color);setPadding(dp(6),0,dp(6),0);isEnabled=!waiting
        maxWidth=dp(104);contentDescription="$title，$summary"
    }
    line.addView(approve,LinearLayout.LayoutParams(-2,-2))
    if(!waiting)line.addView(iconButton("close","取消位置请求",tint=color,action=dismiss),
        LinearLayout.LayoutParams(dp(48),dp(48)).apply {leftMargin=dp(8)})
    // Long addresses remain inspectable before consenting, without an unbounded row.
    if(summary.length>24 || resources.configuration.fontScale>1.3f){
        text.maxLines=2;text.ellipsize=TextUtils.TruncateAt.END;text.minimumHeight=dp(48)
        text.gravity=Gravity.CENTER_VERTICAL
        text.setOnClickListener {alert("位置请求",summary)}
        text.contentDescription="查看位置请求全文，$summary"
    }
    val width=if(inCall && resources.configuration.screenWidthDp<408)-1 else minOf(messageWidth(),dp(356))
    parent.addView(line,LinearLayout.LayoutParams(width,-2).apply {topMargin=dp(8)})
    val expire=Runnable {line.visibility=View.GONE}
    line.addOnAttachStateChangeListener(object:View.OnAttachStateChangeListener {
        override fun onViewAttachedToWindow(v:View){v.postDelayed(expire,(expires.toEpochMilli()-System.currentTimeMillis()).coerceIn(0,120_000))}
        override fun onViewDetachedFromWindow(v:View){v.removeCallbacks(expire)}
    })
    if(line.isAttachedToWindow)line.postDelayed(expire,duration.coerceAtMost(120_000))
}

internal fun MainActivity.renderMapPermissions(parent:LinearLayout,source:String,covered:List<String>){
    for(id in mapPermissions){
        val p=permissionRequests[id]?:continue
        if(id in covered || p.optString("source_message_id")!=source || p.optString("conversation_id")!=selected)continue
        val expiry=runCatching {java.time.Instant.parse(p.getString("expires_at"))}.getOrNull()?:continue
        val key="privacy.dismissed.$id"
        if(store.preferences.getString(key,null)==source)continue
        val allowed=privacy.allowed(id)
        val title=if(allowed)"继续" else if(id=="location")"授权定位" else "允许地图"
        val summary=if(id=="location")"本次对话需要位置权限" else "允许查看地点地图"
        mapApproval(parent,title,summary,expiry,false,false,{
            if(!privacy.allowed(id))requestPrivacyGrant(id)
            else if(!sending){
                permissionRequests.remove(id)
                sendMessage("chat",overrideText="权限已允许，请继续刚才的请求。")
            }
        }){
            store.preferences.edit().putString(key,source).apply()
            permissionRequests.remove(id);renderMessages()
        }
    }
}
