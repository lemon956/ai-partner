import { lazy, Suspense, useEffect, useRef, useState, type FormEvent } from 'react';
import {StrategyField} from './RetrievalTrace';
import { FlaskConical, BookOpen, Check, ChevronDown, CircleHelp, Database, Download, Feather, FileCode2,
  Activity, UserRound, GitBranch, KeyRound, LoaderCircle, Plug, RefreshCw, Server, ShieldCheck } from 'lucide-react';
import { api, downloadConfig, type AdminConfig, type Settings } from './api';
import SaveControl from './SaveControl';
import ModelCatalogPanel from './ModelCatalogPanel';
import {modelConfigPageNames} from '../../shared/model-framework.ts';
import BiographyPanel from './BiographyPanel';
import PersonalProfilePanel from './PersonalProfilePanel';
import RobotPanel from './RobotPanel';
import GatewayPanel,{defaultGateway} from './GatewayPanel';
import ToolsPanel from './ToolsPanel';
import UsagePanel from './UsagePanel';
import TracePanel from './TracePanel';
import CapabilityPanel from './CapabilityPanel';
import {draftOf,mergeDraft,projectDraft,scopePaths,scopeSecrets,scopeChanged,secretConflicts,fieldLabel,rebaseCommitted,type ToolSection} from './config-draft';

// 记忆实验室包含题库、图表和报告视图，首次进入时再加载对应代码。
const MemoryLab = lazy(()=>import('./MemoryLab'));

type Tab = 'profile' | 'lab' | 'biography' | 'protocols' | 'usage' | 'traces' | 'status' | 'companion' | 'apis' | 'models' | 'routers' | 'bindings' | 'memory' | 'tools' | 'system' | 'voice' | 'files' | 'access';
type Draft = Pick<AdminConfig, 'settings' | 'runtime'>;
const tabs: {id:Tab;label:string;group:string;icon:typeof Feather}[]=[
 {id:'status',label:'功能概览',group:'总览',icon:ShieldCheck},
 {id:'protocols',label:modelConfigPageNames.protocols,group:'模型服务',icon:FileCode2},
 {id:'apis',label:modelConfigPageNames.apis,group:'模型服务',icon:KeyRound},
 {id:'models',label:modelConfigPageNames.models,group:'模型服务',icon:Database},
 {id:'routers',label:modelConfigPageNames.routers,group:'模型服务',icon:GitBranch},
 {id:'bindings',label:modelConfigPageNames.bindings,group:'模型服务',icon:Plug},
 {id:'profile',label:'个人资料',group:'陪伴设置',icon:UserRound},
 {id:'companion',label:'机器人管理',group:'陪伴设置',icon:Feather},
 {id:'biography',label:'人物档案',group:'陪伴设置',icon:BookOpen},
 {id:'memory',label:'记忆策略',group:'陪伴设置',icon:BookOpen},
 {id:'lab',label:'记忆实验室',group:'陪伴设置',icon:FlaskConical},
 {id:'voice',label:'通话设置',group:'陪伴设置',icon:Plug},
 {id:'tools',label:'工具与通知',group:'工具与用量',icon:Plug},
 {id:'usage',label:'用量与预算',group:'工具与用量',icon:Database},
 {id:'traces',label:'链路追踪',group:'工具与用量',icon:Activity},
 {id:'access',label:'访问与网关',group:'服务管理',icon:ShieldCheck},
 {id:'system',label:'服务参数',group:'服务管理',icon:Server},
 {id:'files',label:'配置文件',group:'服务管理',icon:FileCode2},
];
const toolLabels:Record<ToolSection,string>={search:'联网与浏览器',maps:'地图服务',notifications:'消息通知',mcp:'MCP 工具',events:'外部事件触发',advanced:'工具高级参数'};
const fieldNames: Record<string, string> = {
  'server.address': '监听地址', 'server.frontend_dir': 'PC 前端目录', 'server.admin_dir':'管理后台目录', 
  'server.allowed_origins': '允许的来源', 'database.url': '数据库连接',
  'database.password': '数据库密码', 'security.access_token': '访问令牌',
  'server.access':'安全访问设置', 'admin.account':'管理员账号或密码',
};

