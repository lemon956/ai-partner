package io.partner.companion

import android.graphics.*
import android.os.SystemClock
import android.view.*
import kotlin.math.*

// Normalised Web Mercator coordinates. Keep the original WGS84 pin separate
// from the viewport so an app handoff cannot navigate to a panned screen centre.
// 地图相机负责缩放层级、中心位置和像素偏移的换算，手势与绘制使用同一套坐标。
internal class MapCamera(val pin:MapPoint,private val density:Float,accuracy:Double?,var maxZoom:Int) {
    private val latitude=pin.lat.coerceIn(-85.05112878,85.05112878)
    private val px=(pin.lon+180)/360
    private val py=(1-asinh(tan(Math.toRadians(latitude)))/Math.PI)/2
    private val circumference=40_075_016.686*cos(Math.toRadians(latitude))
    private val initial=min(15.0,log2(circumference*46/(256*(accuracy?:1.0).coerceAtLeast(1.0)))).coerceAtLeast(2.0)
    var x=px; private set
    var y=py; private set
    var zoom=initial.coerceAtMost(maxZoom.toDouble()); private set
    val world get()=256*density*2.0.pow(zoom)
    val markerX get()=(px-x-round(px-x))*world
    val markerY get()=(py-y)*world
    fun pixels(meters:Double)=meters*world/circumference
    fun reset(){x=px;y=py;zoom=initial.coerceAtMost(maxZoom.toDouble())}
    fun pan(dx:Double,dy:Double){
        x=(x+dx/world).let {it-floor(it)}
        y=(y+dy/world).coerceIn(0.0,1.0)
    }
    // 缩放时保持手指焦点对应的地点稳定，降低地图在缩放前后的跳动。
    fun scale(steps:Double,fx:Double,fy:Double){
        val before=world
        zoom=(zoom+steps).coerceIn(2.0,maxZoom.toDouble())
        pan(fx*(world/before-1),fy*(world/before-1))
    }
}

