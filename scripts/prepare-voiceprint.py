#!/usr/bin/env python3
"""Pinned, checksum-verified offline speaker verification assets. No user data involved."""
from pathlib import Path
import argparse,hashlib,urllib.request,shutil
root=Path(__file__).resolve().parent.parent
items=[('sherpa-onnx-2.0.4.aar','https://github.com/k2-fsa/sherpa-onnx/releases/download/v2.0.4/sherpa-onnx-2.0.4.aar','1a0408dd0b315e20c2f7a340476c56e5581e923f44e0dc38e9f7750640905efc'),('3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx','https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models/3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx','53cab20ba8f2eb2f6e2d89ecc18e88ef3222169b61b4419cbc13666744a4574b')]
def digest(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  while chunk:=f.read(1048576):h.update(chunk)
 return h.hexdigest()
# 按目标移动平台准备离线声纹资源，校验缓存内容后再复用，避免半下载文件被打包。
def main():
 args=argparse.ArgumentParser()
 args.add_argument('--offline',action='store_true')
 args.add_argument('--harmony',action='store_true',help='Prepare only the pinned HarmonyOS speaker model')
 options=args.parse_args()
 offline=options.offline
 harmony_model=root/'harmony/entry/src/main/resources/rawfile/campplus.onnx'
 if options.harmony and harmony_model.exists() and digest(harmony_model)==items[1][2]:
  print('鸿蒙本地声纹模型已校验')
  return
 cache=root/'.build/native-deps';cache.mkdir(parents=True,exist_ok=True)
 for name,url,sha in (items[1:] if options.harmony else items):
  path=cache/name
  if not path.exists() or digest(path)!=sha:
   if offline:raise SystemExit('缺少已校验声纹组件，请先运行 python3 scripts/prepare-voiceprint.py：'+name)
   temporary=path.with_suffix('.partial')
   with urllib.request.urlopen(url,timeout=60) as src,temporary.open('wb') as dst:shutil.copyfileobj(src,dst)
   if digest(temporary)!=sha:temporary.unlink();raise SystemExit('声纹组件校验失败：'+name)
   temporary.replace(path)
 if options.harmony:
  target=harmony_model
  target.parent.mkdir(parents=True,exist_ok=True)
  if not target.exists() or digest(target)!=items[1][2]:shutil.copy2(cache/items[1][0],target)
  print('鸿蒙本地声纹模型已校验')
  return
 assets=root/'.build/native-model-assets/speaker';assets.mkdir(parents=True,exist_ok=True)
 target=assets/'campplus.onnx';source=cache/items[1][0]
 if not target.exists() or digest(target)!=items[1][2]:shutil.copy2(source,target)
 notices=root/'.build/native-model-assets/licenses';notices.mkdir(parents=True,exist_ok=True)
 for name in ['sherpa-onnx-LICENSE','3D-Speaker-LICENSE']:shutil.copy2(root/'android/third_party'/name,notices/name)
 print('离线声纹组件已校验就绪')
if __name__=='__main__':main()