// 后台保留最近已保存版本、本机编辑草稿和远端变动三份信息，供跨页面编辑和保存冲突处理。
export default function AdminPanel({ saved }: { saved: (value: Settings) => void }) {
  const [base, setBase] = useState<AdminConfig | null>(null);
  const [remote, setRemote] = useState<AdminConfig | null>(null);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [secretChanges, setSecretChanges] = useState<Record<string, string | null>>({});
  const [tab, setTab] = useState<Tab>('status');
  const [labOpened,setLabOpened]=useState(false);
  useEffect(()=>{if(tab==='lab')setLabOpened(true)},[tab]);
  const [toolSection,setToolSection]=useState<ToolSection>('search');
  const [catalogSecrets,setCatalogSecrets]=useState<Record<string,string|null>>({});
  const catalogTab=tab==='protocols'||tab==='apis'||tab==='models'||tab==='routers'||tab==='bindings';
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const mounted = useRef(true);
  const live=useRef({base,draft,secretChanges,busy});live.current={base,draft,secretChanges,busy};
  // 收到新配置后合并远端变化，当前用户还没保存的字段需要单独保护。
  const applyLatest=(value:AdminConfig,preferLocal=false)=>{
    const current=live.current;setRemote(value);
    if(!current.base||!current.draft){adopt(value);return;}
    const merged=mergeDraft(draftOf(current.base),current.draft,draftOf(value));
    const conflicts=[...merged.conflicts,...secretConflicts(current.base,value,current.secretChanges)];
    if(!value.external_changes&&(!conflicts.length||preferLocal)){
      live.current={...current,base:value,draft:merged.value};setBase(value);setDraft(merged.value);
      if(current.base.revision!==value.revision)setMessage('已同步最新配置，当前未保存的修改与密钥已保留。');
    }
  };
  // 仅清除这次已经提交且值未再改变的密钥输入，保存期间新录入的内容仍保留在草稿。
  const acceptSaved=(value:AdminConfig,submitted:Record<string,string|null>,baseline:AdminConfig)=>{
    const current=live.current;
    const remaining=Object.fromEntries(Object.entries(current.secretChanges).filter(([name,v])=>!(name in submitted&&submitted[name]===v)));
    const rebased=rebaseCommitted(baseline,current.draft||draftOf(baseline),value,remaining);
    live.current={...current,base:rebased.base,draft:rebased.draft};setBase(rebased.base);setRemote(value);setDraft(rebased.draft);
    setSecretChanges(current=>Object.fromEntries(Object.entries(current).filter(([name,v])=>!(name in submitted&&submitted[name]===v))));
    void api<Settings>('/settings').then(saved).catch(()=>{});
  };

  const adopt = (value: AdminConfig) => {
    setBase(value); setRemote(value);
    setDraft(structuredClone({ settings: value.settings, runtime: value.runtime }));
    setSecretChanges({});
    void api<Settings>('/settings').then(saved).catch(() => {});
  };
  const readLatest = async () => {
    setBusy(true); setError('');
    try { applyLatest(await api<AdminConfig>('/admin/config')); }
    catch (e) { setError((e as Error).message); }
    finally { setBusy(false); }
  };
  // 定期检查服务器版本，让另一窗口保存或文件外部修改能够被当前编辑页面发现。
  useEffect(() => {
    mounted.current = true;
    void readLatest();
    const timer = setInterval(() => {
      if (document.visibilityState === 'visible'&&!live.current.busy) {
        const expected=live.current.base?.revision;
        void api<AdminConfig>('/admin/config').then(value => {
          if (mounted.current&&!live.current.busy&&live.current.base?.revision===expected) applyLatest(value);
        }).catch(() => {});
      }
    }, 10000);
    return () => { mounted.current = false; clearInterval(timer); };
  }, []);

  const changedElsewhere = !!base && !!remote && remote.revision !== base.revision;
  const externalChanges = remote?.external_changes ?? false;
  const updateSettings = (patch: Partial<Settings>) => setDraft(value => value && ({ ...value, settings: { ...value.settings, ...patch } }));
  const activePaths=scopePaths(tab,toolSection);
  const activeSecrets=draft?scopeSecrets(draft,tab,toolSection):[];
  // 根据当前页面实际使用的凭据选择提交范围，防止保存一个页面时误提交其他页面的密钥。
  const selectedSecrets=Object.fromEntries(Object.entries(secretChanges).filter(([name])=>activeSecrets.includes(name)));
  const pageDirty=!!base&&!!draft&&(scopeChanged(draftOf(base),draft,activePaths)||Object.keys(selectedSecrets).length>0);
  const pageName=tab==='tools'?toolLabels[toolSection]:tabs.find(t=>t.id===tab)?.label||'当前页面';
  const pageConflicts=base&&draft&&remote?[...mergeDraft(draftOf(base),projectDraft(draftOf(base),draft,activePaths),draftOf(remote)).conflicts,...secretConflicts(base,remote,selectedSecrets)]:[];
  const invalidName=tab==='profile' && pageDirty && (!draft?.settings.user_name?.trim() || Array.from(draft.settings.user_name.trim()).length>48);
  const saveReason=invalidName?'名称需要 1 到 48 个字符':busy?'正在保存，请稍候':externalChanges?'配置文件有外部改动，请先同步文件':pageConflicts.length?'这些字段同时被修改，请先合并配置':!pageDirty?'当前页面没有未保存的修改':'';
  const editable = !catalogTab && !['traces','lab','files','status','biography'].includes(tab);
  // 保存先取最新配置，用编辑起点、当前页面草稿和最新版本做三方合并。
  const submit=async(event:FormEvent)=>{
    event.preventDefault();
    if(!editable||!base||!draft||saveReason)return;
    setBusy(true);setError('');setMessage('');
    try{
      const latest=await api<AdminConfig>('/admin/config');
      if(latest.external_changes){setRemote(latest);throw new Error('配置文件已在外部修改。请点击“同步文件并保留草稿”后再保存。');}
      // 先把更改限制在当前页，再分别检查普通字段与敏感字段的冲突，最后使用最新版本号提交。
      const scoped=projectDraft(draftOf(base),draft,activePaths);
      const merged=mergeDraft(draftOf(base),scoped,draftOf(latest));
      const conflicts=[...merged.conflicts,...secretConflicts(base,latest,selectedSecrets)];
      if(conflicts.length){setRemote(latest);throw new Error('以下项目在其他位置也有修改：'+conflicts.map(fieldLabel).join('、')+'。草稿与密钥已保留，请先选择合并方式。');}
      merged.value.runtime.server.allowed_origins=merged.value.runtime.server.allowed_origins.map(v=>v.trim()).filter(Boolean);
      const value=await api<AdminConfig>('/admin/config','PUT',{revision:latest.revision,...merged.value,secrets:selectedSecrets});
      // 服务端可能规范化字段或省略默认值，重建草稿时与提交前的值比较，避免刚保存就再次提示未保存。
      // Compare submitted fields to their submitted values, so normalized or
      // omitted optional values from the server do not stay dirty after save.
      acceptSaved(value,selectedSecrets,{...base,...scoped});
      setMessage(tab==='profile'?'个人资料已保存。':pageName+'已保存。'+(tab==='access'?'内置网关需点击发布后生效；外部引导设置按重启提示生效。':((tab==='system')&&value.pending_restart.length?'涉及服务参数的改动将在重启后生效。':'下一次使用生效。')));
    }catch(e){setError((e as Error).message);}finally{setBusy(false);}
  };
  const reload = async () => {
    if (!base) return;
    setBusy(true); setError(''); setMessage('');
    try {
      const value = await api<AdminConfig>('/admin/config/reload', 'POST', { revision: base.revision });
      applyLatest(value); setMessage('已读取文件，未保存的草稿与密钥已保留；相同字段有冲突时请先合并。模型文件变更需在模型库导入。');
    } catch (e) { setError((e as Error).message); }
    finally { setBusy(false); }
  };
  // 管理页面只能读取已配置状态和本次新输入，不能用掩码代替原密钥提交。
  const renderSecret = (name: string, label: string, catalog=false) => {
    const changes=catalog?catalogSecrets:secretChanges;
    const update=catalog?setCatalogSecrets:setSecretChanges;
    if (!name) return <p className="hint">未选择密钥引用；此连接按无密钥服务处理。</p>;
    const status = remote?.secrets.find(secret => secret.name === name);
    const environment = status?.source === 'environment';
    const change = changes[name];
    return <div className="admin-secret" key={name}>
      <label>{label}<input type="password" autoComplete="new-password" spellCheck={false}
        disabled={environment || busy} maxLength={8192}
        placeholder={environment ? '由环境变量提供' : status?.configured ? '已配置，留空保留原值' : '填写新密钥，可留空'}
        value={typeof change === 'string' ? change : ''}
        onChange={event => update(value => {
          const next = { ...value };
          if (event.target.value) next[name] = event.target.value; else delete next[name];
          return next;
        })} />
      </label>
      <div className="admin-secret-state"><KeyRound size={14} /><span>{change === null ? '保存后清除文件中的值' : environment ? '环境变量覆盖 · 后台不读取原值' : typeof change==='string'&&change.length>0 ? '新密钥已填写 · 等待保存' : status?.configured ? '已保存 · 留空保留原值' : '尚未填写密钥'}</span>
        {!environment && (status?.configured || change !== undefined) && <button type="button" className="text-button" onClick={() => update(value => {
          const next = { ...value };
          if (change === null) delete next[name]; else next[name] = null;
          return next;
        })}>{change === null ? '保留原值' : '清除'}</button>}
      </div>
    </div>;
  };

  const secretField=(name:string,label:string)=>renderSecret(name,label);
  if (!base || !draft) return <div className="admin-loading" role="status">
    {busy ? <><LoaderCircle size={20} className="spin" />正在读取配置…</> : <><CircleHelp size={22} /><p>{error || '配置暂时不可用'}</p><button className="button secondary" onClick={() => void readLatest()}>重新读取</button></>}
  </div>;

  // 环境变量覆盖的字段在此标记为锁定，便于区分文件值与服务真正使用的值。
  const locked = (field: string) => !!base.overrides[field];
  const overrideHint = (field: string) => base.overrides[field]
    ? <span className="hint">由环境变量 {base.overrides[field]} 覆盖，请在部署环境中修改。</span> : null;
  const access=draft.runtime.server.access??{mode:'auto' as const,https_url:'',certificate_url:''};
  const updateAccess=(value:Partial<typeof access>)=>setDraft({...draft,runtime:{...draft.runtime,server:{...draft.runtime.server,access:{...access,...value}}}});
  return <div className="admin-panel">
    <div className="admin-intro"><div><p className="eyebrow">PERSONAL CONTROL CENTER</p><h1>管理后台</h1></div><span className="admin-source"><FileCode2 size={16} />文件与模型库</span></div>
    {(externalChanges||changedElsewhere)&&<div className="admin-conflict" role="status"><strong>{externalChanges?'配置文件在外部发生变化':'检测到相同字段有其他修改'}</strong><p>本页未保存的内容与密钥都已保留。{externalChanges?'先同步文件，再检查是否有冲突。':'检查以下字段后，选择如何合并；合并本身不会保存。'}</p>{!externalChanges&&<ul>{[...new Set([...mergeDraft(draftOf(base),draft,draftOf(remote!)).conflicts,...secretConflicts(base,remote!,secretChanges)].map(fieldLabel))].map(label=><li key={label}>{label}</li>)}</ul>}<div className="catalog-actions">{externalChanges?<button type="button" className="button secondary" disabled={busy} onClick={()=>void reload()}>同步文件并保留草稿</button>:<button type="button" className="button secondary" disabled={busy} onClick={()=>applyLatest(remote!,true)}>保留我的修改并同步</button>}<small>保留草稿后，请检查并点击当前页面的保存。</small></div></div>}
    {(remote?.pending_restart.length ?? 0) > 0 && <div className="admin-alert neutral"><RefreshCw size={18} /><p>待重启生效：{remote!.pending_restart.map(field => fieldNames[field] ?? field).join('、')}。当前聊天仍使用正在运行的服务连接。</p></div>}
    {error && <div className="admin-alert error" role="alert"><CircleHelp size={19} /><p>{error}</p></div>}
    {message && <div className="admin-alert success" role="status"><Check size={19} /><p>{message}</p></div>}
    <div className="admin-workspace">
      <nav className="settings-navigation" aria-label="配置分类">{['总览','模型服务','陪伴设置','工具与用量','服务管理'].map(group=><div className="settings-nav-group" key={group}><p>{group}</p>{tabs.filter(t=>t.group===group).map(item=><button type="button" key={item.id} id={`admin-tab-${item.id}`} aria-current={tab===item.id?'page':undefined} className={tab===item.id?'active':''} onClick={()=>{setTab(item.id);setMessage('');setError('');}}><item.icon size={16}/><span>{item.label}</span></button>)}</div>)}</nav>
      <form id="admin-settings" className="settings-editor" onSubmit={submit} noValidate>
      <section role="tabpanel" aria-labelledby="admin-tab-status" hidden={tab!=='status'}>{tab==='status'&&<CapabilityPanel active={tab==='status'} configure={page=>setTab(page)}/>}</section>
      <section role="tabpanel" aria-labelledby="admin-tab-traces" hidden={tab!=='traces'}>{tab==='traces'&&<TracePanel/>}</section>
      <section role="tabpanel" aria-labelledby="admin-tab-usage" hidden={tab!=='usage'}>{tab==='usage'&&<UsagePanel settings={draft.settings} value={draft.settings.usage||{limits:[]}} changed={usage=>updateSettings({usage})}/>}</section>
      <section role="tabpanel" aria-labelledby="admin-tab-access" hidden={tab!=='access'}>
        <div className="admin-section-heading"><ShieldCheck size={21}/><div><h2>访问与网关</h2></div></div>
        <GatewayPanel value={draft.runtime.server.gateway||defaultGateway} changed={gateway=>setDraft({...draft,runtime:{...draft.runtime,server:{...draft.runtime.server,gateway,access:{mode:'auto',https_url:'',certificate_url:''}}}})} revision={base.revision} dirty={pageDirty} blocked={busy||changedElsewhere||externalChanges} applied={()=>void readLatest()}/>
        <details className="advanced-fields"><summary>外部网关与设备引导</summary><p className="hint">使用自有 Caddy / Nginx 时，在此登记入口。内置网关发布后自动提供设备引导。</p>
        <label>访问方案<select value={access.mode||'auto'} disabled={locked('server.access.mode')} onChange={e=>updateAccess({mode:e.target.value as typeof access.mode})}><option value="auto">自动使用部署配置</option><option value="local_ca">局域网证书与扫码引导</option><option value="public_https">已有受信任域名 HTTPS</option><option value="disabled">关闭引导</option></select>{overrideHint('server.access.mode')}</label>
        <label>用户访问的 HTTPS 根地址<input placeholder="https://你的域名 或 https://局域网IP:8443" value={access.https_url} disabled={locked('server.access.https_url')} onChange={e=>updateAccess({https_url:e.target.value})}/>{overrideHint('server.access.https_url')}<span className="hint">留空使用内置网关部署值。域名方案可通过局域网 DNS 解析，无需逐台安装本地证书。</span></label>
        {base.active_runtime.access?.https_url&&<p className="hint">当前 HTTPS 入口：{base.active_runtime.access.https_url}</p>}
        <details><summary>高级证书来源</summary><label>公开根证书来源 URL<input value={access.certificate_url} disabled={locked('server.access.certificate_url')} placeholder="留空使用内置网关" onChange={e=>updateAccess({certificate_url:e.target.value})}/>{overrideHint('server.access.certificate_url')}<span className="hint">仅用于本地 CA 模式。此地址只应提供公开根证书，不能包含私钥。</span></label></details>
        <p className="hint">本地 CA 模式需要内置网关运行，由网关签发并提供公开根证书；网页展示二维码与安装指引，系统信任需在设备上确认。域名 HTTPS 模式使用已部署的网关和受信任证书。</p>
        <a className="button secondary" href="/setup/voice" target="_blank" rel="noreferrer">查看设备引导与当前部署状态</a></details>
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-voice" id="admin-section-voice" hidden={tab!=='voice'}>
        <div className="admin-section-heading"><div><p className="eyebrow">VOICE CALL</p><h2>通话设置</h2><p>从聊天页右上角打电话，通话实录独立保存。这里设置通话体验，保存后用于下一次通话。</p></div></div>
        <label>通话模式<select value={draft.settings.voice.transport||'streaming'} onChange={e=>updateSettings({voice:{...draft.settings.voice,transport:e.target.value as 'streaming'|'vad_http'}})}><option value="streaming">流式对话（低延迟）</option><option value="vad_http">分段对话（兼容模式）</option></select></label><label>实时识别档位<select value={draft.settings.voice.asr_delay||'medium'} onChange={e=>updateSettings({voice:{...draft.settings.voice,asr_delay:e.target.value as 'low'|'medium'|'high'}})}><option value="low">低延迟</option><option value="medium">平衡</option><option value="high">高准确率</option></select></label><label>通话时长上限（分钟）<input type="number" min={1} max={120} value={draft.settings.voice.session_minutes||30} onChange={e=>updateSettings({voice:{...draft.settings.voice,session_minutes:Number(e.target.value)}})}/></label>
        <details className="advanced-fields"><summary>高级音频参数</summary><p className="hint">默认参数可直接使用。只在收音、断句或播报长度不合适时调整。</p>        {([['silence_ms','停顿多久判定说完（毫秒）',300,3000,50],['threshold','语音能量门限（越小越灵敏）',.003,.1,.001],['minimum_ms','分段模式最短有效时长（毫秒）',100,2000,50],['maximum_ms','分段模式收音上限（毫秒）',5000,60000,1000],['max_playback_characters','每轮最多播报字符',500,20000,500]] as const).map(([key,label,min,max,step])=><label key={key}>{label}<input type="number" min={min} max={max} step={step} value={draft.settings.voice[key]} onChange={e=>updateSettings({voice:{...draft.settings.voice,[key]:Number(e.target.value)}})}/></label>)}
</details>
        <label>插话判断<select value={draft.settings.voice.barge_in_mode||'confirmed'} onChange={e=>updateSettings({voice:{...draft.settings.voice,barge_in_mode:e.target.value as 'confirmed'|'adaptive'|'manual'}})}><option value="confirmed">识别到有效文字再打断（推荐）</option><option value="adaptive">持续音量先打断（更快）</option><option value="manual">仅使用手动打断按钮</option></select></label><label>快速插话持续时间（毫秒）<input type="number" min={300} max={2000} step={40} value={draft.settings.voice.barge_in_minimum_ms||480} onChange={e=>updateSettings({voice:{...draft.settings.voice,barge_in_minimum_ms:Number(e.target.value)}})}/></label><p className="hint">回声消除与降噪由设备支持情况决定。Android 可在“我的 → 通话设置”录入本人声纹，在本机过滤旁人插话；启用后先验证说话人，再判断识别文字。网页未提供声纹验证，可使用手动模式。</p>
        <label className="admin-checkbox"><input type="checkbox" checked={draft.settings.voice.barge_in} onChange={e=>updateSettings({voice:{...draft.settings.voice,barge_in:e.target.checked}})}/><span>允许插话打断回复与播报</span></label>
        <p className="hint">通话保留文字实录，不录制整通电话音频。消息框的语音消息、转写和朗读是另外的功能，模型在功能模型中分别选择。</p>
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-tools" id="admin-section-tools" hidden={tab !== 'tools'}>
        <ToolsPanel savedTools={base.settings.tools} searchKeyReady={secretChanges[draft.settings.tools.search.api_key_env]===undefined?!!base.secrets.find(s=>s.name===draft.settings.tools.search.api_key_env)?.configured:!!secretChanges[draft.settings.tools.search.api_key_env]} pendingSecrets={Object.keys(secretChanges)} section={toolSection} sectionChanged={setToolSection} value={draft.settings.tools} changed={tools=>updateSettings({tools})} secretField={secretField} revision={base.revision} blocked={busy||changedElsewhere||externalChanges} generated={value=>acceptSaved(value,{},base)}/>
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-biography" hidden={tab!=='biography'}><BiographyPanel robots={base.settings.robots||[]} library={base.settings.biographies||{profiles:[],active_id:''}} revision={base.revision} blocked={busy||changedElsewhere||externalChanges} active={tab==='biography'} committed={value=>acceptSaved(value,{},base)}/></section>
      <section role="tabpanel" aria-labelledby="admin-tab-profile" hidden={tab!=='profile'}>
        {tab==='profile'&&<PersonalProfilePanel name={draft.settings.user_name||''} changed={user_name=>updateSettings({user_name})}/>}
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-companion" id="admin-section-companion" hidden={tab !== 'companion'}>
        {tab==='companion'&&<RobotPanel defaultName={base.settings.user_name||''} robots={draft.settings.robots||[]} library={base.settings.biographies||{profiles:[],active_id:''}} changed={robots=>updateSettings({robots})}/>}
        <details className="advanced-fields"><summary>通用交流原则</summary><label>通用交流原则<textarea value={draft.settings.persona} rows={4} required maxLength={10000} onChange={e=>updateSettings({persona:e.target.value})}/></label></details>
      </section>

      <section hidden={tab!=='companion'}><h3>长期事件关心</h3><p className="hint">开启后，对有明确未来时间的事件进行一次适时跟进。通知使用站内消息与已配置的标准 Web Push；没有新增模型调用。明确提醒不受此开关影响。</p>
      <label className="admin-checkbox"><input type="checkbox" checked={draft.settings.followup?.enabled||false} onChange={e=>updateSettings({followup:{enabled:e.target.checked,after_hours:draft.settings.followup?.after_hours||24,expiry_days:draft.settings.followup?.expiry_days||7,max_per_day:draft.settings.followup?.max_per_day||1,cooldown_hours:draft.settings.followup?.cooldown_hours||24}})}/><span>允许生活事件主动跟进</span></label>
      <details className="advanced-fields"><summary>调整关心频率与时间</summary><div className="two-columns">{([['after_hours','事件后多久跟进（小时）',1,720,24],['expiry_days','跟进有效期（天）',1,90,7],['max_per_day','每天最多主动关心',1,5,1],['cooldown_hours','两次主动关心间隔（小时）',1,720,24]] as const).map(([key,label,min,max,fallback])=><label key={key}>{label}<input type="number" min={min} max={max} value={draft.settings.followup?.[key]||fallback} onChange={e=>updateSettings({followup:{enabled:false,after_hours:24,expiry_days:7,max_per_day:1,cooldown_hours:24,...draft.settings.followup,[key]:Number(e.target.value)}})}/></label>)}</div></details></section>
      <section role="tabpanel" aria-labelledby={catalogTab?`admin-tab-${tab}`:'admin-tab-models'} id="admin-section-models" hidden={!catalogTab}>
        <div className="admin-section-heading"><Plug size={21} /><div><p className="eyebrow">MODELS & SERVICES</p><h2>{tabs.find(t=>t.id===tab)?.label}</h2><p>{tab==='routers'?'直接使用模型库中的模型，按用途选择首选和备用。':tab==='bindings'?'按用途调整路由策略，或指定固定模型与调用方式。':tab==='apis'?'集中维护服务地址和密钥，可使用通用兼容服务或可选预设。':'兼容配置描述调用格式，服务连接提供地址与鉴权，模型声明能力与可用调用方式，再按用途选择。'}</p></div></div>
        <ModelCatalogPanel active={catalogTab} navigate={setTab} secretDraft={catalogSecrets} restoreSecretDraft={setCatalogSecrets} pendingSecrets={Object.keys(catalogSecrets)} page={catalogTab?tab:'bindings'} billingReferences={base.secrets.filter(s=>s.configured&&s.name.startsWith("PARTNER_BILLING_")).map(s=>s.name)} keyReferences={base.secrets.filter(item=>item.name.startsWith('PARTNER_MODEL_')).map(item=>item.name)} secretsDirty={Object.keys(catalogSecrets).length>0} discardSecrets={names=>setCatalogSecrets(current=>names?Object.fromEntries(Object.entries(current).filter(([name])=>!names.includes(name))):{})} secretField={(name,label)=>renderSecret(name,label,true)} fileRevision={base.revision} blocked={busy || changedElsewhere || externalChanges}
          saved={() => { void api<Settings>('/settings').then(saved).catch(() => {}); void api<AdminConfig>('/admin/config').then(value=>applyLatest(value)).catch(() => {}); }}
          beforeSave={async (names) => {
            const changes=names?Object.fromEntries(Object.entries(catalogSecrets).filter(([name])=>names.includes(name))):catalogSecrets;
            if (!Object.keys(changes).length) return;
            const latest=await api<AdminConfig>('/admin/config');
            if(latest.external_changes||secretConflicts(base,latest,changes).length)throw new Error('服务密钥配置在其他位置发生变化，请先同步并检查后保存。');
            const value=await api<AdminConfig>('/admin/config','PUT',{revision:latest.revision,settings:latest.settings,runtime:latest.runtime,secrets:changes});
            acceptSaved(value,{},base);setCatalogSecrets(current=>Object.fromEntries(Object.entries(current).filter(([name,value])=>!(name in changes)||value!==changes[name])));
          }} />
      </section>

      <section role="tabpanel" aria-labelledby="admin-tab-lab" id="admin-section-lab" hidden={tab!=='lab'}>
        {(tab==='lab'||labOpened)&&<Suspense fallback={<p role="status">正在加载记忆实验室…</p>}>
          <MemoryLab active={tab==='lab'} saved={base.settings.memory}/>
        </Suspense>}
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-memory" id="admin-section-memory" hidden={tab !== 'memory'}>
        <div className="admin-section-heading"><BookOpen size={21} /><div><h2>记忆策略</h2><p>自动维护长期记忆，按周期生成短期摘要与会话状态；你随时可以修正或忘记。</p></div></div>
        <p className="settings-explainer">短期记忆帮助接上当前话题，长期记忆保存你希望被记住的事情。下面的默认值可以直接使用。</p>
        <label className="admin-checkbox"><input type="checkbox" checked={draft.settings.memory.enabled} onChange={e=>updateSettings({memory:{...draft.settings.memory,enabled:e.target.checked}})}/><span><strong>自动整理长期记忆</strong><small>理解保存、修正或遗忘的语义时立即处理；普通对话按轮数批量整理。</small></span></label>
        <StrategyField value={draft.settings.memory.retrieval_strategy||'adaptive'} onChange={v=>updateSettings({memory:{...draft.settings.memory,retrieval_strategy:v}})}/>
        <label className="admin-checkbox"><input type="checkbox" disabled={draft.settings.memory.retrieval_strategy==='classic'} checked={!!draft.settings.memory.extra_vectors} onChange={e=>updateSettings({memory:{...draft.settings.memory,extra_vectors:e.target.checked}})}/><span><strong>额外场景向量</strong><small>需绑定向量模型。启用后也会为符合条件的已有记忆补算，每条会增加一次向量请求，可能产生费用。基础检索不使用。</small></span></label>
        <label className="admin-checkbox"><input type="checkbox" disabled={draft.settings.memory.retrieval_strategy==='classic'} checked={!!draft.settings.memory.semantic_facets} onChange={e=>updateSettings({memory:{...draft.settings.memory,semantic_facets:e.target.checked}})}/><span><strong>偏好、事件与陪伴向量</strong><small>根据记忆类型补充一个专用向量。符合条件的新旧记忆每条额外请求一次，可能产生费用。</small></span></label>
        <label className="admin-checkbox"><input type="checkbox" disabled={!!draft.settings.memory.retrieval_strategy&&draft.settings.memory.retrieval_strategy!=='adaptive'} checked={!!draft.settings.memory.query_rewrite} onChange={e=>updateSettings({memory:{...draft.settings.memory,query_rewrite:e.target.checked}})}/><span><strong>用模型理解复杂问法</strong><small>仅自适应召回使用。弱匹配或多条件时将本轮问题交给记忆模型提取线索，最多额外调用一次记忆模型和一次向量模型。</small></span></label>
        <label>每聊多少轮整理一次<select value={draft.settings.memory.extraction_interval} onChange={e=>updateSettings({memory:{...draft.settings.memory,extraction_interval:Number(e.target.value)}})}>{[3,4,5].map(n=><option key={n} value={n}>{n}轮{n===4?'（默认）':''}</option>)}</select><span className="hint">一轮是一次用户发言和一次完成的回复。</span></label>
        <label className="admin-checkbox"><input type="checkbox" checked={draft.settings.memory.summary_enabled} onChange={e=>updateSettings({memory:{...draft.settings.memory,summary_enabled:e.target.checked}})}/><span><strong>为长对话维护摘要</strong><small>在对话变长时保留当前目标、限制和未完成的话题。</small></span></label>
        <details className="advanced-fields"><summary>高级：短期上下文与长期召回</summary><p className="hint">更大的上下文通常会增加模型用量。遗忘曲线只影响召回优先级，不会把事实自动变得不可信。</p>
        {([['history_messages','保留最近多少条消息',2,100,1],['context_tokens','上下文预算（估算 Token）',512,100000,512],['context_characters','原文字符预算',1000,100000,1000],['max_recalled','最多召回多少条长期记忆',1,30,1],['minimum_confidence','自动保存所需的最低把握',.5,1,.05],['recall_threshold','召回所需的最低匹配度',0,1,.01],['event_stability_days','事件记忆初始稳定天数',1,36500,1],['decay_beta','时间衰减曲线指数',.05,3,.05]] as const).map(([key,label,min,max,step])=><label key={key}>{label}<input type="number" min={min} max={max} step={step} value={draft.settings.memory[key]} onChange={e=>updateSettings({memory:{...draft.settings.memory,[key]:Number(e.target.value)}})}/></label>)}
        </details>
        <div className="admin-footnote"><ShieldCheck size={18}/><p>在聊天客户端的记忆页查看、修正或忘记具体内容；记忆使用的模型在功能模型页选择。</p></div>
      </section>

      <section role="tabpanel" aria-labelledby="admin-tab-system" id="admin-section-system" hidden={tab !== 'system'}>
        <div className="admin-section-heading"><Server size={21} /><div><h2>服务参数</h2><p>这部分通常只在部署时配置。环境变量提供的值保持只读；保存后的运行参数需要重启服务。</p></div></div>
        <p className="settings-explainer">当前网页地址：{window.location.origin}。局域网访问还需要部署时发布对应端口。</p><details className="advanced-fields"><summary>网络监听与网页目录</summary>        <div className="two-columns"><label>监听地址<input value={draft.runtime.server.address} disabled={locked('server.address')} onChange={event => setDraft({ ...draft, runtime: { ...draft.runtime, server: { ...draft.runtime.server, address: event.target.value } } })} />{overrideHint('server.address')}<span className="hint">当前运行：{base.active_runtime.address}</span></label>
          <label>PC Web 文件目录<input value={draft.runtime.server.frontend_dir} disabled={locked('server.frontend_dir')} onChange={event => setDraft({ ...draft, runtime: { ...draft.runtime, server: { ...draft.runtime.server, frontend_dir: event.target.value } } })} />{overrideHint('server.frontend_dir')}</label><label>管理后台文件目录<input value={draft.runtime.server.admin_dir||''} disabled={locked('server.admin_dir')} onChange={event=>setDraft({...draft,runtime:{...draft.runtime,server:{...draft.runtime.server,admin_dir:event.target.value}}})}/>{overrideHint('server.admin_dir')}<span className="hint">独立于聊天客户端；留空关闭管理网页。</span></label></div>
        <label>允许的前端来源<textarea rows={3} value={draft.runtime.server.allowed_origins.join('\n')} disabled={locked('server.allowed_origins')} onChange={event => setDraft({ ...draft, runtime: { ...draft.runtime, server: { ...draft.runtime.server, allowed_origins: event.target.value.split('\n') } } })} />{overrideHint('server.allowed_origins')}<span className="hint">每行一个完整来源地址；同源访问自动允许。</span></label>
</details>
        <details className="advanced-fields"><summary>数据库连接（PostgreSQL）</summary><p className="hint">修改这里不会迁移数据库，也不会修改数据库角色的密码。</p>
        <label>数据库连接 URL<input value={draft.runtime.database.url} disabled={locked('database.url')} onChange={event => setDraft({ ...draft, runtime: { ...draft.runtime, database: { ...draft.runtime.database, url: event.target.value } } })} />{overrideHint('database.url')}<span className="hint">URL 中不填写密码。当前连接：{base.active_runtime.database_url}</span></label>
        <label>数据库密码引用<span className="select-wrap"><select value={draft.runtime.database.password_env} disabled={locked('database.password_env')} onChange={event => setDraft({ ...draft, runtime: { ...draft.runtime, database: { ...draft.runtime.database, password_env: event.target.value } } })}><option value="POSTGRES_PASSWORD">POSTGRES_PASSWORD</option><option value="PGPASSWORD">PGPASSWORD</option></select><ChevronDown size={16} /></span>{overrideHint('database.password_env')}</label>
        {secretField(draft.runtime.database.password_env, '数据库密码（重启后使用）')}
        <p className="hint">这里修改连接凭据，不会修改 PostgreSQL 中已有角色的密码。</p>
        </details><details className="advanced-fields"><summary>聊天客户端访问令牌</summary><p className="hint">只用于聊天网页和移动客户端。管理后台使用独立的管理员账号和密码。</p>
        {secretField(draft.runtime.security.access_token_env, '个人访问令牌（重启后使用）')}
        <p className="hint">非回环监听必须配置客户端令牌。更换令牌并重启后，客户端需重新连接，管理员需重新登录。</p></details>
      </section>
      <section role="tabpanel" aria-labelledby="admin-tab-files" id="admin-section-files" hidden={tab!=='files'}>
        <div className="admin-section-heading"><FileCode2 size={21}/><div><h2>配置文件</h2><p>导出、重载和同步属于独立操作，不会自动保存表单修改。</p></div></div>
        <div className="admin-file-bar"><FileCode2 size={18}/><div><span>当前配置文件</span><code>{base.file_path}</code></div><span className="admin-revision">版本 {base.revision.slice(0,8)}</span></div>
        <div className="file-action-card"><div><h3>导出配置</h3><p>包含当前模型与用途分配，密钥自动脱敏。</p></div><button type="button" className="button secondary" onClick={()=>void downloadConfig().catch(e=>setError((e as Error).message))}><Download size={16}/>导出 YAML</button></div>
        <div className="file-action-card"><div><h3>同步手动修改的文件</h3><p>读取文件里的服务配置并保留当前草稿。模型清单需在模型页面单独导入。</p></div><button type="button" className="button secondary" disabled={busy} onClick={()=>void reload()}><RefreshCw size={16}/>同步文件并保留草稿</button></div>
        <div className="file-action-card"><div><h3>读取最新已保存状态</h3><p>在其他页面修改后，读取最新配置。刷新时保留未保存的草稿；同一字段有冲突时再选择合并。</p></div><button type="button" className="button secondary" disabled={busy} onClick={()=>void readLatest()}><RefreshCw size={16}/>刷新并保留草稿</button></div>
      </section>

      {editable && <SaveControl name={tab==='profile'?'名称':pageName} dirty={pageDirty}
        busy={busy} reason={saveReason} error={error}
        hint={tab==='profile'?'只保存名称。头像在预览后单独确认。':'只保存当前页面，其他页面的草稿与密钥继续保留。'}/>}
    </form>
    </div>
  </div>;
}
