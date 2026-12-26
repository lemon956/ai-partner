package io.partner.companion

import android.animation.ValueAnimator
import android.app.Dialog
import android.view.MotionEvent
import android.view.VelocityTracker
import android.view.View
import android.view.WindowManager

// 底部弹层统一处理入场、背景遮罩、拖动与退出，让各功能菜单共享一致的手势反馈。
/** Bottom anchored surface: synchronized scrim, finger tracking and reversible entrance. */
class MotionSheet(private val host:MainActivity):Dialog(host) {
    var surface:View?=null
    var travel=host.dp(80).toFloat()
    var closing=false;private set
    private var scrim:ValueAnimator?=null
    private var velocity:VelocityTracker?=null
    private var down=0f
    private var offset=0f
    private var dragging=false
    init {window?.setWindowAnimations(0);setCanceledOnTouchOutside(true)}
    override fun show(){super.show();host.openSheets.add(this)}
    fun enter(){
        if(!isShowing||!host.foreground||host.isFinishing||host.isDestroyed){finishDismiss();return}
        closing=false;host.openSheets.add(this)
        val panel=surface?:return
        AppMotion.reset(panel)
        if(!AppMotion.enabled()){dim(.18f);return}
        panel.translationY=travel;panel.alpha=1f;dim(0f)
        panel.animate().translationY(0f).setDuration(AppMotion.SHEET_IN_MS).setInterpolator(AppMotion.enter).start()
        dimTo(.18f,AppMotion.SHEET_IN_MS)
    }
    private fun dim(value:Float){window?.let {w->w.attributes=w.attributes.apply {dimAmount=value}}}
    private fun dimTo(value:Float,duration:Long){scrim?.cancel();scrim=ValueAnimator.ofFloat(window?.attributes?.dimAmount?:0f,value).apply {this.duration=duration;interpolator=if(value==0f)AppMotion.exit else AppMotion.enter;addUpdateListener {dim(it.animatedValue as Float)};start()}}
    // 通过顶部拖动区控制位移，松手后根据当前拖动情况决定复位或关闭。
    fun bindGrip(grip:View){
        grip.contentDescription="向下滑动关闭面板";grip.setOnTouchListener {v,event->
            val panel=surface
            if(panel==null||closing)return@setOnTouchListener false
            when(event.actionMasked){
                MotionEvent.ACTION_DOWN->{down=event.rawY;offset=panel.translationY;dragging=false;velocity?.recycle();velocity=VelocityTracker.obtain();velocity?.addMovement(event);true}
                MotionEvent.ACTION_MOVE->{
                    velocity?.addMovement(event);val distance=event.rawY-down
                    if(distance>host.dp(8)&&!dragging){dragging=true;panel.animate().cancel();scrim?.cancel();offset=panel.translationY}
                    if(dragging){panel.translationY=(offset+distance).coerceIn(0f,travel);panel.alpha=1f;dim(.18f*(1-panel.translationY/travel))};true
                }
                MotionEvent.ACTION_UP,MotionEvent.ACTION_CANCEL->{
                    velocity?.addMovement(event);velocity?.computeCurrentVelocity(1000)
                    val shouldClose=dragging&&event.actionMasked==MotionEvent.ACTION_UP&&(panel.translationY>travel*.28f||((velocity?.yVelocity?:0f)>host.dp(700)&&event.rawY-down>host.dp(12)))
                    velocity?.recycle();velocity=null
                    if(shouldClose)dismiss()else if(dragging){if(AppMotion.enabled()){panel.animate().translationY(0f).alpha(1f).setDuration(180).setInterpolator(AppMotion.enter).start();dimTo(.18f,180)}else{AppMotion.reset(panel);dim(.18f)}}else v.performClick()
                    dragging=false;true
                }
                else->false
            }
        }
    }
    private fun finishDismiss(){scrim?.cancel();scrim=null;surface?.let {it.animate().withEndAction(null).setListener(null).cancel()};velocity?.recycle();velocity=null;host.openSheets.remove(this);super.dismiss()}
    override fun dismiss(){
        if(!isShowing||!host.foreground||host.isFinishing||host.isDestroyed||!AppMotion.enabled()){finishDismiss();return}
        if(closing)return
        closing=true;val panel=surface
        if(panel==null){finishDismiss();return}
        panel.animate().withEndAction(null).cancel();dimTo(0f,AppMotion.SHEET_OUT_MS)
        panel.animate().translationY(travel).setDuration(AppMotion.SHEET_OUT_MS).setInterpolator(AppMotion.exit).withEndAction {finishDismiss()}.start()
    }
    @Deprecated("Platform callback") override fun onBackPressed(){dismiss()}
}
