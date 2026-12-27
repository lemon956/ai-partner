package io.partner.companion

import android.graphics.BitmapFactory
import android.graphics.BitmapShader
import android.graphics.Canvas
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Shader
import android.util.Base64
import android.view.Gravity
import android.view.View
import android.widget.*
import org.json.JSONObject
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.temporal.ChronoUnit

// 相遇当天算第 1 天。使用设备当地日历日期，跨午夜和夏令时都不按 24 小时折算。
internal fun companionDay(firstChatAt:String, zone:ZoneId = ZoneId.systemDefault(), today:LocalDate = LocalDate.now(zone)):Long? {
    val first=runCatching { Instant.parse(firstChatAt).atZone(zone).toLocalDate() }.getOrNull() ?: return null
    return if(first.isAfter(today)) null else ChronoUnit.DAYS.between(first,today)+1
}

fun MainActivity.applyProfile(value:JSONObject) {
    if(value.has("user_name"))settings.put("user_name",value.optString("user_name"))
    if(value.has("user_avatar"))userAvatar=value.optString("user_avatar")
}

// 加载头像时保留昵称占位，图片返回后只更新仍与当前资料绑定的视图。
fun MainActivity.bindProfileAvatar(frame:FrameLayout,name:String,data:String,size:Int) {
    frame.removeAllViews()
    frame.background=rounded(Palette.soft,size/2)
    val photo=if(data.isEmpty() || data.length>3_000_000)null else runCatching {
        val bytes=Base64.decode(data,Base64.DEFAULT)
        val bounds=BitmapFactory.Options().apply {inJustDecodeBounds=true}
        BitmapFactory.decodeByteArray(bytes,0,bytes.size,bounds)
        require(bounds.outWidth in 1..1600 && bounds.outHeight in 1..1600)
        BitmapFactory.decodeByteArray(bytes,0,bytes.size)
    }.getOrNull()
    val face=if(photo==null)label(profileInitial(name),if(size<=40)18 else 27,true).apply {
        gravity=Gravity.CENTER
        setPadding(0,0,0,0)
        setTextColor(Palette.accentText)
    } else object:View(this) {
        // clipToOutline only clips on a hardware-accelerated canvas.
        private val fill=Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG).apply {
            shader=BitmapShader(photo,Shader.TileMode.CLAMP,Shader.TileMode.CLAMP)
        }
        override fun onSizeChanged(w:Int,h:Int,oldw:Int,oldh:Int) {
            val scale=maxOf(w.toFloat()/photo.width,h.toFloat()/photo.height)
            fill.shader.setLocalMatrix(Matrix().apply {
                setScale(scale,scale)
                postTranslate((w-photo.width*scale)/2,(h-photo.height*scale)/2)
            })
        }
        override fun onDraw(canvas:Canvas) {
            canvas.drawCircle(width/2f,height/2f,minOf(width,height)/2f,fill)
        }
    }
    face.importantForAccessibility=View.IMPORTANT_FOR_ACCESSIBILITY_NO
    frame.addView(face,FrameLayout.LayoutParams(-1,-1))
}

private fun MainActivity.chooseProfileAvatar() {
    if(store.current().token.isEmpty()) {navigate("connection");return}
    media.chooseAvatar()
}

fun MainActivity.previewProfileAvatar(data:String) {
    if(page!="profile" || !privacy.allowed("photos"))return
    sheet("预览头像") { dialog ->
        val preview=FrameLayout(this@previewProfileAvatar)
        bindProfileAvatar(preview,"",data,144)
        addView(preview,LinearLayout.LayoutParams(dp(144),dp(144)).apply {gravity=Gravity.CENTER_HORIZONTAL;topMargin=dp(12);bottomMargin=dp(24)})
        addView(primaryButton("使用这张头像") {
            if(privacy.allowed("photos")) saveProfile(obj("user_avatar" to data))
            dialog.dismiss()
        })
    }
}

