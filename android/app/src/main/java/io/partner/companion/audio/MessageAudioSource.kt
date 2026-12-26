package io.partner.companion.audio

import android.content.Context
import android.util.Base64
import org.json.JSONObject

// 聊天语音消息只依赖开始、停止和采集结果，底层录音实现可独立替换。
/** Keeps microphone capture separate from buffering, upload and recording lifecycle. */
interface MessageAudioSource {
    fun start(context:Context,onFrame:(ByteArray)->Unit,onError:(String)->Unit):String?
    fun stop()
}

object AndroidMessageAudioSource:MessageAudioSource {
    override fun start(context:Context,onFrame:(ByteArray)->Unit,onError:(String)->Unit):String? {
        val result=JSONObject(PartnerAudioCapture.start(context) { raw ->
            try {
                val frame=JSONObject(raw)
                if(frame.has("error"))onError(frame.getString("error"))
                else {
                    require(frame.getInt("sample_rate")==16000) { "麦克风采样率不受支持" }
                    onFrame(Base64.decode(frame.getString("pcm"),Base64.DEFAULT))
                }
            } catch(e:Exception) { onError(e.message ?: "麦克风采集失败") }
        })
        return if(result.optBoolean("ok"))null else result.optString("error","无法启动麦克风")
    }
    override fun stop() { PartnerAudioCapture.stop() }
}
