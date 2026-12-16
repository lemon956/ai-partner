package io.partner.companion

import android.app.Dialog
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.view.Gravity
import android.view.MotionEvent
import android.view.VelocityTracker
import android.view.View
import android.view.ViewGroup
import android.view.Window
import android.view.animation.PathInterpolator
import android.widget.FrameLayout

/** Full-window scrim, edge-anchored panel, slide animation and horizontal dismissal. */
class LeftDrawer(private val host:MainActivity):Dialog(host) {
    val overlay=object:FrameLayout(host) {
        private var downX=0f;private var downY=0f;private var dragging=false;private var offset=0f
        private var velocity:VelocityTracker?=null
        override fun onInterceptTouchEvent(event:MotionEvent):Boolean {
            if(event.actionMasked==MotionEvent.ACTION_DOWN) { downX=event.x;downY=event.y;offset=panel.translationX;dragging=false;velocity?.recycle();velocity=VelocityTracker.obtain();velocity?.addMovement(event) }
            if(event.actionMasked==MotionEvent.ACTION_MOVE && downX<drawerWidth && event.x-downX < -host.dp(12) && kotlin.math.abs(event.x-downX)>kotlin.math.abs(event.y-downY)*1.3f){if(!dragging){panel.animate().cancel();scrim.animate().cancel();offset=panel.translationX};dragging=true}
            return dragging
        }
        override fun performClick():Boolean {super.performClick();return true}
        override fun onTouchEvent(event:MotionEvent):Boolean {
            if(!dragging)return super.onTouchEvent(event)
            velocity?.addMovement(event)
            when(event.actionMasked) {
                MotionEvent.ACTION_MOVE->{ panel.translationX=(offset+event.x-downX).coerceIn(-drawerWidth.toFloat(),0f);scrim.alpha=1+panel.translationX/drawerWidth }
                MotionEvent.ACTION_UP,MotionEvent.ACTION_CANCEL->{
                    velocity?.computeCurrentVelocity(1000);val close=event.actionMasked!=MotionEvent.ACTION_CANCEL&&(panel.translationX < -drawerWidth*.24f||(velocity?.xVelocity ?:0f)<-host.dp(650))
                    velocity?.recycle();velocity=null;dragging=false
                    if(close)dismiss() else if(AppMotion.enabled()){panel.animate().translationX(0f).setDuration(180).setInterpolator(AppMotion.enter).start();scrim.animate().alpha(1f).setDuration(180).start()}else{panel.translationX=0f;scrim.alpha=1f}
                }
            };return true
        }
    }
    val drawerWidth=minOf((host.resources.displayMetrics.widthPixels*.86f).toInt(),host.dp(360))
    val panel=host.column().apply {
        contentDescription="机器人与通话记录侧边抽屉";accessibilityPaneTitle="机器人与通话记录"
        setPadding(host.dp(20),host.dp(18),host.dp(20),host.dp(18))
        background=host.rounded(Palette.canvas,0).apply { cornerRadii=floatArrayOf(0f,0f,host.dp(26).toFloat(),host.dp(26).toFloat(),host.dp(26).toFloat(),host.dp(26).toFloat(),0f,0f) }
    }
    private val scrim=View(host).apply { setBackgroundColor(0x550F1C15);contentDescription="关闭机器人侧栏";setOnClickListener { dismiss() } }
    var closing=false;private set
    init {
        requestWindowFeature(Window.FEATURE_NO_TITLE)
        overlay.addView(scrim,FrameLayout.LayoutParams(-1,-1));overlay.addView(panel,FrameLayout.LayoutParams(drawerWidth,-1,Gravity.START))
        overlay.setOnApplyWindowInsetsListener { _,insets -> val bars=insets.getInsets(android.view.WindowInsets.Type.systemBars() or android.view.WindowInsets.Type.ime());panel.setPadding(host.dp(20)+bars.left,host.dp(18)+bars.top,host.dp(20),host.dp(18)+bars.bottom);insets }
        setContentView(overlay);window?.apply { setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT));clearFlags(android.view.WindowManager.LayoutParams.FLAG_DIM_BEHIND);setGravity(Gravity.START or Gravity.CENTER_VERTICAL);setSoftInputMode(android.view.WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE or android.view.WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_HIDDEN) }
    }
    override fun show() {
        super.show();window?.setLayout(ViewGroup.LayoutParams.MATCH_PARENT,ViewGroup.LayoutParams.MATCH_PARENT)
        closing=false;panel.animate().withEndAction(null).cancel();scrim.animate().cancel()
        if(!AppMotion.enabled()){panel.translationX=0f;scrim.alpha=1f;return}
        panel.translationX=-drawerWidth.toFloat();scrim.alpha=0f
        panel.animate().translationX(0f).setDuration(260).setInterpolator(PathInterpolator(.2f,0f,0f,1f)).start();scrim.animate().alpha(1f).setDuration(260).start()
    }
    private fun finishDismiss(){panel.animate().withEndAction(null).cancel();scrim.animate().cancel();super.dismiss();if(host.historyDialog===this)host.historyDialog=null}
    override fun dismiss() {
        if(!AppMotion.enabled()||!isShowing||!host.foreground||host.isFinishing||host.isDestroyed) { finishDismiss();return }
        if(closing)return
        closing=true;panel.animate().cancel();scrim.animate().cancel()
        scrim.animate().alpha(0f).setDuration(200).start();panel.animate().translationX(-drawerWidth.toFloat()).setDuration(200).withEndAction { finishDismiss() }.start()
    }
    @Deprecated("Platform callback") override fun onBackPressed() { dismiss() }
}
