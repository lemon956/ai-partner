package io.partner.companion

import android.content.res.ColorStateList
import android.graphics.*
import android.graphics.drawable.Drawable
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.view.Gravity
import android.view.View
import android.widget.*

// 原生页面共用的语义色。主题切换在此计算实际颜色，业务页面只选择背景、正文和强调色等用途。
object Palette {
    var dark=false; private set
    var sky=false; private set
    fun configure(configuration:android.content.res.Configuration,skyTheme:Boolean=false) {
        dark=configuration.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK==android.content.res.Configuration.UI_MODE_NIGHT_YES
        sky=skyTheme
    }
    private fun tone(light:Int,night:Int,skyLight:Int=light,skyNight:Int=night):Int {
        val rgb=if(sky) { if(dark) skyNight else skyLight } else { if(dark) night else light }
        return Color.BLACK or rgb
    }
    val canvas get()=tone(0xFFFFFF,0x141619,0xF3F8FD,0x122337)
    val surface get()=tone(0xFFFFFF,0x1E2125,0xFFFFFF,0x1B3148)
    val ink get()=tone(0x202427,0xF1F2F4,0x142F48,0xF0F6FF)
    val muted get()=tone(0x61666C,0xB9BDC4,0x415B74,0xB4CBE0)
    val accent get()=tone(0x222629,0xE6E8EC,0x2367A6,0x9FCFFB)
    val onAccent get()=tone(0xFFFFFF,0x202327,0xFFFFFF,0x102D4A)
    val accentText get()=tone(0x30353B,0xE6E8EC,0x154E86,0xC6E4FF)
    val soft get()=tone(0xECEEF1,0x32363C,0xDCEEFF,0x2B4C6C)
    val chart get()=tone(0x505966,0xB8C2CE,0x3978B6,0x99CDFB)
    val trendBar get()=tone(0x3978DE,0x79AFFF)
    val trendSelected get()=tone(0x1752B4,0xB4D5FF)
    val inset get()=tone(0xF4F6F6,0x282C31,0xE8F1FA,0x243E56)
    val line get()=tone(0xDFE3E4,0x41464E,0xD5E2EE,0x425D74)
    val sentBubble get()=tone(0xD9E7FC,0x2D486B,0x2B6CAF,0x285C91)
    val receivedBubble get()=tone(0xF3F4F6,0x282C31,0xFFFFFF,0x1B3148)
    val pinnedSurface get()=tone(0xF4F5F7,0x32363C,0xE8F1E1,0x254137)
    val sentInk get()=if(sky)Color.WHITE else ink
    val highlight get()=if(sky)tone(0x43673C,0xB2DA9C) else if(dark)accent else accentText
    val secondaryControl get()=if(dark||sky)surface else inset
    val switchOff get()=tone(0xE5E8E9,0x33373D)
    val switchOutline get()=tone(0x656B70,0xB5BAC2)
    val switchOn get()=if(sky)accent else highlight
    val switchThumbOn get()=tone(0xFFFFFF,0x202327,0xFFFFFF,0x102D4A)
    val switchThumbOff get()=tone(0x50565B,0xBDC1C9)
    val danger get()=tone(0xA43837,0xFFB4AB)
    val dangerFill=Color.rgb(177,63,59)
    val dangerSoft get()=tone(0xF9E7E3,0x4A2421)
    val callCanvas=Color.rgb(18,21,26)
    val callGlass=Color.argb(170,28,32,39)
    val callButton=Color.rgb(65,73,83)
    val callActive=Color.rgb(231,236,243)
    val callSurface=Color.rgb(55,63,74)
    val callInk=Color.rgb(241,244,248)
    val callMuted=Color.rgb(194,201,210)
}

// 统一定义间距和触摸尺寸，图标可以较小，但外围点击区域仍需方便手指操作。
object UiSpace { const val xs=4;const val sm=8;const val md=12;const val page=20;const val section=24;const val large=32 }

