package io.partner.companion

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import com.k2fsa.sherpa.onnx.SpeakerEmbeddingExtractor
import com.k2fsa.sherpa.onnx.SpeakerEmbeddingExtractorConfig
import io.partner.companion.audio.SpeakerMath
import org.json.JSONObject
import org.json.JSONArray
import java.io.File
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

// 提取音频特征的接口与具体离线推理实现分开，便于测试校准和匹配流程。
interface SpeakerEmbedder:AutoCloseable {fun extract(pcm:ByteArray):FloatArray}
class OfflineSpeakerEmbedder(context:Context):SpeakerEmbedder {
 private val engine=SpeakerEmbeddingExtractor(context.assets,SpeakerEmbeddingExtractorConfig(model="speaker/campplus.onnx",numThreads=2,debug=false,provider="cpu"))
 override fun extract(pcm:ByteArray):FloatArray {
  require(pcm.size>=32000&&pcm.size<=320000&&pcm.size%2==0){"声音片段太短或无效"}
  val samples=FloatArray(pcm.size/2){i->((pcm[i*2+1].toInt() shl 8)or(pcm[i*2].toInt()and 255)).toShort()/32768f}
  val stream=engine.createStream()
  return try {stream.acceptWaveform(samples,16000);stream.inputFinished();check(engine.isReady(stream)){"声音样本不足"};engine.compute(stream).also {require(it.isNotEmpty()&&it.all {v->v.isFinite()})}}finally{samples.fill(0f);stream.release()}
 }
 override fun close(){engine.release()}
}
// 在本机保存和删除校准特征，通话时读取特征用于比较，无需上传注册录音。
object VoiceprintStore {
 const val MODEL="campplus-zh-en-53cab20b"
 private fun file(c:Context)=File(c.filesDir,"voiceprint.enc")
 private fun key():SecretKey{val store=KeyStore.getInstance("AndroidKeyStore").apply {load(null)};return (store.getKey("partner-voiceprint-v1",null)as? SecretKey)?:KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES,"AndroidKeyStore").apply {init(KeyGenParameterSpec.Builder("partner-voiceprint-v1",KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())}.generateKey()}
 fun exists(c:Context)=file(c).isFile
 fun save(c:Context,vector:FloatArray){require(vector.size in 64..2048&&vector.all {it.isFinite()});val json=obj("model" to MODEL,"embedding" to JSONArray(vector.toList())).toString().toByteArray();val cipher=Cipher.getInstance("AES/GCM/NoPadding").apply {init(Cipher.ENCRYPT_MODE,key());updateAAD(MODEL.toByteArray())};val atomic=android.util.AtomicFile(file(c));val stream=atomic.startWrite();try {stream.write(cipher.iv+cipher.doFinal(json));atomic.finishWrite(stream)}catch(e:Exception){atomic.failWrite(stream);throw e}finally{json.fill(0)}}
 fun read(c:Context):FloatArray?=runCatching {val bytes=file(c).readBytes();require(bytes.size in 29..40000);val cipher=Cipher.getInstance("AES/GCM/NoPadding").apply {init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,bytes.copyOfRange(0,12)));updateAAD(MODEL.toByteArray())};val raw=cipher.doFinal(bytes.copyOfRange(12,bytes.size));val value=try {JSONObject(String(raw))}finally{raw.fill(0)};require(value.getString("model")==MODEL);val v=value.getJSONArray("embedding");FloatArray(v.length()){v.getDouble(it).toFloat()}.also {require(it.size in 64..2048&&it.all {n->n.isFinite()})}}.getOrNull()
 fun delete(c:Context){android.util.AtomicFile(file(c)).delete();c.getSharedPreferences("partner-client",Context.MODE_PRIVATE).edit().putBoolean("voiceprint.enabled",false).apply()}
}
// 使用用户校准的向量判断当前音频与本人声音的接近程度，结果仅用于通话交互。
class CallSpeakerVerifier(private val host:MainActivity,private val factory:()->SpeakerEmbedder={OfflineSpeakerEmbedder(host)}):AutoCloseable {
 val enabled=host.store.enabled("voiceprint.enabled",false)&&host.privacy.allowed("voiceprint")
 private var engine:SpeakerEmbedder?=null
 private var reference:FloatArray?=null
 private var loaded=false
 @Synchronized fun matches(pcm:ByteArray):Boolean {
  if(!enabled)return true
  if(!host.privacy.allowed("voiceprint"))return false
  if(!loaded){loaded=true;reference=VoiceprintStore.read(host)}
  val saved=reference?:return false
  return runCatching {val extractor=engine?:factory().also {engine=it};val clipped=pcm.copyOfRange(0,minOf(pcm.size,96000));val vector=try {extractor.extract(clipped)}finally{clipped.fill(0)};val score=SpeakerMath.cosine(saved,vector);vector.fill(0f);score>=host.store.preferences.getFloat("voiceprint.threshold",.60f).coerceIn(.40f,.85f)}.getOrDefault(false)
 }
 @Synchronized override fun close(){reference?.fill(0f);reference=null;engine?.close();engine=null}
}
