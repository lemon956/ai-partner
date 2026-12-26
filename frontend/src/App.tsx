import { useEffect, useLayoutEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { BookOpen, Check, ChevronDown, CircleHelp, Download, Feather, Heart, Menu,
  MessageCircle, Moon, Plus, Search, Settings2, ShieldCheck, SlidersHorizontal,
  Sparkles, Square, Trash2, X, Pencil, Plug, LoaderCircle, LogOut, Phone, CalendarDays, Image, Pin } from 'lucide-react';
import { api, ApiError, chatStream, login, logout, restoreLogin, type Conversation, type Companion, type Memory,
  type ImageInput, type MemoryKind, type Message, type Settings, type MemoryJobStatus, type StreamEvent } from './api';
import VoiceCall from './VoiceCall';
import MessageAudio from './MessageAudio';
import MessageAttachments from './MessageAttachments';

import ClientSettings from './ClientSettings';
import UsageView from './UsageView';
import {useClientPreferences} from './client-preferences';
import Agenda from './Agenda';
import InAppNotifications from './InAppNotifications';
import type {CapabilityReport} from '../../shared/usage.ts';
import { ImagePicker, ImagePreviews, VoiceInput, SpeechButton, stopAudio } from './Multimodal';
import { currentBrowserRecordingBlockReason } from '../../shared/voice/recording-policy.ts';
import { modelFor, modelReady } from './model-readiness';
import { recordingNeedsWAV } from '../../shared/voice/recording-format.ts';
import { recoverChatTurn } from '../../shared/chat-recovery.ts';

type View = 'chat' | 'memories' | 'settings' | 'agenda' | 'usage';
const viewPaths:Record<View,string>={chat:'/',memories:'/memories',settings:'/settings',agenda:'/agenda',usage:'/usage'};
const viewFromPath=():View=>({settings:'settings',memories:'memories',agenda:'agenda',usage:'usage'} as Record<string,View>)[window.location.pathname.split('/')[1]]||'chat';
const kindNames: Record<MemoryKind, string> = { fact: '关于你', preference: '偏好', event: '事件', episode: '共同经历', agreement: '约定' };
const formatDate = (value: string) => new Date(value).toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' });

function Dialog({ title, children, close, className }: { title: string; children: ReactNode; close: () => void; className?: string }) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleID = useId();
  useEffect(() => {
    ref.current?.showModal();
    ref.current?.querySelector<HTMLElement>('input:not([disabled]), textarea:not([disabled]), select:not([disabled])')?.focus();
  }, []);
  return <dialog ref={ref} className={className} aria-labelledby={titleID} onCancel={e => { e.preventDefault(); close(); }} onClick={e => { if (e.target === ref.current) close(); }}>
    <div className="dialog-head"><h2 id={titleID}>{title}</h2><button className="icon-button" onClick={close} aria-label="关闭"><X size={20} /></button></div>
    {children}
  </dialog>;
}

const scopeLabels = { personal: '个人共享', relationship: '双方关系', companion: '机器人设定', private: '仅指定机器人' };
type Access = {scope: keyof typeof scopeLabels; companion_id: string; use_policy: 'quiet'|'normal'; sensitive: boolean};
const initialAccess = (m?: Memory):Access => ({scope:m?.scope || 'personal',companion_id:m?.companion_id || '',use_policy:m?.use_policy || 'normal',sensitive:!!m?.sensitive});

// 记忆的归属范围决定谁能读取，使用策略决定何时可以在回答中提及，两项需要分别保存。
function AccessFields({value, bots, change}:{value:Access;bots:Companion[];change:(next:Access)=>void}) {
  const available=bots.filter(b=>!b.archived);
  return <>
    <label>谁可以使用<select value={value.scope} onChange={e=>change({...value,scope:e.target.value as Access['scope'],companion_id:e.target.value==='personal'?'':value.companion_id||available[0]?.id||''})}>
      <option value="personal">个人资料 · 所有机器人</option>
      <option value="relationship">双方关系 · 与一个机器人的约定和经历</option>
      <option value="companion">机器人设定 · 仅属于该机器人</option>
      <option value="private">私密 · 仅指定机器人在被问到时使用</option>
    </select></label>
    {value.scope!=='personal' && <label>指定机器人<select required value={value.companion_id} onChange={e=>change({...value,companion_id:e.target.value})}>
      <option value="">请选择机器人</option>{available.map(b=><option value={b.id} key={b.id}>{b.name}</option>)}
    </select></label>}
    <label className="memory-check"><input type="checkbox" checked={value.use_policy==='quiet'} onChange={e=>change({...value,use_policy:e.target.checked?'quiet':'normal'})}/>别主动提及或跟进</label>
    <label className="memory-check"><input type="checkbox" checked={value.sensitive} onChange={e=>change({...value,sensitive:e.target.checked})}/>敏感内容，仅在直接问到时使用</label>
  </>;
}

function MemoryEditor({ memory, close, save, bots }: {
  memory: Memory | null; close: () => void; bots: Companion[]; save: (content: string, kind: MemoryKind, access?:Access) => Promise<void>;
}) {
  const [access,setAccess]=useState(initialAccess());
  const [content, setContent] = useState(memory?.content ?? '');
  const [kind, setKind] = useState<MemoryKind>(memory?.kind ?? 'fact');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  // 表单提交时只组装用户可以编辑的字段，记忆标识、确认状态等由服务端维护。
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try { await save(content.trim(), kind, memory?undefined:access); close(); }
    catch (error) { setError((error as Error).message); }
    finally { setBusy(false); }
  };
  return <Dialog title={memory ? '修正这条记忆' : '留下一件关于你的事'} close={close}>
    <form onSubmit={submit} className="stack">
      <label>内容<textarea autoFocus value={content} onChange={e => setContent(e.target.value)} maxLength={2000} rows={5} required placeholder="例如：我更喜欢先被倾听，再一起想办法。" /></label>
      <label>类型<span className="select-wrap"><select value={kind} onChange={e => setKind(e.target.value as MemoryKind)}>
        {Object.entries(kindNames).filter(([k])=>k!=="episode"||memory?.kind==="episode").map(([key, name]) => <option key={key} value={key}>{name}</option>)}
      </select><ChevronDown size={16} /></span></label>
      {!memory&&<AccessFields bots={bots} value={access} change={setAccess}/>}
      {memory?.episode&&<p className="hint">修正后以新内容为准，旧的情景描述和感受将移除。</p>}
      {error && <p className="form-error" role="alert">{error}</p>}
      <p className="hint">保存后，它会成为有效的长期记忆。你随时可以修正或忘记。</p>
      <div className="dialog-actions"><button type="button" className="button secondary" onClick={close}>取消</button><button className="button primary" disabled={!content.trim() || busy}>{busy ? '保存中…' : '保存记忆'}</button></div>
    </form>
  </Dialog>;
}

