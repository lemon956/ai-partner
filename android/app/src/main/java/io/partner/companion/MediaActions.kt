package io.partner.companion

import android.app.Dialog
import android.content.ClipData
import android.content.ContentProvider
import android.content.ContentValues
import android.content.Intent
import android.database.Cursor
import android.database.MatrixCursor
import android.graphics.Color
import android.graphics.Matrix
import android.net.Uri
import android.os.ParcelFileDescriptor
import android.provider.OpenableColumns
import android.view.*
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import org.json.JSONObject
import java.io.File
import java.util.UUID

// 用受限的内容地址向其他应用提供已选文件，无需把内部存储路径直接暴露出去。
/** Only explicitly granted, randomly named cache files can be opened by another app. */
class MediaShareProvider:ContentProvider() {
    override fun onCreate()=true
    private fun file(uri:Uri):File {
        require(uri.pathSegments.size==1 && Regex("[a-f0-9-]{36}\\.(jpg|png|wav|mp3|mp4|bin)").matches(uri.lastPathSegment.orEmpty()))
        val root=File(context!!.cacheDir,"shared-media").canonicalFile
        return File(root,uri.lastPathSegment!!).canonicalFile.also {require(it.parentFile==root)}
    }
    override fun getType(uri:Uri)=when(file(uri).extension){"jpg"->"image/jpeg";"png"->"image/png";"wav"->"audio/wav";"mp3"->"audio/mpeg";"mp4"->"video/mp4";else->"application/octet-stream"}
    override fun openFile(uri:Uri,mode:String):ParcelFileDescriptor {require(mode in listOf("r","w","wt","rw"));return ParcelFileDescriptor.open(file(uri),ParcelFileDescriptor.parseMode(mode))}
    override fun query(uri:Uri,projection:Array<out String>?,selection:String?,selectionArgs:Array<out String>?,sortOrder:String?):Cursor {
        val f=file(uri);val columns=(projection?:arrayOf(OpenableColumns.DISPLAY_NAME,OpenableColumns.SIZE)).filter {it in listOf(OpenableColumns.DISPLAY_NAME,OpenableColumns.SIZE)}.toTypedArray()
        return MatrixCursor(columns).apply {addRow(columns.map {if(it==OpenableColumns.SIZE)f.length() else f.name}.toTypedArray())}
    }
    override fun insert(uri:Uri,values:ContentValues?):Uri?=throw UnsupportedOperationException()
    override fun update(uri:Uri,values:ContentValues?,selection:String?,selectionArgs:Array<out String>?)=0
    override fun delete(uri:Uri,selection:String?,selectionArgs:Array<out String>?)=0
    companion object {
        fun create(host:MainActivity,extension:String):Pair<File,Uri> {
            val dir=File(host.cacheDir,"shared-media").apply {mkdirs()}
            dir.listFiles()?.filter {System.currentTimeMillis()-it.lastModified()>86_400_000}?.forEach {it.delete()}
            val f=File(dir,"${UUID.randomUUID()}.$extension").apply {createNewFile()}
            return f to Uri.parse("content://${host.packageName}.media/${f.name}")
        }
    }
}
// 为本次分享构造读取授权，交给系统选择接收应用。
fun MainActivity.shareMedia(data:ByteArray,mime:String,extension:String) {
    val (file,uri)=MediaShareProvider.create(this,extension);file.writeBytes(data)
    startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).apply {type=mime;putExtra(Intent.EXTRA_STREAM,uri);clipData=ClipData.newUri(contentResolver,"媒体",uri);addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)},"分享媒体"))
}
fun MainActivity.showImageActions(image:JSONObject,open:Boolean=true) {
    sheet("图片选项") { dialog ->
        if(open)listRow(this,"查看大图",glyph="image"){dialog.dismiss();showImageViewer(image)}
        listRow(this,"保存到相册",glyph="file"){dialog.dismiss();media.saveImage(image)}
        listRow(this,"分享图片",glyph="share"){dialog.dismiss();media.shareImage(image)}
    }
}
fun MainActivity.showImageViewer(image:JSONObject) {
    val dialog=Dialog(this,android.R.style.Theme_Black_NoTitleBar_Fullscreen)
    val frame=FrameLayout(this).apply {setBackgroundColor(Color.BLACK)}
    val picture=ZoomImage(this).apply {setImageDrawable(media.preview(image,false).drawable);contentDescription="图片，可双指缩放、双击放大、拖动查看；长按打开选项";setOnLongClickListener {showImageActions(image,false);true}}
    frame.addView(picture,FrameLayout.LayoutParams(-1,-1))
    val close=iconButton("close","关闭图片",Color.argb(150,0,0,0),Color.WHITE){dialog.dismiss()}
    frame.addView(close,FrameLayout.LayoutParams(dp(48),dp(48),Gravity.TOP or Gravity.START).apply {setMargins(dp(16),dp(16),dp(16),dp(16))})
    val actions=row().apply {gravity=Gravity.END}
    actions.addView(iconButton("file","保存图片到相册",Color.argb(150,0,0,0),Color.WHITE){media.saveImage(image)})
    actions.addView(iconButton("more","图片更多选项",Color.argb(150,0,0,0),Color.WHITE){showImageActions(image,false)},LinearLayout.LayoutParams(dp(48),dp(48)).apply {leftMargin=dp(12)})
    frame.addView(actions,FrameLayout.LayoutParams(-2,-2,Gravity.BOTTOM or Gravity.END).apply {setMargins(dp(20),dp(20),dp(20),dp(20))})
    picture.setOnClickListener {val visible=if(actions.visibility==View.VISIBLE)View.GONE else View.VISIBLE;actions.visibility=visible;close.visibility=visible}
    frame.setOnApplyWindowInsetsListener {v,i->val b=i.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout());v.setPadding(b.left,b.top,b.right,b.bottom);i}
    dialog.setContentView(frame);dialog.show();dialog.window?.setLayout(-1,-1)
}
// 放大查看时将适配视口的初始比例与用户手势缩放分开处理，便于切换图片后复位。
class ZoomImage(host:MainActivity):ImageView(host) {
    private val transform=Matrix();private var zoom=1f;private var lastX=0f;private var lastY=0f
    private val scale=ScaleGestureDetector(context,object:ScaleGestureDetector.SimpleOnScaleGestureListener(){override fun onScale(d:ScaleGestureDetector):Boolean {val next=(zoom*d.scaleFactor).coerceIn(1f,5f);transform.postScale(next/zoom,next/zoom,d.focusX,d.focusY);zoom=next;imageMatrix=transform;return true}})
    private val gesture=GestureDetector(context,object:GestureDetector.SimpleOnGestureListener(){override fun onDown(e:android.view.MotionEvent)=true;override fun onSingleTapConfirmed(e:android.view.MotionEvent):Boolean {performClick();return true};override fun onLongPress(e:android.view.MotionEvent){performLongClick()};override fun onDoubleTap(e:android.view.MotionEvent):Boolean {if(zoom>1f)fit()else{transform.postScale(2f,2f,e.x,e.y);zoom=2f;imageMatrix=transform};return true}})
    init {scaleType=ScaleType.MATRIX;isClickable=true;isFocusable=true}
    private fun fit(){val d=drawable?:return;if(width==0||height==0||d.intrinsicWidth<=0||d.intrinsicHeight<=0)return;val s=minOf(width.toFloat()/d.intrinsicWidth,height.toFloat()/d.intrinsicHeight);transform.reset();transform.postScale(s,s);transform.postTranslate((width-d.intrinsicWidth*s)/2,(height-d.intrinsicHeight*s)/2);zoom=1f;imageMatrix=transform}
    override fun onSizeChanged(w:Int,h:Int,oldw:Int,oldh:Int){super.onSizeChanged(w,h,oldw,oldh);fit()}
    override fun onTouchEvent(e:android.view.MotionEvent):Boolean {scale.onTouchEvent(e);gesture.onTouchEvent(e);if(e.actionMasked==MotionEvent.ACTION_MOVE&&!scale.isInProgress&&zoom>1f){transform.postTranslate(e.x-lastX,e.y-lastY);imageMatrix=transform};lastX=e.x;lastY=e.y;return true}
    override fun performClick():Boolean=super.performClick()
}
