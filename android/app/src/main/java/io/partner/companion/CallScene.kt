package io.partner.companion

import android.animation.ValueAnimator
import android.graphics.Color
import android.os.SystemClock
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import android.widget.LinearLayout

// 通话视图协调背景形象、通话阶段、字幕和控制区，底层音频会话由 VoiceSession 管理。
/** Call-only surface; capture, transport, routing and playback stay with VoiceSession. */
class CallScene(
    private val host:MainActivity,
    name:String,
    private val captions:Boolean,
    onMute:(Boolean)->Unit,
    onRoute:()->Unit,
    onInterrupt:()->Unit,
    onHangup:()->Unit
) {
    val view=FrameLayout(host).apply {setBackgroundColor(Palette.callCanvas)}
    val state=host.label("正在接通",14).apply {
        setTextColor(Palette.callActive);accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE
        maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END
    }
    val subtitle=host.label("",14).apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted);visibility=View.GONE;setShadowLayer(6f,0f,1f,Color.BLACK)}
    val reply=host.label("",18,true).apply {gravity=Gravity.CENTER;setTextColor(Color.WHITE);visibility=View.GONE;setShadowLayer(6f,0f,1f,Color.BLACK)}
    val duration=host.caption("呼叫中").apply {setTextColor(Palette.callActive);typeface=android.graphics.Typeface.MONOSPACE}
    private val orb=FrameLayout(host)
    private val lens=host.iconButton("lens","通话镜头",Color.TRANSPARENT,Palette.callActive){}.apply {visibility=View.GONE}
    private val portrait=if(CallPortrait.available(host))CallPortrait(host,::updateCameraLabel) else null
    internal fun updateCameraLabel(label:String?){
        lens.visibility=if(label==null)View.GONE else View.VISIBLE
        lens.contentDescription="通话镜头 · "+label.orEmpty()
        lens.tooltipText=lens.contentDescription
        lens.background=host.ripple(if(label==null || label=="智能镜头")Color.TRANSPARENT else 0x3397ADC8)
    }
    private val indicator=View(host).apply {background=host.rounded(0xFFFFCF88.toInt(),5)}
    private fun glass(radius:Int,dark:Boolean=false)=android.graphics.drawable.GradientDrawable(
        android.graphics.drawable.GradientDrawable.Orientation.TL_BR,
        if(dark)intArrayOf(0xA32D323B.toInt(),0xC31A1F26.toInt())else intArrayOf(0x25DBFCFF,0x10B5DFFF)
    ).apply {cornerRadius=host.dp(radius).toFloat();setStroke(host.dp(1),0x24FFFFFF)}
    val portraitView:String get()=portrait?.viewScope ?: "off"
    private val muteCaption=host.caption("静音").apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted)}
    private val errorDetail=host.button("查看原因") {host.alert("通话未完成",errorMessage)}.apply {setTextColor(Palette.callInk);visibility=View.GONE}
    private var errorMessage=""
    private val permissionPanel=host.column().apply {visibility=View.GONE;setPadding(0,host.dp(8),0,host.dp(8))}
    private val actionPanel=host.column().apply {visibility=View.GONE}
    private val deviceActions=linkedMapOf<String,org.json.JSONObject>()
    private val removeActionListener=host.nativeActions.listen {action->if(!disposed&&deviceActions.containsKey(action.optString("action_id"))){deviceActions[action.optString("action_id")]=action;renderDeviceActions()}}
    private lateinit var routeButton:android.widget.ImageButton
    private lateinit var interruptButton:android.widget.ImageButton
    private var muted=false
    private var started=-1L
    private var connected=false
    private var disposed=false
    private var tone:android.media.ToneGenerator?=null
    private var dialSound:Runnable?=null
    private var releaseTone:Runnable?=null
    private val tick=object:Runnable {
        override fun run() {
            if(disposed||started<0)return
            val seconds=(SystemClock.elapsedRealtime()-started)/1000
            duration.text="%02d:%02d".format(seconds/60,seconds%60)
            host.main.postDelayed(this,1000)
        }
    }
    private var showCaptions=captions
    private var currentUser=""
    private var currentReply=""
    private val compact=host.resources.configuration.screenHeightDp<500
    private val transcriptScroll=limitedScroll(if(compact).19f else .18f,144)

    // Overlays measure independently. Text, tools and permissions never resize the camera.
    private fun limitedScroll(fraction:Float,maxDp:Int)=object:android.widget.ScrollView(host){
        override fun onMeasure(w:Int,h:Int){
            val limit=(view.measuredHeight.takeIf{it>0} ?: host.resources.displayMetrics.heightPixels)
            val cap=minOf(host.dp(maxDp),(limit*fraction).toInt().coerceAtLeast(host.dp(48)))
            val available=if(MeasureSpec.getMode(h)==MeasureSpec.UNSPECIFIED)cap else minOf(cap,MeasureSpec.getSize(h))
            super.onMeasure(w,MeasureSpec.makeMeasureSpec(available,MeasureSpec.AT_MOST))
        }
    }

    init {
        val orbit=FrameLayout(host)
        orb.background=host.rounded(Palette.callSurface,64)
        orb.addView(host.icon("leaf",Palette.callInk,60),FrameLayout.LayoutParams(host.dp(60),host.dp(60),Gravity.CENTER))
        orbit.addView(orb,FrameLayout.LayoutParams(host.dp(if(compact)80 else 124),host.dp(if(compact)80 else 124),Gravity.CENTER).apply{bottomMargin=host.dp(if(compact)56 else 112)})
        portrait?.attach(orbit,orb)
        view.addView(orbit,FrameLayout.LayoutParams(-1,-1))

        val header=host.row().apply {setPadding(host.dp(20),host.dp(if(compact)4 else 12),host.dp(12),0)}
        val identity=host.column()
        identity.addView(host.label(name,if(compact)18 else 22,true).apply {
            maxLines=1;ellipsize=android.text.TextUtils.TruncateAt.END
            setPadding(0,0,0,0);setTextColor(Color.WHITE)
        },LinearLayout.LayoutParams(-1,-2))
        val info=host.row()
        info.addView(indicator,LinearLayout.LayoutParams(host.dp(7),host.dp(7)).apply{rightMargin=host.dp(7)})
        info.addView(duration)
        info.addView(state,LinearLayout.LayoutParams(0,-2,1f).apply{leftMargin=host.dp(10)})
        identity.addView(info)
        header.addView(identity,LinearLayout.LayoutParams(0,-2,1f))
        val tools=host.row().apply {background=glass(29,true);setPadding(host.dp(3),host.dp(3),host.dp(3),host.dp(3))}
        fun tool(button:android.widget.ImageButton){
            button.setPadding(host.dp(13),host.dp(13),host.dp(13),host.dp(13))
            tools.addView(button,LinearLayout.LayoutParams(host.dp(48),host.dp(48)))
        }
        if(portrait!=null){lens.setOnClickListener{portrait.chooseCamera()};tool(lens)}
        val captionsToggle=host.iconButton("captions","字幕",Color.TRANSPARENT,Palette.callInk){}
        fun updateToggle(){
            val label=if(showCaptions)"隐藏字幕" else "显示字幕"
            captionsToggle.apply {
                isSelected=showCaptions;contentDescription=label;tooltipText=label
                background=host.ripple(if(showCaptions)0x488FA4BE else Color.TRANSPARENT)
                setImageDrawable(Glyph("captions",if(showCaptions)Color.WHITE else Palette.callInk))
            }
        }
        updateToggle()
        captionsToggle.setOnClickListener {
            showCaptions=!showCaptions
            updateToggle()
            renderCaptions()
        }
        tool(captionsToggle)
        portrait?.let{ avatar->
            tool(host.iconButton("portrait","切换通话形象",Color.TRANSPARENT,Palette.callInk){avatar.switch()})
        }
        header.addView(tools)
        view.addView(header,FrameLayout.LayoutParams(-1,-2,Gravity.TOP))

        val bottom=host.column().apply {gravity=Gravity.CENTER_HORIZONTAL;setPadding(host.dp(12),0,host.dp(12),host.dp(if(compact)6 else 22))}
        val transcript=host.column().apply{
            setPadding(host.dp(8),0,host.dp(8),0)
            addView(subtitle,LinearLayout.LayoutParams(-1,-2))
            addView(reply,LinearLayout.LayoutParams(-1,-2))
        }
        transcriptScroll.apply {addView(transcript);visibility=View.GONE;isVerticalScrollBarEnabled=false}
        bottom.addView(transcriptScroll,LinearLayout.LayoutParams(-1,-2))
        bottom.addView(errorDetail,LinearLayout.LayoutParams(-2,host.dp(48)))
        val operations=host.column().apply {addView(permissionPanel);addView(actionPanel)}
        val operationsScroll=limitedScroll(if(compact).27f else .35f,276).apply{
            isVerticalScrollBarEnabled=false;addView(operations);background=host.rounded(Palette.callCanvas,20)
        }
        bottom.addView(operationsScroll,LinearLayout.LayoutParams(-1,-2))
        val controls=host.row().apply {
            gravity=Gravity.CENTER
            background=glass(if(compact)30 else 40)
            val inset=host.dp(if(compact)5 else 12)
            setPadding(host.dp(8),inset,host.dp(8),inset)
        }
        val size=if(compact || host.resources.configuration.screenWidthDp<360)48 else 50
        fun control(glyph:String,title:String,description:String,fill:Int,action:()->Unit):android.widget.ImageButton {
            val group=host.column().apply {gravity=Gravity.CENTER}
            val button=host.iconButton(glyph,description,fill,Color.WHITE,size,action)
            val label=if(title=="静音")muteCaption else host.caption(title)
            label.apply {gravity=Gravity.CENTER;setTextColor(Palette.callInk);setPadding(0,host.dp(5),0,0)}
            group.addView(button,LinearLayout.LayoutParams(host.dp(size),host.dp(size)))
            if(!compact)group.addView(label)
            controls.addView(group,LinearLayout.LayoutParams(0,-2,1f))
            return button
        }
        lateinit var mute:android.widget.ImageButton
        mute=control("mic","静音","静音",0x20D3E7EF) {
            muted=!muted;onMute(muted)
            mute.setImageDrawable(Glyph(if(muted)"mute" else "mic",if(muted)Palette.callCanvas else Color.WHITE))
            mute.background=host.ripple(if(muted)Palette.callActive else 0x20D3E7EF,size/2)
            mute.isSelected=muted;mute.contentDescription=if(muted)"取消静音" else "静音";mute.tooltipText=mute.contentDescription
            muteCaption.text=if(muted)"已静音" else "静音"
        }
        routeButton=control("volume","音频","音频设备",0x20D3E7EF,onRoute).apply {isEnabled=false;alpha=.5f}
        interruptButton=control("interrupt","打断","打断回复",0x20D3E7EF,onInterrupt).apply {isEnabled=false;alpha=.5f}
        control("phone","挂断","挂断通话",0xFFFA5866.toInt(),onHangup).rotation=135f
        bottom.addView(controls,LinearLayout.LayoutParams(-1,-2).apply{topMargin=host.dp(if(compact)6 else 20)})
        view.addView(bottom,FrameLayout.LayoutParams(-1,-2,Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL))
        view.addOnLayoutChangeListener { _,l,_,r,_,_,_,_,_->
            val width=minOf(r-l-view.paddingLeft-view.paddingRight,host.dp(580))
            val dockWidth=minOf(width-host.dp(24),host.dp(378))
            if(dockWidth>0 && controls.layoutParams.width!=dockWidth)controls.layoutParams=controls.layoutParams.apply{this.width=dockWidth}
            if(bottom.layoutParams.width!=width && width>0)bottom.layoutParams=bottom.layoutParams.apply{this.width=width}
        }
    }

    // 对长字幕限制可见高度，避免生成过程中控件不断下移或遮住挂断按钮。
    private fun renderCaptions(){
        val user=if(showCaptions)currentUser else ""
        val assistant=if(showCaptions)currentReply else ""
        subtitle.text=user;subtitle.contentDescription=if(user.isEmpty())null else "你，$user"
        reply.text=assistant;reply.contentDescription=if(assistant.isEmpty())null else "助手，$assistant"
        subtitle.visibility=if(user.isBlank())View.GONE else View.VISIBLE
        reply.visibility=if(assistant.isBlank())View.GONE else View.VISIBLE
        transcriptScroll.visibility=if(user.isBlank() && assistant.isBlank())View.GONE else View.VISIBLE
        if(transcriptScroll.visibility==View.VISIBLE)transcriptScroll.post{
            if(!disposed)transcriptScroll.scrollTo(0,transcriptScroll.getChildAt(0).height)
        }
    }

    private fun animateEntrance() {
        // A single quiet entrance; no looping attention cue during an ordinary call.
        if(!disposed&&ValueAnimator.areAnimatorsEnabled()){orb.alpha=0f;orb.animate().alpha(1f).setDuration(160).start()}
    }
    // 接通前播放拨号提示，真正建立会话后切换为通话计时与实时状态。
    fun startDialing() {
        state.text="正在接通";duration.text="呼叫中";animateEntrance()
        if(!host.store.enabled("callTones"))return
        runCatching {
            tone=android.media.ToneGenerator(android.media.AudioManager.STREAM_VOICE_CALL,35)
            dialSound=object:Runnable {override fun run(){if(disposed||connected)return;tone?.startTone(android.media.ToneGenerator.TONE_SUP_RINGTONE,1100);host.main.postDelayed(this,3000)}}.also {it.run()}
        }
    }
    private fun connect() {
        if(connected||disposed)return
        indicator.background=host.rounded(0xFF9CF8CD.toInt(),5)
        connected=true;routeButton.isEnabled=true;routeButton.alpha=1f;interruptButton.isEnabled=true;interruptButton.alpha=1f
        dialSound?.let {host.main.removeCallbacks(it)};tone?.stopTone();runCatching {tone?.startTone(android.media.ToneGenerator.TONE_PROP_ACK,150)}
        releaseTone=Runnable {tone?.release();tone=null}.also {host.main.postDelayed(it,220)}
    }
    fun phase(value:String) {
        if(disposed)return
        portrait?.state(value)
        if(value.startsWith("正在听") && !value.contains("你说") && currentReply.isNotEmpty()){
            currentUser="";currentReply="";renderCaptions()
        }
        val display=when {value.contains("听")->"正在聆听";value.contains("正在想")->"正在思考";value.contains("正在说")->"正在回应";value=="通话已接通"->"通话已接通";else->value}
        state.setTextColor(Palette.callActive);if(state.text.toString()!=display)state.text=display
        if(!connected&&(value=="通话已接通"||value.contains("听")||value.contains("正在想")||value.contains("正在说"))){connect();started=SystemClock.elapsedRealtime();tick.run()}
    }
    fun caption(value:String) {if(!disposed){currentUser=value;renderCaptions()}}
    fun message(value:String) {if(!disposed && currentReply!=value){currentReply=value;renderCaptions()}}
    // 通话中申请权限要保留当前会话，处理完系统弹窗后再刷新设备上下文。
    fun requestPermission(data:org.json.JSONObject){
        if(disposed)return
        val result=data.optJSONObject("result")?:return
        if(data.optString("name")!="device.request_permission"||data.optString("state")!="succeeded"||result.optString("device_id")!=host.privacy.deviceID||result.optString("status")!="permission_required")return
        val id=result.optString("permission");if(DevicePrivacy.accesses.none {it.id==id})return
        if(host.privacy.allowed(id)){host.call?.refreshContext();permissionPanel.visibility=View.GONE;return}
        permissionPanel.removeAllViews();permissionPanel.visibility=View.VISIBLE
        permissionPanel.addView(host.caption(result.optString("reason")).apply {setTextColor(Palette.callInk)})
        permissionPanel.addView(host.button("允许${host.privacy.access(id).title}"){host.requestPrivacyGrant(id){permissionPanel.visibility=View.GONE}}.apply {setTextColor(Palette.callInk)})
    }
    fun refreshAuthorization(){permissionPanel.visibility=View.GONE;renderDeviceActions()}
    private fun renderDeviceActions(){actionPanel.removeAllViews();actionPanel.visibility=if(deviceActions.isEmpty())View.GONE else View.VISIBLE;deviceActions.values.forEach {host.nativeActions.renderAction(actionPanel,it,host.callDialog)}}
    fun requestDeviceAction(data:org.json.JSONObject){
        if(disposed||data.optString("state")!="succeeded"||data.optString("name") !in NativeActionIntents.permissions)return
        val action=data.optJSONObject("result")?:return
        if(action.optString("device_id")!=host.privacy.deviceID)return
        deviceActions[action.optString("action_id")]=action
        renderDeviceActions()
    }
    fun error(value:String) {indicator.background=host.rounded(0xFFFA786E.toInt(),5);portrait?.state("");if(!connected)duration.text="未接通";stopTones();errorMessage=value;state.text="通话未能继续";state.setTextColor(Color.rgb(255,180,171));errorDetail.visibility=View.VISIBLE;routeButton.isEnabled=false;interruptButton.isEnabled=false;host.main.removeCallbacks(tick)}
    private fun stopTones(){dialSound?.let {host.main.removeCallbacks(it)};releaseTone?.let {host.main.removeCallbacks(it)};runCatching {tone?.stopTone();tone?.release()};tone=null}
    // 离开通话时释放提示音和形象资源，避免重复拨打时出现上一通电话的残留状态。
    fun close(){disposed=true;portrait?.close();removeActionListener();deviceActions.clear();stopTones();orb.animate().cancel();host.main.removeCallbacks(tick)}
}
