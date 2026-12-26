package io.partner.companion

import android.app.Dialog
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.text.Editable
import android.text.TextWatcher
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.Window
import android.view.WindowManager
import android.widget.*
import org.json.JSONObject
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

fun MainActivity.sheet(title:String,compact:Boolean=false,build:LinearLayout.(Dialog)->Unit):Dialog {
    val dialog=MotionSheet(this);dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
    val content=column().apply {background=rounded(Palette.surface,if(compact)26 else 30);setPadding(dp(24),dp(8),dp(24),dp(if(compact)16 else 24))}
    val header=android.widget.FrameLayout(this).apply {minimumHeight=dp(56)}
    header.addView(android.view.View(this).apply {background=rounded(Palette.line,3)},android.widget.FrameLayout.LayoutParams(dp(if(compact)28 else 36),dp(3),Gravity.TOP or Gravity.CENTER_HORIZONTAL))
    val heading=row().apply {minimumHeight=dp(48)};heading.addView(label(title,if(compact)16 else 21,true).apply {maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END},LinearLayout.LayoutParams(0,-2,1f));heading.addView(iconButton("close","关闭$title",tint=Palette.muted){dialog.dismiss()})
    header.addView(heading,android.widget.FrameLayout.LayoutParams(-1,-2,Gravity.BOTTOM).apply {topMargin=dp(8)});content.addView(header);dialog.bindGrip(header)
    content.build(dialog)
    val scroll=ScrollView(this).apply {isVerticalScrollBarEnabled=false;addView(content)};dialog.surface=scroll;dialog.setContentView(scroll)
    dialog.window?.apply {setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT));setGravity(Gravity.BOTTOM);addFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND);attributes=attributes.apply {dimAmount=.18f};setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE)}
    dialog.setOnShowListener {
        content.measure(android.view.View.MeasureSpec.makeMeasureSpec(if(root.width>0)root.width else resources.displayMetrics.widthPixels,android.view.View.MeasureSpec.EXACTLY),android.view.View.MeasureSpec.makeMeasureSpec(0,android.view.View.MeasureSpec.UNSPECIFIED))
        val height=minOf(content.measuredHeight,((if(root.height>0)root.height else resources.displayMetrics.heightPixels)*.84).toInt())
        dialog.travel=height.toFloat();dialog.window?.apply {setGravity(Gravity.BOTTOM);setLayout(-1,height);decorView.setPadding(0,0,0,0)};dialog.enter()
    }
    dialog.show();return dialog
}

// 底部个人资料和设置入口与历史列表分开构建，长列表滚动时仍可访问。
private fun MainActivity.drawerFooter(dialog: LeftDrawer) {
    val panel=dialog.panel
    divider(panel)
    val footer=row()
    val profile=row().apply {
        minimumHeight=dp(56)
        setPadding(dp(4),0,dp(4),0)
        background=ripple(Color.TRANSPARENT,24)
        isFocusable=true
        AppMotion.press(this)
        setOnClickListener { if(!dialog.closing)navigate("profile") }
    }
    val avatar=FrameLayout(this)
    val title=label("",16,true).apply {
        maxLines=1
        ellipsize=android.text.TextUtils.TruncateAt.END
        importantForAccessibility=View.IMPORTANT_FOR_ACCESSIBILITY_NO
    }
    profile.addView(avatar,LinearLayout.LayoutParams(dp(40),dp(40)))
    profile.addView(title,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=dp(10)})
    fun bind() {
        val name=settings.optString("user_name").trim()
        val display=name.ifBlank { "栖伴用户" }
        profile.contentDescription="个人主页，$display"
        title.text=display
        bindProfileAvatar(avatar,name,userAvatar,40)
    }
    bind()
    if(store.current().token.isNotEmpty())task({ c->runCatching {api.objectValue(c,"/me/profile")}.getOrNull() }) { value->
        if(value!=null && dialog.isShowing && !dialog.closing) {
            applyProfile(value)
            bind()
        }
    }
    footer.addView(profile,LinearLayout.LayoutParams(0,-2,1f))
    val more=button("更多") { if(!dialog.closing)navigate("preferences") }.apply {
        contentDescription="更多"
        val grid=Glyph("grid",Palette.ink).apply {setBounds(0,0,dp(19),dp(19))}
        setCompoundDrawables(grid,null,null,null)
        compoundDrawablePadding=dp(7)
        setTextColor(Palette.ink)
        background=ripple(Palette.inset,22)
        setPadding(dp(14),0,dp(14),0)
    }
    footer.addView(more,LinearLayout.LayoutParams(-2,-2).apply {leftMargin=dp(8)})
    panel.addView(footer,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(10)})
}

