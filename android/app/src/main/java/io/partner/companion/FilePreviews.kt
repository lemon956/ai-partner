package io.partner.companion

import android.content.Intent
import android.graphics.ImageDecoder
import android.net.Uri
import android.view.Gravity
import android.widget.LinearLayout
import android.widget.ImageView
import java.io.File

// 依据内容类型选择本地预览方式，未知格式保留原始文件名和打开入口。
fun MainActivity.localFilePreview(file:File,mime:String,name:String):android.view.View {
 val group=column().apply {setPadding(0,dp(8),0,dp(8))}
 if(mime.startsWith("image/")){
  val bitmap=runCatching {ImageDecoder.decodeBitmap(ImageDecoder.createSource(file)){d,info,_->val scale=minOf(1.0,720.0/maxOf(info.size.width,info.size.height));d.setTargetSize((info.size.width*scale).toInt().coerceAtLeast(1),(info.size.height*scale).toInt().coerceAtLeast(1))}}.getOrNull()
  if(bitmap!=null){group.addView(ImageView(this).apply {setImageBitmap(bitmap);scaleType=ImageView.ScaleType.CENTER_CROP;contentDescription="预览图片：$name";background=rounded(Palette.inset,18);clipToOutline=true;setOnClickListener {val image=media.imageInput(Uri.fromFile(file),name);showImageViewer(image)}},LinearLayout.LayoutParams(-1,dp(160)));group.addView(caption(name));return group}
 }
 val kind=when {mime.startsWith("audio/")->"音频";mime.startsWith("video/")->"视频";mime.startsWith("text/")->"文字文件";else->"文件"}
 val lane=row().apply {background=rounded(Palette.inset,18);setPadding(dp(14),dp(10),dp(6),dp(10));minimumHeight=dp(64)}
 lane.addView(icon(if(kind=="音频")"volume"else if(kind=="视频")"video"else "file",Palette.accentText,24),LinearLayout.LayoutParams(dp(36),dp(40)))
 val info=column();info.addView(label(name,15,true));info.addView(caption("$kind · ${"%.1f".format(file.length()/1024.0)} KB"));lane.addView(info,LinearLayout.LayoutParams(0,-2,1f))
 lane.addView(iconButton(if(kind=="音频")"volume"else if(kind=="视频")"video"else "file","预览$name") {when(kind){"音频"->media.playLocalFile(file);"视频"->showVideoPlayer(file);"文字文件"->sheet(name){addView(label(file.readText().take(20000),15).apply {setTextIsSelectable(true)})};else->sheet(name){addView(label(name,18,true));addView(caption("暂无内置内容预览，可保存后通过其他应用打开。"))}}})
 group.addView(lane);return group
}
fun MainActivity.openGenericFile(bytes:ByteArray,name:String){
 val extension=name.substringAfterLast('.',"bin").lowercase().takeIf {it.matches(Regex("[a-z0-9]{1,8}"))}?:"bin"
 val (file,uri)=MediaShareProvider.create(this,extension);file.writeBytes(bytes)
 val mime=android.webkit.MimeTypeMap.getSingleton().getMimeTypeFromExtension(extension)?:"application/octet-stream"
 runCatching {startActivity(Intent(Intent.ACTION_VIEW).apply {setDataAndType(uri,mime);addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);clipData=android.content.ClipData.newUri(contentResolver,name,uri)})}.onFailure {toast("没有可打开此文件的应用，请使用保存文件")}
}
