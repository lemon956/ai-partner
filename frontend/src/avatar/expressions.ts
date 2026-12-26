// A model may ship several sets of facial shapes at once. Pick only one
// opening target and one blink (or one per eye), after explicit VRM bindings.
const canonical=(name:string)=>name.normalize('NFKC').toLowerCase()
  .replace(/^.*(?:[:|/]|__)/,'').replace(/[_ .-]/g,'').replace(/^(?:arkit|blendshapes?|face)(?:\d+)?/,'');
// 将面部表情名称对应到实际变形目标，兼容不同制作工具对同一表情的命名。
export function faceTargets(dictionary:Record<string,number>,occupied:Set<number>){
  const byName=new Map<string,number>();
  for(const [name,index] of Object.entries(dictionary)){
    if(!occupied.has(index))byName.set(canonical(name),index);
  }
  const first=(keys:string[])=>keys.find(key=>byName.has(key));
  const mouth=first(['jawopen','mouthopen','visemeaa','vrcvaa','fclmthaa','fclmtha','aa','あ','visemeoh','visemeou']);
  const left=first(['eyeblinkleft','eyeblinkl','blinkleft','blinkl','eyesclosedleft','fcleyeclosel','ウィンク','ウインク']);
  const right=first(['eyeblinkright','eyeblinkr','blinkright','blinkr','eyesclosedright','fcleyecloser','ウィンク右','ウインク右']);
  const both=first(['blink','eyeblink','eyesclosed','eyeclose','fcleyeclose','まばたき','瞬き']);
  const eyes=both&&!(left&&right)?[both]:[left,right];
  const label=(key:string)=>key.startsWith('viseme')?'OVR 口型':key==='vrcvaa'?'VRChat 口型':
    /^(jawopen|eyeblinkleft|eyeblinkright)$/.test(key)?'ARKit 名称':
    /[^a-z]/.test(key)?'MMD 名称':'形态键名称';
  return {mouth:mouth?{index:byName.get(mouth)!,source:label(mouth)}:undefined,
    eyes:eyes.flatMap(key=>key?[{index:byName.get(key)!,left:key===left,source:label(key)}]:[])};
}