// 从聊天左侧展开机器人与通话历史，分类切换只更新抽屉内部的列表内容。
fun MainActivity.showHistoryDrawer(preloaded:List<JSONObject>?=null) {
    if(historyDialog?.isShowing==true)return
    val connection=store.current();val dialog=LeftDrawer(this);historyDialog=dialog;val panel=dialog.panel
    val title=row();title.addView(label("我的陪伴",22,true),LinearLayout.LayoutParams(0,-2,1f));title.addView(iconButton("close","关闭机器人与通话记录"){dialog.dismiss()});panel.addView(title)
    var kind="companions";var requestVersion=0;var entries=preloaded.orEmpty()
    val types=row();panel.addView(types,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(14)})
    val search=input("搜索机器人").apply {contentDescription="搜索机器人与通话记录";background=rounded(Palette.inset,24)}
    panel.addView(search,LinearLayout.LayoutParams(-1,dp(50)).apply {topMargin=dp(10);bottomMargin=dp(8)})
    val list=column();panel.addView(ScrollView(this).apply {isVerticalScrollBarEnabled=false;addView(list)},LinearLayout.LayoutParams(-1,0,1f))
    drawerFooter(dialog)
    fun render(){
        list.removeAllViews();val query=search.text.toString().trim()
        val filtered=entries.filter {if(kind=="companions")!it.has("kind")&&it.optString("name").contains(query,true) else it.optString("kind")=="call"&&(it.optString("companion_name")+it.optString("title")).contains(query,true)}
        if(filtered.isEmpty()){emptyState(if(query.isNotEmpty())"没有找到匹配结果" else if(kind=="call")"还没有通话记录" else "还没有可聊天的机器人",if(query.isNotEmpty())"换个名字试试。" else if(kind=="call")"与机器人的电话聊天会保存在这里。" else "在管理后台的机器人管理中启用机器人。",if(kind=="call")"phone" else "leaf",list);return}
        filtered.forEach {item->
            val id=item.getString("id");val active=kind=="companions"&&id==companionID
            val name=if(kind=="companions")item.optString("name") else item.optString("companion_name").ifBlank {settings.optString("companion_name","栖伴")}
            val copy=if(kind=="companions")(if(item.optBoolean("archived"))"已停用 · "else "")+item.optString("last_message").ifBlank {item.optString("description")}else "${displayDate(item.optString("created_at"))}\n${callRecordSummary(item)}"
            val entry=listRow(list,name,copy,if(kind=="call")"phone" else "leaf"){dialog.dismiss();if(kind=="call")showCallRecord(item)else switchCompanion(item)}
            entry.background=ripple(if(active)Palette.soft else Color.TRANSPARENT,22)
            entry.contentDescription=(if(kind=="companions")"机器人，" else "通话记录，")+name
            entry.isSelected=active;entry.isEnabled=!sending
            if(kind=="call") entry.setOnLongClickListener {confirm("删除通话记录？",name){if(store.current().revision==connection.revision)task({api.json(it,"/conversations/$id","DELETE")}){entries=entries.filterNot {it.optString("id")==id};render()}};true}
        }
    }
    // 读取当前分类的服务端数据，异步返回时需要核对正在显示的抽屉。
    fun load(){
        val version=++requestVersion;search.hint=if(kind=="call")"搜索通话记录" else "搜索机器人"
        if(preloaded!=null){render();return}
        if(connection.token.isEmpty()){list.removeAllViews();emptyState("连接你的个人空间","连接后即可选择机器人。","leaf",list,"连接服务"){dialog.dismiss();navigate("connection")};return}
        list.removeAllViews();list.addView(caption("正在加载…"));val path=if(kind=="call")"/conversations?kind=call" else "/companions"
        task({runCatching {api.array(connection,path).objects()}}){result->if(!dialog.isShowing||dialog.closing||version!=requestVersion)return@task
            result.onSuccess {entries=it;render()}.onFailure {list.removeAllViews();emptyState("暂时无法加载","请检查后端版本与连接。","leaf",list,"重新加载"){load()}}
        }
    }
    fun renderTypes(){
        types.removeAllViews()
        listOf("companions" to "机器人","call" to "通话记录").forEach {(id,text)->
            val tab=chip(text,kind==id) {
                kind=id
                search.setText("")
                renderTypes()
                load()
            }.apply {
                setPadding(dp(8),dp(4),dp(8),dp(4))
                minimumHeight=dp(48)
            }
            types.addView(tab,LinearLayout.LayoutParams(0,-2,1f).apply {
                if(id=="companions")rightMargin=dp(8)
            })
        }
    }
    search.addTextChangedListener(object:TextWatcher{override fun beforeTextChanged(s:CharSequence?,start:Int,count:Int,after:Int){};override fun onTextChanged(s:CharSequence?,start:Int,before:Int,count:Int){render()};override fun afterTextChanged(s:Editable?){} })
    dialog.setOnDismissListener {if(historyDialog===dialog)historyDialog=null}
    renderTypes()
    panel.isFocusableInTouchMode=true
    panel.requestFocus()
    dialog.show()
    load()
}
fun callRecordSummary(item:JSONObject):String {
    val status=mapOf("connecting" to "未接通","connected" to "通话中","ended" to "已结束","failed" to "未接通")[item.optString("call_status")] ?: "通话记录"
    val seconds=item.optLong("duration_seconds");return "$status · ${seconds/60}分${seconds%60}秒"
}
// 通话详情单独展示转写，查看旧通话不应改变当前的文字聊天对象。
fun MainActivity.showCallRecord(item:JSONObject) {
    val id=item.getString("id")
    sheet("通话记录") { dialog ->
        addView(label(item.optString("title"),20,true));addView(caption("${displayDate(item.optString("created_at"))} · ${callRecordSummary(item)}"))
        val transcript=column();addView(transcript);transcript.addView(caption("正在读取通话转写…"))
        task({ api.array(it,"/conversations/$id/messages") }) { values ->
            transcript.removeAllViews();if(values.length()==0)transcript.addView(caption("本次通话没有形成转写。"))
            values.objects().forEach { message ->transcript.addView(caption(if(message.optString("role")=="user")"你" else item.optString("companion_name").ifBlank {settings.optString("companion_name","栖伴")}));transcript.addView(label(message.optString("content"),16).apply { setTextIsSelectable(true) }) }
        }
        listRow(this,"再打一个电话",glyph="phone") { dialog.dismiss();companionID=item.optString("companion_id","default");activeCompanionName=item.optString("companion_name");startVoiceCall() }
    }
}
