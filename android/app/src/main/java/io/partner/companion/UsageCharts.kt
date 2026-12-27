package io.partner.companion

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Typeface
import android.text.TextPaint
import android.text.TextUtils
import android.view.MotionEvent
import android.view.View
import android.widget.Toast
import kotlin.math.max

/** Nullable values remain unknown; charts always use a zero baseline and one unit. */
data class UsagePoint(val label:String,val value:Double?)
// 图表和明细共享同一组统计点，按可用宽度安排绘制区域与触摸选择范围。
class UsageChart(context:Context,private val points:List<UsagePoint>,private val horizontal:Boolean,private val format:(Double)->String):View(context) {
    private val density=resources.displayMetrics.density
    private fun d(value:Float)=value*density
    private val text=TextPaint(Paint.ANTI_ALIAS_FLAG).apply { color=Palette.muted;textSize=d(11f)*resources.configuration.fontScale;typeface=Typeface.create("sans-serif",Typeface.NORMAL) }
    private val fill=Paint(Paint.ANTI_ALIAS_FLAG).apply { color=Palette.chart }
    private val grid=Paint(Paint.ANTI_ALIAS_FLAG).apply { color=Palette.line;strokeWidth=d(1f) }
    private var plotStart=d(48f)
    private var touched=-1
    init { contentDescription=points.joinToString("；") { it.label+"："+(it.value?.let(format) ?: "—") };isFocusable=true }
    override fun onMeasure(widthMeasureSpec:Int,heightMeasureSpec:Int) {
        val desiredWidth=if(horizontal)resources.displayMetrics.widthPixels-d(44f).toInt() else max(resources.displayMetrics.widthPixels-d(44f).toInt(),d(points.size*14f+60f).toInt())
        val desiredHeight=d(if(horizontal)points.size*42f+32f else 222f).toInt()
        setMeasuredDimension(resolveSize(desiredWidth,widthMeasureSpec),resolveSize(desiredHeight,heightMeasureSpec))
    }
    // 以当前数据范围计算柱高，标签和金额展示保留原统计单位。
    override fun onDraw(canvas:Canvas) {
        super.onDraw(canvas);val rawMaximum=points.mapNotNull {it.value}.maxOrNull() ?: 0.0;val maximum=if(rawMaximum>0)rawMaximum else 1.0
        if(horizontal) {
            val left=d(112f);val end=width-max(d(70f),text.measureText(format(maximum))+d(12f));val span=max(d(12f),end-left)
            for(tick in 0..4) { val x=left+span*tick/4;canvas.drawLine(x,d(20f),x,height-d(14f),grid) }
            points.forEachIndexed { i,p ->
                val y=d(32f+i*42f);text.color=Palette.ink
                canvas.drawText(TextUtils.ellipsize(p.label,text,d(102f),TextUtils.TruncateAt.END).toString(),0f,y+d(4f),text)
                if(p.value!=null) {fill.color=if(i==touched)Palette.accentText else Palette.chart;canvas.drawRoundRect(left,y-d(9f),left+max(d(1f),(p.value/maximum*span).toFloat()),y+d(9f),d(5f),d(5f),fill)}
                text.color=Palette.muted;canvas.drawText(p.value?.let(format) ?: "—",end+d(8f),y+d(4f),text)
            }
            canvas.drawText("0",left,height-d(1f),text);text.textAlign=Paint.Align.RIGHT;canvas.drawText(format(maximum),left+span,height-d(1f),text);text.textAlign=Paint.Align.LEFT
        } else {
            plotStart=max(d(48f),text.measureText(format(maximum))+d(12f))
            val left=plotStart;val top=d(16f);val bottom=height-d(34f);val end=width-d(12f);val step=(end-left)/max(1,points.size)
            for(tick in 0..4) {val y=bottom-(bottom-top)*tick/4;canvas.drawLine(left,y,end,y,grid);text.textAlign=Paint.Align.RIGHT;canvas.drawText(format(maximum*tick/4),left-d(8f),y+d(4f),text)}
            text.textAlign=Paint.Align.CENTER
            points.forEachIndexed { i,p ->
                val x=left+step*(i+.5f)
                if(p.value==null)canvas.drawText("—",x,bottom-d(6f),text)
                else if(p.value>0) {
                    fill.color=if(i==touched)Palette.trendSelected else Palette.trendBar
                    val barHeight=(p.value/maximum*(bottom-top)).toFloat()
                    canvas.drawRoundRect(x-step*.28f,bottom-max(d(1f),barHeight),x+step*.28f,bottom,d(4f),d(4f),fill)
                }
                if(i%max(1,(points.size+5)/6)==0 || i==points.lastIndex)canvas.drawText(p.label.takeLast(5),x,bottom+d(22f),text)
            };text.textAlign=Paint.Align.LEFT
        }
    }
    override fun onTouchEvent(event:MotionEvent):Boolean {
        if(event.actionMasked!=MotionEvent.ACTION_UP)return true
        touched=if(horizontal)((event.y/density-11)/42).toInt() else ((event.x-plotStart)/max(1f,(width-plotStart-d(12f))/max(1,points.size))).toInt()
        points.getOrNull(touched)?.let {Toast.makeText(context,it.label+"："+(it.value?.let(format) ?: "—"),Toast.LENGTH_SHORT).show()};invalidate();performClick();return true
    }
    override fun performClick():Boolean {super.performClick();return true}
}
