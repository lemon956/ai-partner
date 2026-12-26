package io.partner.companion

import android.util.Base64
import io.partner.companion.audio.PartnerAudioCapture
import io.partner.companion.audio.PartnerPCMPlayback
import okhttp3.*
import okio.ByteString.Companion.toByteString
import org.json.JSONObject
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import kotlin.math.sqrt

// 安卓负责采集、发送和播放 PCM。服务端负责最终转写、聊天、记忆、工具以及流式语音合成。
/** Streams microphone PCM to Go. Go owns final ASR -> chat/memory/tools -> streamed TTS. */
class NativeVoice(
    private val host:MainActivity, private val api:ApiClient, private val connection:Connection,
    private val conversation:String, private val bargeIn:Boolean, private val threshold:Double,
    private val interruptionMode:String="confirmed", private val interruptionMS:Int=480,
    private val phase:(String)->Unit, private val caption:(String)->Unit,
    private val chat:(String,JSONObject)->Unit, private val error:(String)->Unit
):VoiceSession {
    private val lock=Any()
    @Volatile private var active=true
    private var socket:WebSocket?=null
    private var contextUpdates:Boolean?=null
    private var lastContext=""
    private var portraitUpdates=false
    private var portraitView="off"
    override fun setPortrait(view:String) {
        synchronized(lock) {
            portraitView=view
            if(portraitUpdates)send(obj("type" to "session.portrait","view" to view))
        }
    }
    private var ready=false
    private var muted=false
    private var turn=0L
    private var interrupted=false
    @Volatile override var portraitActions=""
        private set
    override val portraitPositionMS:Long get()=PartnerPCMPlayback.portraitPositionMS
    private var responseDone=true
    private var audioDone=true
    private var queued=0
    private var pending=ByteArray(0)
    private var speechMS=0
    private val speechGate=io.partner.companion.audio.AdaptiveSpeechGate(threshold,interruptionMS)
    private val speakerVerifier=CallSpeakerVerifier(host)
    private val speakerGuard=io.partner.companion.audio.SpeakerGuard(verify={speakerVerifier.matches(it)})
    private val inputWorker=object:java.util.concurrent.ThreadPoolExecutor(1,1,0L,TimeUnit.MILLISECONDS,java.util.concurrent.ArrayBlockingQueue<Runnable>(64),java.util.concurrent.ThreadPoolExecutor.DiscardPolicy()){override fun terminated(){speakerGuard.reset();speakerVerifier.close();super.terminated()}}
    private val heartbeat=Executors.newSingleThreadScheduledExecutor()
    // 先通过已登录连接申请本次通话的票据，再建立实时通道，失败时释放通话资源。
    override fun start() {
        phase("正在连接…")
        host.io.execute {
            try {
                val initial=host.privacy.snapshot()
                synchronized(lock){lastContext=initial.toString()}
                val ticket=api.objectValue(connection,"/voice/sessions","POST",obj("conversation_id" to conversation,"client_context" to initial)).getString("ticket")
                if(!valid())return@execute
                val address=connection.base.replaceFirst("https:","wss:").replaceFirst("http:","ws:")+"/api/voice/realtime?ticket="+java.net.URLEncoder.encode(ticket,"UTF-8")
                val ws=api.http.newWebSocket(Request.Builder().url(address).build(),object:WebSocketListener() {
                    override fun onMessage(webSocket:WebSocket,text:String) { if(valid())receive(text) }
                    override fun onMessage(webSocket:WebSocket,bytes:okio.ByteString) { fail("语音服务返回了无效消息") }
                    override fun onFailure(webSocket:WebSocket,t:Throwable,response:Response?) { if(active)fail(when(response?.code){
                        401->"语音连接凭据失效，请重新拨打"
                        403->"语音握手被拒绝（HTTP 403），请检查服务地址与来源设置"
                        400,404,426,502->"语音握手失败（HTTP ${response.code}），请检查网关 WebSocket 转发"
                        else->if(t is javax.net.ssl.SSLException)"语音服务证书校验失败" else "语音连接中断，请检查网络和后端服务"
                    }) }
                    override fun onClosed(webSocket:WebSocket,code:Int,reason:String) { if(active)fail("通话连接已断开，请重新拨打。") }
                })
                synchronized(lock) { if(active)socket=ws else ws.cancel() }
                heartbeat.scheduleWithFixedDelay({ send(obj("type" to "ping")) },10,10,TimeUnit.SECONDS)
                heartbeat.schedule({ if(active && !ready)fail("实时语音连接超时") },20,TimeUnit.SECONDS)
            } catch(e:Exception) { if(active)fail(host.friendly(e)) }
        }
    }
    // 异步事件可能在挂断或切换服务后才返回，更新前核对活动状态和连接版本。
    private fun valid() = active && host.store.current().revision==connection.revision
    private fun send(value:JSONObject) { synchronized(lock) { if(active)socket?.send(value.toString()) } }
    override fun refreshContext() {
        if(!valid())return
        val snapshot=host.privacy.snapshot()
        val raw=snapshot.toString()
        synchronized(lock) {
            val supported=contextUpdates?:return
            if(!valid() || lastContext==raw)return
            if(!supported) {
                lastContext=raw
                host.main.post {if(valid())host.toast("当前后端不支持通话中更新权限，请重新拨打或更新后端")}
                return
            }
            if(socket?.send(obj("type" to "session.context","client_context" to snapshot).toString())==true)lastContext=raw
        }
    }
    // 模型回答结束与最后一段声音播放完毕是两个时刻，只有播放队列清空后才回到空闲状态。
    private fun idle() { if(responseDone && audioDone && queued==0)phase(if(muted) "已静音" else "正在听你说…") }
    // 按事件类型驱动字幕、形象、权限与音频队列，旧轮次的音频不得覆盖当前回复。
    private fun receive(text:String) {
        try { synchronized(lock) {
            require(text.length<=3*1024*1024) { "语音片段过大" }
            val value=JSONObject(text); val type=value.getString("type"); val data=value.optJSONObject("data") ?: JSONObject()
            when(type) {
                "session.ready" -> {
                    contextUpdates=data.optBoolean("context_update")
                    portraitUpdates=data.optBoolean("portrait_update")
                    setPortrait(portraitView)
                    ready=true;phase("通话已接通");idle()
                    host.main.post { if(valid()) {
                        refreshContext()
                        val result=JSONObject(PartnerAudioCapture.start(host) { raw ->
                            if(valid()) { val frame=JSONObject(raw); if(frame.has("error"))fail(frame.optString("error")) else push(Base64.decode(frame.getString("pcm"),Base64.DEFAULT)) }
                        })
                        if(!result.optBoolean("ok"))fail(result.optString("error","麦克风启动失败"))
                    } }; if(muted)mute(true);return
                }
                "session.context.updated" -> return
                "session.context.rejected" -> {
                    host.main.post {if(valid())host.toast("权限状态更新失败，请重新拨打")}
                    return
                }
                "input.ready" -> { ready=true;idle();return }
                "input.speech" -> { if(!muted&&responseDone&&audioDone&&queued==0)phase("正在听…");return }
                "asr.partial","asr.final" -> { if(!muted && ready)caption(data.optString("text"));return }
                "response.interrupted" -> { if(data.optLong("turn_id")==turn) { turn=0;queued=0;audioDone=true;responseDone=true;portraitActions="";PartnerPCMPlayback.clear();chat("done",obj("status" to "interrupted","memory_queued" to false));idle() };return }
                "response.start" -> { turn=value.getLong("turn_id"); require(turn>0); interrupted=false;responseDone=false;audioDone=false;queued=0;speechMS=0;portraitActions="";PartnerPCMPlayback.clear();phase("正在想…");return }
                "error" -> { fail(data.optString("message","实时语音失败"));return }
                "warning" -> { error(data.optString("message","语音播报未完成，文字仍保留"));return }
            }
            if(value.optLong("turn_id")!=turn || turn<=0)return
            when(type) {
                "chat.event" -> {
                    val event=data.getString("event")
                    val payload=data.getJSONObject("data")
                    if(event=="avatar.actions"){
                        if(!interrupted)portraitActions=avatarPlan(payload)
                        return
                    }
                    if(event=="start")caption("")
                    chat(event,payload)
                }
                "audio.delta" -> {
                    if(interrupted)return
                    require(data.getInt("sample_rate")==24000)
                    val audio=data.getString("audio");val bytes=Base64.decode(audio,Base64.DEFAULT);require(bytes.isNotEmpty() && bytes.size%2==0 && bytes.size<=7680)
                    require(++queued<=64) { "播放积压，请重新拨打" };phase("正在说…");val current=turn
                    PartnerPCMPlayback.write(audio,24000) { message -> synchronized(lock) {
                        if(!valid() || turn!=current || interrupted)return@synchronized
                        if(message.isNotEmpty()) { fail(message);return@synchronized }
                        queued--;send(obj("type" to "audio.ack","turn_id" to current,"bytes" to bytes.size));idle()
                    } }
                }
                "audio.done" -> { audioDone=true;idle() }
                "response.done" -> { responseDone=true;idle() }
            }
        } } catch(e:Exception) { fail(e.message ?: "实时语音协议异常") }
    }
    // 在麦克风采集线程之外处理声纹筛选，降低识别耗时对连续收音的影响。
    private fun push(bytes:ByteArray) {
      if(!active||inputWorker.isShutdown)return
      runCatching {inputWorker.execute {
        val shouldVerify=synchronized(lock){active&&ready&&!muted&&(!responseDone||!audioDone||queued>0)&&bargeIn&&interruptionMode!="manual"&&speakerVerifier.enabled}
        val verified=if(speakerVerifier.enabled)speakerGuard.filter(bytes,shouldVerify)else bytes
        if(verified.isEmpty())return@execute
        pushVerified(verified)
      }}
    }
    // 发送通过检查的分片前再次核对静音和会话状态，避免异步验证期间用户已经挂断。
    private fun pushVerified(bytes:ByteArray) { synchronized(lock) {
        if(!valid() || !ready || muted)return
        val speaking=!responseDone || !audioDone || queued>0
        val sustained=speechGate.accept(bytes,!speaking)
        if(speaking&&bargeIn&&interruptionMode=="adaptive"&&!speakerVerifier.enabled&&!interrupted&&sustained)interrupt()
        val input=if(speaking && (!bargeIn||interruptionMode=="manual")) ByteArray(bytes.size) else bytes
        pending+=input
        while(pending.size>=1280) {
            val frame=pending.copyOfRange(0,1280);pending=pending.copyOfRange(1280,pending.size)
            val ws=socket ?: continue
            if(ws.queueSize()>256*1024 || !ws.send(frame.toByteString())) { fail("语音网络积压，请重新拨打");return }
        }
    } }
    override fun mute(value:Boolean) { synchronized(lock) { muted=value;ready=false;pending=ByteArray(0);caption("");send(obj("type" to "input.mute","muted" to value));phase(if(value) "已静音" else "正在恢复收音…") } }
    // 打断需要同时清理本机待播放内容和通知服务端停止生成，避免收到后续分片又接着播放。
    override fun interrupt() { synchronized(lock) { if(!active)return;interrupted=true;queued=0;portraitActions="";PartnerPCMPlayback.clear();send(obj("type" to "response.interrupt")) } }
    override fun stop() { synchronized(lock) {
        if(!active)return
        send(obj("type" to "session.stop"));active=false;ready=false;pending=ByteArray(0);heartbeat.shutdownNow();inputWorker.shutdownNow();socket?.close(1000,"hangup");socket=null
        PartnerAudioCapture.stop();portraitActions="";PartnerPCMPlayback.clear();caption("");phase("通话已结束")
    } }
    private fun fail(message:String) { if(!active)return;stop();error(message) }
}
