package io.partner.companion

import android.Manifest
import android.media.AudioManager
import android.widget.LinearLayout
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.atomic.AtomicBoolean

// 聊天页将当前机器人、历史记录和输入区组装在一起。刷新消息无需每次重新建立服务连接。
fun MainActivity.showChat() {
    showChatWithoutReload()
    if(store.current().token.isEmpty())return
    task({ c -> Triple(api.objectValue(c,"/settings"),api.objectValue(c,"/capabilities?platform=native"),api.array(c,"/companions")) }) { (config,caps,bots) ->
        companions.clear();companions.addAll(bots.objects())
        if(restoreRecentChat){
            val enabled=companions.filter {!it.optBoolean("archived")}
            val target=enabled.firstOrNull {it.optString("id")==companionID&&RecentChat.read(this)!=null}?:enabled.maxByOrNull {it.optString("updated_at")}
            if(target!=null){
                if(target.optString("id")!=companionID){
                    companionDrafts[companionID]=obj("draft" to (composer?.text?.toString()?:draft),"images" to JSONArray(images),"files" to JSONArray(pendingFiles),"voice" to pendingVoice,"conversation" to selected)
                    selected=target.optString("conversation_id");draft="";images.clear();pendingFiles.clear();pendingVoice=null;composer=null
                }else selected=target.optString("conversation_id")
                companionID=target.optString("id");activeCompanionName=target.optString("name")
            }
            restoreRecentChat=false
        }
        settings=config;capabilities=caps;store.preferences.edit().putString("actions.backend",if(caps.optInt("device_actions_version")>=1)store.current().base else "").putInt("actions.version",caps.optInt("device_actions_version")).apply()
        if(selected.isNotEmpty() && !sending)loadMessages() else showChatWithoutReload()
    }
}
fun MainActivity.showChatWithoutReload() {
    if(page!="chat")return
    val previous=scroll.scrollY;draft=composer?.text?.toString() ?: draft
    body.removeAllViews();body.setPadding(dp(pageInset()),dp(8),dp(pageInset()),dp(12));body.gravity=android.view.Gravity.TOP
    updateChrome()
    messageList=column().also { body.addView(it,LinearLayout.LayoutParams(-1,-2)) }
    renderMessages();showComposer()
    if(!store.enabled("autoScroll"))scroll.post { scroll.scrollTo(0,previous) }
}
// 输入区在文字、附件和按住说话之间切换，草稿与待发送媒体由宿主保存，避免重绘时丢失。
fun MainActivity.showComposer() {
    draft=composer?.text?.toString() ?: draft;composerDock.removeAllViews();composerDock.visibility=android.view.View.VISIBLE
    if(images.isNotEmpty()) {
        val previews=row()
        images.toList().forEachIndexed { index,image ->
            val tile=android.widget.FrameLayout(this)
            tile.addView(media.preview(image).apply { scaleType=android.widget.ImageView.ScaleType.CENTER_CROP;background=rounded(Palette.surface,18);clipToOutline=true },android.widget.FrameLayout.LayoutParams(dp(76),dp(76)))
            tile.addView(iconButton("close","移除图片${index+1}",Palette.surface,Palette.ink,48) { images.removeAt(index);showComposer() },android.widget.FrameLayout.LayoutParams(dp(48),dp(48),android.view.Gravity.TOP or android.view.Gravity.END))
            previews.addView(tile,LinearLayout.LayoutParams(dp(82),dp(80)))
        }
        composerDock.addView(android.widget.HorizontalScrollView(this).apply { isHorizontalScrollBarEnabled=false;addView(previews) })
    }
    if(pendingFiles.isNotEmpty()) {
        val files=column()
        pendingFiles.toList().forEach {file->val line=row();line.addView(caption(file.optString("name")),LinearLayout.LayoutParams(0,-2,1f));line.addView(iconButton("close","移除附件 "+file.optString("name")){pendingFiles.remove(file);showComposer()});files.addView(line)}
        composerDock.addView(files)
    }
    if(imageMode) {
        val hint=row();hint.addView(caption("正在创作图片"),LinearLayout.LayoutParams(0,-2,1f));hint.addView(iconButton("close","退出图片生成",size=48) { imageMode=false;showComposer() });composerDock.addView(hint)
    }
    if(media.isRecording())composerDock.addView(caption("正在录音 · 再点麦克风结束并转写").apply { setTextColor(Palette.danger) })
    val inputRow=row().apply {
        gravity=android.view.Gravity.BOTTOM
        setPadding(dp(5),dp(5),dp(5),dp(5))
        background=rounded(Palette.surface,22).apply {
            if(!Palette.dark) setStroke(dp(1),Palette.line)
        }
        if(!Palette.dark) {
            elevation=dp(2).toFloat()
            outlineAmbientShadowColor=Palette.muted
            outlineSpotShadowColor=Palette.muted
        }
    }
    inputRow.addView(iconButton(if(voiceInputMode)"keyboard" else "mic",if(voiceInputMode)"切换键盘输入" else "切换按住说话",tint=Palette.muted) {
        if(voiceInputMode){voiceInputMode=false;showComposer();composer?.requestFocus()}
        else if(store.current().token.isEmpty())confirm("连接你的个人空间","连接后即可发送语音消息，文字草稿会保留。") {navigate("connection")}
        else if(capabilities.optJSONObject("voice")?.optBoolean("audio_messages")!=true)alert("需要更新后端","按住说话与语音气泡需要 Go 后端0.4.0或以后，请升级后重新进入陪伴页。")
        else permission(arrayOf(Manifest.permission.RECORD_AUDIO)) {if(page=="chat"&&foreground){draft=composer?.text?.toString() ?: draft;imageMode=false;voiceInputMode=true;showComposer()}}
    }.apply {isEnabled=!sending})
    if(voiceInputMode&&!imageMode) {
        composer=null
        inputRow.addView(HoldToTalkButton(this).apply {isEnabled=!sending&&pendingVoice==null},LinearLayout.LayoutParams(0,dp(48),1f).apply {leftMargin=dp(6);rightMargin=dp(6)})
    } else {
        composer=input(if(imageMode) "描述你想画的画面…" else "说点什么…",draft,true).apply {
            minLines=1;maxLines=5;background=null;setPadding(dp(2),dp(10),dp(2),dp(10));gravity=android.view.Gravity.CENTER_VERTICAL;isEnabled=!sending;contentDescription="聊天输入框"
        }
        inputRow.addView(composer,LinearLayout.LayoutParams(0,-2,1f))
    }
    inputRow.addView(iconButton("plus","添加图片或其他内容") { showAttachmentSheet() }.apply { isEnabled=!sending })
    if(!voiceInputMode||sending)inputRow.addView(iconButton(if(sending)"stop" else "send",if(sending)"停止生成" else "发送消息",Palette.accent,Palette.onAccent,48) {if(sending){stopGeneration();loadMessages()}else sendMessage(if(imageMode)"image" else "chat")})
    latestButton=button("回到最新回复") {followLatest(true);chatOperations.dock()}.apply {visibility=if(!followChat)android.view.View.VISIBLE else android.view.View.GONE;setTextColor(Palette.accentText)}
    composerDock.addView(latestButton,LinearLayout.LayoutParams(-1,dp(48)))
    composerDock.addView(inputRow,LinearLayout.LayoutParams(-1,-2))
    chatOperations.dock()
}
// 加号入口集中展示媒体相关操作，拍照、相册和通用文件各自走系统提供的选择流程。
private fun MainActivity.showAttachmentSheet() = showChatFeatures()
fun MainActivity.showChatFeatures(category:String="media") {
    (getSystemService(android.content.Context.INPUT_METHOD_SERVICE) as android.view.inputmethod.InputMethodManager).hideSoftInputFromWindow(composerDock.windowToken,0)
    sheet("添加内容",compact=true) { dialog ->
        fun glyph(name:String,size:Int)=android.widget.ImageView(this@showChatFeatures).apply {
            setImageDrawable(Glyph(name,Palette.accentText,1.5f));scaleType=android.widget.ImageView.ScaleType.FIT_CENTER
            layoutParams=LinearLayout.LayoutParams(dp(size),dp(size));importantForAccessibility=android.view.View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        fun actionable(view:android.view.View,title:String,action:()->Unit) {
            view.contentDescription=title;view.isFocusable=true;view.minimumHeight=dp(48)
            view.accessibilityDelegate=object:android.view.View.AccessibilityDelegate(){override fun onInitializeAccessibilityNodeInfo(host:android.view.View,info:android.view.accessibility.AccessibilityNodeInfo){super.onInitializeAccessibilityNodeInfo(host,info);info.className=android.widget.Button::class.java.name}}
            view.setOnClickListener {dialog.dismiss();action()}
        }
        val sources=row().apply {gravity=android.view.Gravity.TOP}
        listOf(Triple("camera","拍照",{media.takePhoto()}),Triple("image","相册",{media.chooseImages()}),Triple("file","文件",{media.chooseFiles()})).forEach {(name,title,action)->
            val tile=column().apply {gravity=android.view.Gravity.CENTER;setPadding(dp(4),dp(8),dp(4),dp(8));background=ripple()}
            val circle=android.widget.FrameLayout(this@showChatFeatures).apply {background=rounded(Palette.inset,22)}
            circle.addView(glyph(name,22),android.widget.FrameLayout.LayoutParams(dp(22),dp(22),android.view.Gravity.CENTER))
            tile.addView(circle,LinearLayout.LayoutParams(dp(44),dp(44)))
            tile.addView(label(title,13).apply {gravity=android.view.Gravity.CENTER;importantForAccessibility=android.view.View.IMPORTANT_FOR_ACCESSIBILITY_NO},LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(2)})
            actionable(tile,title,action);sources.addView(tile,LinearLayout.LayoutParams(0,-2,1f))
        }
        addView(sources,LinearLayout.LayoutParams(-1,-2))
        addView(caption("AI 创作").apply {textSize=12f;setPadding(dp(4),dp(8),0,dp(6))})
        val creation=row()
        listOf(Triple("star","创作图片",{imageMode=true;showComposer();composer?.requestFocus();Unit}),Triple("video","创作视频",{showVideoCreation()})).forEachIndexed {index,(name,title,action)->
            val entry=row().apply {gravity=android.view.Gravity.CENTER;setPadding(dp(12),dp(8),dp(12),dp(8));background=ripple(Palette.inset,18)}
            entry.addView(glyph(name,18));entry.addView(label(title,13).apply {importantForAccessibility=android.view.View.IMPORTANT_FOR_ACCESSIBILITY_NO},LinearLayout.LayoutParams(-2,-2).apply {leftMargin=dp(8)})
            actionable(entry,title,action);creation.addView(entry,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=dp(if(index==0)0 else 6);rightMargin=dp(if(index==0)6 else 0)})
        }
        addView(creation,LinearLayout.LayoutParams(-1,-2))
    }
}