// 用画布绘制各页面共用的线性图标，按控件尺寸缩放路径以适配不同屏幕密度。
/** App-owned vector strokes; no icon font, image service, or cross-platform runtime. */
class Glyph(private val name:String,private val color:Int=Palette.ink,private val stroke:Float=1.7f):Drawable() {
    override fun draw(canvas:Canvas) {
        val save=canvas.save();canvas.translate(bounds.left.toFloat(),bounds.top.toFloat());canvas.scale(bounds.width()/24f,bounds.height()/24f)
        val p=Paint(Paint.ANTI_ALIAS_FLAG).apply { this.color=this@Glyph.color;style=Paint.Style.STROKE;strokeWidth=stroke;strokeCap=Paint.Cap.ROUND;strokeJoin=Paint.Join.ROUND }
        fun line(x:Float,y:Float,a:Float,b:Float)=canvas.drawLine(x,y,a,b,p)
        fun path(block:Path.()->Unit)=canvas.drawPath(Path().apply(block),p)
        when(name) {
            "pin"->{path {moveTo(12f,22f);cubicTo(8f,18f,4f,14f,4f,10f);cubicTo(4f,0f,20f,0f,20f,10f);cubicTo(20f,14f,16f,18f,12f,22f)};canvas.drawCircle(12f,10f,2.7f,p)}
            "captions"->{canvas.drawRoundRect(2f,4f,22f,20f,4f,4f,p);line(6f,10f,8f,10f);line(12f,10f,18f,10f);line(6f,14f,12f,14f);line(16f,14f,18f,14f)}
            "lens"->{
                for(i in 0..3){
                    path {moveTo(3f,8f);lineTo(3f,5f);quadTo(3f,3f,5f,3f);lineTo(8f,3f)}
                    canvas.rotate(90f,12f,12f)
                }
                canvas.drawCircle(12f,12f,3f,p)
            }
            "portrait"->{canvas.drawCircle(12f,12f,9f,p);canvas.drawCircle(12f,10f,3f,p);path {moveTo(6f,18.5f);cubicTo(7f,13f,17f,13f,18f,18.5f)}}
            "interrupt"->canvas.drawRoundRect(5f,5f,19f,19f,3f,3f,p)
            "minus"->line(5f,12f,19f,12f)
            "focus"->{canvas.drawCircle(12f,12f,7f,p);canvas.drawCircle(12f,12f,2f,p);line(12f,2f,12f,5f);line(12f,19f,12f,22f);line(2f,12f,5f,12f);line(19f,12f,22f,12f)}
            "expand"->{path {moveTo(13f,4f);lineTo(20f,4f);lineTo(20f,11f);moveTo(4f,13f);lineTo(4f,20f);lineTo(11f,20f)};line(5f,19f,19f,5f)}
            "layers"->{path {moveTo(2f,8f);lineTo(12f,3f);lineTo(22f,8f);lineTo(12f,13f);close()};for(y in listOf(12f,16f))path {moveTo(2f,y);lineTo(12f,y+5);lineTo(22f,y)}}
            "direction"->path {moveTo(3f,11f);lineTo(21f,3f);lineTo(13f,21f);lineTo(11f,13f);close()}
            "menu"->{line(4f,6f,20f,6f);line(4f,12f,16f,12f);line(4f,18f,20f,18f)}
            "phone"->path { moveTo(7f,3.5f);lineTo(10f,8f);lineTo(7.8f,10.4f);cubicTo(9.2f,13f,11f,14.8f,13.8f,16.2f);lineTo(16f,14f);lineTo(20.5f,17f);lineTo(19f,20.5f);cubicTo(12f,22f,2f,12f,3.5f,5f);close() }
            "new"->{path { moveTo(18f,13f);lineTo(18f,18f);quadTo(18f,20f,16f,20f);lineTo(5f,20f);quadTo(3f,20f,3f,18f);lineTo(3f,7f);quadTo(3f,5f,5f,5f);lineTo(11f,5f) };path { moveTo(10f,14f);lineTo(11f,10f);lineTo(18f,3f);lineTo(21f,6f);lineTo(14f,13f);close() } }
            "plus"->{line(5f,12f,19f,12f);line(12f,5f,12f,19f)}
            "close"->{line(6f,6f,18f,18f);line(18f,6f,6f,18f)}
            "back"->{line(14f,5f,7f,12f);line(7f,12f,14f,19f)}
            "chevron"->{line(9f,6f,15f,12f);line(15f,12f,9f,18f)}
            "pencil"->{
                path { moveTo(4f,15.5f);lineTo(15.5f,4f);quadTo(17f,2.5f,18.5f,4f);lineTo(20f,5.5f);quadTo(21.5f,7f,20f,8.5f);lineTo(8.5f,20f);lineTo(3f,21f);close() }
                line(14f,5.5f,18.5f,10f)
            }
            "send"->{line(12f,19f,12f,5f);line(6f,11f,12f,5f);line(12f,5f,18f,11f)}
            "stop"->{p.style=Paint.Style.FILL;canvas.drawRoundRect(6f,6f,18f,18f,3f,3f,p)}
            "keyboard"->{canvas.drawRoundRect(2f,5f,22f,19f,3f,3f,p);for(x in listOf(6f,10f,14f,18f)){line(x,9f,x,10f)};line(6f,15f,18f,15f)}
            "mic"->{canvas.drawRoundRect(9f,3f,15f,15f,3f,3f,p);path { moveTo(5f,11f);cubicTo(5f,21f,19f,21f,19f,11f) };line(12f,19f,12f,22f)}
            "mute"->{canvas.drawRoundRect(9f,3f,15f,15f,3f,3f,p);path { moveTo(5f,11f);cubicTo(5f,21f,19f,21f,19f,11f) };line(3f,3f,21f,21f)}
            "chat"->path { moveTo(6f,4f);lineTo(18f,4f);quadTo(21f,4f,21f,7f);lineTo(21f,15f);quadTo(21f,18f,18f,18f);lineTo(9f,18f);lineTo(4f,21f);lineTo(4f,17f);quadTo(2f,16f,2f,14f);lineTo(2f,7f);quadTo(2f,4f,6f,4f);close() }
            "memory","leaf"->{path { moveTo(4f,18f);cubicTo(1f,7f,10f,2f,21f,3f);cubicTo(21f,14f,17f,22f,6f,20f) };path { moveTo(3f,22f);quadTo(10f,12f,17f,7f) } }
            "calendar"->{canvas.drawRoundRect(3f,5f,21f,21f,4f,4f,p);line(3f,10f,21f,10f);line(8f,3f,8f,7f);line(16f,3f,16f,7f);p.style=Paint.Style.FILL;canvas.drawCircle(8f,15f,1f,p);canvas.drawCircle(15f,15f,1f,p)}
            "person"->{canvas.drawCircle(12f,8f,4f,p);path { moveTo(4f,21f);cubicTo(4f,13f,20f,13f,20f,21f) } }
            "search"->{canvas.drawCircle(10.5f,10.5f,6.5f,p);line(16f,16f,21f,21f)}
            "camera"->{canvas.drawRoundRect(3f,7f,21f,21f,3f,3f,p);path {moveTo(7f,7f);lineTo(9f,3f);lineTo(15f,3f);lineTo(17f,7f)};canvas.drawCircle(12f,13.5f,4f,p)}
            "file"->path {moveTo(5f,3f);lineTo(14f,3f);lineTo(20f,9f);lineTo(20f,21f);lineTo(5f,21f);close();moveTo(14f,3f);lineTo(14f,9f);lineTo(20f,9f)}
            "video"->{canvas.drawRoundRect(2f,6f,16f,20f,3f,3f,p);path {moveTo(16f,10f);lineTo(22f,7f);lineTo(22f,19f);lineTo(16f,16f)}}
            "share"->{canvas.drawCircle(18f,5f,3f,p);canvas.drawCircle(6f,12f,3f,p);canvas.drawCircle(18f,20f,3f,p);line(9f,10.5f,15f,6.5f);line(9f,14f,15f,18f)}
            "image"->{canvas.drawRoundRect(3f,3f,21f,21f,4f,4f,p);canvas.drawCircle(8f,8f,1.5f,p);path { moveTo(3f,17f);lineTo(9f,11f);lineTo(14f,16f);lineTo(17f,13f);lineTo(21f,17f) } }
            "volume"->{path { moveTo(4f,9f);lineTo(8f,9f);lineTo(13f,5f);lineTo(13f,19f);lineTo(8f,15f);lineTo(4f,15f);close() };path { moveTo(17f,8f);quadTo(21f,12f,17f,16f) } }
            "copy"->{canvas.drawRoundRect(8f,7f,20f,21f,3f,3f,p);path { moveTo(15f,3f);lineTo(7f,3f);quadTo(4f,3f,4f,6f);lineTo(4f,16f) } }
            "grid"->{for(x in listOf(3f,13.5f))for(y in listOf(3f,13.5f))canvas.drawRoundRect(x,y,x+7.5f,y+7.5f,2f,2f,p)}
            "more"->{p.style=Paint.Style.FILL;listOf(5f,12f,19f).forEach { canvas.drawCircle(it,12f,1.5f,p) } }
            "bell"->{path { moveTo(4f,17f);quadTo(7f,15f,7f,10f);cubicTo(7f,3f,17f,3f,17f,10f);quadTo(17f,15f,20f,17f);close() };path { moveTo(9f,21f);quadTo(12f,23f,15f,21f) } }
            "check"->path { moveTo(5f,12f);lineTo(10f,17f);lineTo(20f,6f) }
            "server","link"->{canvas.drawRoundRect(3f,4f,21f,20f,4f,4f,p);line(3f,12f,21f,12f);canvas.drawCircle(7f,8f,.7f,p);canvas.drawCircle(7f,16f,.7f,p);line(12f,8f,17f,8f);line(12f,16f,17f,16f)}
            "usage"->{line(5f,20f,5f,11f);line(12f,20f,12f,4f);line(19f,20f,19f,8f)}
            "export"->{path { moveTo(4f,14f);lineTo(4f,20f);lineTo(20f,20f);lineTo(20f,14f) };line(12f,3f,12f,15f);line(7f,10f,12f,15f);line(12f,15f,17f,10f)}
            "star"->path { moveTo(12f,3f);lineTo(15f,9f);lineTo(22f,10f);lineTo(17f,15f);lineTo(18f,22f);lineTo(12f,18f);lineTo(6f,22f);lineTo(7f,15f);lineTo(2f,10f);lineTo(9f,9f);close() }
            else->{canvas.drawCircle(12f,12f,8f,p);line(12f,7f,12f,13f);canvas.drawCircle(12f,17f,.5f,p)}
        }
        canvas.restoreToCount(save)
    }
    override fun setAlpha(alpha:Int) { }
    override fun setColorFilter(colorFilter:ColorFilter?) { }
    @Deprecated("Drawable contract") override fun getOpacity()=PixelFormat.TRANSLUCENT
    override fun getIntrinsicWidth()=24
    override fun getIntrinsicHeight()=24
}

