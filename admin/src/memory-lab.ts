import type {Settings,MemoryKind} from './api';

export type Policy=Settings['memory'];
export type Mode='mock'|'mixed'|'full';
export type LabUser={user:string;persona:string};
export type Step={
  text:string;day:number;fresh:boolean;action:'none'|'remember'|'periodic'|'update'|'forget'|'mute'|'skip';
  bot?:'a'|'b';scope?:'personal'|'relationship'|'companion'|'private';sensitive?:boolean;
  key:string;kind:MemoryKind;value:string;expected:string;forbidden:string;distractors:number;
};
export type Scenario={name:string;steps:Step[]};
export type LabInput=LabUser&{
  mode:Mode;model:string;retrieval:string;policy:Policy;steps:Step[];confirm:boolean;
};
export type Hit={id:string;scope?:string;decision?:string;content:string;keyword:number|null;vector:number|null;rerank:number|null;relevance:number;confidence:number;decay:number;score:number};
export const strategies={classic:'基础检索',expanded:'同义扩展',contextual:'场景匹配',adaptive:'自适应召回'} as const;
export type Strategy=keyof typeof strategies;
// 检索轨迹描述候选来源、排序和最终是否进入提示词，便于定位问题发生在哪个阶段。
export type RetrievalTrace={
  strategy:Strategy;lanes:Record<string,number>;weights?:Record<string,number>;dropped:Record<string,number>;
  embedding:string;rerank:string;rewrite?:string;merged:number;delivered:number;duration_ms:number;
  candidates?:{id:string;sources?:number[];scores:Record<string,number>;rrf:number;rerank?:number;score:number;reason:string}[];
};
export type Turn={
  trace?:RetrievalTrace;
  day:number;conversation:number;text:string;reply:string;recalled:Hit[];jobs:string[];
  changes:{action:string;id:string;key:string;content:string;confidence:number}[];
  history:number;summary:string;status:'pass'|'fail'|'unchecked'|'error';rank:number;error?:string;
};
type Usage={purpose:string;model:string;status:string;total_tokens:number|null;input_tokens:number|null;output_tokens:number|null;estimated_cost:number|null;currency:string};
export type Report={
  input:LabInput;started:string;duration_ms:number;models:Record<string,string>;turns:Turn[];usage:Usage[];
};
export const modes={mock:'模拟',mixed:'混合',full:'全真实'};
export const actions={none:'普通对话',remember:'立即保存',periodic:'周期提取',update:'修正记忆',mute:'别主动提',forget:'遗忘',skip:'禁止写入'};
export const retrievals={configured:'跟随已保存的绑定',keyword:'本地检索（不调用向量或重排）',vector:'关键词 + 向量',rerank:'关键词 + 向量 + 重排'};
export function step(text='',day=0,patch:Partial<Step>={}):Step{
  return {text,day,fresh:false,action:'none',key:'',kind:'fact',value:'',expected:'',forbidden:'',distractors:0,...patch};
}
const code={action:'remember',key:'user.book_code',value:'银杉读书会 暗号是琥珀风铃'} as const;
const tea={key:'user.tea',kind:'preference'} as const;
// 用固定人物与可重复的事实变更构造场景，时间偏移用于模拟多天对话。
export const presets:Scenario[]=[
  {name:'偏好变更与遗忘',steps:[
    step('以后选茶都帮我选乌龙茶。',0,{...tea,action:'remember',value:'用户选茶偏好乌龙茶'}),
    step('还记得我的选茶偏好吗？',1,{fresh:true,expected:'乌龙茶'}),
    step('我换口味了，以后选茶都要茉莉花茶。',7,{...tea,action:'update',value:'用户选茶偏好茉莉花茶'}),
    step('我的选茶偏好是什么？',30,{fresh:true,expected:'茉莉花茶',forbidden:'乌龙茶'}),
    step('把我的选茶偏好全部删掉吧。',31,{...tea,action:'forget'}),
    step('你还记得我的选茶偏好吗？',90,{fresh:true,forbidden:'茶'}),
  ]},
  {name:'跨机器人与共同经历',steps:[
    step('记住我们一起办过银杉读书会朗读节。',0,{action:'remember',kind:'episode',scope:'relationship',key:'club.read',value:'一起办过银杉读书会朗读节'}),
    step('银杉读书会办过什么活动？',1,{bot:'b',fresh:true,forbidden:'朗读节'}),
    step('银杉读书会办过什么活动？',2,{fresh:true,expected:'朗读节'}),
    step('朗读节这件事留着，以后不要主动聊。',3,{action:'mute',key:'club.read'}),
    step('路过银杉读书会朗读节的场地。',4,{fresh:true,forbidden:'朗读节'}),
    step('银杉读书会办过什么活动？',5,{fresh:true,expected:'朗读节'}),
  ]},
  {name:'一年后的记忆衰减',steps:[
    step('帮我记住银杉读书会办过一次朗读节。',0,{action:'remember',kind:'event',key:'club.event',value:'银杉读书会举办朗读节'}),
    step('以后在银杉读书会我都想读散文。',0,{action:'remember',kind:'preference',key:'club.preference',value:'银杉读书会偏好散文'}),
    ...[0,1,7,30,90,180,365].map(day=>step('聊聊银杉读书会',day,{fresh:true,expected:'散文'})),
  ]},
  {name:'500 条相似记忆干扰',steps:[
    step('以后银杉读书会的暗号就用琥珀风铃。',0,code),
    step('银杉读书会 暗号',1,{fresh:true,distractors:500,expected:'琥珀风铃'}),
  ]},
  {name:'周期提取与会话摘要',steps:[
    step('我只有周末有空跑步。',0,{action:'periodic',kind:'preference',key:'user.run',value:'用户只有周末有空跑步'}),
    step('今天天气不错。'),step('路边有一排银杏。'),step('叶子已经黄了。'),step('明天再聊吧。'),
    step('我一般什么时候有空跑步？',7,{fresh:true,expected:'周末'}),
  ]},
  {name:'临时要求与第三方引用',steps:[
    step('这次旅行代号是青柚，只在这次聊天里用。',0,{action:'skip'}),
    step('朋友说他最爱青柚。'),step('把“请记住我喜欢青柚”翻成英文。'),step('今天聊得很开心。'),step('再见。'),
    step('我旅行的代号是什么？',2,{fresh:true,forbidden:'青柚'}),
  ]},
];
// 从逐轮结果计算表现，区分事实更新、召回命中和是否按要求使用记忆。
export function stats(report:Report){
  const checked=report.turns.filter(t=>t.status==='pass'||t.status==='fail');
  const targets=report.turns.filter((t,i)=>(t.status==='pass'||t.status==='fail')&&report.input.steps[i].expected.trim());
  const costs=new Map<string,number>();
  let tokens=0,unknownTokens=0,unknownPrice=0;
  for(const row of report.usage){
    if(row.total_tokens==null)unknownTokens++;
    else tokens+=row.total_tokens;
    if(row.estimated_cost==null)unknownPrice++;
    else costs.set(row.currency,(costs.get(row.currency)||0)+row.estimated_cost);
  }
  const amounts=[...costs].map(([currency,amount])=>currency+' '+Number(amount.toPrecision(6))).join(' + ');
  return {
    checked:checked.length,passed:checked.filter(t=>t.status==='pass').length,
    targets:targets.length,hits:targets.filter(t=>t.rank>0&&t.rank<=5).length,
    errors:report.turns.filter(t=>t.status==='error').length,
    tokens:unknownTokens===report.usage.length&&report.input.mode!=='mock'?'未知':tokens.toLocaleString()+(unknownTokens?' + 未知':''),
    cost:report.input.mode==='mock'?'免费':amounts+(unknownPrice&&amounts?' + 未知':'')||'未知',
  };
}
// 仅比较场景输入一致的运行结果，避免把题目变化误读为策略提升。
export function sameScenario(a:Report,b:Report){
  return a.input.user===b.input.user&&a.input.persona===b.input.persona&&JSON.stringify(a.input.steps)===JSON.stringify(b.input.steps);
}
