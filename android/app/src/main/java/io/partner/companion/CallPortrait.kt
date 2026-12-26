package io.partner.companion

import android.animation.ValueAnimator
import android.app.Dialog
import android.app.ActivityManager
import android.os.Build
import android.graphics.Color
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.webkit.*
import android.widget.*
import io.partner.companion.audio.PartnerPCMPlayback
import java.io.File

// 根据渲染器确认的模型范围提供景别，只显示当前形象可以实际展示的选项。
internal fun portraitChoices(scope:String):List<Pair<String,String>> {
    if(scope!="bust" && scope!="whole")return emptyList()
    return buildList {
        add("auto" to "智能镜头")
        add("close" to "固定 · 特写")
        add("near" to "固定 · 近景")
        add("bust" to "固定 · 半身")
        if(scope=="whole")add("whole" to "固定 · 全身")
        add("manual" to "手动镜头")
    }
}

private const val ORIGIN = "https://portrait.invalid"
// 宿主负责下载与缓存，形象 WebView 只读取允许的本地资源。
// The host synchronizes a cache. The rendering WebView has no network access.
class CallPortrait(private val host:MainActivity,private val cameraChanged:(String?)->Unit={}) {
    private val settings=host.store.preferences
    private val connection=host.store.current()
    private val cache=PortraitCache(host.noBackupFilesDir,settings,connection.base,host.companionID)
    private val key=cache.key
    private val model=cache.model
    private var mode=cache.mode
    private var shot="auto"
    private var scope="off"
    val viewScope:String get()=when {
        scope=="off" || mode=="off" -> "off"
        scope=="head" -> "head"
        shot!="auto" || !ValueAnimator.areAnimatorsEnabled() -> "locked"
        else -> scope
    }
    private fun report(value:String){
        scope=value
        cameraChanged(portraitChoices(scope).find { it.first==shot }?.second)
        host.call?.setPortrait(viewScope)
    }
    private var rotation=settings.getInt("$key-angle",0)
    private var zoom=settings.getFloat("$key-zoom",1f)
    private var phase="ready"
    private var web:WebView?=null
    private var target:FrameLayout?=null
    private var fallback:View?=null
    private var viewerDialog:Dialog?=null

    companion object {
        fun available(host:MainActivity)=runCatching {
            host.assets.list("portrait")?.toSet()?.containsAll(listOf("index.html","portrait.js","sprout.glb")) == true
        }.getOrDefault(false)
    }

    fun attach(container:FrameLayout, placeholder:View) {
        target=container;fallback=placeholder
        show()
        synchronize {changed->
            if(changed && target===container){mode=cache.mode;rotation=0;zoom=1f;show()}
        }
    }
    // 异步同步当前服务的模型，结束后核对连接和页面生命周期，避免显示上一个服务的形象。
    private fun synchronize(done:(Boolean)->Unit) {
        if(connection.base.isEmpty()||connection.token.isEmpty()){done(false);return}
        host.io.execute {
            val outcome=runCatching {cache.sync(host.api,connection)}
            host.main.post {
                if(host.isDestroyed||host.isFinishing||connection!=host.store.current()||cache.bot!=host.companionID)return@post
                if(outcome.isFailure && host.page=="call_settings")host.toast("同步失败，暂用缓存或小芽")
                done(outcome.getOrDefault(false))
            }
        }
    }
    private fun show(){
        disposeWeb()
        val parent=target?:return
        fallback?.visibility=View.VISIBLE
        report("off")
        if(mode=="off")return
        if(mode=="custom" && !model.isFile)mode="builtin"
        if(mode=="builtin" && shot=="whole")shot="auto"
        render(parent,if(mode=="custom")model else null,false){result->
            if(result=="failed" || result.startsWith("error:")) {report("off");disposeWeb();host.toast("3D 形象暂时不可用，已保留通话头像")}
            else fallback?.visibility=View.INVISIBLE
        }
    }
    fun chooseCamera(){
        val current=web?:return
        val shots=portraitChoices(scope)
        if(shots.isEmpty())return
        host.choose("通话镜头",shots.map{if(it.first==shot)"✓  "+it.second else it.second}) {i->
            if(target==null || current!==web)return@choose
            shot=shots[i].first
            current.evaluateJavascript("window.portraitShot?.('$shot')",null)
            report(scope)
            if(shot=="manual")host.toast("拖动移位，双指缩放，点右侧按钮复位")
        }
    }
    fun switch() {
        host.choose("通话形象",listOf("显示 · "+cache.name,"只显示叶片")) {index->
            if(target==null)return@choose
            mode=when {index==1->"off";model.isFile->"custom";else->"builtin"}
            settings.edit().putString(key,mode).apply()
            show()
        }
    }
    fun state(value:String){
        phase=when {
            value.contains("正在说")->"speaking"
            value.contains("正在想")->"thinking"
            value.contains("正在识别")->"transcribing"
            value.contains("正在听你说")->"ready"
            value.contains("听")->"hearing"
            else->"ready"
        }
        web?.let { sendPose(it) }
    }

