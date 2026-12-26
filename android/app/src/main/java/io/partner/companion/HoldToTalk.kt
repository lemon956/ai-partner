package io.partner.companion

import android.graphics.Color
import android.os.SystemClock
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView

// 按住开始录音，移动时更新取消意图，松手或到达时限后只允许一次结束动作。
/** Gesture owns recording lifetime; a cancelled gesture can never send on a later UP. */
class HoldToTalkButton(private val host:MainActivity):TextView(host) {
    private var down=false
    private var active=false
    private var cancelling=false
    private var startY=0f
    private val begin=Runnable { if(down&&isAttachedToWindow&&isEnabled) { active=true; if(!host.media.startVoiceRecording({ timeout() }))reset() else update() } }
    init {
        text="按住 说话";textSize=16f;gravity=Gravity.CENTER;minHeight=host.dp(48);setTextColor(Palette.ink);background=host.rounded(Palette.inset,24);isClickable=true;contentDescription="按住说话，松开发送，上滑取消；最长60秒"
    }
    // 同一手势可能因系统接管或视图移除而中断，取消路径要和用户主动松开分开处理。
    override fun onTouchEvent(event:MotionEvent):Boolean {
        if(!isEnabled)return false
        when(event.actionMasked) {
            MotionEvent.ACTION_DOWN->{down=true;startY=event.rawY;parent?.requestDisallowInterceptTouchEvent(true);postDelayed(begin,200);return true}
            MotionEvent.ACTION_MOVE->{if(down){cancelling=startY-event.rawY>=host.dp(72);if(active)update()};return true}
            MotionEvent.ACTION_UP->{removeCallbacks(begin);if(active){host.media.finishVoiceRecording(!cancelling);performClick()};reset();return true}
            MotionEvent.ACTION_CANCEL->{if(active)host.media.finishVoiceRecording(false);reset();return true}
        };return true
    }
    private fun update(){text=if(cancelling)"松开 取消" else "松开 发送";setTextColor(if(cancelling)Palette.danger else Palette.accent);host.media.voiceHint(cancelling)}
    private fun timeout(){if(active){val send=!cancelling;active=false;host.media.finishVoiceRecording(send);reset()}}
    private fun reset(){removeCallbacks(begin);down=false;active=false;cancelling=false;text="按住 说话";setTextColor(Palette.ink);parent?.requestDisallowInterceptTouchEvent(false)}
    override fun performClick():Boolean {super.performClick();return true}
    override fun onDetachedFromWindow(){if(active)host.media.finishVoiceRecording(false);reset();super.onDetachedFromWindow()}
}

// 录音浮层只负责反馈当前手势与剩余时间，录音资源由媒体模块持有。
/** A non-focusable overlay keeps the original finger stream on the hold button. */
class RecordingHud(private val host:MainActivity) {
    private val root=FrameLayout(host)
    private val title=host.label("正在聆听",22,true)
    private val hint=host.label("松开发送 · 上滑取消",15)
    private val time=host.label("0″ / 60″",18)
    private val started=SystemClock.elapsedRealtime()
    private val tick=object:Runnable {override fun run(){time.text="${((SystemClock.elapsedRealtime()-started)/1000).coerceAtMost(60)}″ / 60″";root.postDelayed(this,250)}}
    init {
        root.setBackgroundColor(Color.argb(85,16,35,25));root.isClickable=false;root.isFocusable=false;root.importantForAccessibility=View.IMPORTANT_FOR_ACCESSIBILITY_NO
        val panel=host.column().apply {gravity=Gravity.CENTER;background=host.rounded(Palette.surface,32);setPadding(host.dp(28),host.dp(28),host.dp(28),host.dp(28))}
        panel.addView(host.label("♪",48,true).apply {gravity=Gravity.CENTER;setTextColor(Palette.accent)})
        listOf(title,time,hint).forEach {it.gravity=Gravity.CENTER;panel.addView(it,LinearLayout.LayoutParams(-1,-2).apply {topMargin=host.dp(12)})}
        root.addView(panel,FrameLayout.LayoutParams(host.dp(280),-2,Gravity.CENTER));(host.window.decorView as ViewGroup).addView(root,ViewGroup.LayoutParams(-1,-1));root.post(tick)
    }
    fun cancel(value:Boolean){title.text=if(value)"松开即可取消" else "正在聆听";hint.text=if(value)"移回输入区继续发送" else "松开发送 · 上滑取消";title.setTextColor(if(value)Palette.danger else Palette.accent)}
    fun close(){root.removeCallbacks(tick);(root.parent as? ViewGroup)?.removeView(root)}
}
