package io.partner.companion

import android.graphics.Bitmap
import android.graphics.Canvas
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.EditText
import android.widget.TextView
import org.json.JSONArray
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/** Synthetic local fixtures only: no live backend, model calls or personal history. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class UiLayoutTest {
    private fun views(view:View):List<View> = listOf(view)+if(view is ViewGroup)(0 until view.childCount).flatMap { views(view.getChildAt(it)) } else emptyList()
    private fun imageFixture():org.json.JSONObject {
        val bitmap=Bitmap.createBitmap(160,100,Bitmap.Config.ARGB_8888)
        val canvas=Canvas(bitmap);canvas.drawColor(android.graphics.Color.rgb(228,238,227))
        val paint=android.graphics.Paint(android.graphics.Paint.ANTI_ALIAS_FLAG).apply {color=android.graphics.Color.rgb(40,92,72)}
        canvas.drawCircle(80f,50f,28f,paint)
        val bytes=java.io.ByteArrayOutputStream();bitmap.compress(Bitmap.CompressFormat.PNG,100,bytes);bitmap.recycle()
        return obj("data" to android.util.Base64.encodeToString(bytes.toByteArray(),android.util.Base64.NO_WRAP),"content_type" to "image/png","name" to "合成测试图片")
    }
    private fun capture(view:View,name:String,width:Int=390,height:Int=844,background:View?=null) {
        // Static layout evidence uses the settled page; animation timing is tested separately.
        (view.context as? MainActivity)?.let {AppMotion.reset(it.scroll)}
        view.measure(View.MeasureSpec.makeMeasureSpec(width,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(height,View.MeasureSpec.EXACTLY));view.layout(0,0,width,height)
        val bitmap=Bitmap.createBitmap(width,height,Bitmap.Config.ARGB_8888);val canvas=Canvas(bitmap);canvas.drawColor(Palette.canvas)
        if(background!=null){background.measure(View.MeasureSpec.makeMeasureSpec(width,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(height,View.MeasureSpec.EXACTLY));background.layout(0,0,width,height);background.draw(canvas)};view.draw(canvas)
        val path=File(System.getProperty("partner.ui.output","build/ui-previews"),"$name.png");path.parentFile?.mkdirs();path.outputStream().use { bitmap.compress(Bitmap.CompressFormat.PNG,100,it) };bitmap.recycle()
    }
    private fun captureSheet(host:MainActivity,dialog:android.app.Dialog,name:String) {
        shadowOf(Looper.getMainLooper()).idle()
        val decor=dialog.window!!.decorView
        val desired=dialog.window!!.attributes.height
        if(desired<=0)decor.measure(View.MeasureSpec.makeMeasureSpec(390,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(0,View.MeasureSpec.UNSPECIFIED))
        val height=if(desired>0)desired.coerceAtMost(844) else decor.measuredHeight.coerceIn(1,708)
        host.root.measure(View.MeasureSpec.makeMeasureSpec(390,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(844,View.MeasureSpec.EXACTLY));host.root.layout(0,0,390,844)
        decor.measure(View.MeasureSpec.makeMeasureSpec(390,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(height,View.MeasureSpec.EXACTLY));decor.layout(0,0,390,height)
        val bitmap=Bitmap.createBitmap(390,844,Bitmap.Config.ARGB_8888);val canvas=Canvas(bitmap);host.root.draw(canvas)
        canvas.drawColor(android.graphics.Color.argb((dialog.window!!.attributes.dimAmount*255).toInt(),0,0,0));canvas.translate(0f,(844-height).toFloat());decor.draw(canvas)
        val path=File(System.getProperty("partner.ui.output","build/ui-previews"),"$name.png");path.outputStream().use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)};bitmap.recycle()
    }
    private fun activity(block:(MainActivity)->Unit) {
        val controller=Robolectric.buildActivity(MainActivity::class.java).setup();val activity=controller.get()
        try { shadowOf(Looper.getMainLooper()).idle();block(activity) } finally { controller.pause().stop().destroy() }
    }
    // 同时模拟新一轮发送、布局高度变化和延迟回执，验证跟随最新消息与上滑读历史两种滚动意图互不干扰。
    @Test fun newTurnAndReceiptFollowMeasuredHeightButRespectReadingHistory()=activity { host ->
        fun frame(height:Int) {
            host.root.measure(View.MeasureSpec.makeMeasureSpec(390,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(height,View.MeasureSpec.EXACTLY))
            host.root.layout(0,0,390,height)
            host.root.viewTreeObserver.dispatchOnPreDraw()
        }
        assertNotEquals(Palette.sentBubble,Palette.receivedBubble)
        host.activeCompanionName="林栖"
        repeat(8) { i ->
            host.messages.add(obj("role" to "user","id" to "u$i","content" to when(i){ 7->"家附近新开了一个公园。";6->"我想换个节奏。";else->"最近总是睡到很晚。" }))
            host.messages.add(obj("role" to "assistant","id" to "a$i","content" to when(i){7->"想去走走吗？清晨应该很安静。";6->"有没有什么一直想做的小事？";else->"早上醒来还是会累吗？"},"status" to "completed"))
        }
        host.showChatWithoutReload()
        frame(844)
        host.followChat=false
        host.scroll.scrollTo(0,0)
        host.acceptChatEvent("start",obj("user" to obj("id" to "u","role" to "user","content" to "明天早上八点提醒我去散步。"),
            "assistant" to obj("id" to "a","role" to "assistant","status" to "streaming")))
        frame(844)
        assertTrue(host.scroll.scrollY > 0)
        assertEquals(host.body.height-host.scroll.height,host.scroll.scrollY)
        host.acceptChatEvent("activity",obj("title" to "添加日程","phase" to "running"))
        assertTrue(host.messages.last().has("activity"))
        host.acceptChatEvent("operation",obj("assistant_id" to "a","operation" to obj("kind" to "calendar","title" to "添加日程「晨间散步」","phase" to "listening")))
        host.acceptChatEvent("done",obj("status" to "completed"))
        frame(545)
        assertEquals(host.body.height-host.scroll.height,host.scroll.scrollY)
        frame(844)
        capture(host.root,"chat-operation")
        assertTrue(views(host.root).any {it.contentDescription=="添加日程「晨间散步」，正在跟踪"})
        host.composer!!.setText("保留这份草稿")
        host.followChat=false
        host.scroll.scrollTo(0,10)
        host.chatOperations.apply(listOf(obj("id" to "a","status" to "completed","content" to "系统日历已添加日程「晨间散步」。")))
        frame(844)
        assertEquals(10,host.scroll.scrollY)
        assertEquals("保留这份草稿",host.composer!!.text.toString())
        assertFalse(host.messages.last().has("operation"))
        assertEquals(18,host.messages.size)
        assertTrue(views(host.root).any {it.tag=="operation-jump"})
        views(host.root).first {it.tag=="operation-jump"}.performClick()
        frame(844)
        capture(host.root,"chat-operation-result")
    }
    // 输入框应独立于历史滚动区，消息列表变长时仍能在原位置继续输入。
    @Test fun launchShowsConversationAndKeepsComposerOutsideTheMessageScroller()=activity { activity ->
        assertEquals("chat",activity.page)
        assertSame(activity.root,activity.composerDock.parent)
        assertEquals(3,activity.topBar.childCount)
        assertEquals("打开侧边栏",activity.topBar.getChildAt(0).contentDescription)
        assertEquals("实时语音通话",activity.topBar.getChildAt(2).contentDescription)
        capture(activity.root,"chat-empty")
        assertTrue(activity.composerDock.top>=activity.scroll.bottom)
        assertSame(activity.composerDock,activity.root.getChildAt(activity.root.childCount-1))
        assertEquals(activity.root.height-activity.root.paddingBottom,activity.composerDock.bottom)
        assertFalse(views(activity.root).any { it.contentDescription=="主导航" })
    }
    @Test fun draftAndThreadSurviveProfileVisitWithoutANewChatEntry()=activity { activity ->
        activity.composer!!.setText("想聊聊今天的事")
        activity.navigate("preferences");activity.navigate("chat")
        assertEquals("想聊聊今天的事",activity.composer!!.text.toString())
        activity.selected="fixture-old"
        activity.messages.add(obj("id" to "u1","role" to "user","content" to "今天走了很远，终于看到了那片湖。","status" to "completed"))
        activity.messages.add(obj("id" to "a1","role" to "assistant","content" to "一路走过去，是什么样的风景？","status" to "completed"))
        activity.showChatWithoutReload();capture(activity.root,"chat-conversation")
        assertEquals(2,activity.messages.size)
        activity.navigate("preferences");activity.navigate("chat")
        assertEquals("fixture-old",activity.selected)
        assertEquals(2,activity.messages.size)
        assertEquals("想聊聊今天的事",activity.composer!!.text.toString())
        assertTrue(views(activity.root).none {it.contentDescription=="新建会话"})
        assertEquals("chat",activity.page)
    }
    @Test fun companionDaysCountLocalDatesIncludingToday() {
        val zone=java.time.ZoneId.of("America/New_York")
        val today=java.time.LocalDate.of(2026,3,9)
        assertEquals(1L,companionDay("2026-03-09T04:00:00.000000+00:00",zone,today))
        assertEquals(2L,companionDay("2026-03-09T03:59:59Z",zone,today))
        assertEquals(3L,companionDay("2026-03-08T04:59:59Z",zone,today))
        listOf("","unknown","2026-03-10T04:00:00Z").forEach {assertNull(companionDay(it,zone,today))}
    }
    @Test fun personalProfileUsesRealCountsAndAlignedColumns()=activity {host->
        host.navigate("profile")
        val first=java.time.LocalDate.now().minusDays(27).atStartOfDay(java.time.ZoneId.systemDefault()).toInstant()
        host.showProfile(obj("user_name" to "小栖","first_chat_at" to first.toString(),"messages" to 178,"calls" to 9,"memories" to 23))
        capture(host.root,"personal")
        capture(host.root,"personal-narrow",320,700)
        val labels=views(host.body).filterIsInstance<TextView>()
        val name=labels.single {it.text=="小栖"}
        assertNotNull(name.compoundDrawablesRelative[2])
        assertTrue(labels.any {it.text=="相伴第 28 天" && it.visibility==View.VISIBLE})
        val avatar=views(host.body).single {it.contentDescription=="更换头像"}
        assertTrue(avatar.isClickable && avatar.width>=host.dp(48))
        assertTrue(views(avatar).any {it is android.widget.ImageView && it.drawable is Glyph && !it.isClickable})
        val cells=labels.filter {it.text in listOf("178","23","9")}
        assertEquals(3,cells.size)
        assertTrue(cells.all { it.width>0 && kotlin.math.abs(it.width-cells.first().width)<=1 })
        val longName="很长的昵称".repeat(9)
        host.showProfile(obj("user_name" to longName,"messages" to 0,"memories" to 0,"calls" to 0))
        capture(host.root,"personal-first-use",320,700)
        val updated=views(host.body).filterIsInstance<TextView>()
        assertFalse(updated.any {it.text.startsWith("相伴第") || it.text=="个人空间"})
        val longTitle=updated.single {it.text==longName}
        assertTrue(longTitle.lineCount<=2 && longTitle.width<host.dp(240))
        assertNotNull(longTitle.compoundDrawablesRelative[2])
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi")
    fun profileEditsStayReachableInDarkModeWithLargeText() {
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        try {
            activity { host ->
                host.navigate("profile")
                val first=java.time.LocalDate.now().minusDays(364).atStartOfDay(java.time.ZoneId.systemDefault()).toInstant()
                host.showProfile(obj("user_name" to "小栖","first_chat_at" to first.toString(),"messages" to 178,"calls" to 9,"memories" to 23))
                capture(host.root,"personal-night-large",320,640)
                val avatar=views(host.body).single {it.contentDescription=="更换头像"}
                val name=views(host.body).single {it.contentDescription=="修改名称，小栖"}
                assertEquals("相伴第 365 天",name.stateDescription)
                assertTrue(name.isClickable && name.height>=host.dp(48))
                assertTrue(name.left-avatar.right>=host.dp(8))
                assertTrue(name.right<=host.body.width)
            }
        } finally { org.robolectric.RuntimeEnvironment.setFontScale(1f) }
    }
    @Test fun historyOpensAtTheLeftAndCanFilterActualNativeRows()=activity { activity ->
        activity.settings.put("user_name","林初")
        activity.selected="fixture-1"
        activity.showHistoryDrawer(listOf(obj("id" to "default","name" to "青岚","last_message" to "周末去看海"),obj("id" to "bio_beiyu","name" to "北屿","last_message" to "慢慢开始的新习惯"),obj("id" to "bio_zhixia","name" to "知夏","last_message" to "睡前的一点心事")))
        val dialog=activity.historyDialog!!;val decor=dialog.window!!.decorView
        assertEquals(android.view.Gravity.START,dialog.window!!.attributes.gravity and android.view.Gravity.RELATIVE_HORIZONTAL_GRAVITY_MASK)
        shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(300));capture(decor,"history-drawer",390,844,activity.root)
        val search=views(decor).filterIsInstance<EditText>().single()
        search.setText("北屿")
        val text=views(decor).filterIsInstance<TextView>().map { it.text.toString() }
        assertTrue(text.contains("北屿"));assertFalse(text.contains("青岚"))
        dialog.dismiss();shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(300));assertNull(activity.historyDialog)
    }
    @Test fun drawerDestinationsReturnToTheSameChatAndPreserveInput()=activity { host ->
        host.settings.put("user_name","林初")
        host.composer!!.setText("留在这里的草稿")
        host.agendaTab="notifications"
        for ((title,destination) in listOf("个人主页，林初" to "profile","更多" to "preferences")) {
            host.topBar.getChildAt(0).performClick()
            val drawer=host.historyDialog as LeftDrawer
            assertTrue(views(drawer.panel).none {it.contentDescription in listOf("记忆","日程")})
            val action=views(drawer.panel).single {it.contentDescription==title}
            assertTrue(action.performClick())
            shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(320))
            assertNull(host.historyDialog)
            assertEquals(destination,host.page)
            if(destination=="preferences") {
                for ((label,route) in listOf("记忆" to "memory","日程" to "agenda")) {
                    views(host.body).single {it.contentDescription==label}.performClick()
                    assertEquals(route,host.page)
                    if(route=="agenda")assertEquals("calendar",host.agendaTab)
                    views(host.topBar).single {it.contentDescription=="返回更多"}.performClick()
                    assertEquals("preferences",host.page)
                }
            } else {
                assertTrue(views(host.body).any {it.contentDescription=="修改名称，林初"})
                assertFalse(views(host.body).any {it.contentDescription=="应用设置"})
            }
            val back=views(host.topBar).single {it.contentDescription=="返回聊天"}
            back.performClick()
            assertEquals("chat",host.page)
            assertEquals("留在这里的草稿",host.composer!!.text.toString())
        }
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi") fun drawerFooterStaysReachableWithLongNameAndLargeText() {
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        try { activity { host ->
            val name="望着窗外的特别长的名字"
            host.settings.put("user_name",name)
            host.showHistoryDrawer((1..20).map {obj("id" to "friend-$it","name" to "小伙伴 $it","last_message" to "那就明天见。")})
            val drawer=host.historyDialog as LeftDrawer
            shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(350))
            capture(drawer.window!!.decorView,"drawer-narrow",320,640,host.root)
            val calls=views(drawer.panel).filterIsInstance<TextView>().single {it.text.toString()=="通话记录"}
            assertEquals(1,calls.lineCount)
            assertTrue(calls.height>=48)
            val buttons=listOf("个人主页，$name","更多").map {label->views(drawer.panel).single {it.contentDescription==label}}
            val bounds=buttons.map {button->android.graphics.Rect().also {assertTrue(button.getGlobalVisibleRect(it))}}
            assertTrue(bounds.all {it.width()>=48 && it.height()>=48 && it.bottom<=640})
            assertTrue(bounds.zipWithNext().all {(a,b)->b.left-a.right>=8})
            val list=views(drawer.panel).filterIsInstance<android.widget.ScrollView>().single()
            list.scrollTo(0,list.getChildAt(0).height)
            assertTrue(list.scrollY>0)
            buttons.forEachIndexed {i,button ->
                val rect=android.graphics.Rect()
                assertTrue(button.getGlobalVisibleRect(rect))
                assertEquals(bounds[i],rect)
            }
            drawer.dismiss()
        } } finally { org.robolectric.RuntimeEnvironment.setFontScale(1f) }
    }
    @Test fun supportingPagesRenderNativeListsAndKeepBackendSettingsOutOfTheClient()=activity { activity ->
        activity.navigate("memory");activity.body.removeViewAt(activity.body.childCount-1)
        activity.renderMemoryItems(activity.body,listOf(obj("id" to "m1","kind" to "preference","content" to "喜欢在安静的傍晚散步，偏爱不太甜的热饮。","pinned" to true,"updated_at" to "2026-12-03T11:00:00Z"),obj("id" to "m2","kind" to "event","content" to "正在慢慢恢复每周阅读的习惯。","updated_at" to "2026-12-02T11:00:00Z"),obj("id" to "m3","kind" to "agreement","content" to "聊天时先陪伴，需要建议时再一起想办法。","updated_at" to "2026-12-01T11:00:00Z")))
        capture(activity.root,"memory")
        activity.navigate("agenda");activity.body.removeViewAt(activity.body.childCount-1)
        activity.renderAgendaItems(activity.body,"calendar",listOf(obj("id" to "r1","title" to "下楼走走，看看晚霞","body" to "给忙碌的一天留一点呼吸。","starts_at" to "2026-12-04T09:30:00Z","ends_at" to "2026-12-04T10:00:00Z","sync_state" to "pending","status" to "active"),obj("id" to "r2","title" to "周末给家人打个电话","body" to "聊聊最近发生的小事。","starts_at" to "2026-12-05T02:00:00Z","ends_at" to "2026-12-05T03:00:00Z","sync_state" to "synced","status" to "active")))
        capture(activity.root,"agenda")
        val actions=views(activity.topBar).filter {it.contentDescription in listOf("更多日程功能","添加日程")}
        assertEquals(2,actions.size);assertTrue(actions.all {it.width>=48&&it.right<=activity.topBar.width})
        File(System.getProperty("partner.ui.output"),"agenda-actions.json").writeText(actions.map {obj("label" to it.contentDescription,"left" to it.left,"right" to it.right,"width" to it.width,"toolbar_width" to activity.topBar.width)}.toString())
        activity.navigate("usage");activity.body.removeViewAt(activity.body.childCount-1)
        activity.renderUsageReport(activity.body,"model",obj("totals" to JSONArray().put(obj("currency" to "CNY","requests" to 48,"total_tokens" to 28640,"estimated_cost" to .0836,"unknown_tokens" to 0,"unknown_cost" to 2)),"groups" to JSONArray().put(obj("key" to "陪伴对话","currency" to "CNY","requests" to 36,"total_tokens" to 21800,"estimated_cost" to .0628)).put(obj("key" to "记忆整理","currency" to "CNY","requests" to 12,"total_tokens" to 6840,"estimated_cost" to .0208))))
        capture(activity.root,"usage")
        activity.navigate("preferences");capture(activity.root,"my");activity.navigate("app_settings");capture(activity.root,"app-settings");activity.navigate("preferences")
        val text=views(activity.root).filterIsInstance<TextView>().map { it.text.toString() }
        assertFalse(text.contains("连接个人服务"));assertFalse(text.any { it.contains("API Key")||it.contains("供应商密钥") })
        activity.navigate("profile")
        assertTrue(views(activity.body).any {it.contentDescription=="连接个人服务"})
        assertTrue(views(activity.body).filterIsInstance<TextView>().any {it.text=="用量与费用"})
        assertFalse(views(activity.body).filterIsInstance<TextView>().any {it.text=="修改名称"||it.text=="更换头像"})
        activity.navigate("connection");capture(activity.root,"connection")
        views(activity.root).filterIsInstance<TextView>().first { it.text.toString()=="HTTPS" }.performClick()
        assertTrue(views(activity.root).filterIsInstance<EditText>().any { it.text.toString()=="https://" })
        capture(activity.root,"connection-https")
    }
    @Test fun callControlsForwardActionsWithoutStartingMicrophoneOrNetwork()=activity { activity ->
        var muted=false;var routed=false;var interrupted=false;var ended=false
        val scene=CallScene(activity,"栖伴",true,{muted=it},{routed=true},{interrupted=true},{ended=true})
        try {
            scene.phase("正在听你说…");scene.caption("今天遇到一件有趣的事");scene.message("嗯，我在听。")
            capture(scene.view,"voice-call")
            fun click(description:String) = views(scene.view).first { it.contentDescription==description }.performClick()
            click("静音");assertTrue(muted);click("取消静音");assertFalse(muted)
            click("音频设备");assertTrue(routed);click("打断回复");assertTrue(interrupted);click("挂断通话");assertTrue(ended)
            val privateScene=CallScene(activity,"栖伴",false,{},{},{},{})
            privateScene.caption("不应显示的字幕");privateScene.message("不应显示的回复")
            assertEquals(View.GONE,privateScene.subtitle.visibility);assertTrue(privateScene.reply.text.isEmpty());privateScene.close()
        } finally { scene.close() }
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-mdpi") fun narrowScreenKeepsChatControlsReachable()=activity { activity ->
        activity.store.preferences.edit().putInt("fontSize",24).apply();activity.showChatWithoutReload()
        activity.composer!!.setText("大字号下也能顺畅聊天")
        capture(activity.root,"chat-narrow",320,640)
        val send=views(activity.composerDock).first { it.contentDescription=="发送消息" }
        assertTrue(send.right<=activity.composerDock.width);assertTrue(activity.composer!!.measuredWidth>0);assertTrue(activity.composerDock.bottom<=640)
    }
    @Test fun callTranscriptAndOpeningNeverChangeTheTextConversation()=activity { host ->
        host.selected="text-fixture";host.composer!!.setText("留在文字会话的草稿")
        host.messages.add(obj("id" to "text-user","role" to "user","content" to "原有文字消息"))
        val call=CallTranscript();call.accept("start",obj("user" to org.json.JSONObject.NULL,"assistant" to obj("id" to "opening","role" to "assistant","content" to "")))
        call.accept("delta",obj("text" to "今天过得怎么样？"));call.accept("done",obj("status" to "completed"))
        assertEquals(1,call.messages.size);assertEquals("今天过得怎么样？",call.reply())
        assertEquals("text-fixture",host.selected);assertEquals(1,host.messages.size);assertEquals("原有文字消息",host.messages[0].getString("content"));assertEquals("留在文字会话的草稿",host.composer!!.text.toString())
    }
    @Test fun featureCategoriesAndHeaderButtonsHaveSeparateTouchTargets()=activity { host ->
        capture(host.root,"chat-spacing")
        assertTrue(host.topBar.getChildAt(2).left-host.topBar.getChildAt(1).right>=host.dp(8))
        host.showChatFeatures()
        val dialog=org.robolectric.shadows.ShadowDialog.getLatestDialog()
        captureSheet(host,dialog,"chat-features")
        val controls=views(dialog.window!!.decorView).filterIsInstance<android.widget.Button>()
        assertTrue(controls.all {it.measuredHeight>=host.dp(48)})
        val text=views(dialog.window!!.decorView).filterIsInstance<TextView>().map {it.text.toString()}
        assertTrue(text.containsAll(listOf("拍照","相册","文件","创作图片","创作视频")))
        assertFalse(text.any {it in listOf("日程提醒","会话工具","录音转文字")})
        assertTrue("附件面板过高",dialog.window!!.decorView.measuredHeight<=host.dp(300))
        val actions=views(dialog.window!!.decorView).filter {it.isClickable&&it.contentDescription?.toString() in listOf("拍照","相册","文件","创作图片","创作视频")}
        assertEquals(5,actions.size);assertTrue(actions.all {it.width>=host.dp(48)&&it.height>=host.dp(48)})
        assertEquals(android.view.Gravity.BOTTOM,dialog.window!!.attributes.gravity and android.view.Gravity.VERTICAL_GRAVITY_MASK)
        dialog.dismiss()
    }
    @Test @Config(qualifiers="w640dp-h320dp-land-mdpi") fun horizontalCallKeepsHangupOutsideTheCaptionScroller()=activity {host->
        val call=CallScene(host,"小芽",true,{},{},{},{})
        try {
            call.phase("正在说…")
            call.message("今天想去哪里走走？".repeat(45))
            capture(call.view,"call-horizontal",640,320)
            assertEquals(320,call.view.getChildAt(0).height)
            val button=views(call.view).single {it.contentDescription=="挂断通话"}
            val rect=android.graphics.Rect()
            assertTrue(button.getGlobalVisibleRect(rect))
            assertTrue(rect.height()>=48 && rect.bottom<=320)
            val captions=android.graphics.Rect()
            assertTrue(call.reply.getGlobalVisibleRect(captions))
            assertTrue(captions.bottom<rect.top)
        } finally {call.close()}
    }
    @Test fun videoLayoutKeepsTheCameraStableWhenCaptionsChange()=activity { host ->
        val call=CallScene(host,"小芽",true,{},{},{},{})
        try {
            val stage=call.view.getChildAt(0)
            // Stand in for the scope callback from the WebGL renderer.
            call.updateCameraLabel("智能镜头")
            val camera=views(call.view).single {it.contentDescription=="通话镜头 · 智能镜头"}
            call.phase("正在说…")
            call.caption("我今天有点累。")
            call.message("那我们慢慢聊，今天辛苦啦。")
            capture(call.view,"call-video")
            assertEquals(844,stage.height)
            assertEquals(390,stage.width)
            assertTrue(camera.width>=48 && camera.height>=48)
            call.updateCameraLabel(null)
            assertEquals(View.GONE,camera.visibility)
            call.updateCameraLabel("智能镜头")
            assertEquals(View.VISIBLE,camera.visibility)
            val hangup=views(call.view).single{it.contentDescription=="挂断通话"}
            val before=android.graphics.Rect()
            assertTrue(hangup.getGlobalVisibleRect(before))
            call.message("多行字幕".repeat(100))
            capture(call.view,"call-video-long")
            val after=android.graphics.Rect()
            assertTrue(hangup.getGlobalVisibleRect(after))
            assertEquals(before,after)
            assertEquals(844,stage.height)
            val toggle=views(call.view).single{it.contentDescription=="隐藏字幕"}
            toggle.performClick()
            assertEquals(View.GONE,call.reply.visibility)
            assertEquals("显示字幕",toggle.contentDescription)
            toggle.performClick()
            assertEquals(View.VISIBLE,call.reply.visibility)
            assertTrue(call.reply.text.isNotEmpty())
            // Robolectric cannot draw WebGL. Save the native foreground separately
            // for checking alignment against frames from the offline renderer.
            call.message("那我们慢慢聊，今天辛苦啦。")
            capture(call.view,"call-video")
            val bitmap=Bitmap.createBitmap(390,844,Bitmap.Config.ARGB_8888)
            val canvas=Canvas(bitmap)
            for(i in 1 until call.view.childCount){
                val child=call.view.getChildAt(i)
                canvas.save();canvas.translate(child.left.toFloat(),child.top.toFloat());child.draw(canvas);canvas.restore()
            }
            File(System.getProperty("partner.ui.output","build/ui-previews"),"call-foreground.png")
                .outputStream().use { bitmap.compress(Bitmap.CompressFormat.PNG,100,it) }
            bitmap.recycle()
        } finally {call.close()}
    }
    @Test fun callSceneHasConnectingStateAndStartsDurationOnlyAfterConnection()=activity { host ->
        host.store.preferences.edit().putBoolean("callTones",false).apply()
        val scene=CallScene(host,"栖伴",true,{},{},{},{})
        try {
            scene.startDialing();assertEquals("呼叫中",scene.duration.text.toString());capture(scene.view,"call-connecting")
            scene.phase("正在听你说…");val connectedAt=android.os.SystemClock.elapsedRealtime();shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofSeconds(2))
            val elapsed=(android.os.SystemClock.elapsedRealtime()-connectedAt)/1000;val parts=scene.duration.text.toString().split(":");val shown=parts[0].toLong()*60+parts[1].toLong();assertTrue("timer=$shown elapsed=$elapsed",elapsed>=2&&kotlin.math.abs(shown-elapsed)<=1)
            capture(scene.view,"call-connected");scene.close();val last=scene.duration.text.toString();shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofSeconds(3));assertEquals(last,scene.duration.text.toString())
        }finally{scene.close()}
    }
    @Test fun usageDashboardCombinesCallsAndSeparatesOnlyMoney()=activity { host ->
        host.navigate("usage");host.body.removeAllViews()
        val totals=JSONArray().put(obj("currency" to "CNY","requests" to 51,"total_tokens" to 38220,"input_tokens" to 29820,"output_tokens" to 8400,"estimated_cost" to .1264,"unknown_tokens" to 2,"unknown_cost" to 3)).put(obj("currency" to "USD","requests" to 3,"total_tokens" to 1300,"estimated_cost" to .004))
        val groups=JSONArray().put(obj("key" to "陪伴对话","currency" to "CNY","requests" to 32,"input_tokens" to 21800,"output_tokens" to 6400,"total_tokens" to 28200,"estimated_cost" to .09)).put(obj("key" to "记忆整理","currency" to "CNY","requests" to 19,"input_tokens" to 8020,"output_tokens" to 2000,"total_tokens" to 10020,"estimated_cost" to .0364,"unknown_tokens" to 2))
        val days=JSONArray();listOf(3200,4800,0,8000,6220,10000,6000).forEachIndexed {i,n ->days.put(obj("key" to "2026-12-0${i+1}","currency" to "CNY","requests" to 7,"total_tokens" to n,"estimated_cost" to n*.000003))}
        host.renderUsageReport(host.body,"model",obj("totals" to totals,"groups" to groups),trendReport=obj("groups" to days,"from" to "2026-12-01T00:00:00+08:00","to" to "2026-12-07T23:59:00+08:00","timezone" to "Asia/Shanghai"))
        capture(host.root,"usage-dashboard")
        val charts=views(host.body).filterIsInstance<UsageChart>();assertEquals(2,charts.size);assertTrue(charts.all {it.measuredWidth>0&&it.measuredHeight>0})
        val table=views(host.body).filterIsInstance<android.widget.TableLayout>().single();assertEquals(3,table.childCount)
        capture(host.body,"usage-dashboard-full",390,host.body.measuredHeight)
        assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString().contains("向右滑动")})
        val fee=views(table).filterIsInstance<TextView>().first {it.text.toString()=="费用小计"}
        assertTrue("首屏应显示费用列",fee.right<=(table.parent as View).width)
        fun labels()=views(host.body).filterIsInstance<TextView>().map {it.text.toString()}
        assertTrue(labels().contains("54 次调用   ·   39,520 Token"))
        assertTrue(labels().contains("¥0.1264\nUS$0.004"))
        assertFalse(labels().any {it.contains("CNY")||it.contains("USD")||it.contains("未计价")})
        views(host.body).filterIsInstance<android.widget.Button>().first {it.text.toString()=="费用 US$"}.performClick()
        assertTrue(labels().contains("陪伴对话"))
        assertTrue(labels().contains("54 次调用   ·   39,520 Token"))
    }

    @Test fun usageMetricButtonsRedrawDailyBarsAndReorderRows()=activity {host ->
        host.navigate("usage");host.body.removeAllViews()
        // 三个指标的峰值分别在第一天、第四天和最后一天，避免等比例样本掩盖图表未刷新的问题。
        val tokens=listOf(12500,6600,9350,3500,7800,5100,8600)
        val costs=listOf(.08,.12,.14,.21,.04,.11,.06)
        val counts=listOf(16,12,19,11,24,9,36)
        val days=JSONArray()
        tokens.indices.forEach {i ->days.put(obj("key" to "2026-12-0${i+1}","currency" to "CNY",
            "requests" to counts[i],"total_tokens" to tokens[i],"estimated_cost" to costs[i]))}
        val totals=JSONArray().put(obj("currency" to "CNY","requests" to counts.sum(),
            "total_tokens" to tokens.sum(),"estimated_cost" to costs.sum()))
        host.renderUsageReport(host.body,"day",obj("totals" to totals,"groups" to days))
        fun verify(button:String,title:String,peakDay:Int,expectedThird:Int,file:String) {
            views(host.body).filterIsInstance<android.widget.Button>().single {it.text.toString()==button}.performClick()
            capture(host.root,"usage-trend-$file")
            val children=views(host.body)
            assertTrue(children.filterIsInstance<TextView>().any {it.text.toString()=="每日趋势 · $title"})
            val table=children.filterIsInstance<android.widget.TableLayout>().single()
            assertEquals("2026-12-0$peakDay",views(table.getChildAt(1)).filterIsInstance<TextView>().first().text.toString())
            val chart=children.filterIsInstance<UsageChart>().first()
            val image=Bitmap.createBitmap(chart.width,chart.height,Bitmap.Config.ARGB_8888)
            chart.draw(Canvas(image))
            val heights=IntArray(image.width) {x->(0 until image.height).count {y->image.getPixel(x,y)==Palette.trendBar}}
            image.recycle()
            assertTrue(heights.max()>chart.height/2)
            assertEquals(expectedThird,heights.indexOf(heights.max())*3/chart.width)
        }
        verify("费用","费用（¥）",4,1,"cost")
        verify("调用次数","调用次数",7,2,"requests")
        verify("Token","Token",1,0,"tokens")
    }

    @Test fun usageMergesMissingPricesWithoutInventingCosts()=activity {host ->
        val missing=obj("key" to "聊天","currency" to "","requests" to 699,"total_tokens" to 979976,
            "unknown_tokens" to 172,"unknown_cost" to 699,"estimated_cost" to 0)
        val priced=obj("key" to "聊天","currency" to "CNY","requests" to 13,"total_tokens" to 21671,
            "unknown_tokens" to 3,"unknown_cost" to 0,"estimated_cost" to .27237)
        fun show(rows:JSONArray):List<String> {
            host.body.removeAllViews()
            host.renderUsageReport(host.body,"model",obj("totals" to rows,"groups" to rows,"historical_estimates" to JSONArray().put(priced)))
            return views(host.body).filterIsInstance<TextView>().map {it.text.toString()}
        }
        val all=show(JSONArray().put(missing).put(priced))
        capture(host.root,"usage-merged")
        assertTrue(all.contains("712 次调用   ·   1,001,647 Token"))
        assertTrue(all.contains("费用小计 · 来自 13 次调用"))
        assertTrue(all.contains("¥0.2724"))
        assertEquals(1,all.count {it=="聊天"})
        assertFalse(all.any {it.contains("未计价")||it.contains("CNY")||it.contains("未知")||it.contains("历史参考")})
        val noPrice=show(JSONArray().put(missing))
        assertFalse(noPrice.any {it.contains("费用") || it.contains("¥")})
        assertTrue(noPrice.contains("699 次调用   ·   979,976 Token"))
        val free=show(JSONArray().put(priced.put("estimated_cost",0)))
        assertTrue(free.contains("¥0.00"))
        assertEquals("US$0.000002",usageMoney(.000002,"USD"))
    }

    @Test fun historyDrawerSlidesFromTheEdgeAndKeepsCallRecordsInTheirOwnTab()=activity { host ->
        org.robolectric.util.ReflectionHelpers.callStaticMethod<Any>(android.animation.ValueAnimator::class.java,"setDurationScale",org.robolectric.util.ReflectionHelpers.ClassParameter.from(Float::class.javaPrimitiveType!!,1f))
        try {
            host.showHistoryDrawer(listOf(obj("id" to "default","name" to "青岚","last_message" to "今天的散步"),obj("id" to "call-one","kind" to "call","companion_name" to "北屿","title" to "傍晚的电话","created_at" to "2026-12-04T09:00:00Z","call_status" to "ended","duration_seconds" to 930)))
            val dialog=host.historyDialog as LeftDrawer
            val initial=dialog.panel.translationX
            shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(100));val middle=dialog.panel.translationX
            shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(300));val end=dialog.panel.translationX
            assertTrue(initial<0);assertTrue(middle>initial);assertEquals(0f,end,1f)
            capture(dialog.window!!.decorView,"history-animated",390,844,host.root);assertEquals(0,dialog.panel.left);assertEquals(dialog.drawerWidth,dialog.panel.measuredWidth)
            views(dialog.window!!.decorView).filterIsInstance<android.widget.Button>().first {it.text.toString()=="通话记录"}.performClick()
            capture(dialog.window!!.decorView,"history-calls",390,844,host.root)
            val texts=views(dialog.window!!.decorView).filterIsInstance<TextView>().map {it.text.toString()}
            assertTrue(texts.contains("北屿"));assertFalse(texts.contains("青岚"));assertTrue(texts.any {it.contains("15分30秒")})
            dialog.dismiss();shadowOf(Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(300));assertFalse(dialog.isShowing)
            val file=File(System.getProperty("partner.ui.output","build/ui-previews"),"drawer-animation.json");file.writeText(obj("initial_x" to initial,"after_100ms_x" to middle,"after_400ms_x" to end,"panel_width" to dialog.drawerWidth,"entry_ms" to 260,"exit_ms" to 200).toString(2))
        } finally {
            org.robolectric.util.ReflectionHelpers.callStaticMethod<Any>(android.animation.ValueAnimator::class.java,"setDurationScale",org.robolectric.util.ReflectionHelpers.ClassParameter.from(Float::class.javaPrimitiveType!!,0f))
        }
    }

    @Test fun holdComposerAndVoiceBubbleStayInsideScreenAndShowTranscriptOnDemand()=activity {host ->
        host.draft="未发送的文字";host.voiceInputMode=true;host.showComposer()
        capture(host.root,"chat-hold-voice")
        val hold=views(host.composerDock).filterIsInstance<HoldToTalkButton>().single()
        assertTrue(hold.width>=180);assertTrue(hold.height>=48)
        host.messages.add(obj("id" to "voice-fixture","role" to "user","content" to "今天终于看到了那片湖。","status" to "completed","audio" to obj("id" to "voice-fixture","duration_ms" to 6400)))
        host.messages.add(obj("id" to "voice-reply","role" to "assistant","content" to "一路走过去，是什么样的风景？","status" to "completed"))
        host.showChatWithoutReload();capture(host.root,"chat-voice-bubble")
        assertFalse(views(host.messageList!!).filterIsInstance<TextView>().any {it.text.toString()=="今天终于看到了那片湖。"})
        views(host.messageList!!).first {it.contentDescription?.toString()?.startsWith("语音消息，")==true}.performLongClick()
        val menu=org.robolectric.shadows.ShadowDialog.getLatestDialog()
        views(menu.window!!.decorView).single {it.contentDescription=="转文字"}.performClick()
        assertTrue(views(host.messageList!!).filterIsInstance<TextView>().any {it.text.toString()=="今天终于看到了那片湖。"})
        capture(host.root,"chat-voice-transcript")
        val transcript=views(host.messageList!!).filterIsInstance<TextView>().single {it.text.toString()=="今天终于看到了那片湖。"}
        assertTrue("转写文字被裁切",transcript.height>=transcript.layout.height+transcript.compoundPaddingTop+transcript.compoundPaddingBottom)
        assertEquals(transcript.text.length,transcript.layout.getLineEnd(transcript.lineCount-1))
        val hud=RecordingHud(host);capture(host.window.decorView,"chat-recording-hud");hud.cancel(true);capture(host.window.decorView,"chat-recording-cancel");hud.close()
    }

    @Test fun welcomeSuggestionsOnlyFillTheDraftAndNeverSend()=activity {host ->
        views(host.messageList!!).filterIsInstance<android.widget.Button>().first {it.text.toString()=="我想让你记住一个偏好"}.performClick()
        assertEquals("我想让你记住一个偏好",host.composer!!.text.toString())
        assertTrue(host.messages.isEmpty());assertFalse(host.sending);assertTrue(host.selected.isEmpty())
    }
    @Test fun memoryGroupsCoreItemsAndHidesInactiveLegacyRecords()=activity {host ->
        host.navigate("memory");host.body.removeAllViews()
        host.renderMemoryItems(host.body,listOf(obj("id" to "regular","content" to "普通记录"),obj("id" to "core","content" to "置顶偏好","pinned" to true)))
        fun text()=views(host.body).filterIsInstance<TextView>().map {it.text.toString()}
        assertTrue(text().indexOf("置顶偏好")<text().indexOf("普通记录"));assertTrue(text().contains("核心记忆"))
        host.body.removeAllViews();host.renderMemoryItems(host.body,emptyList(),"不存在的词")
        assertTrue(text().contains("没有找到相关记忆"));assertTrue(text().contains("清空搜索"))
        host.body.removeAllViews();host.renderMemoryItems(host.body,listOf(obj("status" to "pending","content" to "旧版条目")),status="all")
        assertFalse(text().contains("旧版条目"));assertTrue(text().contains("从了解你开始"))
    }
    @Test fun assistantAudioOnlyRepliesFoldTranscriptAndImageOnlyRepliesHaveNoWaitingLabel()=activity {host ->
        host.messages.add(obj("id" to "a-voice","role" to "assistant","content" to "这是语音转写。","status" to "completed","audio" to obj("transcript_only" to true,"duration_ms" to 3200)))
        host.showChatWithoutReload()
        fun text()=views(host.messageList!!).filterIsInstance<TextView>().map {it.text.toString()}
        assertFalse(text().contains("这是语音转写。"));assertTrue(text().any {it.contains("4″")})
        views(host.messageList!!).first {it.contentDescription?.toString()?.startsWith("语音消息，")==true}.performLongClick()
        val menu=org.robolectric.shadows.ShadowDialog.getLatestDialog()
        views(menu.window!!.decorView).single {it.contentDescription=="转文字"}.performClick()
        assertTrue(text().contains("这是语音转写。"))
        host.messages.add(obj("id" to "a-image","role" to "assistant","content" to "","status" to "streaming","images" to JSONArray().put(imageFixture())))
        host.renderMessages();assertFalse(text().contains("···"));assertEquals(1,views(host.messageList!!).count {it.contentDescription=="查看回复图片"})
        capture(host.root,"chat-multimodal")
    }
    @Test fun replyFormattingKeepsCodeContentAndOnlyCreatesHttpLinks() {
        val value=replySpans("**你好**，`println(1)`\n```kotlin\nval x = 1\n```\n[来源](https://example.com) [恶意](javascript:alert)") as android.text.Spanned
        assertTrue(value.toString().contains("val x = 1"));assertTrue(value.toString().contains("[恶意](javascript:alert)"))
        assertEquals(1,value.getSpans(0,value.length,android.text.style.StyleSpan::class.java).size)
        val links=value.getSpans(0,value.length,android.text.style.URLSpan::class.java)
        assertEquals(listOf("https://example.com"),links.map {it.url})
        assertEquals("**未完成",replySpans("**未完成").toString())
    }
    @Test fun agendaKeepsSecondaryDestinationsAndUsesCalendarSyncState()=activity {host ->
        host.navigate("agenda")
        views(host.topBar).first {it.contentDescription=="更多日程功能"}.performClick()
        val dialog=org.robolectric.shadows.ShadowAlertDialog.getLatestAlertDialog()
        val choices=org.robolectric.Shadows.shadowOf(dialog).items.map {it.toString()}
        assertEquals(listOf("近况跟进","日程说明"),choices);dialog.dismiss()
        host.body.removeAllViews();host.renderAgendaItems(host.body,"calendar",listOf(obj("id" to "c1","title" to "湖边散步","starts_at" to "2026-12-12T09:00:00Z","status" to "active","sync_state" to "failed")))
        assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="同步未完成"})
    }
    @Test fun agendaHasNoIndependentReminderOrApplicationAlarmControls()=activity {host ->
        host.navigate("agenda")
        val buttons=views(host.body).filterIsInstance<android.widget.Button>().map {it.text.toString()}
        assertTrue(buttons.containsAll(listOf("日程","消息通知")))
        assertFalse(buttons.contains("提醒"))
        assertEquals("calendar",host.agendaTab)
        assertFalse(views(host.body).filterIsInstance<TextView>().any {it.text.toString() in listOf("添加提醒","锁屏准时提醒","测试系统通知")})
        host.body.removeViewAt(host.body.childCount-1)
        host.renderAgendaItems(host.body,"calendar",listOf(obj("id" to "c-fixture","title" to "下楼走走，看看晚霞","starts_at" to "2026-12-12T09:00:00Z","ends_at" to "2026-12-12T09:30:00Z","status" to "active","sync_state" to "pending")))
        capture(host.root,"system-calendar-only")
    }
    private fun checkPaletteContrast() {
        fun luminance(c:Int):Double {fun channel(v:Int):Double {val x=v/255.0;return if(x<=.04045)x/12.92 else Math.pow((x+.055)/1.055,2.4)};return .2126*channel(android.graphics.Color.red(c))+.7152*channel(android.graphics.Color.green(c))+.0722*channel(android.graphics.Color.blue(c))}
        fun contrast(a:Int,b:Int):Double {val x=luminance(a);val y=luminance(b);return (maxOf(x,y)+.05)/(minOf(x,y)+.05)}
        assertTrue(contrast(Palette.ink,Palette.canvas)>=4.5);assertTrue(contrast(Palette.muted,Palette.surface)>=4.5);assertTrue(contrast(Palette.onAccent,Palette.accent)>=4.5)
        assertTrue(contrast(Palette.sentInk,Palette.sentBubble)>=4.5)
        assertTrue(contrast(Palette.accentText,Palette.soft)>=4.5)
        assertTrue(contrast(Palette.muted,Palette.secondaryControl)>=4.5)
        assertTrue(contrast(Palette.highlight,Palette.pinnedSurface)>=4.5)
    }
    @Test fun themeIsLocalAndSurvivesRestart() {
        activity { host ->
            assertFalse(host.store.skyTheme)
            host.navigate("app_settings")
            views(host.body).filterIsInstance<TextView>().single { it.text.toString()=="晴空与草地" }.performClick()
            assertTrue(host.store.showScenery && Palette.sky)
            checkPaletteContrast()
            capture(host.root,"sky-settings")
            views(host.body).single { it.contentDescription=="云景与草地背景" }.performClick()
            assertFalse(host.store.showScenery)
            assertFalse(host.root.background is Scenery)
        }
        activity { host ->
            assertTrue(Palette.sky)
            assertFalse(host.store.showScenery)
            host.navigate("app_settings")
            views(host.body).single { it.contentDescription=="云景与草地背景" }.performClick()
            host.navigate("chat")
            assertTrue(host.scroll.background is Scenery)
            capture(host.root,"sky-welcome")
            host.messages.add(obj("role" to "user","content" to "我今天又去山上了。","status" to "completed"))
            host.messages.add(obj("role" to "assistant","content" to "这回看到那片草地了吗？","status" to "completed"))
            host.showChatWithoutReload()
            assertNull(host.scroll.background)
            capture(host.root,"sky-chat")
            host.navigate("app_settings")
            views(host.body).filterIsInstance<TextView>().single { it.text.toString()=="炭黑" }.performClick()
            assertFalse(host.store.skyTheme || Palette.sky)
            assertFalse(host.root.background is Scenery)
        }
    }
    @Test @Config(qualifiers="w390dp-h844dp-port-night-mdpi") fun skyNightContrast()=activity {host ->
        host.navigate("app_settings")
        views(host.body).filterIsInstance<TextView>().single { it.text.toString()=="晴空与草地" }.performClick()
        assertTrue(Palette.sky && Palette.dark)
        checkPaletteContrast()
        host.navigate("chat")
        capture(host.root,"sky-night")
    }
    @Test fun daylightKeepsMessagesDistinctFromSelection()=activity {host ->
        assertFalse(Palette.dark)
        checkPaletteContrast()
        assertEquals(android.graphics.Color.WHITE,Palette.canvas)
        assertNotEquals(Palette.sentBubble,Palette.soft)
        assertNotEquals(Palette.sentBubble,Palette.canvas)
        host.activeCompanionName="小芽"
        listOf("我今天又去山上了。","上次走到一半就下雨了，这回呢？看到你说的那片草地了吗？",
            "看到了！还躺了一会儿。","那会儿天上有什么？","有一朵云特别像一只小狗。",
            "那我也在你旁边躺一会儿。它是趴着的，还是在追别的云呀？").forEachIndexed {i,line ->
            host.messages.add(obj("id" to "day-$i","role" to if(i%2==0)"user" else "assistant","content" to line,"status" to "completed"))
        }
        host.showChatWithoutReload()
        capture(host.root,"chat-day")
    }
    @Test @Config(qualifiers="w390dp-h844dp-port-night-mdpi") fun nightThemeUsesReadableNativeSurfaces()=activity {host ->
        assertTrue(Palette.dark)
        checkPaletteContrast()
        host.messages.add(obj("id" to "night","role" to "assistant","content" to "晚一点也没关系，我们慢慢聊。","status" to "completed"));host.showChatWithoutReload()
        capture(host.root,"chat-night")
    }
    @Test @Config(qualifiers="w800dp-h1100dp-port-mdpi") fun tabletKeepsMessagesCenteredWithoutANavigationRail()=activity {host ->
        assertTrue(host.wideLayout);assertSame(host.root,host.composerDock.parent)
        host.messages.add(obj("id" to "tablet","role" to "assistant","content" to "一起看看这张照片。","status" to "completed","images" to JSONArray().put(imageFixture())))
        host.showChatWithoutReload();capture(host.root,"chat-tablet",800,1100)
        val image=views(host.messageList!!).single {it.contentDescription=="查看回复图片"}
        assertTrue(image.height>0);assertTrue(image.width>0&&image.width<=host.body.width-host.body.paddingLeft-host.body.paddingRight)
        assertEquals(800,host.composerDock.width);assertTrue(host.composer!!.width>0);assertEquals(host.composerDock.paddingLeft,host.composerDock.paddingRight)
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-mdpi") fun largeSystemFontKeepsCallActionsVisibleAndErrorsInspectable() {
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        try {activity {host ->
            host.store.preferences.edit().putBoolean("callTones",false).apply()
            val scene=CallScene(host,"栖伴",true,{},{},{},{})
            try {
                scene.error("识别服务暂时不可用，请检查连接。")
                capture(scene.view,"call-large-font",320,640)
                val hangup=views(scene.view).single {it.contentDescription=="挂断通话"};val rect=android.graphics.Rect();assertTrue(hangup.getGlobalVisibleRect(rect));assertTrue(rect.bottom<=640&&rect.height()>=48)
                assertFalse(views(scene.view).single {it.contentDescription=="打断回复"}.isEnabled)
                views(scene.view).filterIsInstance<android.widget.Button>().single {it.text.toString()=="查看原因"}.performClick()
                val dialog=org.robolectric.shadows.ShadowAlertDialog.getLatestAlertDialog();assertTrue(org.robolectric.Shadows.shadowOf(dialog).message.contains("识别服务"));dialog.dismiss()
            }finally{scene.close()}
            host.messages.add(obj("id" to "large","role" to "assistant","content" to "大字号下，每一段话也都可以慢慢读。","status" to "completed"));host.showChatWithoutReload();capture(host.root,"chat-large-font",320,640)
            assertTrue(host.composer!!.width>0);val send=views(host.composerDock).single {it.contentDescription=="发送消息"};assertTrue(send.height>=48)
        }}finally{org.robolectric.RuntimeEnvironment.setFontScale(1f)}
    }

    @Test fun privacyInMyPageAndChatMicRequestsSystemDirectly()=activity {host->
        host.navigate("preferences");assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="隐私设置"})
        host.navigate("privacy");capture(host.root,"privacy-settings")
        val switches=views(host.body).filterIsInstance<android.widget.Switch>();assertEquals(15,switches.size)
        host.navigate("chat");var executed=false
        host.permission(arrayOf(android.Manifest.permission.RECORD_AUDIO)){executed=true}
        assertFalse(executed)
        assertFalse(views(host.body).filterIsInstance<android.widget.Button>().any {it.text.toString()=="授权访问"})
        assertArrayEquals(arrayOf(android.Manifest.permission.RECORD_AUDIO),shadowOf(host).lastRequestedPermission.requestedPermissions)
        shadowOf(host.application).grantPermissions(android.Manifest.permission.RECORD_AUDIO)
        host.onRequestPermissionsResult(80,arrayOf(android.Manifest.permission.RECORD_AUDIO),intArrayOf(android.content.pm.PackageManager.PERMISSION_GRANTED))
        assertTrue(executed);assertTrue(host.privacy.allowed("microphone"))
        host.disablePrivacyAccess("microphone");assertFalse(host.privacy.allowed("microphone"));assertEquals(android.content.pm.PackageManager.PERMISSION_GRANTED,host.checkSelfPermission(android.Manifest.permission.RECORD_AUDIO))
    }
    @Test fun voiceSendUsesAudioBubbleAndHeaderTypingWithoutTranscriptionStatus()=activity {host->
        host.pendingVoice=obj("duration_ms" to 4200,"data" to "","client_id" to "local-voice")
        host.sending=true;host.sendingVoice=true;host.showChatWithoutReload()
        capture(host.root,"voice-message-typing")
        val text=views(host.root).filterIsInstance<TextView>().map {it.text.toString()}
        assertTrue(text.any {it.contains("对方正在输入中")});assertTrue(text.contains("5″"));assertFalse(text.any {it.contains("转写")||it.contains("正在发送")})
        host.sending=false;host.sendingVoice=false;host.showChatWithoutReload()
        assertFalse(views(host.topBar).filterIsInstance<TextView>().any {it.text.toString().contains("正在输入")})
        assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="发送未完成"})
    }
    @Test fun continuingPermissionRequestKeepsUnsentDraftAndMedia()=activity {host->
        host.composer!!.setText("这段草稿稍后再发");host.draft="这段草稿稍后再发";host.images.add(imageFixture());host.pendingFiles.add(obj("id" to "draft-file","name" to "稍后发送.txt"))
        host.preserveDraftForTurn=true;host.sending=true
        host.acceptChatEvent("start",obj("user" to obj("id" to "permission-continue","role" to "user","content" to "权限已允许，请继续刚才的请求。"),"assistant" to obj("id" to "reply-continue","role" to "assistant","content" to "","status" to "streaming")))
        assertEquals("这段草稿稍后再发",host.draft);assertEquals(1,host.images.size);assertEquals(1,host.pendingFiles.size)
    }
    @Test fun switchingCompanionsKeepsSeparateDraftsAndSelectedIdentity()=activity {host->
        host.composer!!.setText("给原助手的草稿")
        host.switchCompanion(obj("id" to "bio_beiyu","name" to "北屿","conversation_id" to ""))
        assertEquals("bio_beiyu",host.companionID);assertEquals("",host.draft);host.composer!!.setText("给北屿的草稿")
        host.switchCompanion(obj("id" to "default","name" to "栖伴","conversation_id" to ""))
        assertEquals("给原助手的草稿",host.draft);assertEquals("default",host.companionID)
        host.switchCompanion(obj("id" to "bio_beiyu","name" to "北屿","conversation_id" to ""));assertEquals("给北屿的草稿",host.draft)
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi") fun privacyHandlesNightAndLargeSystemText(){
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        try{activity {host->host.navigate("privacy");capture(host.root,"privacy-night-large",320,640);assertEquals(15,views(host.body).filterIsInstance<android.widget.Switch>().size);assertTrue(host.body.width<=320)}}finally{org.robolectric.RuntimeEnvironment.setFontScale(1f)}
    }

    @Test fun resizingTheWindowPreservesDraftAttachmentsAndCurrentMessages()=activity {host ->
        host.composer!!.setText("保留这段草稿")
        host.images.add(imageFixture());host.messages.add(obj("id" to "resize","role" to "assistant","content" to "窗口变化也继续这段对话。","status" to "completed"))
        val config=android.content.res.Configuration(host.resources.configuration).apply {screenWidthDp=800;screenHeightDp=1100}
        host.resources.updateConfiguration(config,host.resources.displayMetrics);host.onConfigurationChanged(config)
        assertTrue(host.wideLayout);assertEquals("保留这段草稿",host.composer!!.text.toString());assertEquals(1,host.images.size);assertEquals("resize",host.messages.single().optString("id"))
        config.screenWidthDp=390;config.screenHeightDp=844
        host.resources.updateConfiguration(config,host.resources.displayMetrics);host.onConfigurationChanged(config)
        assertFalse(host.wideLayout);assertEquals("保留这段草稿",host.composer!!.text.toString());assertEquals(1,host.images.size)
    }
    @Test fun assistantAudioAcceptsLongerRepliesButRejectsUnboundedBodies() {
        val voice=ByteArray(2*1024*1024){17}
        assertArrayEquals(voice,readReplyAudio(okhttp3.ResponseBody.create(null as okhttp3.MediaType?,voice)))
        val oversized=object:okhttp3.ResponseBody(){override fun contentType():okhttp3.MediaType?=null;override fun contentLength()=20L*1024*1024+1;override fun source():okio.BufferedSource=okio.Buffer()}
        assertThrows(IllegalArgumentException::class.java){readReplyAudio(oversized)}
        val unknown=object:okhttp3.ResponseBody(){override fun contentType():okhttp3.MediaType?=null;override fun contentLength()=-1L;override fun source():okio.BufferedSource=okio.Buffer().write(ByteArray(20*1024*1024+1))}
        assertThrows(IllegalArgumentException::class.java){readReplyAudio(unknown)}
    }

    @Test fun newRepliesDoNotPullTheReaderAwayFromHistory()=activity {host ->
        repeat(40){i->host.messages.add(obj("id" to "history-$i","role" to if(i%2==0)"user" else "assistant","content" to "第 $i 条合成消息，用于验证向上阅读时的位置保持。","status" to "completed"))}
        host.showChatWithoutReload();capture(host.root,"chat-history-scroll")
        shadowOf(Looper.getMainLooper()).idle();host.scroll.scrollTo(0,200);assertFalse(host.followChat)
        host.sending=true;host.showComposer();host.messages.last().put("content","更新中的回复，不应该抢走当前阅读位置。")
        host.renderMessages();capture(host.root,"chat-reading-history");shadowOf(Looper.getMainLooper()).idle()
        assertEquals(200,host.scroll.scrollY);assertEquals(View.VISIBLE,host.latestButton!!.visibility)
        host.latestButton!!.performClick();shadowOf(Looper.getMainLooper()).idle();assertTrue(host.followChat);assertTrue(host.scroll.scrollY>200)
    }

    @Test fun nativeActionCardsShowAnExactPreviewAndKeepAuthorizationSeparate()=activity {host->
        host.selected="native-ui";host.messages.add(obj("id" to "native-user","role" to "user","content" to "帮我设置七点半的起床闹钟","status" to "completed"));host.messages.add(obj("id" to "native-assistant","role" to "assistant","content" to "可以在下面查看时间，再打开系统时钟确认。","status" to "completed"))
        val action=obj("action_id" to "native-preview","device_id" to host.privacy.deviceID,"conversation_id" to "native-ui","source_message_id" to "native-user","action" to "device.create_alarm","title" to "设置系统闹钟","permission" to "clock","parameters" to obj("hour" to 7,"minute" to 30,"label" to "起床"),"status" to "pending","expires_at" to java.time.Instant.now().plusSeconds(120).toString())
        host.toolEvents.add(obj("id" to "native-preview","name" to "device.create_alarm","state" to "succeeded","result" to action));host.showChatWithoutReload();capture(host.root,"native-action-card")
        assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString().contains("07:30")});assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="打开系统时钟"})
        host.privacy.set("clock",false);host.renderMessages();views(host.body).filterIsInstance<android.widget.Button>().first {it.text.toString()=="允许系统时钟"}.performClick();assertTrue(host.privacy.allowed("clock"));assertNull(shadowOf(host).nextStartedActivity)
    }

    @Test @Config(qualifiers="w320dp-h640dp-port-mdpi") fun callDeviceCardsStayScrollableWithoutHidingHangupAndDoNotDuplicate() {
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        try {activity {host->
            val scene=CallScene(host,"栖伴",true,{},{},{},{})
            try {
                repeat(4){i->
                    val action=obj("action_id" to "call-action-$i","device_id" to host.privacy.deviceID,"conversation_id" to "call-native","action" to "device.start_timer","title" to "设置系统倒计时","permission" to "clock","parameters" to obj("seconds" to (i+1)*60),"status" to "pending","expires_at" to java.time.Instant.now().plusSeconds(120).toString())
                    val event=obj("name" to "device.start_timer","state" to "succeeded","result" to action)
                    scene.requestDeviceAction(event);scene.requestDeviceAction(event)
                }
                scene.requestPermission(obj("name" to "device.request_permission","state" to "succeeded","result" to obj("device_id" to host.privacy.deviceID,"status" to "permission_required","permission" to "microphone","reason" to "需要使用麦克风")))
                capture(scene.view,"call-native-actions-compact",320,640)
                assertEquals(4,views(scene.view).filterIsInstance<TextView>().count {it.text.toString()=="设置系统倒计时"})
                val hangup=views(scene.view).single {it.contentDescription=="挂断通话"};val rect=android.graphics.Rect()
                assertTrue(hangup.getGlobalVisibleRect(rect));assertTrue("挂断按钮被操作卡片挤出: $rect",rect.bottom<=640&&rect.height()>=48)
                val operations=views(scene.view).filterIsInstance<android.widget.ScrollView>().last()
                assertTrue(operations.height>0&&operations.height<320)
                operations.scrollTo(0,10000)
                assertTrue(operations.scrollY>0)
                assertTrue(views(scene.view).filterIsInstance<TextView>().any {it.text.toString()=="允许麦克风"})
            }finally{scene.close()}
        }}finally{org.robolectric.RuntimeEnvironment.setFontScale(1f)}
    }

    @Test fun chatUsesRobotNameAndHidesToolExecutionHistory()=activity {host->
        host.activeCompanionName="青岚";host.toolEvents.add(obj("id" to "search-synthetic","name" to "search.web","state" to "succeeded","result" to obj("results" to JSONArray())))
        host.showChatWithoutReload();capture(host.root,"robot-chat-name")
        assertTrue(views(host.topBar).filterIsInstance<TextView>().any {it.text.toString()=="青岚"})
        assertFalse(views(host.body).filterIsInstance<TextView>().any {it.text.toString() in listOf("工具执行记录","正在使用工具","search.web")})
        host.navigate("call_settings");capture(host.root,"voiceprint-settings")
        assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="本人声音验证"})
        assertTrue(views(host.topBar).any {it.contentDescription=="返回更多"})
    }

}
