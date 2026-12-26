package io.partner.companion

import android.Manifest
import android.animation.ValueAnimator
import android.content.pm.ProviderInfo
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.os.Looper
import android.os.SystemClock
import android.provider.CalendarContract
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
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
import org.robolectric.shadows.ShadowAlertDialog
import org.robolectric.shadows.ShadowContentResolver
import org.robolectric.util.ReflectionHelpers
import org.robolectric.util.ReflectionHelpers.ClassParameter
import java.io.File
import java.time.Duration
import java.util.concurrent.CopyOnWriteArrayList

/** Synthetic native UI and Calendar Provider fixtures; no live service or personal calendar. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CalendarMotionTest {
    private fun views(view:View):List<View> = listOf(view)+if(view is ViewGroup)(0 until view.childCount).flatMap {views(view.getChildAt(it))}else emptyList()
    private fun advance(ms:Long=320){shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(ms))}
    private fun scale(value:Float){ReflectionHelpers.callStaticMethod<Any>(ValueAnimator::class.java,"setDurationScale",ClassParameter.from(Float::class.javaPrimitiveType!!,value))}
    private fun activity(block:(MainActivity)->Unit){
        scale(1f)
        ReflectionHelpers.setStaticField(android.os.Build::class.java,"MODEL","测试手机")
        val controller=Robolectric.buildActivity(MainActivity::class.java).setup()
        try {advance();block(controller.get())}finally{controller.pause().stop().destroy();scale(1f)}
    }
    private fun layout(host:MainActivity,width:Int=390,height:Int=844){
        host.root.measure(View.MeasureSpec.makeMeasureSpec(width,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(height,View.MeasureSpec.EXACTLY));host.root.layout(0,0,width,height)
    }
    private fun capture(host:MainActivity,name:String,sheet:MotionSheet?=null,width:Int=390,height:Int=844){
        layout(host,width,height)
        val bitmap=Bitmap.createBitmap(width,height,Bitmap.Config.ARGB_8888);val canvas=Canvas(bitmap);host.root.draw(canvas)
        sheet?.takeIf {it.isShowing}?.let {
            val decor=it.window!!.decorView;val h=it.window!!.attributes.height.coerceIn(1,height)
            decor.measure(View.MeasureSpec.makeMeasureSpec(width,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(h,View.MeasureSpec.EXACTLY));decor.layout(0,0,width,h)
            canvas.drawColor(Color.argb((it.window!!.attributes.dimAmount*255).toInt(),0,0,0));canvas.translate(0f,(height-h).toFloat());decor.draw(canvas)
        }
        val path=File(System.getProperty("partner.ui.output"),"$name.png");path.parentFile?.mkdirs();path.outputStream().use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)};bitmap.recycle()
    }
    private fun click(host:MainActivity,text:String){views(host.root).filterIsInstance<TextView>().first {it.text.toString()==text}.let {if(it.isClickable)it.performClick()else (it.parent.parent as View).performClick()}}
    private fun waitFor(check:()->Boolean){val end=System.nanoTime()+5_000_000_000;while(!check()&&System.nanoTime()<end){advance(30);Thread.sleep(10)};assertTrue("等待本地测试请求完成",check())}
    private fun grantCalendar(host:MainActivity){shadowOf(host.application).grantPermissions(Manifest.permission.READ_CALENDAR,Manifest.permission.WRITE_CALENDAR);host.privacy.set("calendar",true)}
    private fun fakeSession(host:MainActivity,base:String){
        host.store.preferences.edit().putString("server",base).putString("credential","fixture-envelope").putString("expires","2099-01-01T00:00:00Z").apply()
        ReflectionHelpers.setField(host.store,"cachedBase",base);ReflectionHelpers.setField(host.store,"cachedEnvelope","fixture-envelope");ReflectionHelpers.setField(host.store,"cachedToken","ps_"+"a".repeat(64))
    }
    // 用两份服务配置验证凭据隔离，切换活动服务不应覆盖另一份登录数据。
    @Test fun savedServicesKeepCredentialsSeparateAndRetainTheActiveServiceOnFailure()=activity {host->
        val key=javax.crypto.KeyGenerator.getInstance("AES").generateKey()
        fun withKey(store:SessionStore):SessionStore {
            ReflectionHelpers.setField(store,"deviceKey",lazyOf(key))
            return store
        }
        val first="https://home.example.org"
        val second="http://192.168.1.10:8000"
        val expiry="2099-01-01T00:00:00Z"
        val one="ps_"+"a".repeat(64);val two="ps_"+"b".repeat(64)
        val store=withKey(host.store)
        store.remember(first,one,expiry,"家里的电脑")
        store.remember(second,two,expiry,"局域网")
        store.remember(first,one,expiry,"家里的电脑")
        val restored=withKey(SessionStore(host))
        assertEquals(one,restored.current().token)
        assertEquals(two,restored.saved(second).token)
        assertEquals("",restored.saved(second+"/other").token)
        assertEquals(listOf(first,second),restored.services().map {it.base})
        assertFalse(store.preferences.all.toString().contains(one));assertFalse(store.preferences.all.toString().contains(two))
        host.navigate("connection");advance();capture(host,"services")
        click(host,"添加服务")
        assertEquals("service_editor",host.page)
        host.handleBackNavigation();assertEquals("connection",host.page)
        val saved=store.saved(second)
        assertThrows(IllegalStateException::class.java){store.selectVerified(saved.copy(token=one))}
        assertEquals(first,store.current().base)
        store.selectVerified(saved)
        assertEquals(second,store.current().base)
        assertEquals(one,store.saved(first).token)
        store.renameService(first,"云端")
        assertEquals("云端",store.services().last().label)
        store.disconnect();assertTrue(store.current().token.isBlank())
        assertEquals(one,store.saved(first).token)
        store.forget(second)
        assertEquals(first,store.services().single().base)
        val mock=MockWebServer()
        mock.enqueue(MockResponse().setResponseCode(503))
        mock.start()
        try {
            val url=mock.url("/").toString().trimEnd('/')
            store.remember(url,two,expiry,"离线服务")
            store.remember(first,one,expiry,"云端")
            host.navigate("connection");click(host,"离线服务");advance()
            val dialog=org.robolectric.shadows.ShadowDialog.getLatestDialog() as MotionSheet
            views(dialog.window!!.decorView).filterIsInstance<TextView>().single {it.text=="切换到此服务"}.performClick()
            waitFor {mock.requestCount==1 && views(host.body).any {it is TextView && it.text=="云端"}}
            assertEquals("Bearer "+two,mock.takeRequest().getHeader("Authorization"))
            assertEquals(first,store.current().base)
        } finally {mock.shutdown()}
    }

    // 头像与名称直接同步个人资料，不能通过发送一条聊天附件来完成更新。
    @Test fun personalPhotoAndNameSyncWithoutCreatingChatAttachments() {
        val writes=CopyOnWriteArrayList<RecordedRequest>()
        val identity=obj("user_name" to "林初","user_avatar" to "","messages" to 10,"memories" to 4,"calls" to 2)
        val server=MockWebServer()
        server.dispatcher=object:Dispatcher() {
            override fun dispatch(request:RecordedRequest):MockResponse {
                if(request.method!="GET")writes.add(request)
                if(request.path=="/api/me/profile" && request.method=="PATCH") {
                    val patch=org.json.JSONObject(request.body.clone().readUtf8())
                    for(key in listOf("user_name","user_avatar"))if(patch.has(key))identity.put(key,patch.getString(key))
                }
                if(request.path?.startsWith("/api/usage?")==true){
                    val totals=obj("currency" to "CNY","requests" to 18,"total_tokens" to 42600,"estimated_cost" to 0.1264)
                    val daily=listOf(3200,4800,0,8000,6220,10000,6000).mapIndexed {i,n->obj("currency" to "CNY","key" to "2026-12-0${i+1}","total_tokens" to n,"requests" to 3)}
                    return MockResponse().setBody(obj("totals" to JSONArray().put(totals),"groups" to JSONArray(if(request.path!!.contains("group=day"))daily else listOf(obj("key" to "示例模型","currency" to "CNY","total_tokens" to 42600,"requests" to 18)))).toString())
                }
                return MockResponse().setBody(identity.toString())
            }
        }
        server.start()
        try { activity {host->
            fakeSession(host,server.url("/").toString().trimEnd('/'))
            host.navigate("profile")
            waitFor {host.settings.optString("user_name")=="林初"}
            views(host.body).single {it.contentDescription=="修改名称，林初"}.performClick()
            val editor=org.robolectric.shadows.ShadowDialog.getLatestDialog() as MotionSheet
            val rows=views(editor.window!!.decorView)
            rows.filterIsInstance<android.widget.EditText>().single().setText(" 青禾 ")
            rows.filterIsInstance<TextView>().single {it.text=="保存名称"}.performClick()
            waitFor {host.settings.optString("user_name")=="青禾"}
            val rename=org.json.JSONObject(writes.single().body.clone().readUtf8())
            assertEquals("林初",rename.getString("previous_name"))
            assertEquals("青禾",rename.getString("user_name"))
            assertFalse(rename.has("user_avatar"))
            advance()
            views(host.body).single {it.contentDescription=="更换头像"}.performClick()
            val chooser=shadowOf(host).nextStartedActivityForResult
            assertEquals("image/*",chooser.intent.type)
            val fixture=File(host.cacheDir,"test-avatar.png")
            val bitmap=Bitmap.createBitmap(620,420,Bitmap.Config.ARGB_8888)
            Canvas(bitmap).apply {
                drawColor(Color.rgb(233,236,240))
                val paint=android.graphics.Paint().apply { color=Color.rgb(67,75,85) }
                drawCircle(310f,154f,75f,paint)
                drawCircle(310f,420f,164f,paint)
            }
            fixture.outputStream().use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)}
            bitmap.recycle()
            val result=android.content.Intent().setData(android.net.Uri.fromFile(fixture))
            host.media.result(chooser.requestCode,android.app.Activity.RESULT_OK,result)
            waitFor {org.robolectric.shadows.ShadowDialog.getLatestDialog()!==editor}
            val preview=org.robolectric.shadows.ShadowDialog.getLatestDialog() as MotionSheet
            assertEquals(1,writes.size)
            advance();capture(host,"profile-preview",preview)
            views(preview.window!!.decorView).filterIsInstance<TextView>().single {it.text=="使用这张头像"}.performClick()
            waitFor {host.userAvatar.isNotBlank()}
            assertEquals(2,writes.size)
            assertTrue(writes.all {it.path=="/api/me/profile"&&it.method=="PATCH"})
            val photo=org.json.JSONObject(writes.last().body.clone().readUtf8())
            assertFalse(photo.has("user_name"))
            val bytes=android.util.Base64.decode(photo.getString("user_avatar"),android.util.Base64.DEFAULT)
            val saved=android.graphics.BitmapFactory.decodeByteArray(bytes,0,bytes.size)
            assertEquals(256,saved.width); assertEquals(256,saved.height)
            assertTrue(host.images.isEmpty());assertTrue(host.pendingFiles.isEmpty())
            waitFor {views(host.body).any {it is TextView && it.text=="10"}}
            waitFor {views(host.body).any {it is UsageChart}}
            advance();capture(host,"profile-photo");capture(host,"profile-compact",width=320,height=720)
            capture(host,"profile-tablet",width=740,height=980)
            layout(host)
            val face=views(host.body).first {it.contentDescription=="更换头像，长按恢复默认头像"}
            val canvasBitmap=Bitmap.createBitmap(face.width,face.height,Bitmap.Config.ARGB_8888)
            face.draw(Canvas(canvasBitmap))
            assertEquals(0,Color.alpha(canvasBitmap.getPixel(0,0)))
            assertEquals(255,Color.alpha(canvasBitmap.getPixel(face.width/2,face.height/2)))
            host.privacy.set("photos",false)
            host.previewProfileAvatar(photo.getString("user_avatar"))
            assertSame(preview,org.robolectric.shadows.ShadowDialog.getLatestDialog())
        } } finally {server.shutdown()}
    }
    @Test fun calendarSettingsHasToolbarAndSystemBackWithPrivacyReturningToItsSource()=activity {host->
        host.navigate("preferences");click(host,"应用设置");click(host,"日历管理")
        assertEquals("calendar_settings",host.page);assertEquals("返回应用设置",host.topBar.getChildAt(0).contentDescription)
        advance();capture(host,"calendar-local-disconnected")
        click(host,"前往隐私设置");assertEquals("privacy",host.page)
        assertEquals("返回日历管理",host.topBar.getChildAt(0).contentDescription)
        host.handleBackNavigation();assertEquals("calendar_settings",host.page)
        click(host,"其他已授权设备");assertEquals("calendar_devices",host.page)
        assertEquals("返回日历管理",host.topBar.getChildAt(0).contentDescription)
        host.topBar.getChildAt(0).performClick();assertEquals("calendar_settings",host.page)
        host.handleBackNavigation();assertEquals("app_settings",host.page);host.handleBackNavigation();assertEquals("preferences",host.page);host.navigate("agenda")
        host.showAgenda("life");assertEquals("返回日程",host.topBar.getChildAt(0).contentDescription)
        host.handleBackNavigation();assertEquals("calendar",host.agendaTab)
    }
    @Test fun localSelectionRegistersOnlyThisPhonesWritableAccountAndRemoteDevicesStaySecondary(){
        val requests=CopyOnWriteArrayList<RecordedRequest>();val server=MockWebServer()
        server.dispatcher=object:Dispatcher(){override fun dispatch(request:RecordedRequest):MockResponse {
            requests.add(request)
            return when {
                request.path=="/api/devices"&&request.method=="GET"->MockResponse().setBody("""[{"id":"my-phone","name":"当前手机","calendars":[]},{"id":"study-pc","name":"书房电脑","last_seen_at":"2026-12-12T10:00:00Z","calendars":[{"id":"gnome","name":"个人日历","writable":true,"supports_reminders":true}]}]""")
                request.path?.endsWith("/commands/claim")==true->MockResponse().setBody("null")
                request.method=="POST"->MockResponse().setBody("{}")
                else->MockResponse().setBody("[]")
            }
        }};server.start()
        try {activity {host->
            fakeSession(host,server.url("/").toString().trimEnd('/'));grantCalendar(host)
            host.store.preferences.edit().putString("calendar.device","my-phone").apply()
            val provider=TestCalendarProvider();provider.attachInfo(host,ProviderInfo().apply {authority=CalendarContract.AUTHORITY});ShadowContentResolver.registerProviderInternal(CalendarContract.AUTHORITY,provider)
            provider.calendars.add(mutableMapOf("isPrimary" to 1,"_id" to 1L,"calendar_displayName" to "私人日历","calendar_access_level" to CalendarContract.Calendars.CAL_ACCESS_OWNER,"maxReminders" to 5,"allowedReminders" to "0,1","account_name" to "本地账户","account_type" to "LOCAL","deleted" to 0))
            provider.calendars.add(mutableMapOf("_id" to 2L,"calendar_displayName" to "工作日历","calendar_access_level" to CalendarContract.Calendars.CAL_ACCESS_OWNER,"maxReminders" to 5,"allowedReminders" to "0,1","account_name" to "工作账户","account_type" to "com.example.work","deleted" to 0,"isPrimary" to 1))
            host.navigate("agenda");host.calendar.start()
            waitFor {host.localCalendarTarget()=="device:my-phone/1"}
            assertNull("普通连接不弹出日历账户选择",ShadowAlertDialog.getLatestAlertDialog())
            assertFalse("本机自动连接不应读取其他设备",requests.any {it.method=="GET"&&it.path=="/api/devices"})
            assertEquals(1,host.localCalendarAccounts().size);assertEquals("system",host.store.preferences.getString("calendar.mode",""))
            val registration=requests.first {it.method=="POST"&&it.path=="/api/devices"}.body.clone().readUtf8()
            assertTrue(registration.contains("my-phone"));assertTrue(registration.contains("私人日历"));assertFalse(registration.contains("study-pc"))
            host.navigate("calendar_settings");advance();capture(host,"calendar-local-connected")
            click(host,"同步多份日历");waitFor {ShadowAlertDialog.getLatestAlertDialog()?.isShowing==true}
            val picker=ShadowAlertDialog.getLatestAlertDialog();picker.listView.performItemClick(null,1,1L);picker.getButton(android.app.AlertDialog.BUTTON_POSITIVE).performClick()
            waitFor {host.localCalendarAccounts().size==2};assertEquals("custom",host.store.preferences.getString("calendar.mode",""))
            var polled=false;host.task({host.calendar.poll()}){polled=true};waitFor {polled};assertEquals(2,host.localCalendarAccounts().size)
            host.calendar.disconnect();polled=false;host.task({host.calendar.poll()}){polled=true};waitFor {polled};assertTrue(host.localCalendarAccounts().isEmpty())
            host.connectSystemCalendar();waitFor {host.localCalendarTarget()=="device:my-phone/1"};assertEquals(1,host.localCalendarAccounts().size)
            click(host,"其他已授权设备");waitFor {views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="书房电脑"}}
            assertFalse(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="当前手机"})
            advance();capture(host,"calendar-other-devices")
            assertEquals(listOf("device:study-pc/gnome"),calendarTargetOptions(listOf(obj("id" to "study-pc","name" to "书房电脑","calendars" to JSONArray().put(obj("id" to "gnome","name" to "个人日历","writable" to true)))),"my-phone").map {it.target})
        }}finally{server.shutdown()}
    }
    @Test fun privacyToggleKeepsItsRowFocusAndScrollInsteadOfRebuildingThePage()=activity {host->
        host.navigate("privacy");advance();layout(host)
        val row=host.privacyRows.getValue("photos");val previousBody=host.body.getChildAt(0)
        host.scroll.scrollTo(0,100);val y=host.scroll.scrollY
        row.control.requestFocus();row.control.performClick();advance()
        assertSame(row.control,host.privacyRows.getValue("photos").control);assertSame(previousBody,host.body.getChildAt(0))
        assertFalse(host.privacy.allowed("photos"));assertEquals("应用内已关闭",row.status.text.toString());assertEquals(y,host.scroll.scrollY)
        row.control.performClick();advance();assertTrue(host.privacy.allowed("photos"));assertEquals("已允许单次调用",row.status.text.toString())
        host.scroll.scrollTo(0,0);capture(host,"privacy-motion-light")
    }
    private fun luminance(color:Int):Double {fun channel(v:Int):Double {val x=v/255.0;return if(x<=.04045)x/12.92 else Math.pow((x+.055)/1.055,2.4)};return .2126*channel(Color.red(color))+.7152*channel(Color.green(color))+.0722*channel(Color.blue(color))}
    private fun contrast(a:Int,b:Int):Double {val x=luminance(a);val y=luminance(b);return (maxOf(x,y)+.05)/(minOf(x,y)+.05)}
    @Test fun switchOutlineThumbAndStateMarksHaveVisibleContrastInBothThemes()=activity {host->
        val report=org.json.JSONObject()
        for(dark in listOf(false,true)){
            val config=android.content.res.Configuration(host.resources.configuration).apply {uiMode=if(dark)android.content.res.Configuration.UI_MODE_NIGHT_YES else android.content.res.Configuration.UI_MODE_NIGHT_NO};Palette.configure(config)
            val ratios=mapOf("off_outline_canvas" to contrast(Palette.switchOutline,Palette.canvas),"off_thumb_track" to contrast(Palette.switchThumbOff,Palette.switchOff),"on_thumb_track" to contrast(Palette.switchThumbOn,Palette.switchOn),"on_track_canvas" to contrast(Palette.switchOn,Palette.canvas))
            ratios.forEach {(name,value)->assertTrue("$dark $name=$value",value>=3.0)};report.put(if(dark)"dark" else "light",org.json.JSONObject(ratios))
        }
        File(System.getProperty("partner.ui.output"),"switch-contrast.json").writeText(report.toString(2));Palette.configure(host.resources.configuration)
    }
    @Test fun rapidNavigationFinishesWithNoTranslationAndKeepsToolbar()=activity {host->
        val toolbar=host.topBar
        host.navigate("app_settings");advance(64);host.navigate("calendar_settings");advance(32);host.handleBackNavigation();advance()
        assertEquals("app_settings",host.page);assertSame(toolbar,host.topBar)
        assertEquals(1f,host.scroll.alpha,0f);assertEquals(0f,host.scroll.translationX,0f);assertEquals(0f,host.scroll.translationY,0f)
        host.navigate("privacy");advance();host.refreshPrivacyScreen()
        assertEquals(1f,host.scroll.alpha,0f);assertEquals(0f,host.scroll.translationX,0f)
    }
    @Test fun systemDisabledAnimationsGiveImmediatePageSheetAndDrawerStates()=activity {host->
        scale(0f);assertFalse(AppMotion.enabled());host.navigate("calendar_settings")
        assertEquals(1f,host.scroll.alpha,0f);assertEquals(0f,host.scroll.translationX,0f)
        val sheet=host.sheet("测试面板"){addView(host.label("合成内容"))} as MotionSheet
        shadowOf(Looper.getMainLooper()).idle()
        assertEquals(0f,sheet.surface!!.translationY,0f);assertEquals(.18f,sheet.window!!.attributes.dimAmount,0f)
        sheet.dismiss();assertFalse(sheet.isShowing);assertTrue(host.openSheets.isEmpty())
        host.showHistoryDrawer(emptyList());val drawer=host.historyDialog!! as LeftDrawer;assertEquals(0f,drawer.panel.translationX,0f)
        drawer.dismiss();assertNull(host.historyDialog)
    }
    @Test fun sheetCanReverseDuringEntranceAndActivityStopClosesAnOngoingExit(){
        scale(1f);val controller=Robolectric.buildActivity(MainActivity::class.java).setup();val host=controller.get()
        try {advance();val sheet=host.sheet("反向关闭"){addView(host.label("合成内容"))} as MotionSheet
            advance(64);sheet.dismiss();assertTrue(sheet.closing);advance(240);assertFalse(sheet.isShowing);assertTrue(host.openSheets.isEmpty())
            val next=host.sheet("退出中"){addView(host.label("合成内容"))} as MotionSheet;advance();next.dismiss()
            val pending=host.sheet("尚未进入"){addView(host.label("合成内容"))} as MotionSheet
            host.showHistoryDrawer(emptyList());host.historyDialog!!.dismiss()
            controller.pause().stop();advance();assertFalse(next.isShowing);assertFalse(pending.isShowing);assertNull(host.historyDialog);assertTrue(host.openSheets.isEmpty())
        }finally{controller.destroy();scale(1f)}
    }
    private fun drag(sheet:MotionSheet,dy:Float,cancel:Boolean){
        val grip=views(sheet.surface!!).first {it.contentDescription=="向下滑动关闭面板"};val now=SystemClock.uptimeMillis()
        fun event(action:Int,t:Long,y:Float){val e=MotionEvent.obtain(now,t,action,30f,y,0);grip.dispatchTouchEvent(e);e.recycle()}
        event(MotionEvent.ACTION_DOWN,now,10f);event(MotionEvent.ACTION_MOVE,now+1000,10f+dy);event(if(cancel)MotionEvent.ACTION_CANCEL else MotionEvent.ACTION_UP,now+2000,10f+dy)
    }
    @Test fun sheetDragCancellationReturnsToPlaceAndLongPullDismisses()=activity {host->
        layout(host);val sheet=host.sheet("拖动关闭"){addView(host.label("合成内容"))} as MotionSheet;advance()
        drag(sheet,sheet.travel*.2f,true);advance();assertTrue(sheet.isShowing);assertEquals(0f,sheet.surface!!.translationY,0f);assertEquals(.18f,sheet.window!!.attributes.dimAmount,.001f)
        drag(sheet,sheet.travel*.5f,false);advance();assertFalse(sheet.isShowing)
    }
    @Test fun actualNativeMotionFramesAreRenderedForSheetAndNavigationReview()=activity {host->
        val phases=JSONArray()
        fun frame(name:String,sheet:MotionSheet?=null){capture(host,name,sheet);phases.put(obj("frame" to name,"translation_x" to (sheet?.surface?:host.scroll).translationX,"translation_y" to (sheet?.surface?:host.scroll).translationY,"alpha" to (sheet?.surface?:host.scroll).alpha,"dim" to sheet?.window?.attributes?.dimAmount))}
        fun sample(view:View,time:Long){
            // Sample the actual Android property animator; offscreen rendering has no display vsync.
            val running=ReflectionHelpers.getField<Map<android.animation.Animator,Any>>(view.animate(),"mAnimatorMap")
            running.keys.filterIsInstance<ValueAnimator>().toList().forEach {it.currentPlayTime=time}
        }
        fun sampleSheet(sheet:MotionSheet,time:Long){sample(sheet.surface!!,time);ReflectionHelpers.getField<ValueAnimator?>(sheet,"scrim")?.currentPlayTime=time;assertEquals("遮罩应随面板位置变化",.18f*(1-sheet.surface!!.translationY/sheet.travel),sheet.window!!.attributes.dimAmount,.002f)}
        // Force the Android UI-thread animator path: offscreen Canvas has no RenderThread.
        host.scroll.animate().setUpdateListener{}
        layout(host);frame("motion-page-00")
        host.navigate("calendar_settings");frame("motion-page-01");sample(host.scroll,64);frame("motion-page-02");sample(host.scroll,128);frame("motion-page-03");sample(host.scroll,220);frame("motion-page-04")
        host.navigate("chat");advance();host.showChatFeatures();shadowOf(Looper.getMainLooper()).idle();val sheet=org.robolectric.shadows.ShadowDialog.getLatestDialog() as MotionSheet
        sheet.surface!!.animate().setUpdateListener{};sheet.enter()
        val initial=sheet.surface!!.translationY
        frame("motion-sheet-00",sheet);sampleSheet(sheet,64);assertTrue("initial=$initial y=${sheet.surface!!.translationY} travel=${sheet.travel}",sheet.surface!!.translationY>0f&&sheet.surface!!.translationY<sheet.travel);assertEquals(1f,sheet.surface!!.alpha,0f);frame("motion-sheet-01",sheet)
        sampleSheet(sheet,128);frame("motion-sheet-02",sheet);sampleSheet(sheet,260);frame("motion-sheet-03",sheet)
        sheet.dismiss();sampleSheet(sheet,64);frame("motion-sheet-04",sheet);sampleSheet(sheet,128);frame("motion-sheet-05",sheet);advance();frame("motion-sheet-06")
        File(System.getProperty("partner.ui.output"),"motion-phases.json").writeText(phases.toString(2))
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi") fun localCalendarPageAndSwitchesRemainUsableWithLargeTextAndDarkTheme(){
        org.robolectric.RuntimeEnvironment.setFontScale(1.3f)
        try{activity {host->
            host.navigate("calendar_settings");advance();capture(host,"calendar-management-night-large",width=320,height=640)
            val back=host.topBar.getChildAt(0);assertTrue(back.width>=48);assertTrue(back.right<=320)
            host.navigate("privacy");advance();capture(host,"privacy-motion-night-large",width=320,height=640)
            host.privacyRows.values.forEach {assertEquals(56,it.control.width);assertTrue(it.control.height>=48);assertTrue(it.control.right<=host.body.width)}
        }}finally{org.robolectric.RuntimeEnvironment.setFontScale(1f)}
    }
}