function MemoryCard({ memory, edit, approve, forget, changed, bots, purged }: {
  bots:Companion[]; purged:()=>Promise<void>;
  memory: Memory; edit: () => void; approve: () => void; forget: () => void; changed: () => Promise<void>;
}) {
  const [access,setAccess]=useState<Access|null>(null);
  const [preview,setPreview]=useState<{memory_count:number;message_count:number;confirmation:string}|null>(null);
  const apply=async (fn:()=>Promise<void>)=>{
    setPinning(true); setPolicyError('');
    try {await fn();} catch(e){setPolicyError((e as Error).message);} finally {setPinning(false);}
  };
  const episode=memory.episode;
  const [pinning, setPinning] = useState(false);
  const [policyError, setPolicyError] = useState('');
  return <article className="memory-card">
    <div className="memory-card-top"><span className={`memory-kind ${memory.status === 'pending' ? 'pending' : ''}`}>
      {memory.status === 'pending' ? '旧版未启用' : memory.status === 'superseded' ? '历史版本' : memory.status === 'archived' ? '归档' : kindNames[memory.kind]}</span>{memory.pinned && <span className="memory-core"><Pin size={12} />核心</span>}<time dateTime={memory.updated_at}>{formatDate(memory.updated_at)}</time></div>
    <p>{memory.content}</p>
    <button className="text-button memory-access" onClick={()=>{setPolicyError('');setAccess(initialAccess(memory))}}>
      <ShieldCheck size={15}/>{[scopeLabels[memory.scope||'personal'],bots.find(b=>b.id===memory.companion_id)?.name,memory.sensitive&&'敏感',memory.use_policy==='quiet'&&'不主动提'].filter(Boolean).join(' · ')}<ChevronDown size={14}/>
    </button>
    {access&&<Dialog title="记忆使用范围" close={()=>setAccess(null)}><form className="stack" onSubmit={e=>{
      e.preventDefault();void apply(async()=>{
        const patch:Partial<Access>={};
        if(access.scope!==(memory.scope||'personal')||access.companion_id!==(memory.companion_id||'')){patch.scope=access.scope;patch.companion_id=access.companion_id;}
        if(access.sensitive!==!!memory.sensitive) patch.sensitive=access.sensitive;
        if(access.use_policy!==(memory.use_policy||'normal')) patch.use_policy=access.use_policy;
        if(Object.keys(patch).length){await api('/memories/'+memory.id+'/visibility','PATCH',patch);await changed();}
        setAccess(null);
      });
    }}>
      <AccessFields bots={bots} value={access} change={setAccess}/>
      <p className="hint">范围调整也会影响历史版本和关联经历。置顶不能绕过限制。</p>
      {policyError&&<p className="form-error" role="alert">{policyError}</p>}
      <div className="dialog-actions"><button type="button" className="button secondary" onClick={()=>setAccess(null)}>取消</button><button disabled={pinning} className="button primary">保存</button></div>
    </form></Dialog>}
    {episode&&<details className="memory-details"><summary>{episode.title}</summary>
      <p>{episode.summary}</p><p className="hint">{[episode.participants?.join('、'),episode.location].filter(Boolean).join(' · ')}</p>
      {episode.user_expressed_feeling&&<p>当时的感受「{episode.user_expressed_feeling}」</p>}
      {episode.meaning&&<p>对你的意义「{episode.meaning}」</p>}
    </details>}
    <details className="memory-details"><summary>来源与记忆详情</summary>
    <p className="memory-metadata">提取置信度 {Math.round((memory.confidence ?? .95) * 100)}% · 重要性 {Math.round((memory.importance ?? .5) * 100)}%{memory.pinned ? ' · 核心记忆' : ''}<br />最近确认 {formatDate(memory.last_confirmed_at || memory.updated_at)}{memory.occurred_at ? ` · 事件 ${formatDate(memory.occurred_at)}` : ''}{memory.valid_to ? ` · 截止 ${formatDate(memory.valid_to)}` : ''}</p>
    <RecallDetails memory={memory} />
    {memory.source_content ? <div className="memory-source"><span className="hint">来自对话</span><blockquote>{memory.source_content}</blockquote></div>
      : <span className="hint">由你亲自留下</span>}
    <button className="text-button quiet" disabled={pinning} onClick={()=>void apply(async()=>setPreview(await api<NonNullable<typeof preview>>('/memories/'+memory.id+'/purge')))}>预览彻底删除范围</button>
    </details>
    {preview&&<Dialog title="彻底删除记忆和原文？" close={()=>setPreview(null)}>
      <p className="dialog-description">将永久删除 {preview.memory_count} 条记忆和 {preview.message_count} 条消息，包括关联版本、同来源记忆、相关回复及附件。无法撤销。</p>
      {policyError&&<p className="form-error" role="alert">{policyError}</p>}
      <div className="dialog-actions"><button className="button secondary" onClick={()=>setPreview(null)}>取消</button><button className="button destructive" disabled={pinning} onClick={()=>void apply(async()=>{
        await api('/memories/'+memory.id+'/purge','POST',{confirmation:preview.confirmation});setPreview(null);await purged();
      })}>永久删除</button></div>
    </Dialog>}
    {policyError && !preview && !access && <p className="form-error" role="alert">{policyError}</p>}
    <div className="memory-actions">
      {memory.status === 'pending' && <button className="text-button accent" onClick={approve}><Check size={15} />加入当前记忆</button>}
      {(memory.status === 'active' || memory.status === 'pending') && <button className="text-button" onClick={edit}><Pencil size={14} />修正</button>}
      {memory.status === 'active' && <button className="text-button" aria-pressed={!!memory.pinned} disabled={pinning} onClick={async () => {
        setPinning(true); setPolicyError('');
        try { await api(`/memories/${memory.id}/policy`, 'PATCH', { pinned: !memory.pinned, importance: memory.importance ?? .5, stability_days: memory.stability_days ?? 90 }); await changed(); }
        catch (e) { setPolicyError((e as Error).message); }
        finally { setPinning(false); }
      }}><Pin size={14} />{pinning ? '更新中…' : memory.pinned ? '取消核心记忆' : '设为核心记忆'}</button>}
      <button className="text-button quiet" onClick={forget}><Trash2 size={14} />忘记</button>
    </div>
  </article>;
}

function MemoryJobBadge({ job }: { job?: MemoryJobStatus }) {
  // 普通消息也会经过记忆意图判断，仅在实际进入更新流程后显示保存进度。
  // Ordinary messages are classified too; only an actual update gets a saving badge.
  if (!job || (job.kind === 'intent' && job.state !== 'failed')) return null;
  if (job.kind === 'intent') return <span className="memory-job-badge" role="status"><BookOpen size={13} />记忆意图判断失败，可在记忆页重试</span>;
  const text = job.state === 'running' ? '正在更新记忆…'
    : job.state === 'pending' ? job.attempts ? '记忆更新正在重试…' : '已接收，正在更新记忆…'
    : job.state === 'failed' ? '记忆未保存，请检查模型配置'
    : job.result.outcome === 'invalidated' ? '本次整理因内容修正或删除已取消'
    : (job.result.changed ?? 0) > 0 ? '记忆已更新' : '未发现需要新增或修改的长期记忆';
  return <span className="memory-job-badge" role="status"><BookOpen size={13} />{text}</span>;
}

// 召回详情按需加载，避免浏览记忆列表时为每个条目都额外发起查询。
function RecallDetails({ memory }: { memory: Memory }) {
  const [items, setItems] = useState<{ relevance: number; confidence: number; decay: number; score: number; method: string }[] | null>(null);
  const [error, setError] = useState('');
  return <details onToggle={event => {
    if (event.currentTarget.open) void api<NonNullable<typeof items>>(`/memories/${memory.id}/recalls`).then(setItems).catch(e => setError((e as Error).message));
  }}><summary>召回依据与保留策略</summary>
    <p className="hint">置信度描述提取证据；时间只影响召回优先级。稳定周期 {Math.round(memory.stability_days ?? 90)} 天。</p>
    {items && !items.length && <p className="hint">尚无召回记录。</p>}
    {items?.slice(0, 3).map((item, index) => <p className="hint" key={index}>相关度 {item.relevance.toFixed(2)} · 时间系数 {item.decay.toFixed(2)} · 综合分 {item.score.toFixed(2)}<br />{item.method}</p>)}
    {error && <p className="form-error">{error}</p>}
  </details>;
}

