package io.partner.companion.audio

import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import android.util.Base64
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean

object PartnerPCMPlayback {
    private val lock=Any()
    private var generation=0
    private var track:AudioTrack?=null
    private var written=0L
    // 只保留与播放头位置对应的粗略能量，用于同步口型，无需为动画额外缓存整段声音。
    // Coarse energy envelope keyed to the output head, without retaining audio.
    private val levels=ArrayDeque<Pair<Long,Float>>()
    @Volatile var portraitPositionMS=-1L
        private set
    @Volatile var portraitLevel=0f
        private set
    private val waiting=mutableListOf<Pair<Long,(String)->Unit>>()
    private val writer=Executors.newSingleThreadExecutor()
    private val clock=Executors.newSingleThreadScheduledExecutor()
    private var tick:ScheduledFuture<*>?=null
    // 根据音频设备实际播放的帧数推进形象时钟，避免网络提前到达的分片让口型快于声音。
    private fun startClock() {
        if(tick!=null)return
        tick=clock.scheduleWithFixedDelay({
            val callbacks=mutableListOf<(String)->Unit>()
            synchronized(lock) {
                val played=runCatching { track?.playbackHeadPosition?.toLong()?.and(0xffffffffL)?.times(2) ?: 0 }.getOrDefault(0)
                // 24 kHz, mono PCM16. Count only frames the device has played.
                portraitPositionMS=if(played in 1 until written) played/48 else -1L
                while(levels.isNotEmpty() && levels.first().first<=played)levels.removeFirst()
                portraitLevel=levels.firstOrNull()?.second?:0f
                val iterator=waiting.iterator()
                while(iterator.hasNext()) { val item=iterator.next();if(item.first<=played) { callbacks.add(item.second);iterator.remove() } }
            }
            callbacks.forEach { it("") }
        },20,20,TimeUnit.MILLISECONDS)
    }
    // 清空队列时使原代次的待播放任务失效，用于插话、取消和通话结束。
    fun clear() {
        val callbacks:List<(String)->Unit>
        val old:AudioTrack?
        synchronized(lock) {
            generation++;callbacks=waiting.map { it.second };waiting.clear();written=0;levels.clear();portraitLevel=0f;portraitPositionMS=-1L
            old=track;track=null;tick?.cancel(false);tick=null
        }
        runCatching { old?.pause();old?.flush();old?.release() }
        callbacks.forEach { it("") }
    }
    // 依次写入音频片段，播放回执用于服务端流量控制，不能在刚收到数据时就确认播放。
    fun write(base64:String,rate:Int,played:(String)->Unit) {
        val current=synchronized(lock) { generation }
        val once=AtomicBoolean(false)
        val complete:(String)->Unit={ message -> if(once.compareAndSet(false,true))played(message) }
        writer.execute {
            try {
                require(rate==24000)
                val bytes=Base64.decode(base64,Base64.DEFAULT)
                require(bytes.isNotEmpty() && bytes.size%2==0 && bytes.size<=7680)
                val audio=synchronized(lock) {
                    if(current!=generation)null else {
                        if(track==null) {
                            val minimum=AudioTrack.getMinBufferSize(rate,AudioFormat.CHANNEL_OUT_MONO,AudioFormat.ENCODING_PCM_16BIT)
                            track=AudioTrack.Builder().setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_VOICE_COMMUNICATION).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build())
                                .setAudioFormat(AudioFormat.Builder().setSampleRate(rate).setEncoding(AudioFormat.ENCODING_PCM_16BIT).setChannelMask(AudioFormat.CHANNEL_OUT_MONO).build())
                                .setTransferMode(AudioTrack.MODE_STREAM).setBufferSizeInBytes(maxOf(minimum,rate/5*2)).build().apply { play() }
                            startClock()
                        }
                        track
                    }
                }
                if(audio==null) { complete("");return@execute }
                var offset=0
                while(offset<bytes.size) {
                    if(synchronized(lock) { current!=generation }) { complete("");return@execute }
                    val count=audio.write(bytes,offset,bytes.size-offset,AudioTrack.WRITE_BLOCKING)
                    check(count>0);offset+=count
                }
                val stale=synchronized(lock) { if(current!=generation)true else { if(io.partner.companion.BuildConfig.DEBUG){
                    for(start in bytes.indices step 1440){
                        val end=minOf(bytes.size,start+1440)
                        var power=0.0
                        for(i in start until end step 2){
                            val sample=((bytes[i].toInt() and 255) or (bytes[i+1].toInt() shl 8))/32768.0
                            power+=sample*sample
                        }
                        levels.addLast(written+end to ((kotlin.math.sqrt(power*2/(end-start))-.006)*7).toFloat().coerceIn(0f,1f))
                    }
                }
                written+=bytes.size;waiting.add(written to complete);false } }
                if(stale)complete("")
            } catch(e:Exception) { complete(if(synchronized(lock) { current!=generation }) "" else "实时音频播放失败") }
        }
    }
}
