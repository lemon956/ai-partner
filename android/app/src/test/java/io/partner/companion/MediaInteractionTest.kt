package io.partner.companion

import android.graphics.Bitmap
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import io.partner.companion.audio.AdaptiveSpeechGate
import org.json.JSONArray
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class MediaInteractionTest {
 private fun views(v:View):List<View> = listOf(v)+if(v is ViewGroup)(0 until v.childCount).flatMap {views(v.getChildAt(it))}else emptyList()
 private fun activity(block:(MainActivity)->Unit){val controller=Robolectric.buildActivity(MainActivity::class.java).setup();try{shadowOf(Looper.getMainLooper()).idle();block(controller.get())}finally{controller.pause().stop().destroy()}}
 // 自己和助手发送的语音条都要默认收起转写文字，只有用户主动选择时才展开。
 @Test fun userAndAssistantAudioBothHideTranscriptUntilLongPress()=activity {host->
  for(role in listOf("user","assistant"))host.messages.add(obj("id" to role,"role" to role,"content" to "$role 的转写文字","status" to "completed","audio" to obj("duration_ms" to 3000,"transcript_only" to false)))
  host.showChatWithoutReload()
  val text=views(host.messageList!!).filterIsInstance<TextView>().map {it.text.toString()}
  assertFalse(text.any {it.contains("转写文字")||it=="查看转写"})
  val bars=views(host.messageList!!).filter {it.contentDescription?.toString()?.startsWith("语音消息，")==true};assertEquals(2,bars.size)
  bars[1].performLongClick();val menu=org.robolectric.shadows.ShadowDialog.getLatestDialog();val actions=views(menu.window!!.decorView)
  assertTrue(actions.any {it.contentDescription=="保存音频"});assertTrue(actions.any {it.contentDescription=="分享音频"});assertFalse(actions.any {it.contentDescription=="朗读内容"})
  actions.single {it.contentDescription=="转文字"}.performClick()
  assertTrue(views(host.messageList!!).filterIsInstance<TextView>().any {it.text.toString()=="assistant 的转写文字"})
 }
 // 长按图片与放大预览是不同入口，预览时的操作按钮应保留在画面角落。
 @Test fun imageHasLongPressMenuAndFullScreenCornerControls()=activity {host->
  val bitmap=Bitmap.createBitmap(120,180,Bitmap.Config.ARGB_8888);bitmap.eraseColor(android.graphics.Color.rgb(190,220,200));val buffer=java.io.ByteArrayOutputStream();bitmap.compress(Bitmap.CompressFormat.PNG,100,buffer);bitmap.recycle()
  val image=obj("name" to "示例图片","content_type" to "image/png","data" to android.util.Base64.encodeToString(buffer.toByteArray(),android.util.Base64.NO_WRAP))
  val preview=host.media.preview(image);assertTrue(preview.performLongClick());var dialog=org.robolectric.shadows.ShadowDialog.getLatestDialog()
  assertTrue(views(dialog.window!!.decorView).any {it.contentDescription=="保存到相册"});dialog.dismiss()
  preview.performClick();dialog=org.robolectric.shadows.ShadowDialog.getLatestDialog();val elements=views(dialog.window!!.decorView)
  assertTrue(elements.any {it is ZoomImage});assertTrue(elements.any {it.contentDescription=="关闭图片"});assertTrue(elements.any {it.contentDescription=="保存图片到相册"});assertTrue(elements.any {it.contentDescription=="图片更多选项"})
  dialog.dismiss()
 }
 @Test fun pickerSeparatesCameraGalleryAndMultimodalFiles()=activity {host->
  host.media.chooseImages();var intent=shadowOf(host).nextStartedActivityForResult.intent
  assertEquals(android.provider.MediaStore.ACTION_PICK_IMAGES,intent.action)
  host.media.chooseFiles();intent=shadowOf(host).nextStartedActivityForResult.intent
  assertEquals(android.content.Intent.ACTION_OPEN_DOCUMENT,intent.action);assertTrue(intent.getStringArrayExtra(android.content.Intent.EXTRA_MIME_TYPES)!!.toList().containsAll(listOf("image/*","audio/*","video/*")))
  host.media.takePhoto();intent=shadowOf(host).nextStartedActivityForResult.intent
  assertEquals(android.provider.MediaStore.ACTION_IMAGE_CAPTURE,intent.action)
  val uri=intent.getParcelableExtra(android.provider.MediaStore.EXTRA_OUTPUT,android.net.Uri::class.java)!!
  assertEquals("content",uri.scheme);assertEquals(host.packageName+".media",uri.authority)
  assertTrue(intent.flags and android.content.Intent.FLAG_GRANT_WRITE_URI_PERMISSION!=0)
 }
 @Test fun adaptiveGateRejectsSteadyBackgroundAndBriefPeaksButAcceptsSustainedSpeech(){
  fun frame(value:Int)=ByteArray(1280).also {for(i in it.indices step 2){it[i]=value.toByte();it[i+1]=(value shr 8).toByte()}}
  val gate=AdaptiveSpeechGate(.015,480);repeat(30){assertFalse(gate.accept(frame(100)))}
  repeat(4){assertFalse(gate.accept(frame(10000),false))};repeat(10){assertFalse(gate.accept(frame(0),false))}
  var heard=false;repeat(15){heard=gate.accept(frame(10000),false)||heard};assertTrue(heard)
 }
}