    // 将通话状态、动作计划和音频播放进度交给渲染器，让动作以实际听到的声音为时间基准。
    private fun sendPose(view:WebView, level:Float=0f, demo:Boolean=false) {
        val angle=if(mode=="custom")rotation else 0
        val scale=if(mode=="custom")zoom else 1f
        val call=if(!demo && phase=="speaking")host.call else null
        val plan=call?.portraitActions.orEmpty()
        val position=if(plan.isEmpty())-1L else call?.portraitPositionMS ?: -1L
        val quoted=org.json.JSONObject.quote(plan)
        view.evaluateJavascript("window.pose?.('$phase',$level,$angle,$scale,${!ValueAnimator.areAnimatorsEnabled()},$position,$quoted)",null)
    }

    // 限制渲染页可以访问的资源范围，不开放任意文件地址或通用原生脚本桥接。
    // A closed WebGL surface. All requests are answered from an explicit local
    // allowlist. Neither the Android JS bridge nor file/content URLs are enabled.
    @android.annotation.SuppressLint("SetJavaScriptEnabled")
    private fun render(parent:FrameLayout, file:File?, demo:Boolean, ready:(String)->Unit) {
        val view=runCatching{WebView(host)}.getOrNull()?:return ready("failed")
        val asset="portrait/sprout.glb"
        web=view
        view.setBackgroundColor(Color.TRANSPARENT)
        view.contentDescription=when(mode) {
            "builtin" -> "小芽，轻点眨眼挥手"
            else -> "通话半身形象"
        }
        view.settings.apply {
            javaScriptEnabled=true;allowFileAccess=false;allowContentAccess=false
            blockNetworkLoads=true;domStorageEnabled=false;setSupportMultipleWindows(false)
            mixedContentMode=WebSettings.MIXED_CONTENT_NEVER_ALLOW
        }
        view.webViewClient=object:WebViewClient(){
            override fun shouldOverrideUrlLoading(view:WebView,request:WebResourceRequest)=true
            override fun shouldInterceptRequest(v:WebView,r:WebResourceRequest):WebResourceResponse {
                val denied=WebResourceResponse("text/plain","utf-8",403,"Blocked",emptyMap(),null)
                if(r.method!="GET"||r.url.scheme!="https"||r.url.authority!="portrait.invalid")return denied
                return runCatching {
                    when(r.url.path){
                        "/index.html"->WebResourceResponse("text/html","utf-8",host.assets.open("portrait/index.html"))
                        "/portrait.js"->WebResourceResponse("text/javascript","utf-8",host.assets.open("portrait/portrait.js"))
                        "/model.glb"->WebResourceResponse("application/octet-stream",null,file?.inputStream()?:host.assets.open(asset))
                        else->denied
                    }
                }.getOrDefault(denied)
            }
            override fun onRenderProcessGone(v:WebView,detail:RenderProcessGoneDetail):Boolean {
                if(web===v){disposeWeb();fallback?.visibility=View.VISIBLE;ready("failed")}
                return true
            }
            override fun onPageFinished(v:WebView,url:String){
                // 页面加载完成时模型可能还在解析，需要等渲染器报告就绪后再判断可用景别。
                fun waitForModel(remaining:Int){
                    if(web!==v)return
                    v.evaluateJavascript("window.portraitState?.()"){value->
                        if(web!==v)return@evaluateJavascript
                        when(val status=value.trim('"')){
                            "static","animated","articulated"->{
                                if(!demo)v.evaluateJavascript("window.portraitScope?.()") scopeResult@{raw->
                                    if(web!==v)return@scopeResult
                                    val detected=raw.trim('"').takeIf {it in listOf("head","bust","whole")} ?: "head"
                                    if(portraitChoices(detected).none { it.first==shot }){
                                        shot="auto"
                                        v.evaluateJavascript("window.portraitShot?.('auto')",null)
                                    }
                                    report(detected)
                                }
                                ready(status)
                                if(web!==v)return@evaluateJavascript
                                sendPose(v)
                                if(!demo || status=="animated" || status=="articulated") {
                                    val begin=android.os.SystemClock.uptimeMillis()
                                    var last=-1f
                                    val sample=object:Runnable {
                                        override fun run(){
                                            if(web!==v)return
                                            val age=android.os.SystemClock.uptimeMillis()-begin
                                            val level=if(demo) {
                                                phase=when {age<1300->"hearing";age<2450->"thinking";age<6400->"speaking";else->"ready"}
                                                if(phase=="speaking")(.4+.4*kotlin.math.sin(age*.019)).toFloat() else 0f
                                            } else if(phase=="speaking")PartnerPCMPlayback.portraitLevel else 0f
                                            if(demo || last!=level || phase=="speaking"){sendPose(v,level,demo);last=level}
                                            if(!demo||age<6400)v.postDelayed(this,if(phase=="speaking")48L else 120L)
                                        }
                                    }
                                    v.post(sample)
                                }
                            }
                            "loading"->if(remaining>0)v.postDelayed({waitForModel(remaining-1)},100) else ready("failed")
                            else->ready(if(status.startsWith("error:"))status else "failed")
                        }
                    }
                }
                waitForModel(150)
            }
        }
        parent.addView(view,FrameLayout.LayoutParams(-1,-1))
        val framing=if(file==null)"builtin" else cache.frame
        view.loadUrl(ORIGIN+"/index.html?"+framing+if(demo)"" else "&shot="+shot)
    }
    // 销毁渲染视图前解除宿主引用，防止旧回调继续修改通话画面。
    private fun disposeWeb() {
        val old=web?:return;web=null
        (old.parent as? ViewGroup)?.removeView(old);old.destroy()
    }
    fun close(){target=null;fallback=null;viewerDialog?.dismiss();disposeWeb()}

