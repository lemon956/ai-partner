package io.partner.companion

import android.widget.EditText
import android.widget.LinearLayout
import android.view.Gravity
import android.text.TextUtils
import java.net.URLEncoder
import org.json.JSONObject

// 从记忆列表进入详情和任务状态，用户可以区分已保存的事实与仍在处理的提取任务。
fun MainActivity.showMemories(query:String="",status:String="active") {
    pageVersion++;body.removeAllViews()
    setToolbar("我们的记忆",listOf("more" to ("记忆整理记录" to {showMemoryJobs(query,status)}),"plus" to ("添加记忆" to {if(store.current().token.isEmpty())navigate("connection")else editMemory()})))
    val search=searchBar("搜索记忆",query) {showMemories(it,status)}
    val filters=row()
    listOf("active" to "当前记忆","all" to "全部","pending" to "待确认").forEach {(id,title)->filters.addView(chip(title,id==status){showMemories(search.text.toString(),id)})}
    body.addView(android.widget.HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(filters)},LinearLayout.LayoutParams(-1,-2).apply {bottomMargin=dp(8)})
    if(needConnection())return
    val list=column();body.addView(list);list.addView(caption("正在加载记忆…"))
    task({c->runCatching {api.array(c,"/memories?status=$status&q="+URLEncoder.encode(query,"UTF-8")).objects()}}) {result ->
        list.removeAllViews();result.onSuccess {renderMemoryItems(list,it,query,status)}.onFailure {emptyState("记忆暂时无法加载","已保存的内容不会因此丢失。","memory",list,"重新加载"){showMemories(query,status)}}
    }
}
private fun MainActivity.showMemoryJobs(query:String,status:String) {
    if(store.current().token.isEmpty()){navigate("connection");return}
    task({api.objectValue(it,"/memory-jobs")}) {counts ->sheet("记忆整理") {dialog ->
        addView(label("${counts.optInt("pending")}项等待 · ${counts.optInt("running")}项处理中",17))
        addView(caption("${counts.optInt("completed")}项已完成 · ${counts.optInt("failed")}项失败"))
        listRow(this,"重试失败的整理任务",glyph="memory"){dialog.dismiss();task({api.json(it,"/memory-jobs/retry","POST")}){toast("已提交重试");showMemories(query,status)}}
    }}
}
fun MainActivity.renderMemoryItems(parent:LinearLayout,items:List<JSONObject>,query:String="",status:String="active") {
    if(items.isEmpty()) {
        when {query.isNotBlank()->emptyState("没有找到相关记忆","试试其他词，或清空搜索。","search",parent,"清空搜索"){showMemories("",status)}
            status=="pending"->emptyState("没有待确认的记忆","需要你确认的历史记录会出现在这里。","check",parent)
            else->emptyState("从了解你开始","交流中值得留下的事，会慢慢出现在这里。","memory",parent)}
        return
    }
    val core=items.filter {it.optBoolean("pinned")};val recent=items.filterNot {it.optBoolean("pinned")}
    fun item(memory:JSONObject,pinned:Boolean) {
        val block=column().apply {setPadding(dp(if(pinned)16 else 4),dp(16),dp(if(pinned)16 else 4),dp(16));background=ripple(if(pinned)Palette.pinnedSurface else android.graphics.Color.TRANSPARENT,16);isClickable=true;isFocusable=true;contentDescription=memory.optString("content");setOnClickListener {showMemoryDetail(memory)}}
        val heading=row();heading.addView(caption(memoryKind(memory.optString("kind"))+" · "+accessLabel(memory)).apply {textSize=12f},LinearLayout.LayoutParams(0,-2,1f))
        if(pinned)heading.addView(icon("star",Palette.highlight,18))
        block.addView(heading)
        block.addView(label(memory.optString("content"),17,pinned).apply {maxLines=4;ellipsize=TextUtils.TruncateAt.END;setPadding(0,dp(8),0,dp(8))})
        val date=displayDate(memory.optString("updated_at")).take(10)
        if(date.isNotBlank())block.addView(caption(date).apply {textSize=12f})
        parent.addView(block,LinearLayout.LayoutParams(-1,-2).apply {bottomMargin=dp(if(pinned)12 else 0)})
        if(!pinned)divider(parent)
    }
    if(core.isNotEmpty()){sectionLabel(parent,"核心记忆");core.forEach {item(it,true)}}
    if(recent.isNotEmpty()){sectionLabel(parent,if(status=="pending")"待确认" else "记住的小事");recent.forEach {item(it,false)}}
}
private fun memoryKind(value:String)=mapOf("fact" to "生活里的事实","preference" to "你的偏好","event" to "一件小事","agreement" to "我们的约定","episode" to "共同经历")[value] ?: "一段记忆"
private val memoryScopes=linkedMapOf("personal" to "个人共享", "relationship" to "双方关系", "companion" to "机器人设定", "private" to "私密")

