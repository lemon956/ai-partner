package io.partner.companion

import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.animation.StateListAnimator
import android.animation.ValueAnimator
import android.view.View
import android.view.animation.PathInterpolator

/** One motion vocabulary for native screens. No timers, looped decoration, or model state changes. */
object AppMotion {
    const val PAGE_MS=220L
    const val SHEET_IN_MS=260L
    const val SHEET_OUT_MS=180L
    val enter=PathInterpolator(.2f,0f,0f,1f)
    val exit=PathInterpolator(.4f,0f,1f,1f)
    fun enabled()=ValueAnimator.areAnimatorsEnabled()
    fun reset(view:View){view.animate().setListener(null).withEndAction(null).cancel();view.alpha=1f;view.translationX=0f;view.translationY=0f}
    fun page(view:View,forward:Boolean=true,secondary:Boolean=false){
        reset(view)
        if(!enabled())return
        val density=view.resources.displayMetrics.density
        view.alpha=.4f
        if(secondary)view.translationX=(if(forward)24f else -18f)*density else view.translationY=10f*density
        view.animate().alpha(1f).translationX(0f).translationY(0f).setDuration(PAGE_MS).setInterpolator(enter).start()
    }
    fun press(view:View){
        if(!enabled()){view.stateListAnimator=null;return}
        fun scale(to:Float,duration:Long)=AnimatorSet().apply {playTogether(ObjectAnimator.ofFloat(view,View.SCALE_X,to),ObjectAnimator.ofFloat(view,View.SCALE_Y,to));this.duration=duration;interpolator=enter}
        view.stateListAnimator=StateListAnimator().apply {addState(intArrayOf(android.R.attr.state_pressed,android.R.attr.state_enabled),scale(.97f,90));addState(intArrayOf(),scale(1f,140))}
    }
    fun indicator(view:View,selected:Boolean,animate:Boolean){
        view.animate().cancel()
        if(!animate||!enabled()){view.scaleX=1f;view.scaleY=1f;return}
        view.scaleX=if(selected).92f else 1.04f;view.scaleY=if(selected).92f else 1.04f
        view.animate().scaleX(1f).scaleY(1f).setDuration(180).setInterpolator(enter).start()
    }
}