fun MainActivity.showToolStatus() {
    if(store.current().token.isEmpty()) { navigate("connection");return }
    task({api.objectValue(it,"/capabilities?platform=native")}) { caps ->
        capabilities=caps;val tools=caps.optJSONObject("tools") ?: JSONObject()
        sheet("工具连接状态") { _ ->
            addView(label(if(tools.optBoolean("enabled"))"对话自动工具已开启" else "对话自动工具未开启",20,true))
            addView(caption("开启后，模型可以按你的自然语言请求搜索或管理系统日历日程。开关关闭时仍可在日程页手动创建。"))
            addView(label("网络搜索："+if(tools.optBoolean("search"))"已配置（${tools.optString("search_provider")}）" else "未配置",16))
            addView(label("MCP连接：${tools.optInt("mcp_enabled")}个已启用",16));addView(label("时钟与系统日历：内置",16))
            listRow(this,"检查能力配置","核对功能开关、模型绑定、密钥和外部服务。","search") { showCapabilityDiagnosis() }
            addView(caption("搜索端点、密钥和工具开关在独立管理后台设置。已配置不代表每次网络请求都会成功，执行结果以实际工具记录为准。"))
        }
    }
}
private fun MainActivity.showWebSearch() {
    if(store.current().token.isEmpty()){navigate("connection");return}
    lateinit var dialog:android.app.AlertDialog
    dialog=form("搜索互联网") {
        val query=field(this,"想查些什么？")
        addView(primaryButton("搜索") {
            val text=query.text.toString().trim();if(text.isEmpty())return@primaryButton
            dialog.dismiss();task({api.objectValue(it,"/tools/execute","POST",obj("name" to "search.web","arguments" to obj("query" to text),"idempotency_key" to java.util.UUID.randomUUID().toString()))}) { run ->
                if(run.optString("state")!="succeeded"){alert("搜索未完成",run.optString("error","请检查后台搜索配置。"));return@task}
                sheet("搜索结果") { _ ->val result=run.optJSONObject("result");val entries=result?.optJSONArray("results")?.objects().orEmpty();if(entries.isEmpty())addView(caption("没有找到可用结果。"));entries.forEach { item ->
                    addView(label(item.optString("title"),18,true));addView(caption(item.optString("snippet")))
                    listRow(this,"查看原文",item.optString("url"),"link") {val uri=android.net.Uri.parse(item.optString("url"));if(uri.scheme in listOf("http","https"))startActivity(android.content.Intent(android.content.Intent.ACTION_VIEW,uri))}
                } }
            }
        })
    };dialog.show()
}
private fun MainActivity.deleteSelectedConversation() {
    val id=selected;if(id.isEmpty())return
    confirm("删除对话","同时删除此对话消息及图片附件。") { task({ api.json(it,"/conversations/$id","DELETE") }) { if(selected==id) { stopCall();selected="";messages.clear();toolEvents.clear();images.clear();draft="";composer=null;showChatWithoutReload() } } }
}
// 根据消息所属角色选择气泡外观和对齐方向。语音、图片、附件和进行中的操作使用各自的展示组件。
fun MainActivity.renderMessages() {
    val list=messageList ?: return
    val previous=scroll.scrollY
    list.removeAllViews();messageTexts.clear()
    scroll.background=null
    if(messages.isEmpty()&&pendingVoice==null&&permissionRequests.isEmpty()&&!shareInbox.hasPending) {
        val welcome=column().apply {setPadding(dp(4),dp(if(resources.configuration.screenHeightDp<700)24 else 48),dp(4),dp(24))}
        welcome.addView(icon("leaf",Palette.highlight,40))
        welcome.addView(label("今天，想聊些什么？",27,true).apply {setPadding(0,dp(24),0,dp(8))})
        welcome.addView(caption("一点近况，或一个没想清楚的念头。"))
        listOf("今天发生了一件小事", "有件事，想一起想想", "我想让你记住一个偏好").forEach { prompt ->
            welcome.addView(button(prompt) {draft=prompt;composer?.setText(prompt);composer?.setSelection(prompt.length);composer?.requestFocus()}.apply {gravity=android.view.Gravity.START or android.view.Gravity.CENTER_VERTICAL;background=ripple(Palette.secondaryControl,14);setTextColor(Palette.ink)},LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12)})
        }
        list.addView(welcome,LinearLayout.LayoutParams(-1,-2))
        if(store.showScenery)scroll.background=Scenery(this,true)
        return
    }
    val actionsBySource=nativeActions.byTurn(toolEvents)
    val latestUser=messages.lastOrNull {it.optString("role")=="user"}?.optString("id")
    var source=""
    messages.forEachIndexed { index,message ->
        if(sendingVoice&&message.optString("role")=="assistant"&&message.optString("status")=="streaming"&&message.optString("content").isBlank()&&message.optJSONObject("audio")==null&&!message.has("activity")&&!message.has("operation"))return@forEachIndexed
        val user=message.optString("role")=="user"
        val id=message.optString("id")
        if(user)source=id
        val status=message.optString("status")
        val lane=row().apply {tag="turn-$id";gravity=if(user)android.view.Gravity.END else android.view.Gravity.START}
        val bubble=column().apply {
            if(user){background=rounded(Palette.sentBubble,18);setPadding(dp(14),dp(10),dp(14),dp(10))}else setPadding(0,dp(4),0,0)
            setOnLongClickListener {showMessageActions(message);true}
        }
        if(!user&&(index==0||messages[index-1].optString("role")=="user")) {
            bubble.addView(caption(companionDisplayName()).apply {setPadding(0,0,0,dp(8));textSize=12f})
        }
        val messageInk=if(user)Palette.sentInk else Palette.ink
        val audio=message.optJSONObject("audio")
        val hasImages=message.optJSONArray("images")?.length()?.let {it>0} ?: false
        val files=message.optJSONArray("attachments")?.objects().orEmpty()
        val operation=message.optJSONObject("operation") ?: message.optJSONObject("activity")
        val videoJob=files.any {it.optString("kind")=="video_job"}
        val transcript=audio!=null
        if(audio!=null) {
            val seconds=kotlin.math.ceil(audio.optInt("duration_ms")/1000.0).toInt()
            bubble.addView(button(if(seconds>0)"${seconds}″" else "语音回复"){media.playMessage(id)}.apply {
                contentDescription="语音消息，${if(seconds>0)"${seconds}秒，" else ""}点击播放，长按更多操作"
                background=ripple(if(user)Palette.sentBubble else Palette.receivedBubble,16);setTextColor(messageInk)
                val voiceIcon=Glyph(if(media.isPlaying(id))"stop" else "volume",messageInk).apply {setBounds(0,0,dp(22),dp(22))};compoundDrawablePadding=dp(12)
                setCompoundDrawables(if(user)null else voiceIcon,null,if(user)voiceIcon else null,null)
                minimumWidth=dp((120+seconds.coerceAtMost(30)*3).coerceAtMost(220));setOnLongClickListener {showMessageActions(message);true}
                accessibilityDelegate=object:android.view.View.AccessibilityDelegate(){override fun onInitializeAccessibilityNodeInfo(host:android.view.View,info:android.view.accessibility.AccessibilityNodeInfo){super.onInitializeAccessibilityNodeInfo(host,info);info.addAction(android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction(android.view.accessibility.AccessibilityNodeInfo.ACTION_LONG_CLICK,"语音选项"))}}
            })
        }
        val content=if(!transcript||id in expandedTranscripts)message.optString("content")else ""
        val value=content.ifEmpty {if(status=="streaming"&&!hasImages&&audio==null&&files.isEmpty())"···" else ""}
        val text=label(value,store.fontSize()).apply {
            setTextColor(messageInk)
            if(!user){background=rounded(Palette.receivedBubble,18);setPadding(dp(14),dp(10),dp(14),dp(10))}
            layoutParams=LinearLayout.LayoutParams(-2,-2);setTextIsSelectable(true)
            maxWidth=(messageWidth()*(if(user).76f else .90f)).toInt()
            setLineSpacing(dp(6).toFloat(),1f)
            if(value=="···"){setTextColor(Palette.muted);contentDescription="正在回复"}
            if(!user&&status!="streaming"){this.text=replySpans(content);movementMethod=android.text.method.LinkMovementMethod.getInstance();setLinkTextColor(Palette.accentText)}
        }
        if(operation!=null)bubble.addView(chatOperations.indicator(operation),LinearLayout.LayoutParams(-2,-2))
        else if(videoJob&&!user)bubble.addView(chatOperations.indicator(obj("title" to "生成视频","phase" to "listening")),LinearLayout.LayoutParams(-2,-2))
        else if(value.isNotEmpty()||audio==null&&!hasImages&&files.isEmpty()){bubble.addView(text);messageTexts[id]=text}
        message.optJSONArray("images")?.objects()?.forEach {image ->bubble.addView(media.preview(image).apply {background=rounded(Palette.surface,16);clipToOutline=true;contentDescription="查看回复图片"},LinearLayout.LayoutParams((messageWidth()*(if(user).76f else .9f)).toInt(),-2).apply {topMargin=dp(8)})}
        files.forEach {file->bubble.addView(attachmentView(file),LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(8)});if(file.optString("kind")=="video_job")media.watchVideo(file.optString("id"))}
        if(status=="interrupted"||status=="failed")bubble.addView(caption(if(status=="failed")"回复未完成" else "已停止回复").apply {if(user&&Palette.sky)setTextColor(Palette.sentInk) else if(status=="failed")setTextColor(Palette.danger)})
        val endOfTurn=messages.getOrNull(index+1)?.optString("role")!="assistant"
        if(!user && endOfTurn)nativeActions.renderTurn(bubble,source,actionsBySource[source].orEmpty(),source==latestUser || message.has("operation"))
        if(!user&&operation==null&&!videoJob&&audio==null&&!hasImages&&status!="streaming"&&index==messages.lastIndex) {
            bubble.addView(iconButton("more","回复更多操作",tint=Palette.muted,size=48){showMessageActions(message)})
        }
        lane.addView(bubble,LinearLayout.LayoutParams(if(user)-2 else -1,-2))
        list.addView(lane,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(if(user)16 else 8);bottomMargin=dp(if(user)12 else 20)})
        if(user && endOfTurn)nativeActions.renderTurn(list,source,actionsBySource[source].orEmpty(),source==latestUser)
    }
    pendingVoice?.let {voice->
        val lane=row().apply {gravity=android.view.Gravity.END};val group=column()
        val seconds=kotlin.math.ceil(voice.optInt("duration_ms")/1000.0).toInt()
        group.addView(button("${seconds}″"){media.playPendingVoice(voice)}.apply {contentDescription="语音消息，${seconds}秒，点击播放";background=ripple(Palette.sentBubble,18);setTextColor(Palette.sentInk);minimumWidth=dp((120+seconds.coerceAtMost(30)*3).coerceAtMost(220));val glyph=Glyph("volume",Palette.sentInk).apply {setBounds(0,0,dp(22),dp(22))};setCompoundDrawables(null,null,glyph,null);compoundDrawablePadding=dp(12)})
        if(!sending){group.addView(caption("发送未完成"));val actions=row();actions.addView(chip("重试发送",false){sendMessage("chat",true)});actions.addView(chip("丢弃",false){pendingVoice=null;showChatWithoutReload()});group.addView(actions)}
        lane.addView(group);list.addView(lane,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(16);bottomMargin=dp(12)})
    }
    renderPermissionRequests(list)
    shareInbox.render(list)
    chatOperations.schedule()
    chatOperations.dock()
    if(store.enabled("autoScroll")&&followChat)followLatest()
    else if(!followChat)scroll.post {if(!followChat && list===messageList)scroll.scrollTo(0,previous)}
}
private fun MainActivity.copyReply(text:String) { (getSystemService(android.content.Context.CLIPBOARD_SERVICE) as android.content.ClipboardManager).setPrimaryClip(android.content.ClipData.newPlainText("回复",text));toast("已复制") }
private fun MainActivity.showMessageActions(message:JSONObject) {
    sheet(if(message.optJSONObject("audio")!=null)"语音消息" else "消息选项") { dialog ->
        if(message.optJSONObject("audio")!=null) {
            val id=message.optString("id")
            listRow(this,"播放 / 停止",glyph="volume"){dialog.dismiss();media.playMessage(id)}
            listRow(this,if(id in expandedTranscripts)"收起文字" else "转文字",glyph="chat"){dialog.dismiss();if(!expandedTranscripts.add(id))expandedTranscripts.remove(id);renderMessages()}
            listRow(this,"保存音频",glyph="file"){dialog.dismiss();media.exportAudio(id)}
            listRow(this,"分享音频",glyph="share"){dialog.dismiss();media.shareAudio(id)}
        }
        if(message.optString("content").isNotBlank())listRow(this,"复制文字",glyph="copy") { dialog.dismiss();copyReply(message.optString("content")) }
        if(message.optJSONObject("audio")==null&&message.optString("content").isNotBlank())listRow(this,"朗读内容",glyph="volume") { dialog.dismiss();media.speak(message.optString("content")) }
        val job=message.optString("memory_job_id")
        if(job.isNotEmpty())listRow(this,"记忆整理状态",glyph="memory") {
            dialog.dismiss()
            task({ api.objectValue(it,"/memory-jobs/$job") }) { state ->
                val unclear = state.optJSONObject("result")?.optString("outcome") == "needs_clarification"
                val detail = state.optString("detail").ifBlank {
                    if (unclear) "还没确定是哪条记忆，请补充具体的人或事。" else "暂时没有整理详情"
                }
                alert("记忆整理状态", detail)
            }
        }
        listRow(this,"检查能力与配置方案",glyph="search") {dialog.dismiss();showCapabilityDiagnosis()}
        listRow(this,"当前对话线索",glyph="chat") { dialog.dismiss();conversationDetails() }
    }
}
// 获取历史后使用服务端保存的消息状态恢复对话，包括尚未收到最终回执的操作。
fun MainActivity.loadMessages() {
    if(selected.isEmpty()) { showChatWithoutReload();return }
    val id=selected
    val version=++chatLoadVersion
    val generation=chatGeneration
    task({ c -> Triple(api.array(c,"/conversations/$id/messages"),api.array(c,"/conversations/$id/tool-runs"),api.objectValue(c,"/conversations/$id")) }) { (values,tools,conversation) -> if(id==selected && generation==chatGeneration && version==chatLoadVersion && !sending) {selected=conversation.optString("id",id);companionID=conversation.optString("companion_id","default");activeCompanionName=companions.firstOrNull {it.optString("id")==companionID}?.optString("name")?:conversation.optString("companion_name");RecentChat.remember(this); messages.clear(); messages.addAll(values.objects());permissionRequests.entries.removeAll {it.value.has("source_message_id") && !privacy.allowed(it.key)};toolEvents.clear();toolEvents.addAll(tools.objects());toolEvents.forEach {acceptPermissionTool(it)};showChatWithoutReload() } }
}
fun MainActivity.conversationDetails() {
    if(selected.isEmpty())return
    val id=selected
    task({ c -> Pair(api.objectValue(c,"/conversations/$id/memory-state"),api.array(c,"/conversations/$id/tool-runs")) }) { (state,runs) ->
        form("短期记忆与工具记录") { addView(label(state.toString(2),14)); runs.objects().forEach { addView(label(it.toString(2),13)) } }.show()
    }
}
// 在主线程消费本轮事件。文字增量只更新目标气泡，媒体、权限和操作状态变化可能需要重建内容。
fun MainActivity.acceptChatEvent(type:String,data:JSONObject) {
    val current=messages.find { it.optString("id")==assistant }
    // 首次有效回复到达后清除临时活动提示，避免工具仍显示执行中而最终结果已经出现在下方。
    val finishedActivity=type in listOf("delta","audio","attachment","image","operation","done","error") && current?.remove("activity")!=null
    when(type) {
        "activity" -> current?.put("activity",data)
        "start" -> { followChat=true;permissionRequests.clear();permissionActions.clear();val user=data.getJSONObject("user"); val reply=data.getJSONObject("assistant"); if(messages.none { it.optString("id")==user.optString("id") })messages.add(user); messages.removeAll { it.optString("id")==reply.optString("id") }; messages.add(reply); assistant=reply.getString("id"); if(sendingVoice){pendingVoice=null}else if(!preserveDraftForTurn){NativeDraftStore.clear(this);draft=""; images.clear();pendingFiles.clear();imageMode=false;composer?.setText("")};if(page=="chat")showComposer() }
        "operation" -> messages.find { it.optString("id")==data.optString("assistant_id",assistant) }?.put("operation",data.getJSONObject("operation"))
        "delta" -> messages.find { it.optString("id")==assistant }?.let { it.put("content",it.optString("content")+data.optString("text")) }
        "image" -> messages.find { it.optString("id")==data.optString("assistant_id",assistant) }?.let { val a=it.optJSONArray("images") ?: JSONArray(); a.put(data.getJSONObject("image"));it.put("images",a) }
        "attachment" -> messages.find {it.optString("id")==data.optString("assistant_id",assistant)}?.let {val files=it.optJSONArray("attachments")?:JSONArray();files.put(data.getJSONObject("attachment"));it.put("attachments",files)}
        "audio" -> messages.find {it.optString("id")==data.optString("assistant_id",assistant)}?.let {it.put("audio",data.getJSONObject("audio"));if(data.has("transcript"))it.put("content",data.optString("transcript"))}
        "done" -> messages.find { it.optString("id")==assistant }?.put("status",data.optString("status","completed"))
        "capability_diagnosis" -> messages.find {it.optString("id")==data.optString("assistant_id",assistant)}?.put("capability_diagnostics",data.optJSONArray("reports"))
        // 工具事件用于驱动系统交互与权限请求，界面已有弹层时避免再叠加一个审批窗口。
        "tool" -> {
            acceptPermissionTool(data)
            if(callDialog==null && historyDialog?.isShowing!=true && openSheets.isEmpty()) {
                promptLiveTool(data,selected,messages.lastOrNull {it.optString("role")=="user"}?.optString("id").orEmpty())
            }
            toolEvents.removeAll { it.optString("id")==data.optString("id") };toolEvents.add(data);if(data.optString("state")=="succeeded"&&data.optString("name").startsWith("calendar.")){calendar.refresh();val result=data.optJSONObject("result");val device=store.preferences.getString("calendar.device","").orEmpty();if(device.isNotBlank()&&result?.optString("target")?.startsWith("device:$device/")==true&&!privacy.allowed("calendar"))permissionRequests["calendar"]=obj("permission" to "calendar","reason" to "允许系统日历访问后，才能把这条安排同步到本机日历。","device_id" to privacy.deviceID)};if(data.optString("state")=="failed")toast(data.optString("error","工具执行失败")) }
        "error" -> alert("回复未完成",data.optString("message","请重试"))
    }
    if(page=="chat") {
        if(type=="delta"&&!finishedActivity) { messageTexts[assistant]?.text=messages.find { it.optString("id")==assistant }?.optString("content");followLatest() }
        else if(type!="heartbeat"){renderMessages();if(type=="start")followLatest(true)}
    }
}
// 发送流程先固定本轮输入，再切到后台请求。普通草稿、语音和外部分享分别维护，防止内容混发。
fun MainActivity.sendMessage(mode:String,voice:Boolean=false,overrideText:String?=null,shared:JSONObject?=null,sharedAccepted:(()->Unit)?=null) {
    if(shareInbox.isAdding&&shared==null){toast("分享附件仍在添加，请完成后再发送");return}
    if(!companionIsEnabled()){toast("此机器人已停用，已有记录仍可查看");return}
    val isolated=overrideText!=null||shared!=null
    if(sending || call!=null)return
    if(store.current().token.isEmpty()) { draft=composer?.text?.toString().orEmpty();confirm("连接你的个人空间","连接服务后就可以发送，输入的内容会保留。") { navigate("connection") };return }
    val voiceData=if(voice)pendingVoice?.let {JSONObject(it.toString())} else null
    if(voice&&voiceData==null)return
    val content=shared?.optString("content")?:overrideText ?: if(voice)"" else composer?.text?.toString()?.trim() ?: draft.trim()
    if(!voice && content.isEmpty() && images.isEmpty() && pendingFiles.isEmpty() && (shared?.optJSONArray("images")?.length()?:0)==0 && (shared?.optJSONArray("attachments")?.length()?:0)==0) { toast("请输入文字或选择附件");return }
    if(content.length>16000) { alert("内容过长","请将本轮消息缩短到16000字符以内");return }
    val configured=capabilities.optJSONObject("configured")
    if(!voice && !isolated && (mode=="image" && configured?.optBoolean("image")==false || images.isNotEmpty() && mode=="chat" && configured?.optBoolean("vision")==false)) { alert("能力未配置","请在独立后台分配对应图片模型。草稿已保留。");return }
    val fileIDs=shared?.optJSONArray("attachments")?:JSONArray(if(voice||isolated)emptyList<String>() else pendingFiles.map {it.getString("id")})
    val attachments=shared?.optJSONArray("images")?:if(voice||isolated)JSONArray()else JSONArray(images.map { JSONObject(it.toString()) }); val c=store.current(); val initialID=selected
    val generation=++chatGeneration
    // 连接版本和发送代次共同标识请求，切换个人服务或取消后丢弃原请求晚到的事件。
    fun valid() = !isDestroyed && generation==chatGeneration && store.current().revision==c.revision
    if(!voice&&!isolated)draft=content;preserveDraftForTurn=isolated;sendingVoice=voice;followChat=true; sending=true; showChatWithoutReload()
    io.execute {
        var id=initialID; val done=AtomicBoolean(false); val began=AtomicBoolean(false)
        try {
            if(id.isEmpty()) id=api.objectValue(c,"/conversations","POST",obj("title" to "新对话","companion_id" to companionID)).getString("id")
            if(!valid())return@execute
            val target=id
            main.post { if(valid()) {selected=target;RecentChat.remember(this)} }
            // 断线后重试分享或录音前先核对已有回执，避免已经入库的内容在同一会话内出现两次。
            if(shared!=null){val receipt=try {api.objectValue(c,"/conversations/$id/message-receipts/${shared.getString("client_id")}")}catch(e:ApiException){if(e.status==404)null else throw e};if(receipt?.optBoolean("accepted")==true){main.post {if(valid()){sharedAccepted?.invoke();loadMessages()}};return@execute}}
            if(voiceData!=null) {
                val accepted=api.array(c,"/conversations/$id/messages").objects().any {it.optJSONObject("audio")?.optString("client_id")==voiceData.optString("client_id")}
                if(accepted){main.post {if(valid()){pendingVoice=null;selected=target;toast("语音已接收，正在刷新记录");loadMessages()}};return@execute}
            }
            val payload=obj("client_context" to privacy.snapshot(),"content" to content,"images" to attachments,"mode" to mode,"attachments" to fileIDs)
            if(shared!=null)payload.put("client_message_id",shared.getString("client_id"))
            if(voiceData!=null)payload.put("audio",obj("name" to voiceData.getString("name"),"content_type" to voiceData.getString("content_type"),"data" to voiceData.getString("data"))).put("client_message_id",voiceData.getString("client_id"))
            val request=api.request(c,"/conversations/$id/messages","POST",payload);stream=request
            if(!valid()) { request.cancel();return@execute }
            // 服务器开始接收与整轮正常结束是两个不同节点，流提前关闭时需要根据实际阶段恢复界面。
            api.checked(request.execute()).use { response ->
                EventStream.read(response.body!!.charStream().buffered()) { type,raw ->
                    val data=JSONObject(raw); if(type=="start")began.set(true); if(type=="done")done.set(true)
                    main.post { if(valid() && selected==target) {if(type=="start")sharedAccepted?.invoke();acceptChatEvent(type,data)} }
                }
            }
            if(!done.get())throw java.io.IOException("流式连接中断，请刷新历史确认消息状态后再重发。")
        } catch(e:Exception) {
            main.post { if(valid()) { if(sending)alert("回复未完成",friendly(e)); if(began.get()) messages.find { it.optString("id")==assistant }?.put("status","interrupted") } }
        } finally {
            main.post { if(valid()) { stream=null; sending=false;sendingVoice=false;preserveDraftForTurn=false; if(page=="chat") { showChatWithoutReload(); if(began.get())loadMessages() } } }
        }
    }
}
// 通话有独立的会话与音频资源，启动时先核对麦克风和可用能力，结束后再恢复聊天交互。
fun MainActivity.startVoiceCall() {
    if(!companionIsEnabled()){toast("此机器人已停用，已有记录仍可查看");return}
    if(sending || call!=null || callConnecting)return
    if(store.current().token.isEmpty()) { confirm("连接你的个人空间","连接服务后，就可以与栖伴通话。") { navigate("connection") };return }
    if(capabilities.optJSONObject("conversations")?.optBoolean("independent_calls")!=true) { alert("需要更新后端","此版本使用独立通话记录，请先将Go后端升级到0.4.0或以后，再重新进入陪伴页。");return }
    if(capabilities.optJSONObject("configured")?.optBoolean("realtime")!=true) { alert("实时语音未配置","请在独立后台配置流式识别与流式合成模型。");return }
    permission(arrayOf(Manifest.permission.RECORD_AUDIO)) {
        if(page!="chat" || !foreground || call!=null || callConnecting)return@permission
        media.stopAll();callConnecting=true;updateChrome()
        val connection=store.current();var callId="";var desiredMuted=false
        val audioManager=getSystemService(AudioManager::class.java);val previousDevice=audioManager.communicationDevice
        val dialog=android.app.Dialog(this);val transcript=CallTranscript()
        val scene=CallScene(this,companionDisplayName(),store.enabled("liveCaptions"),
            onMute={ desiredMuted=it;call?.mute(it) },onRoute={permission(arrayOf(Manifest.permission.BLUETOOTH_CONNECT)) {
                if(callDialog===dialog) { val devices=audioManager.availableCommunicationDevices;if(devices.isEmpty())toast("当前没有可切换的音频设备") else choose("音频输出",devices.map { it.productName.toString() }) { i ->if(callDialog===dialog&&!audioManager.setCommunicationDevice(devices[i]))toast("无法切换音频设备") } }
            }},onInterrupt={call?.interrupt()},onHangup={stopCall();updateChrome()})
        getSystemService(android.view.inputmethod.InputMethodManager::class.java).hideSoftInputFromWindow(root.windowToken,0)
        scene.view.setOnApplyWindowInsetsListener { view,insets ->val bars=insets.getInsets(android.view.WindowInsets.Type.systemBars() or android.view.WindowInsets.Type.displayCutout());view.setPadding(bars.left,bars.top,bars.right,bars.bottom);insets }
        dialog.setContentView(scene.view);callDialog=dialog
        fun closeRecord(id:String) { if(id.isEmpty())return;runCatching { io.execute { runCatching { api.objectValue(connection,"/conversations/$id/call-state","POST",obj("status" to "ended")) } } } }
        callCleanup={scene.close();closeRecord(callId);runCatching { if(previousDevice==null)audioManager.clearCommunicationDevice() else audioManager.setCommunicationDevice(previousDevice) };Unit}
        dialog.setOnDismissListener { stopCall();updateChrome() };dialog.show();dialog.window?.setBackgroundDrawable(android.graphics.drawable.ColorDrawable(Palette.callCanvas));dialog.window?.insetsController?.setSystemBarsAppearance(0,android.view.WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS or android.view.WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS);dialog.window?.setLayout(-1,-1);dialog.window?.addFlags(android.view.WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        scene.startDialing()
        io.execute {
            try {
                val id=api.objectValue(connection,"/conversations","POST",obj("kind" to "call","companion_id" to companionID)).getString("id")
                main.post {
                    if(callDialog!==dialog||!foreground||store.current().revision!=connection.revision) { closeRecord(id);return@post }
                    callId=id;callConnecting=false;updateChrome()
                    val options=settings.optJSONObject("voice") ?: JSONObject()
                    val phaseCallback:(String)->Unit={phase ->main.post {if(callDialog===dialog)scene.phase(phase)}}
                    val captionCallback:(String)->Unit={text ->main.post {if(callDialog===dialog)scene.caption(text)}}
                    val chatCallback:(String,JSONObject)->Unit={type,data ->main.post {if(callDialog===dialog){if(type=="tool"){
                        scene.requestPermission(data)
                        scene.requestDeviceAction(data)
                        promptLiveTool(data,id,transcript.messages.lastOrNull {it.optString("role")=="user"}?.optString("id").orEmpty()){
                            if(callDialog===dialog)scene.refreshAuthorization()
                        }
                    };transcript.accept(type,data);scene.message(transcript.reply())}}}
                    val errorCallback:(String)->Unit={error ->main.post {if(callDialog===dialog){callConnecting=false;scene.error(error)}}}
                    val allowBargeIn=store.enabled("bargeIn")&&options.optBoolean("barge_in",true)
                    call=if(options.optString("transport")=="vad_http")SegmentedVoice(this,connection,id,options,allowBargeIn,phaseCallback,captionCallback,chatCallback,errorCallback)
                        else NativeVoice(this,api,connection,id,allowBargeIn,options.optDouble("threshold",.015),options.optString("barge_in_mode","confirmed"),options.optInt("barge_in_minimum_ms",480),phaseCallback,captionCallback,chatCallback,errorCallback)
                    call?.setPortrait(scene.portraitView);call?.start();if(desiredMuted)call?.mute(true)
                }
            }catch(e:Exception){main.post {if(callDialog===dialog){callConnecting=false;scene.error(friendly(e));updateChrome()}}}
        }
    }
}

fun MainActivity.showCapabilityDiagnosis(){
    task({api.objectValue(it,"/capabilities/diagnose","POST",obj("platform" to "native"))}) {result ->
        sheet("能力与配置自检") {dialog ->
            addView(caption("只检查当前配置，不修改开关或调用付费模型。连接状态以实际能力测试为准。"))
            addView(label("本机隐私权限",18,true));addView(caption(DevicePrivacy.accesses.joinToString("\n"){"${it.title}：${privacy.summary(it.id)}"}))
            listRow(this,"隐私设置","管理本机允许访问的能力。","person"){dialog.dismiss();navigate("privacy")}
            divider(this)
            result.optJSONArray("reports")?.objects()?.forEach {report ->
                addView(label(report.optString("name"),18,true));addView(caption(report.optString("summary")))
                val steps=report.optJSONArray("steps");if(steps!=null)for(i in 0 until steps.length())addView(caption(steps.optString(i)))
                divider(this)
            }
            listRow(this,"打开独立管理后台","后台管理登录与客户端分开。","link") {dialog.dismiss();startActivity(android.content.Intent(android.content.Intent.ACTION_VIEW,android.net.Uri.parse(store.current().base+"/admin/")))}
        }
    }
}