private fun MainActivity.accessLabel(memory:JSONObject):String {
    val bot=memory.optString("companion_id")
    return listOfNotNull(memoryScopes[memory.optString("scope","personal")],
        if(bot.isBlank()) null else companions.firstOrNull { it.optString("id")==bot }?.optString("name")?:bot,
        "不主动提".takeIf { memory.optString("use_policy")=="quiet" },
        "敏感".takeIf { memory.optBoolean("sensitive") }).joinToString(" · ")
}

// 选择记忆适用范围时区分个人共享与指定机器人，控制后续哪些对话能够检索这条事实。
private fun MainActivity.pickMemoryScope(done:(String,String,String)->Unit) {
    choose("谁可以使用",listOf("个人资料 · 所有机器人","双方关系 · 约定和经历","机器人自己的设定","私密 · 仅指定机器人在被问到时使用")) { index ->
        val scope=memoryScopes.keys.elementAt(index)
        if(scope=="personal") { done(scope,"","个人共享");return@choose }
        task({api.array(it,"/companions").objects().filterNot { bot -> bot.optBoolean("archived") }}) { bots ->
            if(bots.isEmpty()) toast("请先启用机器人")
            else choose("指定机器人",bots.map {it.getString("name")}) { i ->
                done(scope,bots[i].getString("id"),memoryScopes[scope]+" · "+bots[i].getString("name"))
            }
        }
    }
}

// 管理可以使用该记忆的方式，涉及可见性变化时需保留服务端的影响提示。
private fun MainActivity.memoryAccess(memory:JSONObject) {
    val path="/memories/"+memory.getString("id")
    fun patch(value:JSONObject) {
        task({api.json(it,"$path/visibility","PATCH",value)}) {showMemories()}
    }
    sheet("使用与隐私") { dialog ->
        listRow(this,"共享范围",accessLabel(memory),"memory") {
            dialog.dismiss()
            pickMemoryScope { scope,bot,title ->
                confirm("改为$title？","同时调整历史版本和关联经历。") {
                    patch(obj("scope" to scope,"companion_id" to bot))
                }
            }
        }
        val quiet=memory.optString("use_policy")=="quiet"
        listRow(this,if(quiet)"恢复主动提及" else "别主动提","保留记忆，仅在你主动问到时引用。","chat") {
            dialog.dismiss();patch(obj("use_policy" to if(quiet)"normal" else "quiet"))
        }
        val sensitive=memory.optBoolean("sensitive")
        listRow(this,if(sensitive)"取消敏感标记" else "标为敏感","敏感和私密内容不用于通话开场和跟进。","memory") {
            dialog.dismiss();patch(obj("sensitive" to !sensitive))
        }
        listRow(this,"预览彻底删除范围","包括同来源记忆、消息和附件。","close") {
            dialog.dismiss()
            task({api.objectValue(it,"$path/purge")}) { impact ->
                val detail="将永久删除 "+impact.getInt("memory_count")+" 条记忆和 "+impact.getInt("message_count")+" 条消息，包括相关回复及附件。无法撤销。"
                confirm("彻底删除记忆与原文？",detail) {
                    task({api.json(it,"$path/purge","POST",obj("confirmation" to impact.getString("confirmation")))}) {showMemories()}
                }
            }
        }
    }
}