/** Thumbnail leaves all touch handling to the message. Only the expanded map claims drags. */
@android.annotation.SuppressLint("ViewConstructor") // Programmatic only. Host and tile store are mandatory.
internal class PlaceMapView(
    private val host:MainActivity, private val interactive:Boolean, private var tiles:TileStore,
    source:MapSource, private val status:(String,Boolean)->Unit,
    private var options:MapOptions=MapOptions()
):View(host) {
    var source=source; private set
    var camera:MapCamera?=null; private set
    private var accuracy:Double?=null
    private val paint=Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val dst=RectF()
    private val src=Rect()
    private val visible=Rect()
    private val keys=android.util.LongSparseArray<MapTile>()
    private val inFlight=mutableSetOf<MapTile>()
    private val failures=mutableSetOf<MapTile>()
    private var lastMove=-1000L
    private var lastState=""
    private val drawAfterMove=Runnable {invalidate()}
    var onVisible:(()->Unit)?=null
    private val pin=Path().apply {
        moveTo(0f,0f);cubicTo(-3f,-4f,-12f,-12f,-12f,-20f)
        cubicTo(-12f,-36f,12f,-36f,12f,-20f);cubicTo(12f,-12f,3f,-4f,0f,0f);close()
    }
    init {
        setBackgroundColor(Palette.inset)
        if(interactive){contentDescription="地图，可拖动、双指缩放或双击放大";isFocusable=true}
        else importantForAccessibility=IMPORTANT_FOR_ACCESSIBILITY_NO
    }
    fun display(place:MapPlace){
        val point=place.point?:return
        if(abs(point.lat)>85.05112878){status("该纬度超出底图范围",false);return}
        accuracy=place.accuracy
        camera=MapCamera(point,resources.displayMetrics.density,accuracy,options.maxZoom(source))
        retry()
    }
    fun changeSource(value:MapSource,next:MapOptions=options,store:TileStore=tiles){
        if(tiles!==store)inFlight.clear()
        tiles=store;options=next;source=value
        keys.clear()
        camera?.maxZoom=options.maxZoom(value)
        camera?.scale(0.0,0.0,0.0)
        retry()
    }
    fun retry(){failures.clear();lastState="";invalidate()}
    fun recenter(){camera?.reset();moved()}
    fun zoom(steps:Double,fx:Float=width/2f,fy:Float=height/2f){
        camera?.scale(steps,fx-width/2.0,fy-height/2.0)
        moved()
    }
    private fun moved(){
        lastMove=SystemClock.uptimeMillis()
        removeCallbacks(drawAfterMove);postDelayed(drawAfterMove,110)
        postInvalidateOnAnimation()
    }
    private val pinch by lazy {ScaleGestureDetector(context,object:ScaleGestureDetector.SimpleOnScaleGestureListener(){
        override fun onScale(d:ScaleGestureDetector):Boolean {
            if(d.scaleFactor.isFinite()&&d.scaleFactor>0f)zoom(log2(d.scaleFactor.toDouble()),d.focusX,d.focusY)
            return true
        }
    }).apply {isQuickScaleEnabled=false}}
    private val drag by lazy {GestureDetector(context,object:GestureDetector.SimpleOnGestureListener(){
        override fun onDown(e:MotionEvent)=true
        override fun onDoubleTap(e:MotionEvent):Boolean {zoom(1.0,e.x,e.y);return true}
        override fun onSingleTapConfirmed(e:MotionEvent):Boolean {performClick();return true}
        override fun onScroll(e1:MotionEvent?,e2:MotionEvent,dx:Float,dy:Float):Boolean {
            if(!pinch.isInProgress && e2.pointerCount==1){camera?.pan(dx.toDouble(),dy.toDouble());moved()}
            return true
        }
    })}
    override fun performClick()=super.performClick()
    // GestureDetector calls performClick on a confirmed single tap, after ruling out drag and double tap.
    @android.annotation.SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event:MotionEvent):Boolean {
        if(!interactive)return super.onTouchEvent(event)
        pinch.onTouchEvent(event);drag.onTouchEvent(event)
        return true
    }
    private val scrolled=ViewTreeObserver.OnScrollChangedListener {
        if(getLocalVisibleRect(visible))postInvalidateOnAnimation()
    }
    override fun onAttachedToWindow(){
        super.onAttachedToWindow()
        if(!interactive)viewTreeObserver.addOnScrollChangedListener(scrolled)
    }
    override fun onDetachedFromWindow(){
        if(!interactive && viewTreeObserver.isAlive)viewTreeObserver.removeOnScrollChangedListener(scrolled)
        removeCallbacks(drawAfterMove);super.onDetachedFromWindow()
    }
    override fun onWindowVisibilityChanged(visibility:Int){
        super.onWindowVisibilityChanged(visibility)
        if(visibility==VISIBLE)invalidate()
    }
    // 只为可见区域安排瓦片读取，视图离开窗口后避免继续为旧画面更新。
    private fun request(key:MapTile){
        if(key in failures || inFlight.size>=12 || !inFlight.add(key))return
        val store=tiles
        store.fetch(key){ok->
            if(tiles!==store)return@fetch
            inFlight.remove(key)
            if(!ok && key.source==source){
                if(failures.size>=256)failures.remove(failures.first())
                failures.add(key)
            }
            if(isAttachedToWindow)postInvalidateOnAnimation()
        }
    }
    // Reuse immutable keys during pan/zoom. Each axis needs at most 19 bits at zoom 19.
    private fun tile(z:Int,x:Int,y:Int):MapTile{
        val index=(z.toLong() shl 40) or (x.toLong() shl 20) or y.toLong()
        keys[index]?.let {return it}
        if(keys.size()>=256)keys.clear()
        return MapTile(source,z,x,y).also {keys.put(index,it)}
    }
    // 按当前相机位置绘制底图和地点标记，缓存未命中时等待异步结果再重绘。
    override fun onDraw(canvas:Canvas){
        super.onDraw(canvas)
        if(!host.foreground || !host.privacy.allowed("maps"))return
        if(!options.available(source)){
            val message="图源未配置 · 切换地图来源"
            if(lastState!=message){lastState=message;post {if(isAttachedToWindow && lastState==message)status(message,true)}}
            return
        }
        if(interactive)visible.set(0,0,width,height) else if(!getLocalVisibleRect(visible))return
        onVisible?.let {start->post {
            if(onVisible===start && isAttachedToWindow && host.foreground && host.privacy.allowed("maps")){
                onVisible=null;start()
            }
        }}
        val c=camera?:return
        val z=floor(c.zoom).toInt()
        val n=1 shl z
        val side=c.world/n
        val left=width/2.0-c.x*c.world
        val top=height/2.0-c.y*c.world
        val moving=SystemClock.uptimeMillis()-lastMove<96
        var drawn=0;var missing=0;var errors=0
        for(row in max(0,floor((visible.top-top)/side).toInt())..min(n-1,ceil((visible.bottom-top)/side).toInt()-1)){
            for(col in floor((visible.left-left)/side).toInt() until ceil((visible.right-left)/side).toInt()){
                val key=tile(z,Math.floorMod(col,n),row)
                val bitmap=tiles.peek(key)
                val l=left+col*side;val t=top+row*side
                dst.set(l.roundToInt().toFloat(),t.roundToInt().toFloat(),(l+side).roundToInt().toFloat(),(t+side).roundToInt().toFloat())
                if(bitmap!=null){
                    paint.alpha=255;canvas.drawBitmap(bitmap,null,dst,paint);drawn++
                }else{
                    missing++
                    if(key in failures)errors++ else if(!moving)request(key)
                    // A cached parent keeps the ground visible while zooming in.
                    for(level in 1..min(z,3)){
                        val parent=tiles.peek(tile(z-level,key.x shr level,key.y shr level))?:continue
                        val size=256 shr level
                        val sx=(key.x*size)%256;val sy=(key.y*size)%256
                        src.set(sx,sy,sx+size,sy+size)
                        paint.alpha=210;canvas.drawBitmap(parent,src,dst,paint);drawn++;break
                    }
                }
            }
        }
        val text=when {
            errors>0 && errors==missing -> if(drawn==0)"底图加载失败" else "部分底图未加载"
            drawn==0 -> "正在加载地图…"
            else -> ""
        }
        if(lastState!=text){lastState=text;post {if(isAttachedToWindow&&lastState==text)status(text,errors>0)}}
        if(drawn>0)drawPin(canvas,c)
    }
    private fun drawPin(canvas:Canvas,c:MapCamera){
        val x=(width/2.0+c.markerX).toFloat();val y=(height/2.0+c.markerY).toFloat()
        val d=resources.displayMetrics.density
        val green=Color.rgb(26,105,76)
        paint.style=Paint.Style.FILL
        accuracy?.let {
            val r=c.pixels(it).toFloat()
            if(r>=6*d && r<4*max(width,height)){
                paint.color=Color.argb(35,26,105,76);canvas.drawCircle(x,y,r,paint)
                paint.color=Color.argb(145,26,105,76);paint.style=Paint.Style.STROKE;paint.strokeWidth=d;canvas.drawCircle(x,y,r,paint)
            }
        }
        canvas.save();canvas.translate(x,y);canvas.scale(d,d)
        paint.style=Paint.Style.STROKE;paint.strokeWidth=3f;paint.color=Color.WHITE;canvas.drawPath(pin,paint)
        paint.style=Paint.Style.FILL;paint.color=green;canvas.drawPath(pin,paint)
        paint.color=Color.WHITE;canvas.drawCircle(0f,-20f,4.5f,paint)
        canvas.restore()
    }
}