fun MainActivity.rounded(color:Int,radius:Int=24)=GradientDrawable().apply { setColor(color);cornerRadius=dp(radius).toFloat() }
fun MainActivity.ripple(color:Int=Color.TRANSPARENT,radius:Int=24)=RippleDrawable(ColorStateList.valueOf(0x15396F56),rounded(color,radius),rounded(Color.WHITE,radius))
fun MainActivity.icon(name:String,color:Int=Palette.accent,size:Int=24)=ImageView(this).apply { setImageDrawable(Glyph(name,color));layoutParams=LinearLayout.LayoutParams(dp(size),dp(size));scaleType=ImageView.ScaleType.FIT_CENTER }
fun MainActivity.iconButton(name:String,description:String,fill:Int=Color.TRANSPARENT,tint:Int=Palette.ink,size:Int=48,action:()->Unit)=ImageButton(this).apply {
    contentDescription=description;tooltipText=description;setImageDrawable(Glyph(name,tint));scaleType=ImageView.ScaleType.FIT_CENTER;setPadding(dp(12),dp(12),dp(12),dp(12));background=ripple(fill,size/2);layoutParams=LinearLayout.LayoutParams(dp(size),dp(size)).apply {leftMargin=dp(4);rightMargin=dp(4)};AppMotion.press(this);setOnClickListener { try { action() } catch(e:Exception) { alert("操作未完成",friendly(e)) } }
}
fun MainActivity.caption(text:String)=label(text,13).apply { setTextColor(Palette.muted);setLineSpacing(dp(3).toFloat(),1f) }
fun MainActivity.primaryButton(title:String,action:()->Unit)=button(title,action).apply { setTextColor(Palette.onAccent);background=ripple(Palette.accent,16);layoutParams=LinearLayout.LayoutParams(-1,dp(52)).apply { topMargin=dp(12) };typeface=Typeface.create("sans-serif-medium",Typeface.NORMAL) }
fun MainActivity.sectionTitle(title:String) { body.addView(caption(title).apply { setPadding(dp(4),dp(20),0,dp(10));letterSpacing=.035f }) }
fun MainActivity.divider(parent:LinearLayout=body) { parent.addView(View(this).apply { setBackgroundColor(Palette.line) },LinearLayout.LayoutParams(-1,dp(1)).apply { leftMargin=dp(4);rightMargin=dp(4) }) }
// 通用设置行把主标题、说明、尾部状态和点击行为组合在同一行，减少页面间的布局偏差。
fun MainActivity.listRow(parent:LinearLayout=body,title:String,subtitle:String="",glyph:String="",trailing:String="",action:()->Unit):LinearLayout {
    val row=row().apply { minimumHeight=dp(72);setPadding(dp(6),dp(8),dp(6),dp(8));background=ripple();isClickable=true;isFocusable=true;contentDescription=listOf(title,subtitle).filter { it.isNotBlank() }.joinToString("，");setOnClickListener { try { action() } catch(e:Exception) { alert("操作未完成",friendly(e)) } } }
    if(glyph.isNotEmpty())row.addView(icon(glyph,Palette.accent,22),LinearLayout.LayoutParams(dp(22),dp(22)).apply { rightMargin=dp(14) })
    val text=column();text.addView(label(title,16).apply { maxLines=2 });if(subtitle.isNotBlank())text.addView(caption(subtitle).apply { maxLines=2 })
    row.addView(text,LinearLayout.LayoutParams(0,-2,1f));if(trailing.isNotBlank())row.addView(caption(trailing).apply { setPadding(dp(10),0,dp(8),0) });row.addView(icon("chevron",Palette.muted,16));parent.addView(row,LinearLayout.LayoutParams(-1,-2));return row
}
fun MainActivity.chip(title:String,selected:Boolean=false,action:()->Unit)=button(title,action).apply { setTextColor(if(selected) Palette.accentText else Palette.muted);background=ripple(if(selected) Palette.soft else Color.TRANSPARENT,22);layoutParams=LinearLayout.LayoutParams(-2,dp(48)).apply { rightMargin=dp(8) };setPadding(dp(16),0,dp(16),0);isSelected=selected }
fun MainActivity.emptyState(title:String,copy:String="",glyph:String="leaf",parent:LinearLayout=body,actionTitle:String="",action:()->Unit={}) {
    val group=column().apply { gravity=Gravity.CENTER;setPadding(dp(24),dp(48),dp(24),dp(40)) }
    group.addView(icon(glyph,Palette.accent,36));group.addView(label(title,19,true).apply { gravity=Gravity.CENTER;setPadding(0,dp(18),0,dp(6)) });if(copy.isNotBlank())group.addView(caption(copy).apply { gravity=Gravity.CENTER });if(actionTitle.isNotBlank())group.addView(button(actionTitle,action).apply { background=ripple(Palette.soft,24) });parent.addView(group,LinearLayout.LayoutParams(-1,-2))
}

