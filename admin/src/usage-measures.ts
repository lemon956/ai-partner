import type {UsageCall} from '../../shared/usage.ts';

export const callStatus:Record<string,string>={completed:'成功',failed:'失败',interrupted:'已中断',submitted:'等待结果'};

// 将不同媒体的计量字段转换为可读单位，展示前核对是否有对应的测量结果。
export function usageMeasures(call:UsageCall){
 const u=call.units||{};
 const lines:string[]=[];
 const format=(x:number)=>x.toLocaleString('zh-CN',{maximumFractionDigits:6});
 function add(title:string,value:number|undefined|null,unit=''){
  if(value!=null&&Number.isFinite(value))lines.push(title+' '+format(value)+unit);
 }
 add('输入 Token',call.input_tokens);
 add('输出 Token',call.output_tokens);
 add('缓存命中 Token',call.cached_tokens);
 add('缓存写入 Token',u.cache_write);
 add('一小时缓存写入 Token',u.cache_write_hour);
 add('输入文本',u.input_characters,' 字符');
 add('输出文本',u.output_characters,' 字符');
 add('合成文本',u.characters,' 字符');
 add('音频输入',u.audio_input_seconds??(u.provider_audio_seconds==null?u.audio_seconds:undefined),' 秒');
 add('识别服务返回时长',u.provider_audio_seconds,' 秒');
 add('音频输出',u.audio_output_seconds,' 秒');
 add(u.duration_from_file?'按文件时长估算':'生成计费时长',u.generated_audio_seconds,' 秒');
 add('音频输入大小',u.audio_input_bytes,' 字节');
 add('音频输出大小',u.audio_output_bytes,' 字节');
 function images(prefix:string,title:string){
  const n=u[prefix+'s'];
  if(n==null)return;
  const sizes:string[]=[];
  for(let i=1;i<=Math.min(16,n);i++){
   const name=prefix+'_'+i+'_';
   if(u[name+'width']&&u[name+'height'])sizes.push(u[name+'width']+'×'+u[name+'height']);
  }
  lines.push(title+' '+n+' 张'+(sizes.length?' · '+sizes.join('、'):''));
 }
 images('input_image','输入图片');
 images('image','输出图片');
 // 视频任务的输入、输出和时长可能分别提供，根据实际存在的指标构造详情。
 function video(prefix:string,title:string){
  const size=u[prefix+'width']&&u[prefix+'height']?u[prefix+'width']+'×'+u[prefix+'height']:u[prefix+'resolution']?u[prefix+'resolution']+'p':'';
  const speed=u[prefix+'fps'],seconds=u[prefix+'seconds'],audio=u[prefix+'has_audio'];
  const details=[size,speed?format(speed)+' fps':'',seconds?format(seconds)+' 秒':'',audio==null?'':audio?'有音轨':'无音轨'].filter(Boolean);
  if(details.length)lines.push(title+' '+details.join(' · '));
  add(title+'大小',u[prefix+'bytes'],' 字节');
 }
 add('输入视频',u.input_videos,' 个');
 for(let i=1;i<=Math.min(4,u.input_videos||0);i++)video('input_video_'+i+'_','视频 '+i);
 video('requested_video_','请求视频参数');
 add('输出视频',u.videos,' 个');
 video('video_','输出视频');
 if(!lines.length&&u.requests)add('请求',u.requests,' 次');
 return lines;
}
