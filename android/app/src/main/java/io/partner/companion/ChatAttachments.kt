package io.partner.companion

import android.app.Dialog
import android.view.Gravity
import android.widget.LinearLayout
import android.widget.MediaController
import android.widget.VideoView
import org.json.JSONObject
import org.json.JSONArray
import java.io.File
import java.util.UUID

fun MainActivity.showVideoCreation() {
    var dialog:android.app.AlertDialog?=null
    val clientID=UUID.randomUUID().toString()
    dialog=form("创作视频") {
        addView(caption("使用后台绑定的视频生成模型；生成可能耗时数分钟，任务会保存在聊天中。"))
        val prompt=field(this,"描述画面、动作与镜头",composer?.text?.toString()?:draft,true)
        if(images.isNotEmpty())addView(caption("附带当前 ${images.size} 张参考图片。具体支持数量以所选模型为准。"))
        val send=primaryButton("开始生成"){}
        send.setOnClickListener {
            val description=prompt.text.toString().trim();if(description.isBlank()){prompt.error="请填写视频描述";return@setOnClickListener}
            if(store.current().token.isEmpty()){toast("请先连接后端服务");return@setOnClickListener}
            send.isEnabled=false
            val initial=selected;val refs=JSONArray(images.map {JSONObject(it.toString())})
            task({c->val id=if(initial.isBlank())api.objectValue(c,"/conversations","POST",obj("title" to "视频创作")).getString("id")else initial
                id to api.objectValue(c,"/conversations/$id/videos","POST",obj("prompt" to description,"images" to refs,"client_id" to clientID))
            },completed={send.isEnabled=true}) { (id,result)->
                selected=id;dialog?.dismiss();toast("视频任务已提交，可继续聊天");loadMessages();media.watchVideo(result.getString("id"))
            }
        };addView(send)
    };dialog.show()
}
// 根据附件类型构建聊天预览，无法直接展示的文件仍可通过通用操作打开或分享。
fun MainActivity.attachmentView(file:JSONObject):android.view.View {
    val kind=file.optString("kind");val id=file.optString("id")
    val title=when(kind){"audio"->"▷  语音文件";"video"->"▷  视频 · ${file.optString("name")}";"video_job"->"视频生成中…";else->file.optString("name","文件")}
    return button(title){if(kind=="video_job"){media.watchVideo(id);showAttachmentActions(file)}else media.openAttachment(file)}.apply {
        gravity=Gravity.START or Gravity.CENTER_VERTICAL;setTextColor(Palette.ink);background=ripple(Palette.inset,16);setOnLongClickListener {showAttachmentActions(file);true}
        contentDescription="$title，点击打开，长按更多选项"
    }
}
// 长按附件时按内容类型提供可用动作，避免将不适用的媒体按钮展示给普通文件。
fun MainActivity.showAttachmentActions(file:JSONObject) {
    val kind=file.optString("kind");val id=file.optString("id")
    sheet(if(kind=="audio")"语音文件" else if(kind=="video")"视频选项" else "附件选项") {dialog->
        if(kind=="video_job") {
            listRow(this,"检查生成状态",glyph="video"){dialog.dismiss();media.watchVideo(id)}
            listRow(this,"停止生成任务","停止后按服务方规则处理已产生的费用。","stop"){dialog.dismiss();confirm("停止生成视频","将请求取消远端任务；已经产生的用量不会撤销。"){task({api.objectValue(it,"/video-generations/$id","DELETE")}){loadMessages()}}}
        } else {
            listRow(this,if(kind=="video")"播放视频" else if(kind=="audio")"播放 / 停止" else "查看内容",glyph=if(kind=="video")"video" else "volume"){dialog.dismiss();media.openAttachment(file)}
            if(kind=="audio")listRow(this,"转文字",glyph="chat"){dialog.dismiss();form("语音转写"){addView(label(file.optString("text","转写尚未完成"),16).apply {setTextIsSelectable(true)})}.show()}
            listRow(this,"保存文件",glyph="file"){dialog.dismiss();media.exportAttachment(file)}
            listRow(this,"分享文件",glyph="share"){dialog.dismiss();media.shareAttachment(file)}
        }
    }
}
fun MainActivity.showVideoPlayer(file:File) {
    val dialog=Dialog(this,android.R.style.Theme_Black_NoTitleBar_Fullscreen)
    val frame=android.widget.FrameLayout(this).apply {setBackgroundColor(android.graphics.Color.BLACK)}
    val video=VideoView(this);frame.addView(video,android.widget.FrameLayout.LayoutParams(-1,-1,Gravity.CENTER))
    val control=MediaController(this);control.setAnchorView(video);video.setMediaController(control)
    video.setVideoPath(file.absolutePath);video.setOnPreparedListener {it.start()};video.setOnErrorListener {_,_,_->toast("设备无法解码此视频，可保存后使用其他播放器");true}
    frame.addView(iconButton("close","关闭视频",android.graphics.Color.argb(160,0,0,0),android.graphics.Color.WHITE){dialog.dismiss()},android.widget.FrameLayout.LayoutParams(dp(48),dp(48),Gravity.TOP or Gravity.START).apply {setMargins(dp(16),dp(24),0,0)})
    dialog.setContentView(frame);dialog.setOnDismissListener {video.stopPlayback();file.delete()};dialog.show();dialog.window?.setLayout(-1,-1)
}
