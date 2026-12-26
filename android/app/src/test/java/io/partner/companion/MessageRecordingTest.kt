package io.partner.companion

import android.Manifest
import android.content.Context
import android.os.Looper
import io.partner.companion.audio.MessageAudioSource
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.time.Duration
import java.util.concurrent.TimeUnit

/** Verifies the message microphone path using synthetic PCM and a local HTTP server. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@LooperMode(LooperMode.Mode.PAUSED)
class MessageRecordingTest {
    private class FakeMicrophone:MessageAudioSource {
        var starts=0;var stops=0
        lateinit var frame:(ByteArray)->Unit
        lateinit var error:(String)->Unit
        override fun start(context:Context,onFrame:(ByteArray)->Unit,onError:(String)->Unit):String? {
            starts++;frame=onFrame;error=onError;return null
        }
        override fun stop() { stops++ }
    }
    private fun fixture(test:(MainActivity,FakeMicrophone,MockWebServer)->Unit) {
        MockWebServer().use { server ->
            server.start()
            val controller=Robolectric.buildActivity(MainActivity::class.java).setup();val host=controller.get()
            try {
                shadowOf(host.application).grantPermissions(Manifest.permission.RECORD_AUDIO)
                host.store.preferences.edit().putString("server",server.url("/").toString().trimEnd('/')).commit()
                val microphone=FakeMicrophone();host.media=NativeMedia(host,microphone)
                test(host,microphone,server)
            } finally { controller.pause().stop().destroy() }
        }
    }
    private fun pcm(samples:Int)=ByteBuffer.allocate(samples*2).order(ByteOrder.LITTLE_ENDIAN).apply {
        repeat(samples) { putShort(((it%64-32)*300).toShort()) }
    }.array()
    private fun assertWavUpload(request:RecordedRequest,expected:ByteArray) {
        assertEquals("POST",request.method);assertEquals("/api/voice/transcriptions",request.path)
        assertTrue(request.getHeader("Content-Type").orEmpty().startsWith("multipart/form-data"))
        val data=request.body.readByteArray();val envelope=String(data,Charsets.ISO_8859_1)
        assertTrue(envelope.contains("filename=\"recording.wav\""));assertTrue(envelope.contains("Content-Type: audio/wav"))
        assertFalse(envelope.contains("audio/mp4"));assertFalse(envelope.contains(".m4a"))
        val offset=envelope.indexOf("RIFF");assertTrue(offset>=0)
        val wav=data.copyOfRange(offset,offset+44+expected.size)
        assertArrayEquals(SegmentedVoice.wav(expected),wav)
        val header=ByteBuffer.wrap(wav).order(ByteOrder.LITTLE_ENDIAN)
        assertEquals(1,header.getShort(20).toInt());assertEquals(1,header.getShort(22).toInt())
        assertEquals(16000,header.getInt(24));assertEquals(16,header.getShort(34).toInt())
        assertEquals(wav.size-8,header.getInt(4));assertEquals(expected.size,header.getInt(40))
    }
    private fun awaitDraft(host:MainActivity,text:String) {
        val deadline=System.nanoTime()+TimeUnit.SECONDS.toNanos(5)
        while(host.composer?.text?.contains(text)!=true && System.nanoTime()<deadline) {
            shadowOf(Looper.getMainLooper()).idle();Thread.sleep(10)
        }
        assertTrue(host.composer!!.text.contains(text))
    }
    // 使用实际 PCM 数据核对录音容器和提交次数，防止仅改文件名就把错误格式交给转写服务。
    @Test fun endingMessageRecordingUploadsRealPcmWavOnceAndPreservesTheDraft()=fixture { host,mic,server ->
        server.enqueue(MockResponse().setBody("{\"text\":\"今天的录音\"}"))
        host.composer!!.setText("原有草稿")
        host.media.toggleRecording();assertTrue(host.media.isRecording())
        val audio=pcm(6400);mic.frame(audio.copyOfRange(0,6400));mic.frame(audio.copyOfRange(6400,audio.size))
        host.media.toggleRecording();assertFalse(host.media.isRecording());assertEquals(1,mic.stops)
        val request=server.takeRequest(5,TimeUnit.SECONDS)!!;assertWavUpload(request,audio)
        awaitDraft(host,"今天的录音");assertEquals("原有草稿\n今天的录音",host.composer!!.text.toString())
        mic.frame(audio);host.media.cancelRecording();assertEquals(1,mic.stops);assertEquals(1,server.requestCount)
        assertTrue(host.messages.isEmpty()) // Transcription alone does not send or save a chat message.
    }
    // 模拟取消和末尾采集回调交错到达，取消后不能把剩余录音当作一次正常发送。
    @Test fun cancellingRecordingDropsQueuedFramesAndDoesNotUpload()=fixture { host,mic,server ->
        host.media.toggleRecording();mic.frame(pcm(6400));host.media.cancelRecording()
        mic.frame(pcm(6400));mic.error("旧录音已停止")
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMinutes(3))
        assertFalse(host.media.isRecording());assertEquals(1,mic.stops);assertEquals(0,server.requestCount)
        assertTrue(host.composer!!.text.isEmpty())
    }
    @Test fun shortOrInvalidCaptureIsReleasedWithoutAnAsrRequest()=fixture { host,mic,server ->
        host.media.toggleRecording();mic.frame(pcm(80));host.media.toggleRecording()
        assertFalse(host.media.isRecording());assertEquals(1,mic.stops);assertEquals(0,server.requestCount)
        host.media.toggleRecording();mic.frame(byteArrayOf(1))
        assertFalse(host.media.isRecording());assertEquals(2,mic.stops);assertEquals(0,server.requestCount)
    }
    @Test fun durationLimitStopsTheMicrophoneAndUploadsTheCapturedAudio()=fixture { host,mic,server ->
        server.enqueue(MockResponse().setBody("{\"text\":\"达到录音时长上限\"}"))
        host.media.toggleRecording();val audio=pcm(6400);mic.frame(audio)
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(120))
        assertFalse(host.media.isRecording());assertEquals(1,mic.stops)
        assertWavUpload(server.takeRequest(5,TimeUnit.SECONDS)!!,audio);awaitDraft(host,"达到录音时长上限")
    }
    @Test fun recordingBufferHasAHardLimitAndCannotSubmitTheTailTwice()=fixture { host,mic,server ->
        server.enqueue(MockResponse().setBody("{\"text\":\"录音长度受限\"}"))
        host.media.toggleRecording();val audio=pcm(NativeMedia.MAX_RECORDING_BYTES/2+640)
        mic.frame(audio);assertFalse(host.media.isRecording());assertEquals(1,mic.stops)
        assertWavUpload(server.takeRequest(5,TimeUnit.SECONDS)!!,audio.copyOf(NativeMedia.MAX_RECORDING_BYTES))
        awaitDraft(host,"录音长度受限");mic.frame(audio);shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(120))
        assertEquals(1,server.requestCount);assertEquals(1,mic.stops)
    }
    private fun holdButton(host:MainActivity):HoldToTalkButton {
        host.draft=host.composer?.text?.toString().orEmpty();host.voiceInputMode=true;host.showComposer()
        fun find(v:android.view.View):HoldToTalkButton? {if(v is HoldToTalkButton)return v;if(v is android.view.ViewGroup)for(i in 0 until v.childCount)find(v.getChildAt(i))?.let{return it};return null}
        return find(host.composerDock)!!
    }
    private fun touch(button:HoldToTalkButton,action:Int,y:Float){val e=android.view.MotionEvent.obtain(0,android.os.SystemClock.uptimeMillis(),action,80f,y,0);button.onTouchEvent(e);e.recycle()}
    @Test fun holdSlideUpCancelsWithoutAnyUploadAndPreservesDraft()=fixture {host,mic,server ->
        host.composer!!.setText("这段文字先留着")
        val button=holdButton(host);touch(button,android.view.MotionEvent.ACTION_DOWN,200f)
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(220));assertTrue(host.media.isRecording());mic.frame(pcm(6400))
        touch(button,android.view.MotionEvent.ACTION_MOVE,80f);assertEquals("松开 取消",button.text.toString())
        touch(button,android.view.MotionEvent.ACTION_UP,80f);shadowOf(Looper.getMainLooper()).idle()
        assertFalse(host.media.isRecording());assertNull(host.pendingVoice);assertEquals(1,mic.stops);assertEquals(0,server.requestCount);assertEquals("这段文字先留着",host.draft)
    }
    @Test fun holdShortTapAndSystemCancelNeverSend()=fixture {host,mic,server ->
        val button=holdButton(host);touch(button,android.view.MotionEvent.ACTION_DOWN,200f);touch(button,android.view.MotionEvent.ACTION_UP,200f)
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(250));assertEquals(0,mic.starts)
        touch(button,android.view.MotionEvent.ACTION_DOWN,200f);shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(220));mic.frame(pcm(6400))
        touch(button,android.view.MotionEvent.ACTION_CANCEL,200f);touch(button,android.view.MotionEvent.ACTION_UP,200f)
        assertFalse(host.media.isRecording());assertNull(host.pendingVoice);assertEquals(0,server.requestCount)
    }
    @Test fun holdTimeoutKeepsOneVoiceAttachmentAndUpCannotSendItAgain()=fixture {host,mic,server ->
        val button=holdButton(host);touch(button,android.view.MotionEvent.ACTION_DOWN,200f);shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(220));val audio=pcm(6400);mic.frame(audio)
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(60));assertFalse(host.media.isRecording());val pending=host.pendingVoice!!
        assertArrayEquals(SegmentedVoice.wav(audio),android.util.Base64.decode(pending.getString("data"),android.util.Base64.DEFAULT))
        val id=pending.getString("client_id");touch(button,android.view.MotionEvent.ACTION_UP,200f);shadowOf(Looper.getMainLooper()).idle()
        assertEquals(id,host.pendingVoice!!.getString("client_id"));assertEquals(1,mic.stops);assertEquals(0,server.requestCount)
    }
    @Test fun holdTimeoutInCancelZoneDiscardsAudio()=fixture {host,mic,server ->
        val button=holdButton(host);touch(button,android.view.MotionEvent.ACTION_DOWN,200f);shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(220));mic.frame(pcm(6400));touch(button,android.view.MotionEvent.ACTION_MOVE,80f)
        shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(60));touch(button,android.view.MotionEvent.ACTION_UP,80f)
        assertNull(host.pendingVoice);assertEquals(1,mic.stops);assertEquals(0,server.requestCount)
    }
    @Test fun releasedVoiceSendsAudioBubbleTranscriptAndKeepsKeyboardDraft()=fixture {host,mic,server ->
        val base=host.store.current().base;val envelope="synthetic-session"
        host.store.preferences.edit().putString("credential",envelope).putString("expires","2099-01-01T00:00:00Z").commit()
        for((name,value) in listOf("cachedBase" to base,"cachedEnvelope" to envelope,"cachedToken" to ("ps_"+"a".repeat(64))))SessionStore::class.java.getDeclaredField(name).apply{isAccessible=true}.set(host.store,value)
        host.selected="text-record";host.composer!!.setText("原来的键盘草稿")
        val saved=java.util.concurrent.atomic.AtomicBoolean(false)
        val user=obj("id" to "voice-user","role" to "user","content" to "今天走了很远","status" to "completed","audio" to obj("id" to "voice-user","duration_ms" to 400,"client_id" to "fixture"))
        val assistant=obj("id" to "reply","role" to "assistant","content" to "一路上看到了什么？","status" to "completed")
        server.dispatcher=object:okhttp3.mockwebserver.Dispatcher(){override fun dispatch(request:RecordedRequest):MockResponse {
            if(request.method=="POST"&&request.path=="/api/conversations/text-record/messages"){
                val payload=org.json.JSONObject(request.body.readUtf8());assertEquals("",payload.getString("content"));assertEquals(0,payload.getJSONArray("images").length());assertEquals("audio/wav",payload.getJSONObject("audio").getString("content_type"))
                assertEquals("RIFF",String(android.util.Base64.decode(payload.getJSONObject("audio").getString("data"),android.util.Base64.DEFAULT).copyOfRange(0,4)))
                user.getJSONObject("audio").put("client_id",payload.getString("client_message_id"));saved.set(true)
                return MockResponse().setHeader("Content-Type","text/event-stream").setBody("event: start\ndata: "+obj("user" to user,"assistant" to assistant)+"\n\nevent: done\ndata: {\"status\":\"completed\"}\n\n")
            }
            if(request.path=="/api/conversations/text-record/messages")return MockResponse().setBody(if(saved.get())org.json.JSONArray(listOf(user,assistant)).toString() else "[]")
            return MockResponse().setBody("[]")
        }}
        val button=holdButton(host);touch(button,android.view.MotionEvent.ACTION_DOWN,200f);shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(220));mic.frame(pcm(6400));touch(button,android.view.MotionEvent.ACTION_UP,200f)
        val deadline=System.nanoTime()+TimeUnit.SECONDS.toNanos(5)
        while((host.messages.size<2||host.sending)&&System.nanoTime()<deadline){shadowOf(Looper.getMainLooper()).idle();Thread.sleep(10)}
        assertTrue(saved.get());assertFalse(host.sending);assertNull(host.pendingVoice);assertEquals(2,host.messages.size);assertNotNull(host.messages.first().optJSONObject("audio"));assertEquals("今天走了很远",host.messages.first().optString("content"));assertEquals("原来的键盘草稿",host.draft);assertEquals("text-record",host.selected)
    }

}
