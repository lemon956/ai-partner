#!/usr/bin/env python3
"""Linux/JVM smoke test of the pinned real speaker model; public upstream fixtures only."""
from pathlib import Path
import argparse,hashlib,os,platform,subprocess,sys,tarfile,urllib.request
root=Path(__file__).resolve().parent.parent
assets=[('sherpa-onnx-v2.0.4-linux-x64-jni.tar.bz2','v2.0.4','d255f68767dcf16e39fda1b7608b2848f420502e494130ce76f99793b74657de'),('fangjun-sr-1.wav','speaker-recongition-models','33c24061180224d2350143ee19e3af031446995c676bd25996325d34bb20a4d5'),('fangjun-test-sr-1.wav','speaker-recongition-models','9175e523081bf6a630ce72a55b05f92148eaafaf58cbbbe743686cd81c50848e'),('leijun-test-sr-1.wav','speaker-recongition-models','36cda04ee4d10e38095de73b77c99e8e7c54347232967a9cde4cf54f7d496bab')]
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
# 用固定录音样本验证声纹模型和运行库能否配套工作，既检查同一说话人也检查不同说话人。
def main():
 parser=argparse.ArgumentParser();parser.add_argument('--offline',action='store_true');args=parser.parse_args()
 if platform.system()!='Linux' or platform.machine() not in ('x86_64','amd64'):raise SystemExit('This opt-in smoke runner requires Linux x86_64; Android device checks are separate.')
 subprocess.run([sys.executable,str(root/'scripts/prepare-voiceprint.py')]+(['--offline']if args.offline else []),check=True)
 work=root/'.build/speaker-research';work.mkdir(parents=True,exist_ok=True)
 for name,tag,digest in assets:
  path=work/name
  if not path.exists() or sha(path)!=digest:
   if args.offline:raise SystemExit('Missing verified smoke fixture: '+name)
   temporary=path.with_suffix('.partial')
   with urllib.request.urlopen('https://github.com/k2-fsa/sherpa-onnx/releases/download/'+tag+'/'+name,timeout=60) as src,temporary.open('wb') as dst:
    while chunk:=src.read(1048576):dst.write(chunk)
   if sha(temporary)!=digest:temporary.unlink();raise SystemExit('Fixture checksum mismatch: '+name)
   temporary.replace(path)
 with tarfile.open(work/assets[0][0]) as archive:archive.extractall(work/'linux-jni',filter='data')
 import zipfile
 with zipfile.ZipFile(root/'.build/native-deps/sherpa-onnx-2.0.4.aar') as aar:(work/'classes.jar').write_bytes(aar.read('classes.jar'))
 stdlib=next((root/'.build/gradle-cache/caches/modules-2/files-2.1/org.jetbrains.kotlin/kotlin-stdlib/2.1.0').rglob('*.jar'),None)
 sdk=Path(os.getenv('ANDROID_HOME',str(root/'.build/android-sdk')));jdk=Path(os.getenv('JAVA_HOME',str(root/'.build/android-toolchain/jdk17')))
 if stdlib is None or not (sdk/'platforms/android-35/android.jar').is_file():raise SystemExit('Build Android once to prepare JDK/SDK/Kotlin caches.')
 cp=os.pathsep.join(map(str,[work/'classes.jar',stdlib,sdk/'platforms/android-35/android.jar']))
 subprocess.run([str(jdk/'bin/javac'),'-cp',cp,'-d',str(work),str(root/'scripts/voiceprint/SpeakerSmoke.java')],check=True)
 lib=work/'linux-jni/sherpa-onnx-v2.0.4-linux-x64-jni/lib';env=os.environ.copy();env['LD_LIBRARY_PATH']=str(lib)
 command=[str(jdk/'bin/java'),'-Djava.library.path='+str(lib),'-cp',str(work)+os.pathsep+cp,'SpeakerSmoke',str(root/'.build/native-deps/3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx')]+[str(work/a[0]) for a in assets[1:]]
 result=subprocess.run(command,env=env,text=True,capture_output=True);(work/'speaker-smoke.log').write_text(result.stdout+result.stderr);print(result.stdout,end='')
 if result.returncode:print(result.stderr,file=sys.stderr);raise SystemExit(result.returncode)
if __name__=='__main__':main()
