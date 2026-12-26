package io.partner.companion.audio
import android.content.Context
import android.media.AudioManager
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import android.media.audiofx.AcousticEchoCanceler
import android.media.audiofx.NoiseSuppressor
import android.os.Handler
import android.os.Looper
import android.util.Base64
import org.json.JSONObject

// 负责底层录音设备的启动和释放。通过代次区分录音实例，防止旧采集线程继续投递数据。
object PartnerAudioCapture {
 @Volatile private var generation=0
 private var recorder:AudioRecord?=null
 private var manager:AudioManager?=null;private var oldMode=AudioManager.MODE_NORMAL
 private var focus:AudioFocusRequest?=null
 @Synchronized @JvmStatic fun stop(){generation++;try{recorder?.stop()}catch(_:Exception){};recorder=null;focus?.let{manager?.abandonAudioFocusRequest(it)};focus=null;manager?.clearCommunicationDevice();manager?.mode=oldMode;manager=null}
 @Synchronized @JvmStatic fun start(context:Context,callback:(String)->Unit):String{
  stop();val current=generation;val handler=Handler(Looper.getMainLooper())
  return try{
   if(context.checkSelfPermission(android.Manifest.permission.RECORD_AUDIO)!=android.content.pm.PackageManager.PERMISSION_GRANTED)return "{\"ok\":false,\"error\":\"未授予麦克风权限\"}"
   manager=context.getSystemService(Context.AUDIO_SERVICE) as AudioManager;oldMode=manager!!.mode;manager!!.mode=AudioManager.MODE_IN_COMMUNICATION
   focus=AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT).setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_VOICE_COMMUNICATION).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build()).setOnAudioFocusChangeListener { change ->
    if((change==AudioManager.AUDIOFOCUS_LOSS||change==AudioManager.AUDIOFOCUS_LOSS_TRANSIENT)&&generation==current){stop();handler.post{callback("{\"error\":\"系统音频被占用，麦克风采集已停止，请重试\"}")}}
   }.build()
   check(manager!!.requestAudioFocus(focus!!)==AudioManager.AUDIOFOCUS_REQUEST_GRANTED)
   val minimum=AudioRecord.getMinBufferSize(16000,AudioFormat.CHANNEL_IN_MONO,AudioFormat.ENCODING_PCM_16BIT)
   check(minimum>0)
   val audio=AudioRecord.Builder().setAudioSource(MediaRecorder.AudioSource.VOICE_COMMUNICATION).setAudioFormat(AudioFormat.Builder().setSampleRate(16000).setChannelMask(AudioFormat.CHANNEL_IN_MONO).setEncoding(AudioFormat.ENCODING_PCM_16BIT).build()).setBufferSizeInBytes(maxOf(minimum*2,6400)).build()
   check(audio.state==AudioRecord.STATE_INITIALIZED);recorder=audio
   val echo=if(AcousticEchoCanceler.isAvailable())AcousticEchoCanceler.create(audio.audioSessionId)?.apply{enabled=true}else null
   val noise=if(NoiseSuppressor.isAvailable())NoiseSuppressor.create(audio.audioSessionId)?.apply{enabled=true}else null
   audio.startRecording()
   Thread({
    try{val frame=ByteArray(1280);while(generation==current){val count=audio.read(frame,0,frame.size,AudioRecord.READ_BLOCKING);if(count<0)error("收音中断");if(count>0){val raw=JSONObject().put("sample_rate",16000).put("pcm",Base64.encodeToString(frame,0,count,Base64.NO_WRAP)).toString();handler.post{if(generation==current)callback(raw)}}}}
    catch(_:Exception){handler.post{if(generation==current)callback("{\"error\":\"麦克风采集中断\"}")}}
    finally{echo?.release();noise?.release();try{audio.stop()}catch(_:Exception){};audio.release()}
   },"partner-pcm").start()
   "{\"ok\":true}"
  }catch(_:Exception){try{recorder?.release()}catch(_:Exception){};stop();"{\"ok\":false,\"error\":\"设备无法启动持续收音\"}"}
 }
}