private fun MainActivity.editProfileName() {
    if(store.current().token.isEmpty()){navigate("connection");return}
    val original=settings.optString("user_name")
    sheet("修改名称") {dialog->
        val edit=input("怎么称呼你",original)
        edit.setSelection(edit.length())
        addView(edit,LinearLayout.LayoutParams(-1,-2))
        edit.requestFocus()
        edit.post { if(dialog.isShowing)getSystemService(android.view.inputmethod.InputMethodManager::class.java).showSoftInput(edit,0) }
        addView(caption("最多 48 个字符。未设置专属称呼的机器人将使用这个名称。"))
        addView(primaryButton("保存名称") {
            val name=edit.text.toString().trim()
            if(name.codePointCount(0,name.length) !in 1..48) {edit.error="请输入 1 到 48 个字符";return@primaryButton}
            dialog.dismiss()
            if(name!=original)saveProfile(obj("user_name" to name,"previous_name" to original))
        })
    }
}

// 将名称或头像修改提交给服务端，用保存后的资料同步个人页和侧边栏。
private fun MainActivity.saveProfile(patch:JSONObject) {
    if(page!="profile")return
    pageVersion++
    body.removeAllViews()
    body.addView(caption("正在保存个人资料…"))
    task({c->runCatching {api.objectValue(c,"/me/profile","PATCH",patch)}}) { result ->
        result.onSuccess { applyProfile(it);toast("个人资料已更新") }.onFailure {
            val message=if(it is ApiException && it.status in listOf(404,405)) "请先更新栖伴后端，再修改个人资料。" else if(it is Exception)friendly(it) else "请稍后再试"
            alert("保存失败",message)
        }
        showProfile()
    }
}

internal fun profileInitial(raw:String):String {
    val name=raw.trim()
    return if(name.isEmpty())"我" else name.substring(0,name.offsetByCodePoints(0,1))
}