export default function App() {
  const preferences=useClientPreferences();
  const recordingRestriction = currentBrowserRecordingBlockReason();
  const [view, setView] = useState<View>(viewFromPath);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [capabilities,setCapabilities]=useState<CapabilityReport|null>(null);
  const [conversations, setConversations] = useState<Conversation[]>([]);
 const [companions,setCompanions]=useState<Companion[]>([]),[companionID,setCompanionID]=useState('default');
 const companionDrafts=useRef<Record<string,{draft:string;images:ImageInput[];selected:string|null}>>({});
  const [selected, setSelected] = useState<string | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [,setToolRuns]=useState<{id?:string;name:string;state:string;result?:unknown;error?:string}[]>([]);
  const [memories, setMemories] = useState<Memory[]>([]);
  const [draft, setDraft] = useState('');
  const [images, setImages] = useState<ImageInput[]>([]);
  const [imageMode,setImageMode]=useState(false);
  const [callOpen,setCallOpen]=useState(false);
  const voiceConversation=useRef<string|null>(null);
  const [voiceMessages,setVoiceMessages]=useState<Message[]>([]);
  const [callHistory,setCallHistory]=useState<Conversation[]|null>(null);
  const [callRecord,setCallRecord]=useState<{title:string;messages:Message[]}|null>(null);
  const [mediaBusy, setMediaBusy] = useState(false);
  const [imageBusy, setImageBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const [loading, setLoading] = useState(true);
  const [connected, setConnected] = useState(false);
  const [loggingOut,setLoggingOut]=useState(false);
  const authRevision=useRef(0);
  const [needsToken, setNeedsToken] = useState(false);
  const [tokenDraft, setTokenDraft] = useState('');
  const [sidebar, setSidebar] = useState(false);
  const [memoryPanel, setMemoryPanel] = useState(false);
  const [conversationQuery, setConversationQuery] = useState('');
  const [notice, setNotice] = useState('');
  const [memoryQuery, setMemoryQuery] = useState('');
  const [memoryFilter, setMemoryFilter] = useState<'all' | 'active' | 'pending'>('all');
  const [editor, setEditor] = useState<{ memory: Memory | null } | null>(null);
  const [deletion, setDeletion] = useState<{ type: 'memory' | 'conversation'; id: string } | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [jobFailures, setJobFailures] = useState(0);
  const [memoryJobs, setMemoryJobs] = useState<Record<string, MemoryJobStatus>>({});
  const [shortMemory, setShortMemory] = useState<{ summary: string; working_state: { topic: string; goal: string; open_questions?: string[] } } | null>(null);
  const bottom = useRef<HTMLDivElement>(null);
  const follow = useRef(true), revealSend = useRef(false), lastScroll = useRef(0);
  const [receiptOffline,setReceiptOffline] = useState(false);
  const textarea = useRef<HTMLTextAreaElement>(null);
  const abort = useRef<AbortController | null>(null);
  const loadVersion = useRef(0);

  const refreshMemories = async () => {
    const version=authRevision.current;
    const [items, jobs] = await Promise.all([api<Memory[]>('/memories'), api<Record<string, number>>('/memory-jobs')]);
    if(version!==authRevision.current)return;
    setMemories(items); setJobFailures(jobs.failed ?? 0);
  };
  // 并行读取客户端启动所需数据。登录版本用于丢弃退出或重新登录之前的旧请求结果。
  const boot = async () => {
    const version=authRevision.current;
    setLoading(true);
    try {
      const [config, chats, caps,bots] = await Promise.all([api<Settings>('/settings'),api<Conversation[]>('/conversations'),api<CapabilityReport>('/capabilities?platform=desktop_web'),api<Companion[]>('/companions')]);
      if(version!==authRevision.current)return;
      setSettings(config);setCapabilities(caps); setConversations(chats);setCompanions(bots); setConnected(true); setNeedsToken(false);
      const linked=new URLSearchParams(location.search).get('conversation');if(linked&&chats.some(c=>c.id===linked)){await openConversation(linked);history.replaceState({},'','/');}else if(!selected){const bot=bots.find(b=>b.id===companionID)||bots[0];if(bot){setCompanionID(bot.id);if(bot.conversation_id)await openConversation(bot.conversation_id);}}
      await refreshMemories();
      if(version===authRevision.current)setNotice('');
    } catch (error) {
      if(version!==authRevision.current)return;
      setConnected(false);
      setNeedsToken(error instanceof ApiError && error.status === 401);
      if (!(error instanceof ApiError && error.status === 401)) setNotice((error as Error).message);
    } finally { if(version===authRevision.current)setLoading(false); }
  };
  const signOut=async()=>{
    if(loggingOut)return;setLoggingOut(true);
    try{await logout();authRevision.current++;loadVersion.current++;abort.current?.abort();stopAudio();setCallOpen(false);setConnected(false);setSettings(null);setCapabilities(null);setConversations([]);setCompanions([]);setCompanionID('default');companionDrafts.current={};setSelected(null);setMessages([]);setToolRuns([]);setMemories([]);setMemoryJobs({});setShortMemory(null);setDraft('');setImages([]);setSending(false);setSidebar(false);setTokenDraft('');setEditor(null);setDeletion(null);setNotice('');setNeedsToken(true);}
    catch(error){setNotice((error as Error).message);}
    finally{setLoggingOut(false);}
  };
  useEffect(() => { void restoreLogin().then(boot).catch(e=>{setNeedsToken(e instanceof ApiError && e.status===401);setLoading(false);setNotice((e as Error).message);}); return () => abort.current?.abort(); }, []);
  useEffect(() => {
    if (!connected) return;
    const timer = setInterval(() => {
      if (document.visibilityState === 'visible') void refreshMemories().catch(() => {});
    }, 5000);
    return () => clearInterval(timer);
  }, [connected]);
  useEffect(()=>{
    if(!connected)return;
    let sequence=0,active=true;
    const refresh=()=>{if(document.visibilityState==='hidden')return;const n=++sequence,revision=authRevision.current;void Promise.all([api<Settings>('/settings'),api<CapabilityReport>('/capabilities?platform=desktop_web'),api<Companion[]>('/companions').catch(()=>null)]).then(([value,caps,bots])=>{if(active&&n===sequence&&revision===authRevision.current){setSettings(value);setCapabilities(caps);if(bots)setCompanions(bots);}}).catch(()=>{});};
    window.addEventListener('focus',refresh);document.addEventListener('visibilitychange',refresh);const timer=setInterval(refresh,30000);
    return()=>{active=false;window.removeEventListener('focus',refresh);document.removeEventListener('visibilitychange',refresh);clearInterval(timer);};
  },[connected]);
  const jobKey = messages.filter(m => m.memory_job_id).slice(-10).map(m => m.memory_job_id).join('|');
  // 跟踪本轮记忆任务的最终状态，结束时刷新记忆列表，组件切换后撤销旧轮询。
  useEffect(() => {
    if (!connected || !jobKey) return;
    let active = true; let timer: ReturnType<typeof setTimeout> | undefined;
    const poll = async () => {
      const responses = await Promise.all(jobKey.split('|').map(id => api<MemoryJobStatus>(`/memory-jobs/${id}`).catch(() => null)));
      const values = responses.filter((value): value is MemoryJobStatus => value !== null);
      if (!active) return;
      setMemoryJobs(previous => ({ ...previous, ...Object.fromEntries(values.map(v => [v.id, v])) }));
      if (responses.some(v => v === null) || values.some(v => v.state === 'pending' || v.state === 'running')) timer = setTimeout(() => void poll(), 1500);
      else void refreshMemories().catch(() => {});
    };
    void poll(); return () => { active = false; clearTimeout(timer); };
  }, [connected, jobKey]);
  useEffect(() => {
    if (!connected || !selected) { setShortMemory(null); return; }
    let active = true; setShortMemory(null);
    const read = () => { void api<NonNullable<typeof shortMemory>>(`/conversations/${selected}/memory-state`).then(value => { if (active) setShortMemory(value); }).catch(() => {}); };
    read(); const timer = setInterval(read, 5000); return () => { active = false; clearInterval(timer); };
  }, [connected, selected]);
  const watched=messages.filter(m=>m.operation && m.status!=='streaming').slice(0,32).map(m=>m.id).join('|');
  // 只在当前聊天含未完成操作时查询回执。依赖变化时同时取消网络请求和下一次定时器。
  useEffect(()=>{
    setReceiptOffline(false);
    if (!connected || !selected || view!=='chat' || !watched) return;
    const controller=new AbortController();
    let timer:ReturnType<typeof setTimeout>;
    async function poll(){
      let delay=1800;
      try {
        const {updates}=await api<{updates:Pick<Message,'id'|'content'|'status'|'operation'>[]}>(
          `/conversations/${selected}/operations`,'POST',{ids:watched.split('|')},controller.signal);
        if(controller.signal.aborted)return;
        setReceiptOffline(false);
        // 回执按助手消息标识就地合并，用户可能已经发送了新消息，不能默认替换最后一条。
        setMessages(items=>items.map(m=>{
          const update=m.operation && updates.find(v=>v.id===m.id);
          if(!update)return m;
          return {...m,operation:update.operation,status:update.status,content:update.content};
        }));
      }catch{
        if(controller.signal.aborted)return;
        setReceiptOffline(true);delay=5000;
      }
      timer=setTimeout(poll,delay);
    }
    void poll();
    return ()=>{clearTimeout(timer);controller.abort()};
  },[connected,selected,view,watched]);
  // 在浏览器绘制前根据最终内容高度定位。主动发送优先显示新消息，上滑阅读时保留用户位置。
  useLayoutEffect(()=>{
    const node=bottom.current?.parentElement;
    if(!node || !(revealSend.current || follow.current && preferences.value.autoScroll))return;
    node.scrollTop=node.scrollHeight;
    lastScroll.current=node.scrollTop;
    revealSend.current=false;
  },[messages,sending,view,preferences.value.autoScroll]);
  useEffect(() => {
    if (textarea.current) { textarea.current.style.height = 'auto'; textarea.current.style.height = `${Math.min(textarea.current.scrollHeight, 160)}px`; }
  }, [draft]);

  useEffect(() => {
    const navigate = () => {setCallOpen(false);setMemoryPanel(false);stopAudio();setView(viewFromPath());setSidebar(false);};
    window.addEventListener('popstate', navigate);
    return () => window.removeEventListener('popstate', navigate);
  }, []);
  const changeView = (next: View) => {
    setCallOpen(false);
    setMemoryPanel(false);
    const path = viewPaths[next];
    if (window.location.pathname !== path) window.history.pushState({}, '', path);
    stopAudio(); setView(next); setSidebar(false); setNotice('');
  };
  // 打开其他会话时同时加载对应历史和关联数据，按调用目的决定是否保留原输入草稿。
  const openConversation = async (id: string,preserveDraft=false) => {
    if (sending) return;
    const version = ++loadVersion.current;
    follow.current=true;changeView('chat');if(!preserveDraft)setImages([]); setSelected(id); setMessages([]); setToolRuns([]); setLoading(true);
    try { const [items,runs,conversation] = await Promise.all([api<Message[]>(`/conversations/${id}/messages`),api<{id?:string;name:string;state:string;result?:unknown;error?:string}[]>(`/conversations/${id}/tool-runs`),api<Conversation>(`/conversations/${id}`)]); if (version === loadVersion.current) {setSelected(conversation.id);setMessages(items);setToolRuns(runs);setCompanionID(conversation.companion_id||'default');setConversations(current=>current.some(v=>v.id===conversation.id)?current: [conversation,...current]);} }
    catch (error) { setNotice((error as Error).message); }
    finally { if (version === loadVersion.current) setLoading(false); }
  };
  const openCompanion=async(bot:Companion)=>{
    if(sending||callOpen)return;
    if(bot.id===companionID&&selected){changeView('chat');return;}
    companionDrafts.current[companionID]={draft,images,selected};
    const saved=companionDrafts.current[bot.id];setCompanionID(bot.id);setDraft(saved?.draft||'');setImages(saved?.images||[]);
    const id=bot.conversation_id;
    if(id)await openConversation(id,true);else{loadVersion.current++;setSelected(null);setMessages([]);setToolRuns([]);setLoading(false);changeView('chat');}
  };
  const clearCurrentChat = () => {
    if (sending) return;
    loadVersion.current++; setSelected(null); setMessages([]); setToolRuns([]); setDraft(''); setImages([]); setLoading(false); changeView('chat');
    setTimeout(() => textarea.current?.focus(), 0);
  };
  // 发送前按文字、图片理解和图片生成选择用途。配置不完整时保留输入，避免用户重新填写。
  const send = async () => {
    if ((!draft.trim() && !images.length) || sending || loading || !connected || mediaBusy || imageBusy) return;
    stopAudio();
    const profile = settings?.profiles.find(p => p.id === (imageMode?settings.model_bindings?.image?.model_id:images.length ? settings.vision_profile_id : settings.chat_profile_id));
    const role=imageMode?'image':images.length?'vision':'chat';
    if (!(capabilities?.configured[role]??(!!profile?.base_url&&!!profile.model))) {
      changeView('settings'); setNotice('请在独立管理后台配置可用模型，你想说的话会保留在输入框里。'); return;
    }
    const content = draft.trim(); const sentImages = images; const beforeIDs = messages.map(message => message.id); const version = authRevision.current;
    let conversationId = selected; let assistantId = ''; let started = false;
    setSending(true); setDraft(''); setImages([]); setNotice(''); abort.current = new AbortController();
    try {
      if (!conversationId) {
        const conversation = await api<Conversation>('/conversations', 'POST',{companion_id:companionID});
        conversationId = conversation.id; setSelected(conversation.id); setConversations(chats => [conversation, ...chats.filter(c=>c.id!==conversation.id)]);
      }
      // 一次请求可返回多类事件。先用开始事件取得消息标识，后续文字、媒体和操作状态都关联回原消息。
      await chatStream(conversationId, content, abort.current.signal, event => {
        if (event.event === 'start') {
          started = true; assistantId = event.data.assistant.id;
          follow.current=true;revealSend.current=true;
          setMessages(previous => [...previous, ...(event.data.user?[event.data.user]:[]), event.data.assistant]);
        } else if(event.event==='activity') {
          setMessages(items=>items.map(m=>m.id===assistantId?{...m,activity:event.data}:m));
        } else if(event.event==='operation') {
          setMessages(items=>items.map(m=>m.id===assistantId?{...m,activity:undefined,operation:event.data.operation}:m));
        } else if (event.event === 'delta') {
          setMessages(previous => previous.map(m => m.id === assistantId ? { ...m, activity:undefined, content: m.content + event.data.text } : m));
        } else if(event.event==='audio'){setMessages(previous=>previous.map(m=>m.id===event.data.assistant_id?{...m,audio:event.data.audio,...(event.data.transcript?{content:event.data.transcript}:{})}:m));
        } else if(event.event==='attachment'){setMessages(previous=>previous.map(m=>m.id===event.data.assistant_id?{...m,attachments:[...(m.attachments||[]),event.data.attachment]}:m));
        } else if(event.event==='image'){setMessages(previous=>previous.map(m=>m.id===event.data.assistant_id?{...m,images:[...(m.images||[]),event.data.image]}:m));
        } else if (event.event === 'tool') {setToolRuns(previous=>[event.data,...previous.filter(v=>event.data.id?v.id!==event.data.id&&(v.id||v.name!==event.data.name):true)].slice(0,10));
        } else if (event.event === 'error') setNotice(event.data.message);
        else if (event.event === 'done') {
          setMessages(previous => previous.map(m => m.id === assistantId ? { ...m, activity:undefined, status: event.data.status } : m));
        }
      }, sentImages, imageMode?'image':'chat');
    } catch (error) {
      if (version !== authRevision.current) return;
      if ((error as Error).name !== 'AbortError') setNotice((error as Error).message || '连接中断，请检查网络。');
      if (started) setMessages(previous => previous.map(m => m.id === assistantId ? { ...m, status: 'interrupted' } : m));
      try {
        if (!conversationId) throw error;
        const recovered = await recoverChatTurn(() => api<Message[]>(`/conversations/${conversationId}/messages`), {
          beforeIDs, content, images: sentImages, assistantID: assistantId, rejected: error instanceof ApiError && error.status >= 400 && error.status < 500,
        });
        if (version !== authRevision.current) return;
        setMessages(recovered.messages);
        if (!recovered.accepted) { setDraft(previous => previous || content); setImages(sentImages); }
      } catch {
        if (version !== authRevision.current) return;
        if (!started) { setDraft(previous => previous || content); setImages(sentImages); }
        if (!(error instanceof ApiError && error.status)) setNotice('连接已中断，暂时无法确认消息是否已保存。恢复网络后请先检查历史，再重试。');
      }
    } finally {
      if (version !== authRevision.current) return;
      setSending(false); abort.current = null;
      void api<Conversation[]>('/conversations').then(setConversations).catch(() => {});void api<Companion[]>('/companions').then(setCompanions).catch(()=>{});
      void refreshMemories().catch(() => {});
    }
  };
  // 电话使用独立消息列表，语音事件只影响通话字幕与记录，避免混入正在查看的文字聊天。
  const voiceEvent=(event:StreamEvent)=>{
    if(event.event==='start'){setSending(true);setVoiceMessages(items=>[...items,...(event.data.user?[event.data.user]:[]),event.data.assistant]);}
    else if(event.event==='delta')setVoiceMessages(items=>items.map((item,i)=>i===items.length-1&&item.role==='assistant'?{...item,content:item.content+event.data.text}:item));
    else if(event.event==='audio')setVoiceMessages(items=>items.map(item=>item.id===event.data.assistant_id?{...item,audio:event.data.audio,...(event.data.transcript?{content:event.data.transcript}:{})}:item));
    else if(event.event==='image')setVoiceMessages(items=>items.map(item=>item.id===event.data.assistant_id?{...item,images:[...(item.images||[]),event.data.image]}:item));
    else if(event.event==='done'){setSending(false);setVoiceMessages(items=>items.map((item,i)=>i===items.length-1&&item.role==='assistant'?{...item,status:event.data.status}:item));void refreshMemories().catch(()=>{});}
    else if(event.event==='error')setNotice(event.data.message);
    
  };
  const prepareVoiceConversation=async()=>{const conversation=await api<Conversation>('/conversations','POST',{kind:'call',companion_id:companionID});voiceConversation.current=conversation.id;setVoiceMessages([]);return conversation.id;};
  // 分段语音调用复用聊天接口，同时返回取消句柄，让插话能及时终止上一次请求。
  const sendVoice=(text:string,emit:(event:StreamEvent)=>void,view:string)=>{
    const controller=new AbortController();let cancelled=false;setSending(true);
    const done=(async()=>{try{
      if(!voiceConversation.current){const conversation=await api<Conversation>('/conversations','POST',{kind:'call',companion_id:companionID});voiceConversation.current=conversation.id;}
      for(let attempt=0;attempt<12;attempt++){if(cancelled)return;try{await chatStream(voiceConversation.current,text,controller.signal,emit,[],'chat',view);return;}catch(error){if(!(error instanceof ApiError&&error.status===409)||attempt===11)throw error;await new Promise(resolve=>setTimeout(resolve,250));}}
    }catch(error){if(!cancelled)throw error;}finally{setSending(false);void refreshMemories().catch(()=>{});}})();
    return{done,cancel:async()=>{cancelled=true;controller.abort();setVoiceMessages(items=>items.map(item=>item.status==='streaming'?{...item,status:'interrupted'}:item));if(voiceConversation.current)await api('/conversations/'+voiceConversation.current+'/cancel','POST').catch(()=>{});}};
  };
  const closeVoiceCall=()=>{const id=voiceConversation.current;voiceConversation.current=null;setCallOpen(false);setSending(false);if(id)void api(`/conversations/${id}/call-state`,'POST',{status:'ended'}).catch(()=>{});};
  const stop = async () => {
    if (selected) try { await api(`/conversations/${selected}/cancel`, 'POST'); }
    catch (error) { abort.current?.abort(); setNotice((error as Error).message); }
  };
  const approve = async (id: string) => {
    try { await api(`/memories/${id}/approve`, 'POST'); await refreshMemories(); }
    catch (error) { setNotice((error as Error).message); }
  };
  const afterMemoryChange = async () => {
    setShortMemory(null);
    await refreshMemories();
  };
  // 永久清除可能影响来源消息和已显示的上下文，完成后需要同步刷新关联视图。
  const afterPurge = async () => {
    const revision = authRevision.current, version = loadVersion.current;
    setMessages([]); setToolRuns([]); setShortMemory(null);
    const [bots, chats, history] = await Promise.all([
      api<Companion[]>('/companions'), api<Conversation[]>('/conversations'),
      selected ? api<Message[]>('/conversations/'+selected+'/messages') : Promise.resolve([]),
      refreshMemories()
    ]);
    if (revision!==authRevision.current) return;
    setCompanions(bots); setConversations(chats);
    if (version===loadVersion.current) setMessages(history);
    setNotice('已删除确认范围内的记忆和消息。');
  };
  const confirmDeletion = async () => {
    if (!deletion) return;
    setDeleting(true);
    try {
      if (deletion.type === 'memory') {
        await api(`/memories/${deletion.id}`, 'DELETE'); await afterMemoryChange(); setNotice('这条记忆已忘记，它的来源也不会被再次自动提取。');
      } else {
        await api(`/conversations/${deletion.id}?scope=companion`, 'DELETE');
        setConversations(items => items.filter(item => item.id !== deletion.id));
        setCompanions(items => items.map(bot => bot.conversation_id===deletion.id ? {...bot,conversation_id:'',last_message:''} : bot));
        if (selected === deletion.id) clearCurrentChat();
        await refreshMemories(); setNotice('对话及来源于它的记忆已删除。');
      }
      setDeletion(null);
    } catch (error) { setNotice((error as Error).message); }
    finally { setDeleting(false); }
  };
  const exportData = async () => {
    try {
      const data = await api('/export');
      const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
      const link = document.createElement('a'); link.href = url; link.download = `partner-${new Date().toISOString().slice(0, 10)}.json`; link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (error) { setNotice((error as Error).message); }
  };

  useEffect(()=>{if(view!=='chat')setCallOpen(false);},[view]);
  const ready = (role: 'stt' | 'tts' | 'vision') => capabilities?.configured[role]??modelReady(settings, role);
  const pending = memories.filter(m => m.status === 'pending');
  const activeMemories = memories.filter(m => m.status === 'active');
  const filteredMemories = memories.filter(m => (memoryFilter === 'all' || m.status === memoryFilter)
    && m.content.toLocaleLowerCase().includes(memoryQuery.toLocaleLowerCase()));
  const currentConversation = conversations.find(c => c.id === selected);
  const asideMemories=activeMemories.filter(m=>!m.sensitive&&m.use_policy!=='quiet'&&m.scope!=='private'&&(!m.companion_id||m.companion_id===companionID));
 const visibleCompanions=companions.filter(c=>c.name.toLocaleLowerCase().includes(conversationQuery.trim().toLocaleLowerCase()));
 const companionName=companions.find(c=>c.id===companionID)?.name||conversations.find(c=>c.id===selected)?.companion_name||'聊天';
  const configured = capabilities?.configured.chat??modelReady(settings, 'chat');
  const memoryPanelContent = <div className="memory-panel-content">
    <div className="aside-heading"><BookOpen size={17} /><h2>慢慢了解你</h2><span>{asideMemories.length}</span></div>
    <p className="aside-description">记得你的偏好，也接住这次对话。</p>
    {shortMemory?.summary && <details className="short-memory" open><summary>当前会话线索</summary><p>{shortMemory.summary}</p>{shortMemory.working_state.topic && <p>话题：{shortMemory.working_state.topic}</p>}{shortMemory.working_state.goal && <p>当前目标：{shortMemory.working_state.goal}</p>}</details>}
    <div className="aside-section-label">长期记忆</div>
    {asideMemories.length ? <div className="aside-memories">{asideMemories.slice(0, 3).map(memory => <div key={memory.id} className={memory.pinned ? 'is-core' : undefined}><span>{kindNames[memory.kind]}</span><p>{memory.content}</p></div>)}</div>
      : <div className="memory-empty"><BookOpen size={24} strokeWidth={1.4} /><p>还没有长期记忆<br /><small>交流中值得留下的事，会慢慢出现在这里。</small></p></div>}
    {pending.length > 0 && <button className="pending-note" onClick={() => { setMemoryFilter('pending'); changeView('memories'); }}><Sparkles size={16} />有 {pending.length} 条旧版未启用记录</button>}
    <button className="button secondary memory-manage" onClick={() => changeView('memories')}>一起照看记忆</button>
    <div className="memory-aside-footer"><ShieldCheck size={16} /><span>随时查看、修正或忘记。<br />记住什么，由你决定。</span></div>
  </div>;

  return <div className="app-shell" data-theme={preferences.value.theme} data-scenery={preferences.value.scenery} style={{'--message-font-size':preferences.value.fontSize+'px'} as React.CSSProperties}>
    {sidebar && <button className="sidebar-backdrop" onClick={() => setSidebar(false)} aria-label="关闭侧栏" />}
    <aside id="sidebar" className={`sidebar ${sidebar ? 'is-open' : ''}`} aria-label="侧栏导航">
      <button className="brand" onClick={() => changeView('chat')}><span className="brand-mark"><Moon size={21} /></span><span>栖伴<small>PARTNER</small></span></button>
      <nav aria-label="主导航"><button className={view === 'chat' ? 'active' : ''} onClick={() => changeView('chat')}><MessageCircle size={18} />日常陪伴</button>
        <button className={view === 'memories' ? 'active' : ''} onClick={() => changeView('memories')}><BookOpen size={18} />我们的记忆{pending.length > 0 && <span className="count-badge">{pending.length}</span>}</button>
        <button className={view === 'agenda' ? 'active' : ''} onClick={() => changeView('agenda')}><CalendarDays size={18} />系统日历日程</button><button className={view==='usage'?'active':''} onClick={()=>changeView('usage')}><SlidersHorizontal size={18}/>用量与费用</button></nav>
      <button className="text-button call-history-entry" disabled={!connected||callOpen} onClick={()=>void api<Conversation[]>('/conversations?kind=call').then(setCallHistory).catch(e=>setNotice((e as Error).message))}><Phone size={16}/>通话记录</button>
      <div className="conversation-label">我的机器人</div>
      {!!companions.length&&<div className="conversation-search"><Search size={15}/><input type="search" aria-label="搜索机器人" placeholder="搜索机器人" value={conversationQuery} onChange={e=>setConversationQuery(e.target.value)}/></div>}
      <div className="conversation-list">{!companions.length?<p className="sidebar-empty">连接个人后端后，<br/>选择与你聊天的机器人。</p>:!visibleCompanions.length?<div className="sidebar-empty">没有找到机器人<button className="text-button" onClick={()=>setConversationQuery('')}>清除搜索</button></div>:visibleCompanions.map(bot=><div key={bot.id} className={`conversation-row companion-row ${companionID===bot.id&&view==='chat'?'selected':''}`}>
       <button disabled={sending||callOpen} onClick={()=>void openCompanion(bot)}><span className="companion-row-title"><Feather size={17}/>{bot.name}</span><small>{bot.last_message||bot.description}{bot.archived?' · 已归档':''}</small></button>
       {bot.conversation_id&&<button className="conversation-delete" disabled={sending||callOpen} aria-label={`清空与${bot.name}的聊天记录`} onClick={()=>setDeletion({type:'conversation',id:bot.conversation_id})}><Trash2 size={16}/></button>}
      </div>)}</div>
      <div className="sidebar-bottom"><button className={view === 'settings' ? 'sidebar-setting active' : 'sidebar-setting'} onClick={() => changeView('settings')}><SlidersHorizontal size={18} />客户端设置</button>
        <div className="connection-status"><span className={`status-dot ${connected ? 'online' : ''}`} />{connected ? '已连接个人后端' : '后端尚未连接'}{!connected && <button onClick={() => void boot()}>重连</button>}</div>
        {connected && <button className="logout-button" disabled={loggingOut} onClick={()=>void signOut()}><LogOut size={13}/>{loggingOut?'正在退出…':'退出当前设备'}</button>}
      </div>
    </aside>

    <main className="main-area">
      <header className="topbar"><div className="topbar-title"><button className="icon-button mobile-menu" aria-label="打开菜单" aria-controls="sidebar" aria-expanded={sidebar} onClick={() => setSidebar(true)}><Menu size={21} /></button>
        <span>{view === 'chat' ? companionName+(sending?' · 对方正在输入中…':'') : view === 'memories' ? '我们的记忆' : view === 'agenda' ? '系统日历日程' : view==='usage'?'用量与费用':'客户端设置'}</span>{view === 'chat' && connected && <span className="topbar-divider" />}<span className="topbar-subtitle">{view === 'chat' ? '给日常，留一个回音' : ''}</span></div>
        <div className="topbar-actions">{view === 'chat' && connected && <button className="memory-panel-toggle" aria-label="查看会话记忆" onClick={() => setMemoryPanel(true)}><BookOpen size={17} /><span>会话记忆</span></button>}
        {recordingRestriction&&<a className="setup-access-link" href="/setup/voice" target="_blank" rel="noreferrer">设置安全访问</a>}
        {view==='chat'&&<button className="call-entry" disabled={!connected||sending||mediaBusy||imageBusy||!!recordingRestriction} title={recordingRestriction || '发起语音通话'} onClick={()=>{stopAudio();voiceConversation.current=null;setVoiceMessages([]);setCallOpen(true);}} aria-label="发起语音通话"><Phone size={18}/><span>语音通话</span></button>}<button className="model-pill" onClick={() => changeView('settings')}><span className={`status-dot ${configured ? 'online' : ''}`} />{configured ? modelFor(settings, 'chat')?.name : '模型尚未配置'}<Settings2 size={14} /></button></div>
      </header>
      {connected&&preferences.value.notificationBanners&&<InAppNotifications paused={sending||callOpen} open={id=>{if(id&&conversations.some(c=>c.id===id)){changeView('chat');setSelected(id);}else changeView('agenda');}}/>}
      {notice && <div className="notice" role={connected ? "status" : "alert"}><CircleHelp size={17} /><span>{notice}</span><button className="icon-button" onClick={() => setNotice('')} aria-label="关闭提示"><X size={16} /></button></div>}

      {view === 'chat' && connected && <div className="chat-layout"><section className="chat-panel" aria-label="聊天">
        <div className="message-scroll" onScroll={({currentTarget:n})=>{
          if(n.scrollHeight-n.scrollTop-n.clientHeight<24)follow.current=true;
          else if(n.scrollTop<lastScroll.current)follow.current=false;
          lastScroll.current=n.scrollTop;
        }}>
          {messages.length === 0 ? <div className="welcome"><span className="welcome-mark"><Moon size={32} strokeWidth={1.4} /><span /></span>
            <p className="eyebrow">一个属于你的安静角落</p><h1>{settings?.user_name ? `${settings.user_name}，` : ''}这一刻，想聊些什么？</h1>
            <p className="welcome-description">一点小事，一些心情，或者还没整理好的想法。<br />都可以慢慢说。</p>
            <div className="conversation-starters">{['聊聊今天发生的事', '有件事情想一起想想', '只是想找个人说说话'].map(text => <button key={text} onClick={() => { setDraft(text); textarea.current?.focus(); }}><Feather size={15} />{text}</button>)}</div>
            {!configured && <button className="setup-link" onClick={() => changeView('settings')}><Plug size={15} />查看连接与功能说明</button>}
          </div> : <div className="messages"><div className="conversation-heading">{currentConversation?.title ?? '新的对话'}</div>
            {messages.map(message => <article key={message.id} className={`message ${message.role}`}>
              <div className="message-avatar">{message.role === 'assistant' ? <Moon size={18} /> : (settings?.user_name?.slice(0, 1) || '你')}</div>
              <div className="message-body"><div className="message-author">{message.role === 'assistant' ? companionName : settings?.user_name || '你'}</div>
                {message.audio&&<MessageAudio message={message}/>}
                {message.operation || message.activity && message.status==='streaming' && !message.audio && !message.attachments?.length && !message.images?.length ?
                  <div className="operation-chip" role="status">
                    {message.operation?.phase==='approval'?<ShieldCheck size={20}/>:<LoaderCircle className="spin" size={20}/>}
                    <div><strong>{(message.operation||message.activity)?.title}</strong><small>{message.operation ? receiptOffline?'重新连接中':message.operation.phase==='approval'?'等待确认':'正在跟踪':'处理中'}</small></div>
                  </div> :
                <div className="message-content">{(!message.audio?.transcript_only&&message.content) || (message.images?.length||message.audio||message.attachments?.length ? '' : (message.status === 'streaming' ? <span className="thinking"><span /><span /><span /></span> : '这次回复没有生成完整内容。'))}</div>}
                {!!message.images?.length && <ImagePreviews images={message.images} />}
                {!!message.attachments?.length&&<MessageAttachments message={message} updated={fresh=>setMessages(items=>items.map(m=>m.id===fresh.id?m.status==='streaming'?{...fresh,content:m.content,status:m.status}:fresh:m))}/>}
                {message.role === 'user' && message.memory_job_id && <MemoryJobBadge job={memoryJobs[message.memory_job_id]} />}
                {message.role === 'assistant' && message.status === 'completed' && message.content && !message.audio && ready('tts') && <SpeechButton text={message.content} error={setNotice} conversationId={message.conversation_id} />}
                {message.status === 'interrupted' && <span className="message-status">回复已停止</span>}{message.status === 'failed' && <span className="message-status">回复未完成</span>}
              </div></article>)}
          </div>}
          <div ref={bottom} />
        </div>
        <div className="composer-area"><div className={`composer ${sending ? 'is-streaming' : ''}`}>
          {!!images.length && <ImagePreviews images={images} remove={index => setImages(previous => previous.filter((_, i) => i !== index))} />}
          {imageMode && <div className="composer-mode-banner"><Image size={16} /><span>图片生成模式</span><button className="text-button" disabled={sending} onClick={() => setImageMode(false)}>切回文字对话</button></div>}
          <textarea ref={textarea} value={draft} onChange={e => setDraft(e.target.value)} maxLength={12000} placeholder={sending ? '还想说些什么？可以先写下来…' : imageMode ? '描述你想生成的画面…' : '把此刻的想法，放在这里…'} aria-label="消息内容" rows={2}
            onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing && (preferences.value.sendShortcut==='ctrl_enter'?(e.ctrlKey||e.metaKey):!e.ctrlKey&&!e.metaKey)) { e.preventDefault(); void send(); } }} />
          <div className="composer-tools">
            <div className="composer-actions"><button className="text-button image-mode-toggle" aria-pressed={imageMode} disabled={sending} onClick={()=>setImageMode(v=>!v)}><Image size={17} />{imageMode?'✓ 生成图片':'生成图片'}</button><ImagePicker key={`images-${selected ?? 'new'}`} images={images} changed={setImages} busyChanged={setImageBusy} disabled={sending || mediaBusy || (!imageMode&&!ready('vision'))} error={setNotice} />
              <VoiceInput key={`voice-${selected ?? 'new'}`} wavRequired={recordingNeedsWAV(modelFor(settings, 'stt'),settings?.model_bindings?.stt?.operation)} disabled={sending || imageBusy || !ready('stt')} transcript={text => { setDraft(previous => previous ? `${previous}\n${text}` : text); textarea.current?.focus(); }} error={setNotice} busyChanged={setMediaBusy} />
              <button className="send-button" onClick={() => void (sending ? stop() : send())} disabled={!sending && ((!draft.trim() && !images.length) || loading || !connected || mediaBusy || imageBusy)}>{sending ? <><Square size={14} fill="currentColor" />停止</> : <><Sparkles size={16} />发送</>}</button></div></div>
        </div>{recordingRestriction&&<p className="composer-hint" role="note">{recordingRestriction}</p>}<div className="composer-hint"><span className="composer-shortcuts">{preferences.value.sendShortcut==='ctrl_enter'?'Ctrl / ⌘ + Enter 发送 · Enter 换行':'Enter 发送 · Shift + Enter 换行'}</span><span className="memory-auto-label"><BookOpen size={13} />{settings?.memory.enabled === false ? '记忆更新已关闭' : `每 ${settings?.memory.extraction_interval ?? 4} 轮整理 · 语义即时更新`}</span></div></div>
      </section><aside className="memory-aside" aria-label="当前会话与长期记忆">{memoryPanelContent}</aside></div>}

      {view === 'memories' && connected && <section className="page-scroll"><div className="page-content"><div className="page-intro"><p className="eyebrow">被理解，从记得开始</p><h1>把值得的事，慢慢留下</h1><p>这里的每一条记忆，你都可以查看、修正和忘记。</p></div>
        <div className="memory-toolbar"><div className="search-field"><Search size={18} /><input value={memoryQuery} onChange={e => setMemoryQuery(e.target.value)} aria-label="搜索记忆" placeholder="找找关于你的事…" /></div><button className="button primary" onClick={() => setEditor({ memory: null })}><Plus size={17} />留下记忆</button></div>
        <div className="memory-tabs" aria-label="记忆筛选">{(['all', 'active', 'pending'] as const).map(filter => <button key={filter} aria-pressed={memoryFilter === filter} className={memoryFilter === filter ? 'active' : ''} onClick={() => setMemoryFilter(filter)}>{filter === 'all' ? '全部与历史' : filter === 'active' ? '当前有效' : '旧版未启用'}<span>{filter === 'all' ? memories.length : filter === 'active' ? activeMemories.length : pending.length}</span></button>)}</div>
        {jobFailures > 0 && <div className="hint job-warning">有 {jobFailures} 次记忆整理未完成，请检查记忆模型配置。已保存的对话和记忆不受影响。<button type="button" className="text-button" onClick={async () => { try { const result = await api<{ retried: number }>('/memory-jobs/retry', 'POST'); setNotice(`已重新安排 ${result.retried} 个记忆任务。`); await refreshMemories(); } catch (e) { setNotice((e as Error).message); } }}>重试失败任务</button></div>}
        {filteredMemories.length ? <div className="memory-grid">{filteredMemories.map(memory => <MemoryCard bots={companions} purged={afterPurge} key={memory.id} memory={memory} edit={() => setEditor({ memory })} approve={() => void approve(memory.id)} forget={() => setDeletion({ type: 'memory', id: memory.id })} changed={afterMemoryChange} />)}</div>
          : <div className="empty-state"><BookOpen size={32} strokeWidth={1.3} /><h2>{memoryQuery ? '暂时没有找到' : memoryFilter === 'pending' ? '没有等待确认的记忆' : '给记忆一点时间'}</h2><p>{memoryQuery ? '换一个词试试，或查看其他类型。' : '聊聊日常，也可以亲自留下一件关于你的事。'}</p></div>}
        <div className="memory-footer"><ShieldCheck size={17} /><p>点击盾牌可调整共享范围。忘记会保留聊天记录，如需同时删除原文，请先在「来源与记忆详情」里预览删除范围。</p><button className="text-button" onClick={() => void exportData()}><Download size={15} />导出个人数据</button></div>
      </div></section>}

      {view === 'agenda' && connected && <section className="page-scroll"><Agenda/></section>}
      {view === 'usage' && connected && <section className="page-scroll"><div className="page-content"><UsageView settings={settings} conversations={conversations}/></div></section>}
      {view === 'settings' && <section className="page-scroll"><div className="page-content"><ClientSettings value={preferences.value} changed={preferences.save} error={preferences.error} connected={connected}/></div></section>}
      {loading && !needsToken && <div className="loading-indicator" role="status"><LoaderCircle size={17} className="spin" />正在连接…</div>}
    </main>
    {callHistory&&<Dialog title="通话记录" close={()=>{setCallHistory(null);setCallRecord(null);}}><div className="call-history-list">{callHistory.length?callHistory.map(item=><button className="button secondary" key={item.id} onClick={()=>void api<Message[]>(`/conversations/${item.id}/messages`).then(messages=>setCallRecord({title:item.title,messages})).catch(e=>setNotice((e as Error).message))}>{item.companion_name||settings?.companion_name} · {formatDate(item.created_at)} · {Math.floor((item.duration_seconds||0)/60)}分{(item.duration_seconds||0)%60}秒</button>):<p>还没有独立的通话记录。</p>}</div>{callRecord&&<section><h3>{callRecord.title}</h3>{callRecord.messages.map(message=><article key={message.id}><small>{message.role==='user'?'你':settings?.companion_name}</small><p>{message.content}</p></article>)}</section>}</Dialog>}
    {callOpen&&view==='chat' &&settings&&<VoiceCall key={companionID} companionId={companionID} messages={voiceMessages} name={companionName} options={{...settings.voice,barge_in:settings.voice.barge_in&&preferences.value.bargeIn}} captions={preferences.value.liveCaptions} prepare={prepareVoiceConversation} available={capabilities?.configured.realtime??false} send={sendVoice} event={voiceEvent} close={closeVoiceCall}/>}
    {memoryPanel && connected && view === 'chat' && <Dialog title="当前会话与长期记忆" className="memory-panel-dialog" close={() => setMemoryPanel(false)}>{memoryPanelContent}</Dialog>}
    {needsToken && <Dialog title="连接你的个人空间" className="connection-dialog" close={() => setNeedsToken(false)}><form className="stack" onSubmit={e => { e.preventDefault(); setNotice('');setLoading(true); void login(tokenDraft.trim()).then(()=>{setTokenDraft('');return boot();}).catch(error=>{setNotice((error as Error).message);setLoading(false);}); }}><div className="connection-brand"><Moon size={24} /><span>栖伴 <small>PARTNER</small></span></div><p className="hint">首次验证后保持登录 30 天。客户端与独立管理后台分别登录；退出设备或凭据失效后再验证。</p><label>个人访问令牌<input autoFocus type="password" autoComplete="current-password" value={tokenDraft} onChange={e => setTokenDraft(e.target.value)} required disabled={loading} /></label>{notice && <p className="form-error" role="alert">{notice}</p>}<button className="button primary" disabled={loading}>{loading ? '正在验证…' : '验证并登录'}</button></form></Dialog>}
    {editor && <MemoryEditor bots={companions} memory={editor.memory} close={() => setEditor(null)} save={async (content, kind, access) => {
      await api(editor.memory ? `/memories/${editor.memory.id}` : '/memories', editor.memory ? 'PUT' : 'POST', { content, kind,...access });
      await afterMemoryChange(); setNotice('记忆已经保存。');
    }} />}
    {deletion && <Dialog title={deletion.type === 'memory' ? '忘记这条记忆？' : '清空与这个机器人的全部聊天？'} close={() => { if (!deleting) setDeletion(null); }}><p className="dialog-description">{deletion.type === 'memory' ? '将移除这条记忆、历史版本和关联经历。原始对话仍可查看，相关消息不再用于后续聊天和提取。' : '对话消息，以及来源于这段对话的记忆将一并删除。建议先导出需要保留的数据。'}</p><div className="dialog-actions"><button className="button secondary" disabled={deleting} onClick={() => setDeletion(null)}>取消</button><button className="button destructive" disabled={deleting} onClick={() => void confirmDeletion()}>{deleting ? '处理中…' : deletion.type === 'memory' ? '确认忘记' : '确认删除'}</button></div></Dialog>}
  </div>;
}
