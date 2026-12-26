package io.partner.companion

import android.content.Intent
import android.net.Uri
import android.provider.OpenableColumns
import android.widget.LinearLayout
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.time.Instant
import java.util.UUID

/** Shares remain local until the user reviews and adds them to a chat draft. */
class ShareInbox(private val host:MainActivity) {
    private val folder=File(host.cacheDir,"incoming-shares").apply {mkdirs()}
    private val batches=runCatching {JSONArray(host.store.preferences.getString("shares.pending","[]")).objects().toMutableList()}.getOrDefault(mutableListOf())
    var receiving=false;private set
    private var adding=false
    @Volatile private var cancelled=false
    @Volatile private var uploadCall:okhttp3.Call?=null
    var launchHandled=false
    val isAdding get()=adding
    val hasPending get()=batches.isNotEmpty()||receiving
    companion object {fun accepts(intent:Intent?)=intent?.action in listOf(Intent.ACTION_SEND,Intent.ACTION_SEND_MULTIPLE)}
    private fun save(){host.store.preferences.edit().putString("shares.pending",JSONArray(batches).toString()).apply()}
    private fun redraw(){if(!host.isDestroyed){if(host.page=="chat"){host.updateChrome();host.renderMessages()}else if(host.page=="share_target")showTargets()}}
    private fun allowedMime(mime:String)=mime.isNotBlank()&&mime.length<=160&&mime.contains("/")
    private fun fileFor(item:JSONObject):File {val file=File(item.getString("path")).canonicalFile;require(file.path.startsWith(folder.canonicalPath+File.separator)&&file.isFile&&file.length()<=32L*1024*1024){"分享文件已失效，请重新分享"};return file}
    // 接收系统分享的文字和文件，把临时内容准备好后再让用户选择目标机器人。
    fun receive(intent:Intent){
        if(!accepts(intent))return
        if(!host.privacy.allowed("share")){host.requirePrivacyAccess("share","允许接收你主动分享给栖伴的内容，先查看，再决定是否发送。 "){receive(intent)};return}
        if(receiving||adding||batches.size>=3){host.alert("待处理分享较多","请先添加或取消已有分享，再接收新的内容。");return}
        val streams=if(intent.action==Intent.ACTION_SEND_MULTIPLE)intent.getParcelableArrayListExtra(Intent.EXTRA_STREAM,Uri::class.java).orEmpty() else listOfNotNull(intent.getParcelableExtra(Intent.EXTRA_STREAM,Uri::class.java))
        val uris=(streams+(intent.clipData?.let {clip->(0 until clip.itemCount).mapNotNull {clip.getItemAt(it).uri}}?:emptyList())).distinctBy {it.toString()}
        val text=intent.getCharSequenceExtra(Intent.EXTRA_TEXT)?.toString().orEmpty();val subject=intent.getStringExtra(Intent.EXTRA_SUBJECT).orEmpty()
        if(uris.size>4||uris.any {it.scheme!="content"}||text.length+subject.length>12000||!allowedMime(intent.type.orEmpty())){host.alert("分享内容无法接收","支持最多4个文件，以及不超过12000字的文字。请使用系统分享提供的内容。");launchHandled=true;return}
        if(text.isBlank()&&subject.isBlank()&&uris.isEmpty()){host.toast("分享中没有可添加的内容");launchHandled=true;return}
        val required=if(intent.type.orEmpty().startsWith("image/"))"photos"else "files"
        if(uris.isNotEmpty()&&!host.privacy.allowed(required)){host.requirePrivacyAccess(required,"仅接收这次分享中你选中的媒体或文件。 "){receive(intent)};return}
        val usedBytes=batches.sumOf {batch->batch.optJSONArray("files")?.objects().orEmpty().sumOf {File(it.optString("path")).length()}}
        receiving=true;redraw();val created=mutableListOf<File>()
        host.io.execute {try {
            val files=JSONArray();var total=usedBytes
            for(uri in uris){
                require(host.privacy.allowed("share")){"分享接收已关闭"}
                val mime=host.contentResolver.getType(uri)?.takeIf {it.isNotBlank()}?:intent.type.orEmpty();require(allowedMime(mime)){"该文件类型暂不支持"}
                require(host.privacy.allowed(if(mime.startsWith("image/"))"photos"else "files")){"请在隐私设置中允许接收相应媒体或文件"}
                var name="分享附件";host.contentResolver.query(uri,arrayOf(OpenableColumns.DISPLAY_NAME),null,null,null)?.use {if(it.moveToFirst())name=it.getString(0).orEmpty().take(120).ifBlank {"分享附件"}}
                val file=File(folder,UUID.randomUUID().toString());created.add(file);var size=0L
                host.contentResolver.openInputStream(uri)?.use {input->file.outputStream().use {output->val buffer=ByteArray(8192);while(true){require(host.privacy.allowed("share")&&host.privacy.allowed(if(mime.startsWith("image/"))"photos"else "files")){"分享访问已关闭"};val n=input.read(buffer);if(n<0)break;size+=n;total+=n;require(size<=32L*1024*1024&&total<=64L*1024*1024){"分享文件过大，单个最多32MiB，待接收文件总量最多64MiB"};output.write(buffer,0,n)}}}?:error("分享文件无法读取")
                require(size>0){"分享文件为空"};files.put(obj("path" to file.path,"name" to name,"mime" to mime,"size" to size))
            }
            val batch=obj("id" to UUID.randomUUID().toString(),"created_at" to Instant.now().toString(),"text" to listOf(subject,text).filter {it.isNotBlank()}.distinct().joinToString("\n"),"files" to files)
            host.main.post {receiving=false;launchHandled=true;if(host.isDestroyed||!host.privacy.allowed("share")){created.forEach {it.delete()};return@post};batches.add(batch);save();host.navigate("share_target")}
        }catch(e:Exception){created.forEach {it.delete()};host.main.post {receiving=false;launchHandled=true;if(!host.isDestroyed){if(!host.privacy.allowed("share"))host.toast("分享接收已关闭")else host.alert("分享未添加",host.friendly(e));redraw()}}}}
    }
    private var targetID=""
    private var targets=emptyList<JSONObject>()
    private var targetLoading=false
    private var targetError=""
    fun render(parent:LinearLayout){if(hasPending){host.listRow(parent,"待发送的分享",if(receiving)"正在接收…"else "${batches.size} 项，选择接收机器人","share"){host.navigate("share_target")}}}
    // 选择目标页只展示当前服务可发送的对话，选定后直接进入对应的发送流程。
    fun showTargets(){
        if(host.page!="share_target")return
        host.body.removeAllViews();host.setToolbar("发送给机器人")
        if(receiving){host.body.addView(host.caption("正在接收分享…"));return}
        val batch=batches.firstOrNull()?:run {host.body.addView(host.label("没有待发送的分享"));return}
        val preview=host.column();preview.addView(host.label("分享内容",16,true));val text=batch.optString("text")
        if(text.isNotBlank()){preview.addView(host.label(text.take(800)+(if(text.length>800)"…"else ""),15));if(text.length>800)preview.addView(host.button("查看完整文字"){host.sheet("分享文字"){addView(host.label(text,15).apply {setTextIsSelectable(true)})}})}
        batch.optJSONArray("files")?.objects()?.forEach {item->
            val file=runCatching {fileFor(item)}.getOrNull();if(file!=null)preview.addView(host.localFilePreview(file,item.optString("mime"),item.optString("name")))
        }
        host.body.addView(preview);host.sectionTitle("接收机器人")
        if(host.store.current().token.isBlank()){host.body.addView(host.button("连接个人服务"){host.navigate("connection")});return}
        if(targets.isEmpty()&&!targetLoading&&targetError.isBlank())loadTargets()
        if(targetLoading)host.body.addView(host.caption("正在加载机器人…"))
        if(targetError.isNotBlank()){host.body.addView(host.caption(targetError));host.body.addView(host.button("重新加载"){targetError="";loadTargets();showTargets()})}
        targets.forEach {bot->val selected=bot.optString("id")==targetID
            host.listRow(host.body,bot.optString("name"),if(selected)"已选择"else "发送到聊天",if(selected)"check"else "chat"){targetID=bot.optString("id");showTargets()}
        }
        val target=targets.firstOrNull {it.optString("id")==targetID}
        if(target!=null){host.body.addView(host.caption(if(batch.optString("target_conversation").isNotBlank())"重试会核对接收记录，不重复发送。"else "发送到选中的聊天，保留原来未发送的草稿。"));host.body.addView(host.primaryButton(if(adding)"正在发送…"else "发送给${target.optString("name")}"){send(batch,target)}.apply {isEnabled=!adding&&!host.sending})}
        host.body.addView(host.button("取消本次分享"){if(!adding){discard(batch);if(batches.isEmpty())host.navigate("chat")else showTargets()}}.apply {isEnabled=!adding})
    }
    private fun loadTargets(){
        if(targetLoading)return;targetLoading=true
        val c=host.store.current();host.io.execute {val result=runCatching {host.api.array(c,"/companions").objects().filter {!it.optBoolean("archived")}};host.main.post {targetLoading=false;if(host.isDestroyed||c.revision!=host.store.current().revision)return@post
            result.onSuccess {items->targets=items;if(targets.none {it.optString("id")==targetID}){val first=items.firstOrNull {it.optString("id")==host.companionID}?:items.firstOrNull();targetID=first?.optString("id").orEmpty()};if(items.isEmpty())targetError="后台暂无启用的机器人"}.onFailure {targetError=host.friendly(it as? Exception?:Exception(it))}
            if(host.page=="share_target")showTargets()
        }}
    }
    // 使用本次分享的稳定标识发起发送，网络异常重试时可向服务端查询是否已经接收。
    private fun send(batch:JSONObject,target:JSONObject){
        if(adding||host.sending)return
        if(!host.privacy.allowed("share")){host.requirePrivacyAccess("share","允许发送本次主动分享的内容。 "){send(batch,target)};return}
        val items=batch.optJSONArray("files")?.objects().orEmpty();val c=host.store.current()
        if(c.token.isBlank()){host.navigate("connection");return}
        val botID=target.optString("id");if(batch.optString("target_bot").isNotBlank()&&batch.optString("target_bot")!=botID){host.alert("接收目标已锁定","这次分享已向原机器人提交过，请重试原目标，或取消后重新分享。");return};val requestedConversation=target.optString("conversation_id")
        val oldBase=batch.optString("target_base");if(oldBase.isNotBlank()&&oldBase!=c.base){host.alert("请核对原服务","此分享曾向另一个服务提交，请先核对接收状态，或取消后重新分享。");return}
        batch.put("target_bot",botID).put("target_base",c.base);save();cancelled=false;adding=true;redraw()
        host.io.execute {try {
            var conversation=batch.optString("target_conversation")
            if(conversation.isBlank()){conversation=if(requestedConversation.isNotBlank())requestedConversation else host.api.objectValue(c,"/conversations","POST",obj("companion_id" to botID)).getString("id");batch.put("target_conversation",conversation);save()}
            val receipt=try {host.api.objectValue(c,"/conversations/$conversation/message-receipts/${batch.getString("id")}")}catch(e:ApiException){if(e.status==404)null else throw e}
            val images=mutableListOf<JSONObject>();val attachments=mutableListOf<JSONObject>()
            if(receipt?.optBoolean("accepted")!=true)for(item in items){
                require(!cancelled&&host.privacy.allowed("share")&&host.privacy.allowed(if(item.optString("mime").startsWith("image/"))"photos"else "files")){"相应分享或媒体访问已关闭"}
                require(host.store.current().revision==c.revision){"服务连接已切换，分享仍保留"}
                val file=fileFor(item);val cached=item.optJSONObject("uploaded")?.takeIf {item.optString("uploaded_base")==c.base}
                if(cached!=null)attachments.add(cached)
                else {val prepared=host.media.prepareSharedFile(c,file,item.optString("mime"),item.optString("name")){call->uploadCall=call;if(cancelled)call?.cancel()};if(prepared.first)images.add(prepared.second)else {attachments.add(prepared.second);item.put("uploaded",prepared.second).put("uploaded_base",c.base);save()}}
            }
            val id=conversation
            host.main.post {adding=false;if(host.isDestroyed)return@post
                if(cancelled||!host.privacy.allowed("share")){clear();redraw();return@post}
                if(host.store.current().revision!=c.revision){host.toast("服务连接已切换，分享已保留");redraw();return@post}
                host.companionDrafts[host.companionID]=obj("draft" to (host.composer?.text?.toString()?:host.draft),"images" to JSONArray(host.images),"files" to JSONArray(host.pendingFiles),"voice" to host.pendingVoice,"conversation" to host.selected)
                host.companionID=botID;host.activeCompanionName=target.optString("name");val existing=host.companionDrafts[botID]
                host.draft=existing?.optString("draft").orEmpty();host.images.clear();host.images.addAll(existing?.optJSONArray("images")?.objects().orEmpty());host.pendingFiles.clear();host.pendingFiles.addAll(existing?.optJSONArray("files")?.objects().orEmpty());host.pendingVoice=existing?.optJSONObject("voice")
                host.selected=id;host.restoreRecentChat=false;host.messages.clear();host.toolEvents.clear();host.composer=null;host.navigate("chat");RecentChat.remember(host)
                if(receipt?.optBoolean("accepted")==true){discard(batch);host.loadMessages();return@post}
                val payload=obj("client_id" to batch.getString("id"),"content" to batch.optString("text"),"images" to JSONArray(images),"attachments" to JSONArray(attachments.map {it.getString("id")}))
                host.sendMessage("chat",shared=payload,sharedAccepted={discard(batch)})
            }
        }catch(e:Exception){host.main.post {adding=false;targetLoading=false;if(!host.isDestroyed){if(cancelled){clear();host.toast("已取消分享发送")}else host.alert("分享未发送",host.friendly(e));redraw()}}}}
    }
    private fun discard(batch:JSONObject){batch.optJSONArray("files")?.objects()?.forEach {runCatching {fileFor(it).delete()}};batches.removeAll {it.optString("id")==batch.optString("id")};save()}
    fun resume(){val old=batches.filter {runCatching {Instant.parse(it.getString("created_at")).plusSeconds(3600).isBefore(Instant.now())}.getOrDefault(true)};old.forEach {discard(it)};folder.listFiles()?.filter {System.currentTimeMillis()-it.lastModified()>3600_000&&batches.none {b->b.optJSONArray("files")?.objects()?.any {f->f.optString("path")==it.path}==true}}?.forEach {it.delete()}}
    fun clear(){if(adding){cancelled=true;uploadCall?.cancel();return};if(!adding){batches.toList().forEach {discard(it)};folder.listFiles()?.forEach {it.delete()}}}
}
