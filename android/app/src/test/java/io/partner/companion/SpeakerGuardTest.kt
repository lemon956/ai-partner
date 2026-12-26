package io.partner.companion
import io.partner.companion.audio.SpeakerGuard
import io.partner.companion.audio.SpeakerMath
import org.junit.Assert.*
import org.junit.Test
import kotlin.math.sin
class SpeakerGuardTest {
 private fun pcm(size:Int=38400)=ByteArray(size).also {for(i in 0 until size/2){val v=(sin(i*.17)*12000).toInt();it[i*2]=(v and 255).toByte();it[i*2+1]=(v shr 8).toByte()}}
 @Test fun cosineRejectsInvalidVectorsAndDistinguishesDifferentSpeakers(){assertEquals(1.0,SpeakerMath.cosine(floatArrayOf(1f,0f),floatArrayOf(2f,0f)),1e-8);assertEquals(0.0,SpeakerMath.cosine(floatArrayOf(1f,0f),floatArrayOf(0f,1f)),1e-8);assertEquals(-1.0,SpeakerMath.cosine(floatArrayOf(Float.NaN),floatArrayOf(1f)),0.0);assertEquals(-1.0,SpeakerMath.cosine(floatArrayOf(0f),floatArrayOf(0f)),0.0)}
 // 在助手说话时模拟陌生声纹和未通过验证的短音频，确认它们不会进入后续识别路径。
 @Test fun unverifiedAndForeignVoiceCannotReachRecognitionDuringAReply(){var calls=0;val g=SpeakerGuard(verify={calls++;false});val frame=pcm(1280);repeat(29){assertTrue(g.filter(frame,true).isEmpty())};val rejected=g.filter(frame,true);assertEquals(38400,rejected.size);assertTrue(rejected.all {it==0.toByte()});assertEquals(1,calls)}
 @Test fun verifiedSpeechIsBufferedThenPassedWithoutChangingBytes(){val sample=pcm();val g=SpeakerGuard(verify={true});val result=g.filter(sample,true);assertArrayEquals(sample,result);assertTrue(result.any {it!=0.toByte()})}
 @Test fun silenceAndVerifierFailuresNeverApproveInterruption(){var calls=0;val g=SpeakerGuard(verify={calls++;error("unavailable")});assertTrue(g.filter(ByteArray(38400),true).all {it==0.toByte()});assertEquals(0,calls);assertTrue(g.filter(pcm(),true).all {it==0.toByte()});assertEquals(1,calls)}
 @Test fun leavingReplyDiscardsUnverifiedTailAndDoesNotBlockOrdinaryListening(){val g=SpeakerGuard(verify={false});assertTrue(g.filter(pcm(1280),true).isEmpty());val ordinary=pcm(1280);assertArrayEquals(ordinary,g.filter(ordinary,false));assertTrue(g.filter(pcm(1280),true).isEmpty())}
}
