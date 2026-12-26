package io.partner.companion

import android.media.AudioAttributes
import android.media.MediaPlayer
import android.util.Base64
import io.partner.companion.audio.PartnerAudioCapture
import okhttp3.Call
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.File
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import kotlin.math.sqrt

internal fun avatarPlan(data:JSONObject):String =
    data.optJSONArray("actions")?.takeIf { it.length() in 1..4 }?.toString()?.takeIf { it.length<=512 } ?: ""

// 通话界面依赖统一的会话接口，实时流与分段语音可以复用静音、打断和形象控制。
interface VoiceSession {
    fun setPortrait(view:String) {}
    val portraitActions:String get()=""
    val portraitPositionMS:Long get()=-1L
    fun start()
    fun stop()
    fun mute(value:Boolean)
    fun interrupt()
    // Segmented calls already send a fresh snapshot with each utterance.
    fun refreshContext() {}
}

// 分段模式在设备侧识别一段发言的边界，然后依次进行识别、对话和语音播放。
/** Compatibility mode for deployments that configure ordinary HTTP STT/TTS. */
class SegmentedVoice(
    private val host:MainActivity,private val connection:Connection,private val conversation:String,
    private val options:JSONObject,private val bargeIn:Boolean,
    private val phase:(String)->Unit,private val caption:(String)->Unit,
    private val chat:(String,JSONObject)->Unit,private val error:(String)->Unit
):VoiceSession {
    @Volatile private var active=true
    @Volatile private var muted=false
    @Volatile private var generation=0
    @Volatile private var busy=false
    private var request:Call?=null
    @Volatile private var synthesis:Call?=null
    private val limit=Runnable { if(active) { stop();error("本次通话已达到时长上限，可重新拨打。") } }
    private val speakerVerifier=CallSpeakerVerifier(host)
    private val speaker=Executors.newSingleThreadExecutor()
    private var player:MediaPlayer?=null
    @Volatile private var portraitView="off"
    override fun setPortrait(view:String) { portraitView=view }
    @Volatile override var portraitActions=""
        private set
    private var completedMS=0L
    override val portraitPositionMS:Long get()=synchronized(this) {
        val media=player ?: return@synchronized -1L
        runCatching { completedMS+media.currentPosition }.getOrDefault(-1L)
    }
    private val lead=ArrayDeque<ByteArray>()
    private var speech=ByteArrayOutputStream()
    private var speaking=false
    private var silence=0
    private var duration=0
    private var onset=0
    private var heardSpeech=false
    private var checkingBarge=false
    private var confirmation:Call?=null
    private val opening=Runnable { if(active&&!heardSpeech&&!busy)process(null) }
    private val threshold=options.optDouble("threshold",.015)
    private val speechGate=io.partner.companion.audio.AdaptiveSpeechGate(threshold,options.optInt("barge_in_minimum_ms",480))
    override fun start() {
        host.main.postDelayed(limit,options.optInt("session_minutes",30).coerceIn(1,60)*60_000L)
        val result=JSONObject(PartnerAudioCapture.start(host) { raw ->
            try { val value=JSONObject(raw);if(value.has("error"))throw IllegalStateException(value.optString("error"));push(Base64.decode(value.getString("pcm"),Base64.DEFAULT)) }
            catch(e:Exception) { error(e.message ?: "收音失败");stop() }
        });if(!result.optBoolean("ok")) { error(result.optString("error","麦克风启动失败"));stop();return }
        phase("通话已接通");phase("正在听你说…")
        host.io.execute {
            try { host.api.objectValue(connection,"/conversations/$conversation/call-state","POST",obj("status" to "connected"));host.main.post { if(active&&!heardSpeech)host.main.postDelayed(opening,5000) } }
            catch(e:Exception) { if(active) { error(host.friendly(e));stop() } }
        }
    }
    private fun valid(n:Int) = active && generation==n && host.store.current().revision==connection.revision
    private fun reset() { lead.clear();speech=ByteArrayOutputStream();speaking=false;silence=0;duration=0;onset=0 }
    // 连续处理麦克风分片，根据声音活动和静音间隔决定何时形成一整句输入。
    private fun push(bytes:ByteArray) {
        if(!active || muted)return
        var sum=0.0;var samples=0
        for(i in 0 until bytes.size-1 step 2) { val value=((bytes[i+1].toInt() shl 8) or (bytes[i].toInt() and 255)).toShort().toDouble()/32768;sum+=value*value;samples++ }
        val loud=samples>0 && sqrt(sum/samples)>threshold
        val sustained=speechGate.accept(bytes,!busy)
        if(loud){heardSpeech=true;host.main.removeCallbacks(opening)}
        val millis=bytes.size*1000/32000
        if(busy&&checkingBarge)return
        if(busy&&options.optString("barge_in_mode","confirmed")=="manual")return
        if(busy&&options.optString("barge_in_mode","confirmed")=="adaptive"&&!speakerVerifier.enabled) {
            if(!bargeIn||options.optString("barge_in_mode","confirmed")=="manual")return
            onset=if(loud)onset+millis else 0
            lead.addLast(bytes);while(lead.size>8)lead.removeFirst()
            if(!sustained)return
            val buffered=lead.toList();interrupt();buffered.forEach { speech.write(it) };speaking=true;duration=buffered.sumOf { it.size }*1000/32000
            return
        }
        if(busy&&!bargeIn)return
        if(!speaking) {
            if(busy&&!sustained){lead.addLast(bytes);while(lead.size>12)lead.removeFirst();return}
            if(!loud) { lead.addLast(bytes);while(lead.size>8)lead.removeFirst();return }
            lead.forEach { speech.write(it) };lead.clear();speaking=true;phase("正在听…")
        }
        speech.write(bytes);duration+=millis;silence=if(loud)0 else silence+millis
        if(silence>=options.optInt("silence_ms",750) || duration>=options.optInt("maximum_ms",30000)) {
            val data=speech.toByteArray();val longEnough=duration-silence>=options.optInt("minimum_ms",250);reset()
            if(longEnough){if(busy)confirmInterruption(data)else process(data)}
        }
    }
    // 正在播放时对疑似插话做额外确认，避免短促噪声直接取消回答。
    private fun confirmInterruption(pcm:ByteArray) {
        if(checkingBarge)return
        checkingBarge=true;val current=generation
        host.io.execute {var own:Call?=null;try {
            if(speakerVerifier.enabled&&!speakerVerifier.matches(pcm))return@execute
            val form=MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file","interruption.wav",wav(pcm).toRequestBody("audio/wav".toMediaType())).addFormDataPart("conversation_id",conversation).build()
            val call=host.api.request(connection,"/voice/transcriptions","POST",body=form);confirmation=call;own=call
            val text=host.api.checked(call.execute()).use {JSONObject(it.body!!.string()).optString("text").trim()}
            host.main.post {if(valid(current)&&!muted&&(text.count {it.isLetterOrDigit()}>=2||text=="停")){interrupt();process(null,text)}}
        }catch(_:Exception){/* Noise or an unconfirmed clip must not stop the current reply. */}
        finally{host.main.post {if(confirmation===own){checkingBarge=false;confirmation=null}}}}
    }
    private fun process(pcm:ByteArray?,recognized:String?=null) {
        busy=true;val current=++generation;phase("正在识别…")
        synchronized(this){ portraitActions="";completedMS=0L }
        host.io.execute {
            var textBuffer=""
            var spoken=0
            fun enqueue(text:String) { val remaining=options.optInt("max_playback_characters",8000).coerceIn(200,16000)-spoken;if(remaining>0) { val part=text.take(remaining);spoken+=part.length;queueSpeech(part,current) } }
            try {
                val chatCall=if(pcm==null&&recognized==null) {
                    phase("正在想…");host.api.request(connection,"/conversations/$conversation/call-opening?avatar_view=$portraitView","POST",obj())
                } else {
                    val text=recognized?:run {
                        val multipart=MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file","voice.wav",wav(pcm!!).toRequestBody("audio/wav".toMediaType())).addFormDataPart("conversation_id",conversation).build()
                        val transcribe=host.api.request(connection,"/voice/transcriptions","POST",body=multipart);request=transcribe
                        host.api.checked(transcribe.execute()).use {JSONObject(it.body!!.string()).getString("text")}
                    }
                    if(!valid(current))return@execute
                    caption(text);phase("正在想…")
                    host.api.request(connection,"/conversations/$conversation/messages?avatar_view=$portraitView","POST",obj("content" to text,"client_context" to host.privacy.snapshot()))
                };request=chatCall
                var done=false
                host.api.checked(chatCall.execute()).use { response -> EventStream.read(response.body!!.charStream().buffered()) { type,raw ->
                    if(!valid(current))return@read
                    val data=JSONObject(raw)
                    if(type=="avatar.actions"){
                        synchronized(this){ if(valid(current))portraitActions=avatarPlan(data) }
                        return@read
                    }
                    chat(type,data)
                    if(type=="start")caption("")
                    if(type=="delta") {
                        textBuffer+=data.optString("text")
                        while(true) { val end=textBuffer.indexOfFirst { it in "。！？!?\n" };if(end<0 && textBuffer.length<180)break;val count=if(end in 0..219)end+1 else minOf(180,textBuffer.length);val sentence=textBuffer.take(count);textBuffer=textBuffer.drop(count);enqueue(sentence) }
                    }
                    if(type=="done")done=true
                } }
                if(!valid(current))return@execute
                check(done) { "语音聊天连接中断" };if(textBuffer.isNotBlank())enqueue(textBuffer)
                speaker.execute { if(valid(current)) { busy=false;phase("正在听你说…") } }
            } catch(e:Exception) { if(valid(current)) { busy=false;error(host.friendly(e));phase("正在听你说…") } }
        }
    }
    // 将可朗读的回复片段排队，生成速度和实际播放速度可以不同。
    private fun queueSpeech(text:String,current:Int) {
        if(text.isBlank())return
        speaker.execute {
            var file:File?=null
            var ownedPlayer:MediaPlayer?=null
            var ownedRequest:Call?=null
            try {
                if(!valid(current))return@execute
                val call=host.api.request(connection,"/voice/speech","POST",obj("text" to text,"conversation_id" to conversation))
                ownedRequest=call;synthesis=call;if(!valid(current)) { call.cancel();return@execute }
                val data=host.api.checked(call.execute()).use { require(it.header("Content-Type").orEmpty().startsWith("audio/"));it.body!!.bytes() }
                if(!valid(current))return@execute
                file=File.createTempFile("partner-call-",".audio",host.cacheDir).apply { writeBytes(data) }
                val finished=CountDownLatch(1)
                val audio=MediaPlayer().apply { setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_VOICE_COMMUNICATION).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build());setDataSource(file!!.absolutePath);setOnCompletionListener { finished.countDown() };setOnErrorListener { _,_,_->finished.countDown();true };prepare() }
                ownedPlayer=audio
                synchronized(this) { if(!valid(current))return@execute;player=audio;phase("正在说…");audio.start() }
                while(valid(current) && !finished.await(100,TimeUnit.MILLISECONDS)) { }
                synchronized(this) {
                    if(valid(current) && player===audio){
                        completedMS+=audio.duration.coerceAtLeast(0)
                        player=null
                    }
                }
            } catch(e:Exception) { if(valid(current))error("语音播报失败，文字结果已保留："+host.friendly(e)) }
            finally { synchronized(this) { if(player===ownedPlayer)player=null;runCatching { ownedPlayer?.stop() };runCatching { ownedPlayer?.release() } };if(synthesis===ownedRequest)synthesis=null;file?.delete() }
        }
    }
    override fun mute(value:Boolean) { muted=value;reset();if(value)interrupt();caption("");phase(if(value) "已静音" else "正在听你说…") }
    override fun interrupt() { confirmation?.cancel();confirmation=null;checkingBarge=false;generation++;request?.cancel();synthesis?.cancel();synchronized(this) { portraitActions="";runCatching { player?.stop() };player=null };busy=false;reset();phase("正在听你说…") }
    override fun stop() { if(!active)return;active=false;host.main.removeCallbacks(limit);host.main.removeCallbacks(opening);interrupt();PartnerAudioCapture.stop();speaker.shutdownNow();runCatching {host.io.execute {speakerVerifier.close()}};caption("");phase("通话已结束") }
    companion object {
        fun wav(pcm:ByteArray):ByteArray = ByteBuffer.allocate(44+pcm.size).order(ByteOrder.LITTLE_ENDIAN).apply {
            put("RIFF".toByteArray());putInt(36+pcm.size);put("WAVEfmt ".toByteArray());putInt(16);putShort(1);putShort(1);putInt(16000);putInt(32000);putShort(2);putShort(16);put("data".toByteArray());putInt(pcm.size);put(pcm)
        }.array()
    }
}
