package io.partner.companion

import android.animation.ValueAnimator
import android.graphics.Color
import android.os.SystemClock
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import android.widget.LinearLayout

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
    val view=host.column().apply {setBackgroundColor(Palette.callCanvas);setPadding(host.dp(24),host.dp(16),host.dp(24),host.dp(18))}
    val state=host.label("正在接通",18,true).apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted);accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE;maxLines=3}
    val subtitle=host.label("",16).apply {setTextColor(Palette.callMuted);visibility=View.GONE}
    val reply=host.label("",18).apply {setTextColor(Palette.callInk);visibility=View.GONE}
    val duration=host.caption("呼叫中").apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted);typeface=android.graphics.Typeface.MONOSPACE}
    private val orb=FrameLayout(host)
    private val muteCaption=host.caption("静音").apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted)}
    private val errorDetail=host.button("查看原因") {host.alert("通话未完成",errorMessage)}.apply {setTextColor(Palette.callInk);visibility=View.GONE}
    private var errorMessage=""
    private val permissionPanel=host.column().apply {visibility=View.GONE;setPadding(0,host.dp(8),0,host.dp(8))}
    private val actionPanel=host.column().apply {visibility=View.GONE}
    private val deviceActions=linkedMapOf<String,org.json.JSONObject>()
    private val removeActionListener=host.nativeActions.listen {action->if(!disposed&&deviceActions.containsKey(action.optString("action_id"))){deviceActions[action.optString("action_id")]=action;renderDeviceActions()}}
    private lateinit var routeButton:android.widget.ImageButton
    private lateinit var interruptButton:android.widget.Button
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
    init {
        val top=host.row();top.addView(host.icon("phone",Palette.callMuted,18));top.addView(host.caption("语音通话").apply {setTextColor(Palette.callMuted);setPadding(host.dp(8),0,0,0)},LinearLayout.LayoutParams(0,-2,1f));top.addView(duration)
        view.addView(top,LinearLayout.LayoutParams(-1,host.dp(40)))
        view.addView(host.label(name,30,true).apply {gravity=Gravity.CENTER;setTextColor(Palette.callInk);setPadding(0,host.dp(24),0,host.dp(8));maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END})
        val orbit=object:FrameLayout(host){override fun onSizeChanged(w:Int,h:Int,oldw:Int,oldh:Int){super.onSizeChanged(w,h,oldw,oldh);orb.visibility=if(h>=host.dp(128))View.VISIBLE else View.INVISIBLE}}
        orb.background=host.rounded(Palette.callSurface,40)
        orb.addView(host.icon("leaf",Palette.callInk,64),FrameLayout.LayoutParams(host.dp(64),host.dp(64),Gravity.CENTER))
        orbit.addView(orb,FrameLayout.LayoutParams(host.dp(128),host.dp(128),Gravity.CENTER))
        view.addView(orbit,LinearLayout.LayoutParams(-1,0,2f))
        view.addView(state,LinearLayout.LayoutParams(-1,-2))
        view.addView(errorDetail,LinearLayout.LayoutParams(-1,host.dp(48)))
        val transcript=host.column().apply {setPadding(host.dp(16),host.dp(12),host.dp(16),host.dp(12));addView(subtitle);addView(reply)}
        view.addView(android.widget.ScrollView(host).apply {isFillViewport=false;isVerticalScrollBarEnabled=false;addView(transcript);visibility=if(captions)View.VISIBLE else View.INVISIBLE},LinearLayout.LayoutParams(-1,0,1f))
        interruptButton=host.button("打断回复",onInterrupt).apply {contentDescription="打断回复";setTextColor(Palette.callMuted);isEnabled=false;alpha=.4f}
        val operations=host.column().apply {addView(permissionPanel);addView(actionPanel)}
        val operationsScroll=object:android.widget.ScrollView(host){override fun onMeasure(w:Int,h:Int){val cap=host.dp((host.resources.configuration.screenHeightDp*.36).toInt().coerceIn(96,300));val available=if(View.MeasureSpec.getMode(h)==View.MeasureSpec.UNSPECIFIED)cap else minOf(cap,View.MeasureSpec.getSize(h));super.onMeasure(w,View.MeasureSpec.makeMeasureSpec(available,View.MeasureSpec.AT_MOST))}}.apply {isVerticalScrollBarEnabled=false;addView(operations)}
        view.addView(operationsScroll,LinearLayout.LayoutParams(-1,-2))
        view.addView(interruptButton,LinearLayout.LayoutParams(-1,host.dp(48)))
        val controls=host.row().apply {gravity=Gravity.CENTER;setPadding(0,host.dp(12),0,host.dp(8))}
        fun control(glyph:String,title:String,description:String,size:Int,fill:Int,action:()->Unit):android.widget.ImageButton {
            val group=host.column().apply {gravity=Gravity.CENTER}
            val button=host.iconButton(glyph,description,fill,Palette.callInk,size,action)
            group.addView(button);group.addView(if(title=="静音")muteCaption else host.caption(title).apply {gravity=Gravity.CENTER;setTextColor(Palette.callMuted);setPadding(0,host.dp(8),0,0)})
            controls.addView(group,LinearLayout.LayoutParams(0,-2,1f));return button
        }
        lateinit var mute:android.widget.ImageButton
        mute=control("mic","静音","静音",56,Palette.callSurface) {
            muted=!muted;onMute(muted);mute.setImageDrawable(Glyph(if(muted)"mute" else "mic",if(muted)Palette.callCanvas else Palette.callInk));mute.background=host.ripple(if(muted)Palette.callInk else Palette.callSurface);mute.isSelected=muted;mute.contentDescription=if(muted)"取消静音" else "静音";muteCaption.text=if(muted)"已静音" else "静音"
        }
        control("phone","挂断","挂断通话",72,Palette.dangerFill,onHangup).rotation=135f
        routeButton=control("volume","音频","音频设备",56,Palette.callSurface,onRoute).apply {isEnabled=false;alpha=.4f}
        view.addView(controls)
    }
    private fun animateEntrance() {
        // A single quiet entrance; no looping attention cue during an ordinary call.
        if(!disposed&&ValueAnimator.areAnimatorsEnabled()){orb.alpha=0f;orb.animate().alpha(1f).setDuration(160).start()}
    }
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
        connected=true;routeButton.isEnabled=true;routeButton.alpha=1f;interruptButton.isEnabled=true;interruptButton.alpha=1f
        dialSound?.let {host.main.removeCallbacks(it)};tone?.stopTone();runCatching {tone?.startTone(android.media.ToneGenerator.TONE_PROP_ACK,150)}
        releaseTone=Runnable {tone?.release();tone=null}.also {host.main.postDelayed(it,220)}
    }
    fun phase(value:String) {
        if(disposed)return
        val display=when {value.contains("听")->"正在聆听";value.contains("正在想")->"正在思考";value.contains("正在说")->"正在回应";value=="通话已接通"->"通话已接通";else->value}
        state.setTextColor(Palette.callMuted);if(state.text.toString()!=display)state.text=display
        if(!connected&&(value=="通话已接通"||value.contains("听")||value.contains("正在想")||value.contains("正在说"))){connect();started=SystemClock.elapsedRealtime();tick.run()}
    }
    fun caption(value:String) {if(captions){subtitle.text=value;subtitle.contentDescription="你：$value";subtitle.visibility=if(value.isBlank())View.GONE else View.VISIBLE}}
    fun message(value:String) {if(captions){reply.text=value;reply.contentDescription="助手：$value";reply.visibility=if(value.isBlank())View.GONE else View.VISIBLE}}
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
    fun error(value:String) {if(!connected)duration.text="未接通";stopTones();errorMessage=value;state.text="通话未能继续";state.setTextColor(Color.rgb(255,180,171));errorDetail.visibility=View.VISIBLE;routeButton.isEnabled=false;interruptButton.isEnabled=false;host.main.removeCallbacks(tick)}
    private fun stopTones(){dialSound?.let {host.main.removeCallbacks(it)};releaseTone?.let {host.main.removeCallbacks(it)};runCatching {tone?.stopTone();tone?.release()};tone=null}
    fun close(){disposed=true;removeActionListener();deviceActions.clear();stopTones();orb.animate().cancel();host.main.removeCallbacks(tick)}
}
