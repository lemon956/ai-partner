package io.partner.companion.audio

import java.io.ByteArrayOutputStream
import kotlin.math.sqrt

object SpeakerMath {
 fun cosine(a:FloatArray,b:FloatArray):Double {
  if(a.size!=b.size||a.isEmpty()||a.any {!it.isFinite()}||b.any {!it.isFinite()})return -1.0
  var ab=0.0;var aa=0.0;var bb=0.0
  a.indices.forEach {ab+=a[it]*b[it].toDouble();aa+=a[it]*a[it].toDouble();bb+=b[it]*b[it].toDouble()}
  return if(aa<=0||bb<=0)-1.0 else (ab/sqrt(aa*bb)).coerceIn(-1.0,1.0)
 }
 fun voicedMS(pcm:ByteArray):Int {var total=0;var start=0;while(start+640<=pcm.size){var energy=0.0;for(i in start until start+640 step 2){val n=((pcm[i+1].toInt() shl 8)or(pcm[i].toInt()and 255)).toShort()/32768.0;energy+=n*n};if(sqrt(energy/320)>.012)total+=20;start+=640};return total}
}
// 助手播报期间先积累足够的音频再核对声纹，只有通过检查的片段才送入识别。
/** Only verified blocks reach ASR during a reply. Never infer identity from volume alone. */
class SpeakerGuard(private val verify:(ByteArray)->Boolean,private val blockBytes:Int=38400){
 private var buffer=ByteArrayOutputStream()
 fun filter(pcm:ByteArray,duringReply:Boolean):ByteArray {
  if(!duringReply){reset();return pcm}
  buffer.write(pcm)
  if(buffer.size()<blockBytes)return ByteArray(0)
  val clip=buffer.toByteArray();buffer.reset()
  val allowed=SpeakerMath.voicedMS(clip)>=600&&runCatching {verify(clip)}.getOrDefault(false)
  return if(allowed)clip else ByteArray(clip.size).also {clip.fill(0)}
 }
 fun reset(){val bytes=buffer.toByteArray();bytes.fill(0);buffer.reset()}
}
