package io.partner.companion

import android.content.Context
import android.graphics.Canvas
import android.graphics.ColorFilter
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PixelFormat
import android.graphics.drawable.Drawable
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.StateListDrawable
import android.widget.Switch

// 自绘开关轨道和滑块，将选中状态与主题颜色同步，浅色背景下也要保持清晰的开关边界。
/** Standard Android switch gestures/semantics with owned, visible track and thumb assets. */
class AppSwitch(context:Context):Switch(context) {
    init {
        fun px(v:Int)=(v*resources.displayMetrics.density).toInt()
        showText=false;splitTrack=false;switchMinWidth=px(52);thumbTextPadding=0;minimumWidth=px(56);minimumHeight=px(48);setPadding(0,0,0,0)
        trackTintList=null;thumbTintList=null
        fun track(on:Boolean)=GradientDrawable().apply {shape=GradientDrawable.RECTANGLE;setSize(px(52),px(32));cornerRadius=px(16).toFloat();setColor(if(on)Palette.switchOn else Palette.switchOff);setStroke(px(2),if(on)Palette.switchOn else Palette.switchOutline)}
        trackDrawable=StateListDrawable().apply {addState(intArrayOf(android.R.attr.state_checked),track(true));addState(intArrayOf(),track(false))}
        thumbDrawable=object:Drawable(){
            private val paint=Paint(Paint.ANTI_ALIAS_FLAG)
            override fun getIntrinsicWidth()=px(28)
            override fun getIntrinsicHeight()=px(28)
            override fun isStateful()=true
            override fun onStateChange(states:IntArray):Boolean{invalidateSelf();return true}
            override fun draw(canvas:Canvas){
                val on=state.contains(android.R.attr.state_checked);val r=px(12).toFloat();val x=bounds.exactCenterX();val y=bounds.exactCenterY()
                paint.style=Paint.Style.FILL;paint.color=if(on)Palette.switchThumbOn else Palette.switchThumbOff;canvas.drawCircle(x,y,r,paint)
                paint.style=Paint.Style.STROKE;paint.strokeWidth=px(2).toFloat();paint.strokeCap=Paint.Cap.ROUND;paint.strokeJoin=Paint.Join.ROUND;paint.color=if(on)Palette.switchOn else Palette.switchOff
                if(on)canvas.drawPath(Path().apply {moveTo(x-px(5),y);lineTo(x-px(1),y+px(4));lineTo(x+px(6),y-px(4))},paint)
                else canvas.drawLine(x-px(4),y,x+px(4),y,paint)
            }
            override fun setAlpha(alpha:Int){paint.alpha=alpha;invalidateSelf()}
            override fun setColorFilter(filter:ColorFilter?){paint.colorFilter=filter;invalidateSelf()}
            @Deprecated("Drawable contract") override fun getOpacity()=PixelFormat.TRANSLUCENT
        }
    }
}