// 个人页把可直接编辑的头像、昵称、服务入口和用量摘要放在同一滚动区域。
fun MainActivity.showProfile(summary:org.json.JSONObject?=null) {
    pageVersion++
    body.removeAllViews()
    setToolbar("个人主页")
    val identity=row().apply { setPadding(dp(4),dp(12),dp(4),dp(20)) }
    // 图片异步刷新时仅替换内层头像。角标与整张头像使用同一个点击和长按区域。
    val face=FrameLayout(this)
    val avatar=FrameLayout(this).apply {
        addView(face,FrameLayout.LayoutParams(dp(64),dp(64),Gravity.TOP or Gravity.START))
        val camera=icon("camera",Palette.onAccent,26).apply {
            background=rounded(Palette.accent,13).apply { setStroke(dp(2),Palette.canvas) }
            setPadding(dp(5),dp(5),dp(5),dp(5))
            importantForAccessibility=View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        addView(camera,FrameLayout.LayoutParams(dp(26),dp(26),Gravity.BOTTOM or Gravity.END))
        contentDescription="更换头像"
        isFocusable=true
        setOnClickListener { chooseProfileAvatar() }
        setOnLongClickListener {
            if(userAvatar.isEmpty())return@setOnLongClickListener false
            confirm("恢复默认头像？","将移除照片，使用名称首字作为头像。"){saveProfile(obj("user_avatar" to ""))}
            true
        }
    }
    identity.addView(avatar,LinearLayout.LayoutParams(dp(68),dp(68)).apply {marginEnd=dp(12)})
    val title=label("",23,true).apply {maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END}
    val since=caption("").apply { visibility=View.GONE }
    val info=column().apply {
        addView(title,LinearLayout.LayoutParams(-2,-2))
        addView(since)
        minimumHeight=dp(56);gravity=Gravity.CENTER_VERTICAL
        isFocusable=true;contentDescription="修改名称"
        background=ripple()
        setOnClickListener {editProfileName()}
    }
    title.setCompoundDrawablesRelative(null,null,Glyph("pencil",Palette.muted,1.9f).apply {setBounds(0,0,dp(18),dp(18))},null)
    title.compoundDrawablePadding=dp(8)
    identity.addView(info,LinearLayout.LayoutParams(0,-2,1f));body.addView(identity)
    fun renderName(raw:String) {
        val name=raw.trim().ifBlank {"栖伴用户"}
        title.text=name
        info.contentDescription="修改名称，$name"
        avatar.contentDescription=if(userAvatar.isEmpty())"更换头像" else "更换头像，长按恢复默认头像"
        bindProfileAvatar(face,raw,userAvatar,64)
    }
    renderName(settings.optString("user_name"))
    val stats=row().apply {
        background=rounded(Palette.surface,24);gravity=android.view.Gravity.TOP
        setPadding(dp(4),dp(12),dp(4),dp(12));visibility=View.GONE
    }
    body.addView(stats,LinearLayout.LayoutParams(-1,-2))
    val actions=row().apply {gravity=Gravity.TOP}
    fun shortcut(iconName:String,text:String,description:String,action:()->Unit) {
        val box=column().apply {
            gravity=Gravity.CENTER_HORIZONTAL
            background=ripple()
            isFocusable=true
            contentDescription=description
            setOnClickListener {action()}
            AppMotion.press(this)
            setPadding(0,dp(8),0,dp(8))
            val symbol=FrameLayout(this@showProfile).apply {
                background=rounded(Palette.inset,18)
                addView(icon(iconName,Palette.ink,21),FrameLayout.LayoutParams(dp(21),dp(21),Gravity.CENTER))
            }
            addView(symbol,LinearLayout.LayoutParams(dp(46),dp(46)))
            addView(label(text,13).apply {gravity=Gravity.CENTER;setPadding(0,dp(7),0,0)})
        }
        actions.addView(box,LinearLayout.LayoutParams(0,-2,1f).apply {leftMargin=dp(4);rightMargin=dp(4)})
    }
    shortcut("server","个人服务","连接个人服务"){navigate("connection")}
    shortcut("check","功能状态","功能状态"){if(store.current().token.isEmpty())navigate("connection") else showFeatureStatus()}
    shortcut("export","导出数据","导出个人数据"){if(store.current().token.isEmpty())navigate("connection") else media.exportPersonalData()}
    body.addView(actions,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(8);bottomMargin=dp(16)})
    divider(body)
    body.addView(label("用量与费用",19,true).apply {setPadding(0,dp(22),0,dp(14));setAccessibilityHeading(true)})
    usageSection(body)
    fun renderSummary(me:org.json.JSONObject?) {
        if(me!=null){applyProfile(me);renderName(settings.optString("user_name"))}
        if(me!=null && me.has("messages")){
            companionDay(me.optString("first_chat_at"))?.let { day ->
                since.text="相伴第 ${day} 天"
                since.visibility=View.VISIBLE
                info.stateDescription=since.text
            }
            listOf("messages" to "发出消息","memories" to "长期记忆","calls" to "接通电话").forEach {(key,text)->
                val group=column().apply {gravity=android.view.Gravity.CENTER_HORIZONTAL}
                group.addView(label(me.optString(key,"—"),22,true).apply {
                    gravity=android.view.Gravity.CENTER;maxLines=1
                    setAutoSizeTextTypeUniformWithConfiguration(14,22,1,android.util.TypedValue.COMPLEX_UNIT_SP)
                },LinearLayout.LayoutParams(-1,-2))
                group.addView(caption(text).apply {gravity=android.view.Gravity.CENTER})
                stats.addView(group,LinearLayout.LayoutParams(0,-2,1f))
            }
            stats.visibility=View.VISIBLE
        }
    }
    renderSummary(summary)
    if(summary!=null)return
    if(store.current().token.isNotEmpty())task({ c->runCatching {api.objectValue(c,"/me")}.getOrNull() }) {
        if(it==null){
            stats.addView(button("统计读取失败，点击重试"){showProfile()})
            stats.visibility=View.VISIBLE
        } else renderSummary(it)
    }
}
