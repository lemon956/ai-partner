import {useEffect,useRef,useState} from 'react';
import {TriangleAlert,ChevronDown,FlaskConical,LoaderCircle,Play,Plus,Save,Trash2} from 'lucide-react';
import {api} from './api';
import {presets,step,scenarioStep,type LabUser,type Policy,type Report,type Scenario,type Step} from './memory-lab';
import LabResults from './LabResults';

import MemoryBenchmark from './MemoryBenchmark';
import MemoryExams from './MemoryExams';

const initialUser={user:'小禾',persona:'爱喝茶，也喜欢参加读书会。'};
const localKey='partner-memory-lab-v1';
type Library={users:LabUser[];scenarios:Scenario[]};
// 从本机恢复用户自己维护的场景，浏览器存储不可用时仍可使用内置样例。
function loadLibrary():Library{
  try{
    const v=JSON.parse(localStorage.getItem(localKey)||'null');
    if(Array.isArray(v?.users)&&v.users.every((u:LabUser)=>typeof u?.user==='string'&&typeof u?.persona==='string')&&
       Array.isArray(v?.scenarios)&&v.scenarios.every((s:Scenario)=>typeof s?.name==='string'&&Array.isArray(s?.steps)&&s.steps.length&&s.steps.every((t:Step)=>typeof t?.text==='string'))){
      return {users:v.users,scenarios:v.scenarios.map((s:Scenario)=>({name:s.name,steps:s.steps.map(scenarioStep)}))};
    }
  }catch{/* Local storage may be unavailable. */}
  return {users:[],scenarios:[]};
}

// 场景由按顺序执行的步骤组成，既能推进模拟时间，也能指定期望行为供回归检查。
function StepEditor({item,index,update,remove}:{item:Step;index:number;update:(patch:Partial<Step>)=>void;remove?:()=>void}){
  const [editing,setEditing]=useState(false);
  const summary=[item.bot==='b'&&'机器人 B',item.fresh&&index>0&&'隔离短期上下文',item.expected&&'应含 '+item.expected,item.forbidden&&'排除 '+item.forbidden].filter(Boolean).join(' · ');
  return <div className="lab-step">
    <span className="lab-index">{index+1}</span>
    <label className="lab-day">第<input aria-label={`第${index+1}轮天数`} type="number" min={0} max={3650} value={item.day} onChange={e=>update({day:Number(e.target.value)})}/>天</label>
    <div className="lab-line">
      <input aria-label={`第${index+1}轮发言`} maxLength={2000} placeholder="输入虚构用户的话" value={item.text} onChange={e=>update({text:e.target.value})}/>
      <button type="button" className="lab-more" aria-expanded={editing} onClick={()=>setEditing(!editing)}>{summary||'设置机器人与检查条件'}<ChevronDown size={14}/></button>
    </div>
    <button type="button" className="lab-remove" aria-label={`移除第${index+1}轮`} disabled={!remove} onClick={remove}><Trash2 size={16}/></button>
    {editing&&<div className="lab-step-options">
      {index>0&&<label className="lab-check"><input type="checkbox" checked={item.fresh} onChange={e=>update({fresh:e.target.checked})}/>隔离短期上下文，只测试长期记忆</label>}
      <div className="lab-pair">
        <label>测试机器人<select value={item.bot||'a'} onChange={e=>update({bot:e.target.value as Step['bot']})}><option value="a">机器人 A</option><option value="b">机器人 B</option></select></label>
        <label>应召回的片段<input maxLength={200} placeholder="选填，如 乌龙茶" value={item.expected} onChange={e=>update({expected:e.target.value})}/></label>
        <label>不应召回的片段<input maxLength={200} placeholder="选填，如 旧地址" value={item.forbidden} onChange={e=>update({forbidden:e.target.value})}/></label>
      </div>
    </div>}
  </div>;
}

