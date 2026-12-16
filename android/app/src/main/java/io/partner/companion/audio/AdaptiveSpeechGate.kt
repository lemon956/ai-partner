package io.partner.companion.audio

import kotlin.math.sqrt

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
        val noise=if(floor.size<8)minimum/3 else floor.sorted()[floor.size/5]
        val loud=rms>maxOf(minimum,noise*3.0)
        if(learn&&(!loud||sustained==0)){floor.addLast(rms);while(floor.size>50)floor.removeFirst()}
        sustained=if(loud)sustained+pcm.size*1000/32000 else maxOf(0,sustained-80)
        return sustained>=requiredMS
    }
}