private fun MainActivity.showMemoryDetail(memory:JSONObject) {
    sheet(memoryKind(memory.optString("kind"))) { dialog ->
        addView(label(memory.optString("content"),20));if(memory.optBoolean("pinned"))addView(caption("核心记忆"))
        memory.optJSONObject("episode")?.let { e ->
            addView(caption(listOf(e.optString("title"), e.optString("location"), e.optJSONArray("participants")?.let { people -> (0 until people.length()).joinToString("、") { people.optString(it) } }.orEmpty()).filter {it.isNotBlank()}.joinToString(" · ")))
            addView(label(e.optString("summary"),16))
            listOf("user_expressed_feeling" to "当时的感受", "meaning" to "对你的意义").forEach { (key,title) ->
                if(e.optString(key).isNotBlank()) addView(caption(title+"「"+e.optString(key)+"」"))
            }
        }
        listRow(this,"使用与隐私",accessLabel(memory),"memory") {dialog.dismiss();memoryAccess(memory)}
        listRow(this,"修正这条记忆",glyph="new") { dialog.dismiss();editMemory(memory) }
        listRow(this,if(memory.optBoolean("pinned"))"取消核心记忆" else "设为核心记忆",glyph="star") { dialog.dismiss();task({ api.json(it,"/memories/${memory.getString("id")}/policy","PATCH",obj("pinned" to !memory.optBoolean("pinned"),"importance" to memory.optDouble("importance",.5),"stability_days" to memory.optDouble("stability_days",30.0))) }) { showMemories() } }
        listRow(this,"来源与召回依据","置信度、匹配度和时间衰减。","memory") { dialog.dismiss();task({ api.array(it,"/memories/${memory.getString("id")}/recalls") }) { recalls -> sheet("来源与召回依据") { _ ->
            addView(label(memory.optString("source_content").takeIf { it.isNotBlank()&&it!="null" } ?: "尚未记录来源",16))
            addView(caption("置信度 ${"%.2f".format(memory.optDouble("confidence"))} · 重要性 ${memory.optDouble("importance")} · 稳定周期 ${memory.optDouble("stability_days")}天"))
            if(recalls.length()==0)addView(caption("尚无召回记录"))
            recalls.objects().forEach { addView(caption("${displayDate(it.optString("created_at"))}\n匹配 ${"%.2f".format(it.optDouble("relevance"))} · 衰减 ${"%.2f".format(it.optDouble("decay"))} · 得分 ${"%.2f".format(it.optDouble("score"))}")) }
        } } }
        listRow(this,"调整召回优先级","重要性和稳定周期，不改变事实置信度。","usage") { dialog.dismiss();editMemoryPriority(memory) }
        if(memory.optString("status")=="pending")listRow(this,"确认这条历史记忆",glyph="check") { dialog.dismiss();task({ api.json(it,"/memories/${memory.getString("id")}/approve","POST") }) { showMemories() } }
        listRow(this,"遗忘这条记忆",glyph="close") { dialog.dismiss();confirm("遗忘这条记忆？","将移除历史版本和关联经历。相关消息仍可查看，后续聊天不会再引用。") { task({ api.json(it,"/memories/${memory.getString("id")}","DELETE") }) { showMemories() } } }
    }
}
// 调整召回优先级只影响后续查找时的排序，和直接修改记忆正文分开处理。
private fun MainActivity.editMemoryPriority(memory:JSONObject) {
    lateinit var editor:android.app.AlertDialog
    editor=form("调整召回优先级") {
        val importance=field(this,"重要性（0–1）",memory.optDouble("importance",.5).toString());val stability=field(this,"稳定周期天数",memory.optDouble("stability_days",30.0).toString())
        addView(caption("时间衰减只影响召回优先级，不降低事实置信度。"))
        addView(primaryButton("保存") { val weight=importance.text.toString().toDouble();val days=stability.text.toString().toDouble();require(weight.isFinite()&&weight in 0.0..1.0&&days.isFinite()&&days in 1.0..36500.0) { "请输入有效的重要性和稳定周期" };task({ api.json(it,"/memories/${memory.getString("id")}/policy","PATCH",obj("pinned" to memory.optBoolean("pinned"),"importance" to weight,"stability_days" to days)) }) { editor.dismiss();showMemories() } })
    };editor.show()
}
private fun MainActivity.editMemory(memory:JSONObject?=null) {
    var scope="personal"
    var bot=""
    var kind=memory?.optString("kind") ?: "fact"
    lateinit var text:EditText
    lateinit var dialog:android.app.AlertDialog
    dialog=form(if(memory==null) "添加记忆" else "修正记忆") {
        val kinds=listOf("fact","preference","event","agreement")
        val kindButton=button("类型：${memoryKind(kind)}") {}; kindButton.setOnClickListener { choose("记忆类型",listOf("事实","偏好","事件","约定")) { kind=kinds[it];kindButton.text="类型：${memoryKind(kind)}" } };addView(kindButton)
        if(memory==null){
            val access=button("个人共享 · 所有机器人") {}
            access.setOnClickListener { pickMemoryScope { next,id,title -> scope=next;bot=id;access.text=title } }
            addView(access)
        } else if(kind=="episode") addView(caption("修正后以新内容为准，旧的情景描述和感受将移除。"))
        text=field(this,"内容",memory?.optString("content") ?: "",true)
        addView(primaryButton("保存") {
            val content=text.text.toString().trim();if(content.isEmpty()||content.length>2000) { toast("记忆须为1–2000字符");return@primaryButton }
            task({ api.json(it,"/memories"+(memory?.let { m -> "/"+m.getString("id") } ?: ""),if(memory==null) "POST" else "PUT",obj("content" to content,"kind" to kind).apply {if(memory==null){put("scope",scope);put("companion_id",bot)}}) }) { dialog.dismiss();showMemories() }
        })
    };dialog.show()
}
