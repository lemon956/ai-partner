import com.k2fsa.sherpa.onnx.*;
import javax.sound.sampled.*;
import java.io.*;
import java.nio.*;
import java.util.*;
// 对比完整录音和短片段的特征相似度，模拟助手播报期间只有一小段用户插话的情况。
public class SpeakerSmoke {
 static float[] samples(String path)throws Exception{try(AudioInputStream stream=AudioSystem.getAudioInputStream(new File(path))){if(stream.getFormat().getSampleRate()!=16000||stream.getFormat().getChannels()!=1)throw new Exception("fixture must be 16k mono");byte[] b=stream.readAllBytes();float[] f=new float[b.length/2];ByteBuffer data=ByteBuffer.wrap(b).order(ByteOrder.LITTLE_ENDIAN);for(int i=0;i<f.length;i++)f[i]=data.getShort()/32768f;return f;}}
 static float[] embed(SpeakerEmbeddingExtractor engine,float[] samples){OnlineStream stream=engine.createStream();try{stream.acceptWaveform(samples,16000);stream.inputFinished();if(!engine.isReady(stream))throw new RuntimeException("not ready");return engine.compute(stream);}finally{stream.release();}}
 static double cosine(float[] a,float[] b){double ab=0,aa=0,bb=0;for(int i=0;i<a.length;i++){ab+=a[i]*b[i];aa+=a[i]*a[i];bb+=b[i]*b[i];}return ab/Math.sqrt(aa*bb);}
 public static void main(String[] args)throws Exception{SpeakerEmbeddingExtractor engine=new SpeakerEmbeddingExtractor(null,new SpeakerEmbeddingExtractorConfig(args[0],2,false,"cpu"));try{float[] reference=embed(engine,samples(args[1]));float[] same=samples(args[2]);float[] different=samples(args[3]);double full=cosine(reference,embed(engine,same));double shortSame=cosine(reference,embed(engine,Arrays.copyOf(same,19200)));double shortOther=cosine(reference,embed(engine,Arrays.copyOf(different,19200)));System.out.printf(Locale.ROOT,"{\"dimension\":%d,\"same_full\":%.6f,\"same_1_2s\":%.6f,\"different_1_2s\":%.6f,\"threshold\":0.60}%n",reference.length,full,shortSame,shortOther);if(full<.60||shortSame<.60||shortOther>=.60)throw new RuntimeException("fixture verification failed");}finally{engine.release();}}
}
