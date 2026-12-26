package io.partner.companion

import android.Manifest
import android.os.SystemClock
import io.partner.companion.audio.PartnerAudioCapture
import io.partner.companion.audio.SpeakerMath
import org.json.JSONObject
import java.io.ByteArrayOutputStream

fun MainActivity.showCallSettings(){
 body.removeAllViews();setToolbar("通话设置")
 sectionTitle("通话体验")
 if(CallPortrait.available(this))listRow(body,"通话形象",companionDisplayName()+" · 半身预览与本机适配建议","leaf"){CallPortrait(this).menu()}
 preferenceToggle(body,"接通提示音","callTones");preferenceToggle(body,"显示实时字幕","liveCaptions");preferenceToggle(body,"允许自动插话","bargeIn")
 sectionTitle("本人声纹")
 val exists=VoiceprintStore.exists(this)
 body.addView(label(if(exists)"已录入本人声音"else "尚未录入",18,true))
 body.addView(caption("使用本机离线模型验证插话者。约增加1.2秒判断时间；旁人混说或远距离时仍可能误判，手动打断始终可用。"))
 val enabled=AppSwitch(this).apply {contentDescription="仅允许匹配本人声纹的声音自动打断";isChecked=store.enabled("voiceprint.enabled",false)&&privacy.allowed("voiceprint");setOnCheckedChangeListener {_,value->if(value&&!exists){isChecked=false;toast("请先录入本人声音")}else if(value&&!privacy.allowed("voiceprint")){isChecked=false;requestPrivacyGrant("voiceprint"){showCallSettings()}}else store.preferences.edit().putBoolean("voiceprint.enabled",value).apply()}}
 val lane=row();lane.addView(label("本人声音验证",17,true),android.widget.LinearLayout.LayoutParams(0,-2,1f));lane.addView(enabled,android.widget.LinearLayout.LayoutParams(dp(56),dp(48)));body.addView(lane)
 body.addView(primaryButton(if(exists)"重新录入声音"else "录入本人声音"){requirePrivacyAccess("voiceprint","仅在本机保存声纹特征，用于过滤旁人的插话。 "){permission(arrayOf(Manifest.permission.RECORD_AUDIO)){startVoiceprintEnrollment()}}})
 if(exists){listRow(body,"匹配严格度",when(store.preferences.getFloat("voiceprint.threshold",.60f)){.5f->"较宽松";.7f->"更严格";else->"平衡"},"more"){choose("声纹匹配严格度",listOf("较宽松：更容易响应本人","平衡","更严格：更容易漏掉本人")){index->store.preferences.edit().putFloat("voiceprint.threshold",listOf(.5f,.6f,.7f)[index]).apply();showCallSettings()}}
 body.addView(button("删除本机声纹"){VoiceprintStore.delete(this);showCallSettings();toast("已删除声纹，恢复普通插话策略")})}
 body.addView(caption("原始录音不保存、不上传；仅将声纹特征加密保存在本机。关闭访问开关可停用，删除后需要重新录入。声纹不用于身份登录或安全认证。"))
}
// 声纹校准在设备侧采集短语音，完成或取消时都需停止占用麦克风。
fun MainActivity.startVoiceprintEnrollment(){
 if(call!=null||callConnecting||media.isRecording()){toast("请先结束通话或录音");return}
 var alive=true;var capturing=true;val audio=ByteArrayOutputStream();val started=SystemClock.elapsedRealtime()
 var dialog:android.app.Dialog?=null;var ticker:Runnable?=null
 fun cancel(){if(!alive)return;alive=false;capturing=false;PartnerAudioCapture.stop();ticker?.let {main.removeCallbacks(it)};voiceprintCalibrationCancel=null}
 fun finish(){
  if(!alive||!capturing)return;capturing=false;PartnerAudioCapture.stop();ticker?.let {main.removeCallbacks(it)}
  val pcm=audio.toByteArray();val status=(dialog?.window?.decorView?.findViewWithTag<android.widget.TextView>("voiceprint-status"))
  status?.text="正在本机计算声纹…"
  io.execute {val result=runCatching {
    require(SpeakerMath.voicedMS(pcm)>=3000){"有效说话时间不足，请靠近手机并连续说话"}
    OfflineSpeakerEmbedder(this).use {engine->val cut=pcm.size/4*2;val a=engine.extract(pcm.copyOfRange(0,cut));val b=engine.extract(pcm.copyOfRange(cut,pcm.size));require(SpeakerMath.cosine(a,b)>=.60){"两段声音差异较大，请在安静环境由本人重新录入"};FloatArray(a.size){(a[it]+b[it])/2}.also {a.fill(0f);b.fill(0f)}}
   };pcm.fill(0)
   main.post {if(!alive||isDestroyed||!foreground||!privacy.allowed("voiceprint")||!privacy.allowed("microphone")){result.getOrNull()?.fill(0f);cancel();return@post}
    result.onSuccess {vector->try {VoiceprintStore.save(this,vector);store.preferences.edit().putBoolean("voiceprint.enabled",true).apply();dialog?.dismiss();toast("声纹已保存在本机");showCallSettings()}catch(e:Exception){status?.text="声纹保存失败，可关闭后重试：${friendly(e)}"}finally{vector.fill(0f)}}.onFailure {status?.text="录入未完成：${it.message}。关闭后可重新录入。"}
   }
  }
 }
 dialog=sheet("录入本人声音"){d->
  addView(label("请在安静环境，由本人说约8秒钟。",17,true))
  addView(label("今天我想和你聊聊最近的生活，也说说接下来想做的一件小事。",17))
  addView(caption("正在准备麦克风…").apply {tag="voiceprint-status"})
  addView(button("取消录入"){d.dismiss()})
 }
 val status=dialog!!.window!!.decorView.findViewWithTag<android.widget.TextView>("voiceprint-status")
 dialog!!.setOnDismissListener {cancel()};voiceprintCalibrationCancel={dialog?.dismiss();cancel()}
 val opened=JSONObject(PartnerAudioCapture.start(this){raw->if(alive&&capturing){val frame=JSONObject(raw);if(frame.has("error")){status.text=frame.optString("error");cancel()}else {val pcm=android.util.Base64.decode(frame.getString("pcm"),android.util.Base64.DEFAULT);if(audio.size()+pcm.size<=256000)audio.write(pcm);if(audio.size()>=256000)finish()}}})
 if(!opened.optBoolean("ok")){status.text=opened.optString("error","麦克风无法启动");cancel();return}
 ticker=object:Runnable{override fun run(){if(!alive||!capturing)return;val seconds=((SystemClock.elapsedRealtime()-started)/1000).toInt();status.text="正在录入 · ${(8-seconds).coerceAtLeast(0)}秒";if(seconds>=8)finish()else main.postDelayed(this,250)}}.also {it.run()}
}
