import type {CapabilityStatus} from '../../shared/usage.ts';
export const overviewGroups=[
 {id:'chat',name:'日常对话',description:'文字聊天与上下文',roles:['chat']},
 {id:'memory',name:'记忆',description:'长期记忆、摘要与检索',roles:['information','memory','summary','embedding','rerank']},
 {id:'voice',name:'语音与音频',description:'语音消息、声音创作与实时电话',roles:['realtime','stt','tts','audio_generation','realtime_stt','realtime_tts']},
 {id:'image',name:'图片',description:'理解图片与生成图片',roles:['vision','image']},
 {id:'video',name:'视频',description:'原视频理解与异步生成',roles:['video_understanding','video']},
 {id:'tools',name:'工具规划',description:'聊天中理解并调用工具的模型',roles:['tools']},
] as const;
// 功能概览、待处理计数和跳转目标共用同一组用途，避免界面各处重复维护项目清单。
export function overviewItems(statuses:Record<string,CapabilityStatus>){return overviewGroups.flatMap(g=>g.roles.flatMap(role=>statuses[role]?[{role,status:statuses[role]}]:[]));}
export function overviewIssues(statuses:Record<string,CapabilityStatus>){
 return overviewItems(statuses).filter(({role,status:s})=>role!=='realtime'&&s.state!=='disabled'&&(['failed','needs_key','unsupported'].includes(s.state)||(s.state==='unconfigured'&&(role==='chat'||role==='memory'||!!s.model_id))));
}
export type OverviewTarget='apis'|'bindings'|'models'|'usage'|'memory'|'tools'|'voice';
// 按问题所属的配置位置确定跳转页面，便于从未通过的功能直接定位到编辑入口。
export function overviewTarget(role:string,status:CapabilityStatus):OverviewTarget{
 if(status.state==='disabled')return role==='information'||role==='memory'||role==='summary'?'memory':role==='tools'?'tools':'models';
 if(status.state==='needs_key')return 'apis';
 if(!status.model_id||status.state==='unconfigured')return 'bindings';
 return 'models';
}
export function overviewGroupLabel(items:{role:string;status:CapabilityStatus}[]){
 if(!items.length)return '暂未读取';
 const active=items.filter(i=>i.status.state!=='disabled');
 if(!active.length)return '已关闭';
 if(active.some(i=>['failed','needs_key','unsupported'].includes(i.status.state)))return '待处理';
 if(active.every(i=>i.status.state==='available'))return '最近测试通过';
 if(active.every(i=>i.status.configured))return '配置就绪';
 if(active.some(i=>i.status.configured))return '部分已配置';
 return '未配置';
}