// 统一协调场景编辑、题库评测和结果展示，所有测试使用服务端已保存的模型和策略。
export default function MemoryLab({active,saved}:{active:boolean;saved:Policy}){
  const [standard,setStandard]=useState(true),[advanced,setAdvanced]=useState(false);
  const policy=saved;
  const [library,setLibrary]=useState(loadLibrary);
  const [person,setPerson]=useState(initialUser);
  const [scenario,setScenario]=useState<Scenario>(presets[0]);
  const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
  const [reports,setReports]=useState<Report[]>([]),[show,setShow]=useState(false);
  const controller=useRef<AbortController|null>(null);
  const root=useRef<HTMLDivElement>(null);
  const steps=scenario.steps;
  const all=[...presets,...library.scenarios];
  const max=12;
  useEffect(()=>()=>controller.current?.abort(),[]);
  function changeSteps(next:Step[]){setScenario({...scenario,steps:next});}
  function remember(data:Library){
    try{localStorage.setItem(localKey,JSON.stringify(data));setLibrary(data);setNotice('本机实验资料已更新');setError('');}
    catch{setError('浏览器存储不可用，仍可运行本次实验。');}
  }
  // 自定义场景保存在当前浏览器，覆盖同名内容前需要确认，不能替换内置用例。
  function saveScenario(){
    const name=window.prompt('场景名称，保存在当前浏览器',presets.some(s=>s.name===scenario.name)?scenario.name+' · 副本':scenario.name)?.trim();
    if(!name)return;
    if(presets.some(s=>s.name===name)){setError('请为自定义场景选择其他名称。');return;}
    if(library.scenarios.some(s=>s.name===name)&&!window.confirm('更新本机同名场景？'))return;
    const next={name,steps};
    remember({...library,scenarios:[...library.scenarios.filter(s=>s.name!==name),next]});
    setScenario(next);
  }
  function switchView(next:boolean){
    setShow(next);
    if(root.current?.getClientRects().length)root.current.scrollIntoView({block:'start'});
  }
  async function run(){
    setError('');setNotice('');
    if(steps.length>max||steps.some((s,i)=>!s.text.trim()||s.day<(steps[i-1]?.day??0)||s.day>3650)){
      setError('请填写每轮发言，检查天数顺序及轮次上限。');return;
    }
    if(!window.confirm('本次将向已配置的模型服务发送虚构对话，可能产生模型费用。实验用量仅列入本次报告。确认运行？'))return;
    const input={...person,mode:'full',steps,confirm:true};
    const c=new AbortController();
    controller.current=c;setBusy(true);
    try{
      const report=await api<Report>('/admin/memory-lab/run','POST',input,c.signal);
      setReports(r=>[report,...r].slice(0,8));
      switchView(true);
    }catch(e){setError(c.signal.aborted?'实验已停止。已经发出的模型请求可能仍然计费。':(e as Error).message);}
    finally{setBusy(false);controller.current=null;}
  }
  const savedUser=library.users.some(u=>u.user===person.user);
  const custom=library.scenarios.some(s=>s.name===scenario.name);
  return <div ref={root} className="memory-lab">
    <div className="lab-head"><h2><FlaskConical size={21}/>记忆实验室</h2>
      {!standard&&<div className="lab-switch">
        <button type="button" disabled={busy} onClick={()=>{setStandard(true);switchView(false)}}>返回题库</button>
        <button type="button" aria-pressed={!show} onClick={()=>switchView(false)}>自定义实验</button>
        {!!reports.length&&<button type="button" disabled={busy} aria-pressed={show} onClick={()=>switchView(true)}>实验报告 {reports.length}</button>}
      </div>}
    </div>
    <p className="lab-cost-warning" role="note"><TriangleAlert size={17} aria-hidden="true"/>
      <span><strong>运行评测和实验会消耗 Token，可能产生费用。</strong> 预估请求与费用、查看历史报告不会调用模型。</span>
    </p>
    <MemoryExams active={active&&standard&&!advanced} advanced={()=>{setAdvanced(true);switchView(false)}}/>
    <MemoryBenchmark back={()=>{setAdvanced(false);switchView(false)}} visible={active&&standard&&advanced} policy={policy} onCustom={()=>{setStandard(false);switchView(false)}}/>
    {standard?null:show?<LabResults reports={reports} clear={()=>{setReports([]);switchView(false)}} edit={()=>switchView(false)}/>:
    <>
      <div className="lab-bar">
        <div><strong>{steps.length} 轮对话 · 第 {steps.at(-1)?.day} 天</strong><p>每次从空白记忆开始，结束后自动释放实验数据。</p></div>
        {busy?<button type="button" className="lab-run" onClick={()=>controller.current?.abort()}><LoaderCircle className="lab-spinner" size={16}/>停止实验</button>:
          <button type="button" className="lab-run" onClick={()=>void run()}><Play size={15}/>运行端到端实验</button>}
      </div>
      {error&&<p className="lab-error" role="alert">{error}</p>}
      {notice&&<small role="status">{notice}</small>}
      <fieldset className="lab-controls" disabled={busy}>
        <p>沿用已保存的模型与记忆策略，每轮整理。对话模型扮演虚构用户并生成回复，最多 12 轮，调用可能计费。</p>
        <div className="lab-pair">
          <label>测试用户<select value={savedUser?person.user:''} onChange={e=>setPerson(library.users.find(u=>u.user===e.target.value)||initialUser)}>
            <option value="">{savedUser?'默认测试用户':person.user+' · 临时'}</option>
            {library.users.map(u=><option key={u.user} value={u.user}>{u.user}</option>)}</select></label>
          <label>对话场景<select value={all.indexOf(scenario)>=0?scenario.name:''} onChange={e=>setScenario(all.find(s=>s.name===e.target.value)||{name:'自定义对话',steps:[step()]})}>
            {all.indexOf(scenario)<0&&<option value="">{scenario.name} · 编辑中</option>}
            {all.map(s=><option key={s.name} value={s.name}>{s.name}</option>)}<option value="__new">＋ 新建空白场景</option>
          </select></label>
        </div>
        <details><summary>管理测试用户</summary>
          <div className="lab-pair"><label>称呼<input maxLength={48} value={person.user} onChange={e=>setPerson({...person,user:e.target.value})}/></label>
            <label>虚拟用户背景 · 全真实模式使用<input maxLength={500} value={person.persona} onChange={e=>setPerson({...person,persona:e.target.value})}/></label></div>
          <div className="lab-row">
            <button type="button" onClick={()=>setPerson({user:'',persona:''})}><Plus size={15}/>新建</button>
            <button type="button" disabled={!person.user.trim()} onClick={()=>remember({...library,users:[...library.users.filter(u=>u.user!==person.user),person]})}><Save size={15}/>{savedUser?'更新':'保存到本机'}</button>
            {savedUser&&<button type="button" onClick={()=>{if(window.confirm('从本机删除该测试用户？')){remember({...library,users:library.users.filter(u=>u.user!==person.user)});setPerson(initialUser)}}}><Trash2 size={15}/>删除</button>}
          </div>
        </details>
        <div className="lab-caption"><h3>对话时间线</h3>
          <div className="lab-row"><button type="button" onClick={saveScenario}><Save size={15}/>保存场景</button>
          {custom&&<button type="button" onClick={()=>{if(window.confirm('从本机删除该场景？')){remember({...library,scenarios:library.scenarios.filter(s=>s.name!==scenario.name)});setScenario(presets[0])}}}>删除场景</button>}</div>
        </div>
        <p>展开每轮设置检查条件。检查只匹配本轮实际注入的长期记忆，留空的轮次仅观察。</p>
        <div key={scenario.name}>{steps.map((item,i)=><StepEditor key={i} index={i} item={item}
          remove={steps.length>1?()=>changeSteps(steps.filter((_,j)=>j!==i)):undefined}
          update={patch=>changeSteps(steps.map((s,j)=>i===j?{...s,...patch}:s))}/>)}</div>
        <div className="lab-row"><button type="button" disabled={steps.length>=max} onClick={()=>changeSteps([...steps,step('',steps.at(-1)?.day)])}><Plus size={16}/>添加一轮</button><small>{steps.length} / {max} 轮</small></div>
      </fieldset>
    </>}
  </div>;
}
