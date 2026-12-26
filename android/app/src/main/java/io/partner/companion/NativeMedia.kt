package io.partner.companion

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.graphics.BitmapFactory
import android.media.MediaPlayer
import android.net.Uri
import android.provider.OpenableColumns
import android.util.Base64
import android.widget.ImageView
import io.partner.companion.audio.AndroidMessageAudioSource
import io.partner.companion.audio.MessageAudioSource
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.File

// 统一管理系统媒体选择、录音和回放，聊天页面只需要处理准备好的附件及播放状态。
class NativeMedia(private val host:MainActivity,private val audioSource:MessageAudioSource=AndroidMessageAudioSource) {
    private var recording:ByteArrayOutputStream?=null
    private var recordingGeneration=0
    private var voiceMode=false
    private var voiceTimeout:(()->Unit)?=null
    private var hud:RecordingHud?=null
    private val voiceLimit=Runnable { voiceTimeout?.invoke() }
    private var playingMessage=""
    private val recordingLimit=Runnable { if(isRecording())finishRecording() }
    private var player:MediaPlayer?=null
    private var playing:File?=null
    private var generation=0
    private var pickVersion=0
    private var pickRevision=0L
    fun exportPersonalData() { pickVersion=host.pageVersion;pickRevision=host.store.current().revision;host.startActivityForResult(Intent(Intent.ACTION_CREATE_DOCUMENT).apply { type="application/json";putExtra(Intent.EXTRA_TITLE,"partner-personal-export.json");addCategory(Intent.CATEGORY_OPENABLE) },103) }
    private var cameraFile:File?=null
    private var cameraUri:Uri?=null
    private var pendingExport:ByteArray?=null
    fun chooseAvatar() {
        host.requirePrivacyAccess("photos","仅使用你选择的照片作为个人头像。") {
            pickVersion=host.pageVersion
            pickRevision=host.store.current().revision
            host.startActivityForResult(Intent(android.provider.MediaStore.ACTION_PICK_IMAGES).apply { type="image/*" },108)
        }
    }
    fun chooseImages() {host.requirePrivacyAccess("photos","选择你愿意发送的照片。") {chooseImagesAllowed()}}
    private fun chooseImagesAllowed() { pickVersion=host.pageVersion;pickRevision=host.store.current().revision;host.startActivityForResult(Intent(android.provider.MediaStore.ACTION_PICK_IMAGES).apply {type="image/*";putExtra(android.provider.MediaStore.EXTRA_PICK_IMAGES_MAX,4)},101) }
    fun chooseAudio()=chooseFiles()
    fun chooseFiles() {host.requirePrivacyAccess("files","仅访问你选中并发送的文件。") {chooseFilesAllowed()}}
    private fun chooseFilesAllowed() {pickVersion=host.pageVersion;pickRevision=host.store.current().revision;host.startActivityForResult(Intent(Intent.ACTION_OPEN_DOCUMENT).apply {type="*/*";putExtra(Intent.EXTRA_MIME_TYPES,arrayOf("image/*","audio/*","video/*","text/plain","text/markdown","text/csv"));addCategory(Intent.CATEGORY_OPENABLE)},105)}
    fun takePhoto() {host.requirePrivacyAccess("camera","调用系统相机拍摄本次照片。") {takePhotoAllowed()}}
    // 通过系统相机生成照片，提前提供输出位置，返回后按原始图片处理。
    private fun takePhotoAllowed() {
        pickVersion=host.pageVersion;pickRevision=host.store.current().revision
        val (file,uri)=MediaShareProvider.create(host,"jpg");cameraFile=file;cameraUri=uri
        try {host.startActivityForResult(Intent(android.provider.MediaStore.ACTION_IMAGE_CAPTURE).apply {putExtra(android.provider.MediaStore.EXTRA_OUTPUT,uri);clipData=android.content.ClipData.newUri(host.contentResolver,"拍照",uri);addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION or Intent.FLAG_GRANT_READ_URI_PERMISSION)},104)}
        catch(e:android.content.ActivityNotFoundException){file.delete();cameraFile=null;cameraUri=null;host.toast("此设备没有可用的相机应用")}
    }
    // 发送前按图片实际尺寸和方向整理内容，避免直接把大幅原图作为聊天请求载荷。
    fun imageInput(uri:Uri,displayName:String?=null,avatar:Boolean=false):JSONObject {
        val data=bytes(uri,24*1024*1024);require(data.isNotEmpty()){ "图片为空" }
        val bounds=BitmapFactory.Options().apply {inJustDecodeBounds=true};BitmapFactory.decodeByteArray(data,0,data.size,bounds)
        require(bounds.outWidth in 1..20000&&bounds.outHeight in 1..20000&&bounds.outWidth.toLong()*bounds.outHeight<=100_000_000){"图片尺寸无效或过大"}
        val bitmap=android.graphics.ImageDecoder.decodeBitmap(android.graphics.ImageDecoder.createSource(java.nio.ByteBuffer.wrap(data))) {decoder,info,_->
            decoder.allocator=android.graphics.ImageDecoder.ALLOCATOR_SOFTWARE
            val ratio=minOf(1.0,1600.0/maxOf(info.size.width,info.size.height));decoder.setTargetSize(maxOf(1,(info.size.width*ratio).toInt()),maxOf(1,(info.size.height*ratio).toInt()))
        }
        val out=ByteArrayOutputStream()
        if(avatar) {
            // Never upload the margins outside the square shown in the picker preview.
            val edge=minOf(bitmap.width,bitmap.height)
            val left=(bitmap.width-edge)/2
            val top=(bitmap.height-edge)/2
            val size=minOf(edge,256)
            val cropped=android.graphics.Bitmap.createBitmap(size,size,android.graphics.Bitmap.Config.ARGB_8888)
            android.graphics.Canvas(cropped).apply {
                drawColor(android.graphics.Color.WHITE)
                drawBitmap(bitmap,android.graphics.Rect(left,top,left+edge,top+edge),android.graphics.Rect(0,0,size,size),
                    android.graphics.Paint(android.graphics.Paint.FILTER_BITMAP_FLAG))
            }
            cropped.compress(android.graphics.Bitmap.CompressFormat.JPEG,92,out)
            cropped.recycle()
        } else bitmap.compress(android.graphics.Bitmap.CompressFormat.JPEG,86,out)
        bitmap.recycle()
        require(out.size()<=2*1024*1024){"压缩后的图片仍超过2MiB"}
        return obj("name" to (displayName?:name(uri)).take(120),"content_type" to "image/jpeg","data" to Base64.encodeToString(out.toByteArray(),Base64.NO_WRAP))
    }
    fun prepareSharedFile(c:Connection,file:File,mime:String,displayName:String,onCall:(okhttp3.Call?)->Unit={}):Pair<Boolean,JSONObject> {
        if(mime.startsWith("image/")){val image=runCatching {imageInput(Uri.fromFile(file),displayName)}.getOrNull();if(image!=null)return true to image}
        require(file.length() in 1..32L*1024*1024){"分享文件为空或超过32MiB"}
        val body=MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file",displayName.take(120),file.readBytes().toRequestBody(mime.toMediaType())).build()
        val call=host.api.request(c,"/attachments","POST",body=body);onCall(call)
        return try {host.api.checked(call.execute()).use {false to JSONObject(it.body!!.string())}}finally{onCall(null)}
    }
    private fun addImages(uris:List<Uri>) {requireSafe {require(host.images.size+uris.size<=4){"每轮最多4张图片"};host.task({uris.map {imageInput(it)}}){values->host.draft=host.composer?.text?.toString()?:host.draft;host.images.addAll(values);host.showChatWithoutReload()}}}
    private fun attachFile(uri:Uri) {
        val mime=host.contentResolver.getType(uri).orEmpty()
        if(mime.startsWith("image/")){addImages(listOf(uri));return}
        if(host.pendingFiles.size>=4){host.toast("每轮最多4个文件");return}
        host.toast("正在添加附件…")
        host.task({c->
            val data=bytes(uri,32*1024*1024);require(data.isNotEmpty()) {"文件为空"}
            val body=MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file",name(uri).take(120),data.toRequestBody(mime.ifEmpty {"application/octet-stream"}.toMediaType())).build()
            host.api.checked(host.api.request(c,"/attachments","POST",body=body).execute()).use {JSONObject(it.body!!.string())}
        }) {file->host.pendingFiles.add(file);host.imageMode=false;host.showComposer()}
    }
    private fun bytes(uri:Uri,limit:Int):ByteArray = host.contentResolver.openInputStream(uri)?.use { stream ->
        val out=ByteArrayOutputStream(); val buffer=ByteArray(8192)
        while(true) { val n=stream.read(buffer); if(n<0) break; require(out.size()+n<=limit) { "文件超过大小上限" }; out.write(buffer,0,n) }; out.toByteArray()
    } ?: error("文件无法读取")
    private fun name(uri:Uri):String { host.contentResolver.query(uri,arrayOf(OpenableColumns.DISPLAY_NAME),null,null,null)?.use { if(it.moveToFirst()) return it.getString(0) }; return "attachment" }
    // 根据请求类型处理系统返回的资源，用户取消选择时不应清掉原有的其他附件。
    fun result(code:Int,result:Int,intent:Intent?) {
        if(code !in 101..108)return
        if(result!=Activity.RESULT_OK||pickVersion!=host.pageVersion||pickRevision!=host.store.current().revision) {if(code==104){cameraFile?.delete();cameraFile=null;cameraUri=null};if(code==107)pendingExport=null;return}
        if(code==108) {
            val uri=intent?.data?:return
            if(host.page=="profile" && host.privacy.allowed("photos")) {
                host.task({ imageInput(uri,"avatar.jpg",avatar=true).getString("data") }) {host.previewProfileAvatar(it)}
            }
            return
        }
        if(code==104){val uri=cameraUri;cameraUri=null;if(uri!=null)addImages(listOf(uri));return}
        if(code==107){val data=pendingExport;pendingExport=null;intent?.data?.let {uri->if(data!=null)host.task({host.contentResolver.openOutputStream(uri,"wt")!!.use {it.write(data)}}){host.toast("音频已保存")}};return}
        if(code==103){intent?.data?.let {uri->host.task({c->host.api.checked(host.api.request(c,"/export").execute()).use {response->host.contentResolver.openOutputStream(uri,"wt")!!.use {output->response.body!!.byteStream().use {it.copyTo(output)}}}}){host.toast("个人数据已导出")}};return}
        if(code==101){val uris=if(intent?.clipData!=null)(0 until intent.clipData!!.itemCount).map {intent.clipData!!.getItemAt(it).uri}else listOfNotNull(intent?.data);addImages(uris)}
        else intent?.data?.let {attachFile(it)}
    }
    private fun requireSafe(work:()->Unit) { try { work() } catch(e:Exception) { host.alert("文件不可用",host.friendly(e)) } }
    fun toggleRecording() {
        if(isRecording()) { finishRecording(); return }
        if(host.call!=null || host.callConnecting)return
        host.permission(arrayOf(Manifest.permission.RECORD_AUDIO)) {
            if(host.page!="chat" || host.isDestroyed || !host.foreground || host.call!=null || host.callConnecting) return@permission
            if(!host.privacy.allowed("microphone"))return@permission
            stopPlayback(); cancelRecording()
            val current=++recordingGeneration
            recording=ByteArrayOutputStream()
            try {
                val error=audioSource.start(host,{ frame ->
                    if(current==recordingGeneration) {
                        val buffer=recording
                        if(buffer!=null) {
                            if(frame.isEmpty() || frame.size%2!=0)recordingFailed(current,"麦克风返回了无效音频，请重新录音。")
                            else {
                                val count=minOf(frame.size,MAX_RECORDING_BYTES-buffer.size())
                                buffer.write(frame,0,count)
                                if(buffer.size()>=MAX_RECORDING_BYTES)finishRecording()
                            }
                        }
                    }
                },{ message -> recordingFailed(current,message) })
                if(error!=null)throw IllegalStateException(error)
                if(current==recordingGeneration && isRecording()) {
                    host.main.postDelayed(recordingLimit,120_000)
                    host.toast("正在录音，再点麦克风结束并转写");host.showChatWithoutReload()
                }
            } catch(e:Exception) { cancelRecording(); host.alert("录音失败",host.friendly(e)) }
        }
    }
    fun isRecording() = recording!=null
    private fun recordingFailed(current:Int,message:String) {
        if(current!=recordingGeneration || !isRecording())return
        cancelRecording();host.showChatWithoutReload();host.alert("录音中断",message)
    }
    private fun finishRecording() {
        val pcm=recording?.toByteArray() ?: return
        cancelRecording();host.showChatWithoutReload()
        if(pcm.size<8_000) { host.alert("录音太短","请说完一句话，再点麦克风结束录音。");return }
        transcribe { Triple(SegmentedVoice.wav(pcm),"recording.wav","audio/wav") }
    }
    fun cancelRecording() {
        val owned=recording!=null;recording=null;recordingGeneration++;host.main.removeCallbacks(recordingLimit)
        host.main.removeCallbacks(voiceLimit);voiceTimeout=null;voiceMode=false;hud?.close();hud=null
        if(owned)runCatching { audioSource.stop() }
    }
    // 长按录音使用独立的开始和结束流程，允许手势取消后丢弃本次尚未发送的内容。
    fun startVoiceRecording(onLimit:()->Unit):Boolean {
        if(host.sending||host.call!=null||host.callConnecting||!host.foreground||host.pendingVoice!=null)return false
        if(!host.privacy.allowed("microphone")) { host.toast("请先授权麦克风，再按住说话");return false }
        stopPlayback();cancelRecording();voiceMode=true;voiceTimeout=onLimit
        val current=++recordingGeneration;recording=ByteArrayOutputStream();hud=RecordingHud(host)
        try {
            val error=audioSource.start(host,{frame ->
                if(current==recordingGeneration&&voiceMode) {
                    val buffer=recording
                    if(buffer!=null) {
                        if(frame.isEmpty()||frame.size%2!=0)recordingFailed(current,"麦克风音频无效")
                        else { val n=minOf(frame.size,VOICE_BYTES-buffer.size());buffer.write(frame,0,n);if(buffer.size()>=VOICE_BYTES)voiceTimeout?.invoke() }
                    }
                }
            },{recordingFailed(current,it)})
            if(error!=null)throw IllegalStateException(error)
            if(isRecording())host.main.postDelayed(voiceLimit,60_000)
            return isRecording()
        } catch(e:Exception){cancelRecording();host.alert("录音失败",host.friendly(e));return false}
    }
    fun voiceHint(cancel:Boolean){hud?.cancel(cancel)}
    // 根据最终手势决定丢弃还是提交语音，发送后仍保留服务端语音条的播放入口。
    fun finishVoiceRecording(send:Boolean) {
        if(!voiceMode)return
        val pcm=recording?.toByteArray();cancelRecording()
        if(!send||pcm==null)return
        if(pcm.size<8000){host.toast("说话时间太短，请重新录制");return}
        host.pendingVoice=obj("name" to "voice-message.wav","content_type" to "audio/wav","data" to Base64.encodeToString(SegmentedVoice.wav(pcm),Base64.NO_WRAP),"client_id" to java.util.UUID.randomUUID().toString(),"duration_ms" to pcm.size*1000/32000)
        // Delay composer rebuild until the finger event finishes dispatching.
        host.main.post {host.sendMessage("chat",true)}
    }
    fun isPlaying(id:String)=playingMessage==id&&runCatching {player?.isPlaying==true}.getOrDefault(false)
    fun playPendingVoice(voice:JSONObject){stopPlayback();playBytes(Base64.decode(voice.getString("data"),Base64.NO_WRAP))}
    // 按消息读取用户或助手的语音条，统一交给本机播放器，不需要再次调用语音合成。
    fun playMessage(id:String) {
        if(playingMessage==id){generation++;stopPlayback();return}
        val current=++generation;stopPlayback();val conversation=host.selected;playingMessage=id
        host.task({c ->host.api.checked(host.api.request(c,"/messages/$id/audio").execute()).use {readReplyAudio(it.body!!)}}) {data ->
            if(current==generation&&host.selected==conversation)playBytes(data)
        }
    }
    private fun playBytes(data:ByteArray){
        val file=File.createTempFile("partner-voice-",".audio",host.cacheDir);file.writeBytes(data);playing=file
        player=MediaPlayer().apply {setDataSource(file.absolutePath);setOnPreparedListener {it.start();host.renderMessages()};setOnCompletionListener {stopPlayback()};setOnErrorListener {_,_,_->stopPlayback();host.toast("音频播放失败");true};prepareAsync()}
    }
    private fun transcribe(read:()->Triple<ByteArray,String,String>) {
        val current=++generation; val initial=host.composer?.text?.toString() ?: host.draft; val conversation=host.selected
        host.toast("正在转写…")
        host.task({ c ->
            val(data,name,mime)=read(); require(data.isNotEmpty() && data.size<=20*1024*1024) { "录音为空或超过20MiB" }
            val body=MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file",name,data.toRequestBody(mime.toMediaType())).apply { if(conversation.isNotEmpty()) addFormDataPart("conversation_id",conversation) }.build()
            host.api.checked(host.api.request(c,"/voice/transcriptions","POST",body=body).execute()).use { JSONObject(it.body!!.string()).getString("text") }
        }) { text -> if(current==generation && conversation==host.selected) { val existing=host.composer?.text?.toString() ?: initial; require(existing.length+text.length<=16000) { "转写与草稿超过长度上限，请缩短草稿后重试" }; host.draft=listOf(existing,text).filter { it.isNotBlank() }.joinToString("\n"); host.composer?.setText(host.draft); host.toast("转写已放入草稿，发送后进入对话") } }
    }
    fun speak(text:String) {
        if(text.isBlank())return
        val current=++generation; val conversation=host.selected; stopPlayback(); host.toast("正在合成语音…")
        host.task({ c -> host.api.checked(host.api.request(c,"/voice/speech","POST",obj("text" to text.take(4000),"conversation_id" to conversation)).execute()).use { response ->
            val mime=response.header("Content-Type").orEmpty(); require(mime.startsWith("audio/")) { "后端没有返回音频" }
            val data=response.body!!.bytes(); require(data.size<=32*1024*1024) { "音频过大" }; data
        } }) { data -> if(current==generation && host.selected==conversation) { val file=File.createTempFile("partner-speech-",".audio",host.cacheDir); file.writeBytes(data); playing=file; player=MediaPlayer().apply { setDataSource(file.absolutePath); setOnPreparedListener { it.start() }; setOnCompletionListener { stopPlayback() }; setOnErrorListener { _,_,_->stopPlayback(); host.toast("音频播放失败");true }; prepareAsync() } } }
    }
    fun stopPlayback() { runCatching { player?.stop() }; player?.release(); player=null; playing?.delete(); playing=null;playingMessage="";if(host.page=="chat"&&!host.isDestroyed)host.main.post {host.renderMessages()} }
    fun stopAll() {watchGeneration++;watchingVideos.clear(); generation++; cancelRecording(); stopPlayback() }
    private val watchingVideos=mutableSetOf<String>()
    private var watchGeneration=0
    // 视频生成交给后台异步处理，客户端跟踪任务完成后再刷新消息附件。
    fun watchVideo(id:String) {
        if(!watchingVideos.add(id))return
        val revision=host.store.current().revision;val conversation=host.selected;val generation=watchGeneration
        fun poll(){
            if(host.isDestroyed||!host.foreground||host.page!="chat"||host.selected!=conversation||host.store.current().revision!=revision||generation!=watchGeneration){watchingVideos.remove(id);return}
            host.io.execute {
                val result=runCatching {host.api.objectValue(host.store.current(),"/video-generations/$id")}
                host.main.post {
                    if(generation!=watchGeneration||host.selected!=conversation){watchingVideos.remove(id);return@post}
                    val terminal=result.getOrNull()?.optString("state") in listOf("succeeded","failed","canceled")
                    if(terminal){watchingVideos.remove(id);if(!host.sending)host.loadMessages()}
                    else host.main.postDelayed({poll()},if(result.isSuccess)3000 else 10000)
                }
            }
        };poll()
    }
    private fun attachmentBytes(c:Connection,id:String):ByteArray=host.api.checked(host.api.request(c,"/attachments/$id").execute()).use {response->
        require((response.body?.contentLength()?:0)<=32*1024*1024){"附件超过32MiB"}
        val out=ByteArrayOutputStream();response.body!!.byteStream().use {stream->val buffer=ByteArray(8192);while(true){val n=stream.read(buffer);if(n<0)break;require(out.size()+n<=32*1024*1024){"附件超过32MiB"};out.write(buffer,0,n)}};out.toByteArray()
    }
    fun playLocalFile(file:File){if(playingMessage==file.path){generation++;stopPlayback();return};stopPlayback();playingMessage=file.path;playBytes(file.readBytes())}
    fun openAttachment(file:JSONObject) {
        val id=file.getString("id");val kind=file.optString("kind")
        if(kind=="file"){host.sheet(file.optString("name","文件")){addView(host.label(file.optString("name"),18,true));addView(host.caption("${file.optInt("size")} 字节 · 暂无内置内容预览"));host.listRow(this,"使用其他应用打开",glyph="file"){host.task({attachmentBytes(it,id)}){bytes->host.openGenericFile(bytes,file.optString("name"))}};host.listRow(this,"保存文件",glyph="file"){exportAttachment(file)}};return}
        if(kind=="text"){host.form(file.optString("name")){addView(host.label(file.optString("text"),16).apply {setTextIsSelectable(true)})}.show();return}
        if(kind=="audio"&&playingMessage==id){generation++;stopPlayback();return}
        stopPlayback();val current=++generation;val conversation=host.selected
        host.toast(if(kind=="video")"正在加载视频…" else "正在加载音频…")
        host.task({attachmentBytes(it,id)}){data->if(current==generation&&host.selected==conversation){if(kind=="video"){val f=File.createTempFile("partner-video-",".mp4",host.cacheDir);f.writeBytes(data);host.showVideoPlayer(f)}else if(kind=="image"){host.showImageViewer(obj("data" to Base64.encodeToString(data,Base64.NO_WRAP),"content_type" to file.optString("content_type")))}else{playingMessage=id;playBytes(data)}}}
    }
    fun exportAttachment(file:JSONObject) {host.task({attachmentBytes(it,file.getString("id"))}){data->pendingExport=data;pickVersion=host.pageVersion;pickRevision=host.store.current().revision;host.startActivityForResult(Intent(Intent.ACTION_CREATE_DOCUMENT).apply {type=file.optString("content_type","application/octet-stream");putExtra(Intent.EXTRA_TITLE,file.optString("name","attachment"));addCategory(Intent.CATEGORY_OPENABLE)},107)}}
    fun shareAttachment(file:JSONObject) {host.task({attachmentBytes(it,file.getString("id"))}){data->val mime=file.optString("content_type");host.shareMedia(data,mime,if(mime.startsWith("video/"))"mp4" else if(mime.contains("wav"))"wav" else if(mime.contains("mpeg"))"mp3" else "bin")}}
    fun exportAudio(id:String) {host.task({c->host.api.checked(host.api.request(c,"/messages/$id/audio").execute()).use {readReplyAudio(it.body!!)}}){data->pendingExport=data;pickVersion=host.pageVersion;pickRevision=host.store.current().revision;host.startActivityForResult(Intent(Intent.ACTION_CREATE_DOCUMENT).apply {type="audio/*";putExtra(Intent.EXTRA_TITLE,"voice-message.audio");addCategory(Intent.CATEGORY_OPENABLE)},107)}}
    fun shareAudio(id:String) {host.task({c->host.api.checked(host.api.request(c,"/messages/$id/audio").execute()).use {it.header("Content-Type").orEmpty() to readReplyAudio(it.body!!)}}){(mime,data)->host.shareMedia(data,mime,if(mime.contains("wav"))"wav" else if(mime.contains("mpeg"))"mp3" else "bin")}}
    fun shareImage(image:JSONObject) {host.shareMedia(Base64.decode(image.getString("data"),Base64.DEFAULT),image.optString("content_type"),if(image.optString("content_type").contains("png"))"png" else "jpg")}
    fun saveImage(image:JSONObject) {host.task({
        val mime=image.optString("content_type");val values=android.content.ContentValues().apply {put(android.provider.MediaStore.Images.Media.DISPLAY_NAME,"Partner-${System.currentTimeMillis()}."+if(mime.contains("png"))"png" else "jpg");put(android.provider.MediaStore.Images.Media.MIME_TYPE,mime);put(android.provider.MediaStore.Images.Media.RELATIVE_PATH,"Pictures/Partner");put(android.provider.MediaStore.Images.Media.IS_PENDING,1)}
        val uri=host.contentResolver.insert(android.provider.MediaStore.Images.Media.EXTERNAL_CONTENT_URI,values)?:error("无法创建相册图片")
        try {host.contentResolver.openOutputStream(uri)!!.use {it.write(Base64.decode(image.getString("data"),Base64.DEFAULT))};host.contentResolver.update(uri,android.content.ContentValues().apply {put(android.provider.MediaStore.Images.Media.IS_PENDING,0)},null,null)}catch(e:Exception){host.contentResolver.delete(uri,null,null);throw e}
    }){host.toast("已保存到相册")}}
    fun preview(image:JSONObject,interactive:Boolean=true):ImageView {
        return ImageView(host).apply {
            contentDescription=image.optString("name","聊天图片"); adjustViewBounds=true; maxHeight=host.dp(360); scaleType=ImageView.ScaleType.FIT_CENTER
            runCatching { val data=Base64.decode(image.getString("data"),Base64.DEFAULT);require(data.size<=12*1024*1024);val bounds=BitmapFactory.Options().apply { inJustDecodeBounds=true };BitmapFactory.decodeByteArray(data,0,data.size,bounds);require(bounds.outWidth in 1..8192 && bounds.outHeight in 1..8192 && bounds.outWidth.toLong()*bounds.outHeight<=24_000_000);var sample=1;while(maxOf(bounds.outWidth,bounds.outHeight)/sample>1200)sample*=2;val options=BitmapFactory.Options().apply { inSampleSize=sample };setImageBitmap(BitmapFactory.decodeByteArray(data,0,data.size,options)) }
            if(interactive){setOnClickListener {host.showImageViewer(image)};setOnLongClickListener {host.showImageActions(image);true}}
        }
    }
    companion object { const val VOICE_BYTES=16000*2*60; const val MAX_RECORDING_BYTES=16000*2*120 }
}

/** Replies may contain synthesized audio longer than a user's 60-second recording. */
internal fun readReplyAudio(body:okhttp3.ResponseBody):ByteArray {
    val limit=20*1024*1024
    require(body.contentLength()<=limit){"音频超过20MiB"}
    return body.byteStream().use {stream ->
        val out=ByteArrayOutputStream();val buffer=ByteArray(8192)
        while(true){val n=stream.read(buffer);if(n<0)break;require(out.size()+n<=limit){"音频超过20MiB"};out.write(buffer,0,n)}
        require(out.size()>0){"音频为空"};out.toByteArray()
    }
}