fun MainActivity.sectionLabel(parent:LinearLayout,title:String) {
    parent.addView(label(title,13,true).apply {setTextColor(Palette.muted);setPadding(0,dp(UiSpace.section),0,dp(UiSpace.sm));setAccessibilityHeading(true)})
}
fun MainActivity.badge(text:String,fill:Int=Palette.soft,foreground:Int=Palette.accentText)=label(text,12,true).apply {
    background=rounded(fill,8);setTextColor(foreground);setPadding(dp(8),dp(3),dp(8),dp(3))
}
fun MainActivity.searchBar(hint:String,value:String,search:(String)->Unit):EditText {
    val shell=row().apply { background=rounded(Palette.inset,16);setPadding(dp(12),dp(2),dp(2),dp(2)) }
    val field=input(hint,value).apply {background=null;contentDescription=hint;setPadding(dp(10),dp(10),dp(6),dp(10));imeOptions=android.view.inputmethod.EditorInfo.IME_ACTION_SEARCH;setOnEditorActionListener {_,action,_->if(action==android.view.inputmethod.EditorInfo.IME_ACTION_SEARCH){search(text.toString());true}else false}}
    shell.addView(field,LinearLayout.LayoutParams(0,-2,1f));shell.addView(iconButton("search","执行搜索") {search(field.text.toString())})
    body.addView(shell,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12);bottomMargin=dp(12)})
    return field
}