    fun menu(){
        synchronize { changed->
            if(!host.foreground || host.page!="call_settings")return@synchronize
            if(changed){rotation=0;zoom=1f}
            host.choose("通话形象 · 由管理后台分配",listOf("预览与调整 · "+cache.name,"只显示叶片")) {index->
                if(index==0)preview(if(model.isFile)model else null)
                else {settings.edit().putString(key,"off").apply();host.showCallSettings()}
            }
        }
    }
    private fun preview(source:File?) {
        mode=if(source==null)"builtin" else "custom"
        val dialog=Dialog(host)
        host.portraitPreview?.close()
        host.portraitPreview=this
        viewerDialog=dialog
        val column=host.column().apply{setPadding(host.dp(14),host.dp(16),host.dp(14),host.dp(12));setBackgroundColor(Palette.callCanvas)}
        val surface=FrameLayout(host)
        val status=host.label("正在读取形象…",15).apply{setTextColor(Palette.callMuted);gravity=Gravity.CENTER}
        column.addView(surface,LinearLayout.LayoutParams(-1,host.dp((host.resources.configuration.screenHeightDp*.36).toInt().coerceIn(125,365))))
        column.addView(status)
        val ram=runCatching {
            val info=ActivityManager.MemoryInfo()
            host.getSystemService(ActivityManager::class.java)!!.getMemoryInfo(info)
            info.totalMem/(1024*1024)
        }.getOrDefault(0L)
        var textureLimit=0
        val advice=host.label("",13).apply{setTextColor(Palette.callMuted);gravity=Gravity.CENTER}
        val hardware=host.label("Android · ${Build.MODEL} · ${ram} MiB",13).apply{setTextColor(Palette.callMuted);gravity=Gravity.CENTER}
        val share=host.button("同步本机配置到管理后台") {
            if(connection!=host.store.current())return@button
            val profile=obj("platform" to "Android","model" to Build.MODEL,"ram_mib" to ram,"max_texture" to textureLimit)
            host.io.execute {
                val sent=runCatching {host.api.json(connection,"/portrait-devices","POST",profile)}
                host.main.post {
                    if(viewerDialog===dialog && connection==host.store.current())
                        host.toast(if(sent.isSuccess)"已同步，可在管理后台刷新手机配置" else "同步失败，请检查连接和后端版本")
                }
            }
        }.apply{setTextColor(Palette.callInk);isEnabled=false;gravity=Gravity.CENTER}
        if(ram>=512) {
            column.addView(advice)
            column.addView(hardware)
            column.addView(share,LinearLayout.LayoutParams(-1,host.dp(48)))
        }
        if(source!=null){
            val adjust=host.row().apply{gravity=Gravity.CENTER}
            fun adjuster(title:String,action:()->Unit){
                adjust.addView(host.button(title){action();web?.let{sendPose(it)}}.apply {setTextColor(Palette.callInk)},LinearLayout.LayoutParams(0,-2,1f))
            }
            adjuster("转向"){rotation=(rotation+45)%360}
            adjuster("放大"){zoom=(zoom+.2f).coerceAtMost(2.4f)}
            adjuster("缩小"){zoom=(zoom-.2f).coerceAtLeast(.8f)}
            adjuster("复位"){rotation=0;zoom=1f}
            column.addView(adjust)
        }
        val saveButton=host.primaryButton("保存显示设置"){
            settings.edit().putString(key,mode).putInt("$key-angle",rotation).putFloat("$key-zoom",zoom).apply()
            dialog.dismiss();host.showCallSettings()
        }.apply{isEnabled=false}
        column.addView(saveButton)
        column.addView(host.button("取消"){dialog.dismiss()}.apply{setTextColor(Palette.callInk)})
        dialog.setContentView(ScrollView(host).apply{addView(column)})
        dialog.setOnDismissListener{
            if(host.portraitPreview===this)host.portraitPreview=null
            disposeWeb();viewerDialog=null
        }
        dialog.show()
        dialog.window?.setLayout((host.resources.displayMetrics.widthPixels*.91).toInt(),-2)
        render(surface,source,true){result->
            saveButton.isEnabled=result in listOf("animated","articulated","static")
            share.isEnabled=!saveButton.isEnabled
            if(saveButton.isEnabled && ram>=512)web?.let { view->
                view.evaluateJavascript("window.portraitTextureLimit"){limit->
                    if(web===view) {
                        share.isEnabled=true
                        textureLimit=limit.toIntOrNull()?:0
                        if(textureLimit>0)hardware.append(" · 贴图上限 ${textureLimit} px")
                    }
                }
                view.evaluateJavascript("window.portraitAdvice?.($ram)"){value->
                    if(web===view && value!="null")advice.text=value.trim('"')
                }
            }
            status.text=when(result){
                "animated"->when(mode){
                    "builtin"->"轻点小芽，试试眨眼挥手"
                    else->"支持说话口型 · 后台已同步"
                }
                "articulated"->"支持通话动作 · 无匹配口型"
                "static"->"无匹配口型 · 仅展示形象"
                else->if(result.startsWith("error:")) result.removePrefix("error:") else "无法渲染，请检查模型文件和系统 WebView"
            }
        }
    }
}
