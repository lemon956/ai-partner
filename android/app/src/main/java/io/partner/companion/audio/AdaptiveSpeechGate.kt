package io.partner.companion.audio

import kotlin.math.sqrt

// 通过短时能量和环境底噪判断是否存在持续声音，具体说话人和语义由其他模块判断。
/** An adaptive energy guard, not speaker identification or a substitute for ASR. */
class AdaptiveSpeechGate(private val minimum:Double,private val requiredMS:Int=480) {
    private val floor=ArrayDeque<Double>()
    private var sustained=0
    fun reset(){sustained=0}
    fun accept(pcm:ByteArray,learn:Boolean=true):Boolean {
        if(pcm.size<2)return false
        var squares=0.0
        for(i in 0 until pcm.size-1 step 2){val n=((pcm[i+1].toInt() shl 8) or (pcm[i].toInt() and 255)).toShort()/32768.0;squares+=n*n}
        val rms=sqrt(squares/(pcm.size/2))
        // 取近期能量的较低分位估计环境噪声，阈值同时受最低音量约束，降低突发噪声误触发。
        val noise=if(floor.size<8)minimum/3 else floor.sorted()[floor.size/5]
        val loud=rms>maxOf(minimum,noise*3.0)
        if(learn&&(!loud||sustained==0)){floor.addLast(rms);while(floor.size>50)floor.removeFirst()}
        sustained=if(loud)sustained+pcm.size*1000/32000 else maxOf(0,sustained-80)
        return sustained>=requiredMS
    }
}
