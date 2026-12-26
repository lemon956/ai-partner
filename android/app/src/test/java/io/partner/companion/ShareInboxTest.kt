package io.partner.companion

import android.content.ContentProvider
import android.content.ContentValues
import android.content.Intent
import android.content.pm.ProviderInfo
import android.database.MatrixCursor
import android.graphics.Bitmap
import android.graphics.Canvas
import android.net.Uri
import android.os.Looper
import android.os.ParcelFileDescriptor
import android.provider.OpenableColumns
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.json.JSONObject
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
import java.io.File
import java.time.Duration
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

class SharedSourceProvider:ContentProvider(){
    lateinit var file:File;var mime="image/png";var reads=0;var queries=0
    override fun onCreate()=true
    override fun getType(uri:Uri)=mime
    override fun query(uri:Uri,p:Array<out String>?,s:String?,a:Array<out String>?,o:String?)=MatrixCursor(p?:arrayOf(OpenableColumns.DISPLAY_NAME)).apply {queries++;addRow(arrayOf(file.name))}
    override fun openFile(uri:Uri,mode:String):ParcelFileDescriptor{reads++;return ParcelFileDescriptor.open(file,ParcelFileDescriptor.MODE_READ_ONLY)}
    override fun insert(uri:Uri,v:ContentValues?)=null
    override fun update(uri:Uri,v:ContentValues?,s:String?,a:Array<out String>?)=0
    override fun delete(uri:Uri,s:String?,a:Array<out String>?)=0
}
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ShareInboxTest {
    private fun advance(){shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(32))}
    private fun waitFor(check:()->Boolean){val end=System.nanoTime()+8_000_000_000;while(!check()&&System.nanoTime()<end){advance();Thread.sleep(10)};assertTrue("等待分享流程",check())}
    private fun views(v:View):List<View> = listOf(v)+if(v is ViewGroup)(0 until v.childCount).flatMap {views(v.getChildAt(it))}else emptyList()
    private fun click(host:MainActivity,label:String){var v:View=views(host.body).filterIsInstance<TextView>().first {it.text.toString()==label};while(!v.isClickable&&v.parent is View)v=v.parent as View;assertTrue(v.performClick());advance()}
    private fun source(host:MainActivity):SharedSourceProvider {
        val provider=SharedSourceProvider();provider.file=File(host.cacheDir,"synthetic-share.png")
        val bitmap=Bitmap.createBitmap(32,24,Bitmap.Config.ARGB_8888);Canvas(bitmap).drawColor(Palette.accent);provider.file.outputStream().use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)};bitmap.recycle()
        provider.attachInfo(host,ProviderInfo().apply {authority="share-source"});ShadowContentResolver.registerProviderInternal("share-source",provider);return provider
    }
    private fun incoming(mime:String="image/png",path:String="one")=Intent(Intent.ACTION_SEND).setType(mime).putExtra(Intent.EXTRA_STREAM,Uri.parse("content://share-source/$path"))
    private fun capture(host:MainActivity,name:String){AppMotion.reset(host.scroll);host.root.measure(View.MeasureSpec.makeMeasureSpec(390,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(844,View.MeasureSpec.EXACTLY));host.root.layout(0,0,390,844);val b=Bitmap.createBitmap(390,844,Bitmap.Config.ARGB_8888);host.root.draw(Canvas(b));val path=File(System.getProperty("partner.ui.output"),"$name.png");path.parentFile?.mkdirs();path.outputStream().use {b.compress(Bitmap.CompressFormat.PNG,100,it)};b.recycle()}
    private class Backend:Dispatcher(){
        val server=MockWebServer();val uploads=java.util.concurrent.atomic.AtomicInteger();val posts=java.util.concurrent.CopyOnWriteArrayList<RecordedRequest>();val accepted=java.util.concurrent.ConcurrentHashMap<String,Boolean>();val messages=java.util.concurrent.ConcurrentHashMap<String,org.json.JSONArray>();var failUpload=0;var gate:CountDownLatch?=null
        init{server.dispatcher=this;server.start()}
        override fun dispatch(r:RecordedRequest):MockResponse {
            val path=r.path.orEmpty();fun json(value:String)=MockResponse().setHeader("Content-Type","application/json").setBody(value)
            if(path=="/api/companions")return json("""[{"id":"a","name":"青岚","conversation_id":"chat-a","updated_at":"2026-12-01"},{"id":"b","name":"北屿","conversation_id":"chat-b","updated_at":"2026-12-02"}]""")
            if(path=="/api/settings")return json("{}")
            if(path.startsWith("/api/capabilities"))return json("""{"device_actions_version":2,"share_receipts":true,"configured":{"vision":true}}""")
            if(path=="/api/attachments"){val n=uploads.incrementAndGet();gate?.await(4,TimeUnit.SECONDS);return if(n==failUpload)MockResponse().setResponseCode(503).setBody("""{"detail":"合成上传失败"}""")else json("""{"id":"file-$n","name":"合成附件","kind":"audio","content_type":"audio/wav","size":1200}""")}
            if(path.contains("/message-receipts/"))return if(accepted[path.substringAfterLast('/')] ==true)json("""{"accepted":true,"message_id":"shared-user"}""")else MockResponse().setResponseCode(404).setBody("{}")
            if(path.endsWith("/messages")&&r.method=="POST"){
                posts.add(r);val body=JSONObject(r.body.clone().readUtf8());accepted[body.getString("client_message_id")]=true
                val files=org.json.JSONArray();body.optJSONArray("attachments")?.let {ids->for(i in 0 until ids.length())files.put(obj("id" to ids.getString(i),"kind" to "audio","name" to "合成音频","content_type" to "audio/wav"))}
                val user=obj("id" to "shared-user","role" to "user","content" to body.optString("content"),"status" to "completed","images" to body.optJSONArray("images"),"attachments" to files)
                val assistant=obj("id" to "shared-assistant","role" to "assistant","content" to "收到了，我们一起看看。","status" to "completed")
                messages[path]=org.json.JSONArray().put(user).put(assistant)
                return MockResponse().setHeader("Content-Type","text/event-stream").setBody("event: start\ndata: "+obj("user" to user,"assistant" to assistant).toString()+"\n\nevent: done\ndata: {\"status\":\"completed\"}\n\n")
            }
            if(path.endsWith("/messages"))return json(messages[path]?.toString()?:"[]")
            if(path.endsWith("/tool-runs"))return json("[]")
            if(path=="/api/conversations/chat-a")return json("""{"companion_id":"a","companion_name":"青岚"}""")
            if(path=="/api/conversations/chat-b")return json("""{"companion_id":"b","companion_name":"北屿"}""")
            return json("{}")
        }
        fun connect(host:MainActivity){val base=server.url("/").toString().trimEnd('/');host.store.preferences.edit().putString("server",base).putString("credential","fixture-envelope").putString("expires","2099-01-01T00:00:00Z").apply();ReflectionHelpers.setField(host.store,"cachedBase",base);ReflectionHelpers.setField(host.store,"cachedEnvelope","fixture-envelope");ReflectionHelpers.setField(host.store,"cachedToken","ps_"+"d".repeat(64));host.companionID="a";host.activeCompanionName="青岚";host.selected="chat-a"}
    }
    // 选中目标机器人后应只投递一次，不能再弹确认页或重复发送同一份分享内容。
    @Test fun selectingRobotAndSendDeliversOnceWithoutAnExtraConfirmationAndKeepsOriginalDraft(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val backend=Backend();backend.connect(host)
        try {host.composer!!.setText("原来的话还没说完");c.newIntent(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT,"https://example.invalid/分享内容"));waitFor {host.page=="share_target"&&views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="北屿"}}
            capture(host,"share-target-text");assertEquals(0,backend.posts.size);click(host,"北屿");click(host,"发送给北屿")
            waitFor {backend.posts.size==1&&!host.sending&&!host.shareInbox.hasPending};assertEquals("/api/conversations/chat-b/messages",backend.posts.single().path);assertEquals("https://example.invalid/分享内容",JSONObject(backend.posts.single().body.clone().readUtf8()).getString("content"));assertEquals("北屿",host.companionDisplayName());assertEquals("原来的话还没说完",host.companionDrafts["a"]!!.getString("draft"));assertFalse(ShadowAlertDialog.getLatestAlertDialog()?.isShowing==true)
        }finally{c.pause().stop().destroy();backend.server.shutdown()}
    }
    @Test fun imagesPreviewLocallyBeforeSendingAndAppearInTheTargetConversation(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val backend=Backend();backend.connect(host);val provider=source(host)
        try {c.newIntent(incoming());waitFor {host.page=="share_target"&&views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="发送给青岚"}};capture(host,"share-target-image")
            assertEquals(0,backend.uploads.get());assertTrue(views(host.body).any {it.contentDescription?.startsWith("预览图片") ==true});click(host,"发送给青岚");waitFor {backend.posts.size==1&&!host.shareInbox.hasPending};assertEquals(1,provider.reads);assertEquals(1,JSONObject(backend.posts.single().body.clone().readUtf8()).getJSONArray("images").length());assertEquals(0,backend.uploads.get())
        }finally{c.pause().stop().destroy();backend.server.shutdown()}
    }
    @Test fun cancellationAndPrivacyDenialDoNotReadUnexpectedContent(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val provider=source(host)
        try {host.privacy.set("share",false);c.newIntent(incoming());advance();assertEquals(0,provider.reads);assertEquals(0,provider.queries)
            host.privacy.set("share",true);c.newIntent(incoming());waitFor {host.page=="share_target"};host.disablePrivacyAccess("share");assertFalse(host.shareInbox.hasPending);assertTrue(File(host.cacheDir,"incoming-shares").listFiles().orEmpty().isEmpty())
        }finally{c.pause().stop().destroy()}
    }
    @Test fun genericFilesHaveADefaultPreviewAndUnsafeUrisAndExcessFilesAreRejected(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val provider=source(host);provider.mime="application/pdf";provider.file=File(host.cacheDir,"sample.pdf").apply {writeBytes(byteArrayOf(37,80,68,70,0,1))}
        try {c.newIntent(incoming("application/pdf"));waitFor {host.page=="share_target"};capture(host,"share-target-generic-file");assertTrue(views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="sample.pdf"});host.shareInbox.clear();host.navigate("chat")
            val before=provider.reads;c.newIntent(Intent(Intent.ACTION_SEND).setType("image/png").putExtra(Intent.EXTRA_STREAM,Uri.parse("file:///private/secret")));advance();ShadowAlertDialog.getLatestAlertDialog()?.dismiss();c.newIntent(Intent(Intent.ACTION_SEND_MULTIPLE).setType("image/png").putParcelableArrayListExtra(Intent.EXTRA_STREAM,ArrayList((1..5).map {Uri.parse("content://share-source/$it")})));advance();assertEquals(before,provider.reads)
        }finally{c.pause().stop().destroy()}
    }
    @Test fun partiallyUploadedFilesAreRetainedForRetryWithoutDuplicateUploads(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val provider=source(host);provider.mime="audio/wav";val backend=Backend();backend.failUpload=2;backend.connect(host)
        try {c.newIntent(Intent(Intent.ACTION_SEND_MULTIPLE).setType("audio/wav").putParcelableArrayListExtra(Intent.EXTRA_STREAM,arrayListOf(Uri.parse("content://share-source/a"),Uri.parse("content://share-source/b"))));waitFor {views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="发送给青岚"}};capture(host,"share-target-audio");click(host,"发送给青岚");waitFor {backend.uploads.get()==2&&ShadowAlertDialog.getLatestAlertDialog()?.isShowing==true};ShadowAlertDialog.getLatestAlertDialog().dismiss();assertTrue(host.shareInbox.hasPending)
            click(host,"发送给青岚");waitFor {backend.posts.size==1&&!host.shareInbox.hasPending};assertEquals(3,backend.uploads.get());assertEquals(2,JSONObject(backend.posts.single().body.clone().readUtf8()).getJSONArray("attachments").length())
        }finally{c.pause().stop().destroy();backend.server.shutdown()}
    }
    @Test fun pendingSharesSurviveRecreationWithoutReadingTheSourceTwice(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();var host=c.get();val provider=source(host)
        try {c.newIntent(incoming());waitFor {host.page=="share_target"};assertEquals(1,provider.reads);c.recreate();host=c.get();advance();assertTrue(host.shareInbox.hasPending);assertEquals("share_target",host.page);assertEquals(1,provider.reads)}finally{c.pause().stop().destroy()}
    }
    @Test fun disablingShareDuringUploadCancelsAndPreventsLaterFilesOrSending(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val provider=source(host);provider.mime="audio/wav";val backend=Backend();val gate=CountDownLatch(1);backend.gate=gate;backend.connect(host)
        try {c.newIntent(Intent(Intent.ACTION_SEND_MULTIPLE).setType("audio/wav").putParcelableArrayListExtra(Intent.EXTRA_STREAM,arrayListOf(Uri.parse("content://share-source/a"),Uri.parse("content://share-source/b"))));waitFor {views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="发送给青岚"}};click(host,"发送给青岚");waitFor {backend.uploads.get()==1};host.disablePrivacyAccess("share");gate.countDown();waitFor {!host.shareInbox.isAdding&&!host.shareInbox.hasPending};assertEquals(1,backend.uploads.get());assertTrue(backend.posts.isEmpty())}finally{gate.countDown();c.pause().stop().destroy();backend.server.shutdown()}
    }
    @Test fun mostRecentRobotIsRestoredAndRecentSelectionIsScopedToTheBackend(){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val backend=Backend();backend.connect(host)
        try {host.selected="";host.restoreRecentChat=true;host.navigate("chat");waitFor {host.companionID=="b"&&host.selected=="chat-b"};waitFor {RecentChat.read(host)?.optString("companion_id")=="b"};assertEquals("北屿",host.companionDisplayName());host.store.preferences.edit().putString("server","https://another.invalid").apply();assertNull(RecentChat.read(host))}finally{c.pause().stop().destroy();backend.server.shutdown()}
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-mdpi") fun smallScreenAndLargeFontKeepShareSendReachable(){
        org.robolectric.RuntimeEnvironment.setFontScale(1.5f)
        val c=Robolectric.buildActivity(MainActivity::class.java).setup();val host=c.get();val backend=Backend();backend.connect(host);source(host)
        try {c.newIntent(incoming());waitFor {host.page=="share_target"&&views(host.body).filterIsInstance<TextView>().any {it.text.toString()=="发送给青岚"}}
            host.root.measure(View.MeasureSpec.makeMeasureSpec(320,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(640,View.MeasureSpec.EXACTLY));host.root.layout(0,0,320,640)
            host.scroll.scrollTo(0,host.body.height);advance()
            val send=views(host.body).filterIsInstance<TextView>().first {it.text.toString()=="发送给青岚"};val rect=android.graphics.Rect();assertTrue(send.getGlobalVisibleRect(rect));assertTrue(rect.height()>=48);assertTrue(rect.right<=320&&rect.bottom<=host.root.height-host.root.paddingBottom)
            assertTrue(views(host.topBar).any {it.contentDescription=="返回聊天"})
            click(host,"发送给青岚");waitFor {backend.posts.size==1&&!host.shareInbox.hasPending}
        }finally{c.pause().stop().destroy();backend.server.shutdown();org.robolectric.RuntimeEnvironment.setFontScale(1f)}
    }

}
