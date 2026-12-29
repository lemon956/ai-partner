import { useEffect, useState, type ReactNode } from 'react';
import { ChevronDown, Plus, RefreshCw, Trash2, Pencil, Search } from 'lucide-react';
import { api, type ModelCatalog, type ModelEndpoint, type ModelProfile, type ModelRole, type ServiceAdapter, type ServiceOptions } from './api';
import ModelDiagnostics from './ModelDiagnostics';
import ConnectionParameters from './ConnectionParameters';
import {BillingConnection,ModelBilling} from './Pricing';
import DynamicAuthFields from './DynamicAuthFields';
import {modelCredentialReferences,modelAuthNames,selectModelAuth} from '../../shared/model-auth.ts';
import ProtocolCompatibilityPanel from './ProtocolCompatibilityPanel';
import ModelOperationsEditor from './ModelOperationsEditor';
import GlobalRoutingPanel from './GlobalRoutingPanel';
import {purposeGroup} from './global-routing';
import PurposeBindings from './PurposeBindings';
import {catalogBindingsIssue,effectiveBinding,modelInvocationUsers} from '../../shared/model-invocations.ts';
import {blankOperation,operationModelName,operationsIssue,usesConnection,compatibleProtocols} from './model-operations';
import SaveControl from './SaveControl';
import CatalogDialog from './CatalogDialog';
import ArkModelsDialog from './ArkModelsDialog';
import {capabilityNames,modelRoleOrder,modelRoleDefinitions,modelConfigPageNames,invocationDefinitions} from '../../shared/model-framework.ts';
import { catalogPageSecretReferences, endpointDependents, mergeCatalog, projectCatalog, rebaseCatalog, speechConfigurationIssue,synchronizeCatalogEditor } from './catalog-draft';

// 模型可暂停并保留原绑定，提示用户哪些固定用途会暂时不可用。
function modelSwitchHint(catalog:ModelCatalog,model:ModelProfile){
  const global=catalog.global_routing?.enabled;
  const fixed=modelRoleOrder.filter(role=>{
    const binding=catalog.bindings[role];
    if(global&&role!=='embedding'&&(!binding?.mode||binding.mode==='prefer'))return false;
    return effectiveBinding(catalog,role).model_id===model.id;
  }).map(role=>modelRoleDefinitions[role].name);
  if(model.enabled)return '暂停后保留配置和用途绑定，保存后生效。';
  if(fixed.length)return '暂停期间将无法使用'+fixed.join('、')+'。';
  return global?'路由将跳过此模型，原有设置保留。':'暂停期间不再发起新调用，原有设置保留。';
}
const suffix = () => crypto.randomUUID().slice(0, 8);
const pathNames: Record<string, string> = { models:'模型目录', chat: '文字与图片理解', image: '图片生成', image_edit: '图片编辑', stt: '录音转文字', tts: '文字转语音', embedding: '向量嵌入', rerank: '重排',stt_stream:'实时语音转文字',tts_stream:'实时语音合成' };
const roleDescriptions=Object.fromEntries(modelRoleOrder.map(role=>[role,modelRoleDefinitions[role].description])) as Record<ModelRole,string>;

// 目录在服务、协议、模型和用途间共享。抽屉内的临时修改和页面已接受的草稿分层保存。
export default function ModelCatalogPanel({ active=true, navigate, secretField, beforeSave, saved, fileRevision, blocked, page, secretsDirty, discardSecrets, dirtyChanged, keyReferences = [],billingReferences=[],pendingSecrets=[],secretDraft={},restoreSecretDraft }: {
	 pendingSecrets?:string[]; secretDraft?:Record<string,string|null>; restoreSecretDraft:(value:Record<string,string|null>)=>void;
  active?:boolean;
  navigate:(page:'models'|'bindings')=>void;
  keyReferences?: string[]; billingReferences?:string[];
  dirtyChanged?:(dirty:boolean)=>void;
  page: 'apis' | 'models' | 'routers' | 'bindings' | 'protocols'; secretsDirty: boolean; discardSecrets:(names?:string[])=>void;
  secretField: (name: string, label: string) => ReactNode;
  beforeSave: (names?:string[]) => Promise<void>; saved: () => void; fileRevision: string; blocked: boolean;
}) {
  const [base, setBase] = useState<ModelCatalog | null>(null);
  const [catalogDraft, setCatalogDraft] = useState<ModelCatalog | null>(null);
  const [editingDraft,setEditingDraft] = useState<ModelCatalog|null>(null);
  const [secretCheckpoint,setSecretCheckpoint] = useState<Record<string,string|null>|null>(null);
  const draft=editingDraft??catalogDraft;
  const setDraft=(value:ModelCatalog|null)=>editingDraft?setEditingDraft(value):setCatalogDraft(value);
  const [compatibilityError,setCompatibilityError]=useState('');
  const [connectionPending,setConnectionPending]=useState(false);
 const [operationError,setOperationError]=useState('');
  const [loadedOptions, setOptions] = useState<ServiceOptions | null>(null);
  const [presetID, setPresetID] = useState('siliconflow');
  const [apiID,setAPIID]=useState('');
  const [modelID,setModelID]=useState('');
  const [editor,setEditor]=useState<'apis'|'models'|'protocols'|null>(null);
  const [deleting,setDeleting]=useState<{kind:'apis'|'models';id:string}|null>(null);
  const [query,setQuery]=useState('');
  const [showPresets,setShowPresets]=useState(false);
	const [showArk,setShowArk]=useState(false);
  const [bindingGroup,setBindingGroup]=useState('chat');
  const [targetRole,setTargetRole]=useState<ModelRole>();
  // 从概览跳转至功能模型时，先聚焦对应的绑定控件，再滚动到可视区域中间，完成后清除跳转目标。
  useEffect(()=>{
    if(!targetRole||page!=='bindings')return;
    const target=document.getElementById('binding-'+targetRole);
    target?.focus({preventScroll:true});
    target?.scrollIntoView({block:'center'});
    setTargetRole(undefined);
  },[page, targetRole]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [newer,setNewer]=useState<ModelCatalog|null>(null);
  const adopt = (value: ModelCatalog) => { setBase(value); setCatalogDraft(structuredClone(value)); };
  const load = async () => { setBusy(true); setError(''); try {
    const [catalog, services] = await Promise.all([api<ModelCatalog>('/admin/catalog'), api<ServiceOptions>('/admin/service-presets')]);
    adopt(catalog); setOptions(services);
  } catch (e) { setError((e as Error).message); } finally { setBusy(false); } };
  useEffect(() => { void load(); }, []);
  useEffect(() => { setEditor(null); setEditingDraft(null); setSecretCheckpoint(null); setDeleting(null); setQuery(''); setNotice(''); setError(''); }, [page]);
  const dirty = JSON.stringify(base) !== JSON.stringify(draft) || secretsDirty;
  const editorDirty=!!editingDraft&&(JSON.stringify(editingDraft)!==JSON.stringify(catalogDraft)||JSON.stringify(secretDraft)!==JSON.stringify(secretCheckpoint)||!!operationError||!!compatibilityError||connectionPending);
  
  const drivers=loadedOptions?.drivers||loadedOptions?.adapters||[];
  const options=loadedOptions?{...loadedOptions,adapters:compatibleProtocols(drivers,draft?.protocol_compatibilities||[])}:null;
  const pageName=modelConfigPageNames[page];
  const projected=base&&draft?projectCatalog(base,draft,page):null;
  const pageSecretRefs=base&&draft?catalogPageSecretReferences(base,draft,page):[];
  const pageDirty=JSON.stringify(base)!==JSON.stringify(projected)||pendingSecrets.some(name=>pageSecretRefs.includes(name));
  useEffect(()=>{dirtyChanged?.(dirty);},[dirty,dirtyChanged]);
  if (!draft) return <div role="status">{error || '正在读取模型库…'}{error && <button type="button" className="text-button" onClick={() => void load()}>重试</button>}</div>;
  const endpoint = (id: string) => draft.endpoints.find(e => e.id === id);
  const updateAPI = (id: string, patch: Partial<ModelEndpoint>) => setDraft({ ...draft, endpoints: draft.endpoints.map(e => e.id === id ? { ...e, ...patch } : e) });
  const updateModel = (id: string, patch: Partial<ModelProfile>) => setDraft({ ...draft, models: draft.models.map(m => m.id === id ? { ...m, ...patch } : m) });
  const activeAPI=draft.endpoints.find(e=>e.id===apiID)??draft.endpoints[0];
  const activeModel=draft.models.find(m=>m.id===modelID)??draft.models[0];
  // 打开编辑器时同时记录密钥输入快照，取消该次编辑后可以恢复到进入抽屉之前的状态。
  const beginEditor=(kind:'apis'|'models'|'protocols',value:ModelCatalog)=>{setEditingDraft(structuredClone(value));setSecretCheckpoint({...secretDraft});setEditor(kind);setError('');setNotice('');};
  const finishEditor=()=>{setEditor(null);setEditingDraft(null);setSecretCheckpoint(null);setOperationError('');setCompatibilityError('');setConnectionPending(false);};
  const cancelEditor=()=>{if(secretCheckpoint)restoreSecretDraft(secretCheckpoint);finishEditor();setError('');setNotice('');};
  const editAPI=(id:string,value=draft)=>{setAPIID(id);beginEditor('apis',value);};
  const editModel=(id:string,value=draft)=>{setModelID(id);beginEditor('models',value);};
  const listed=catalogDraft!;
  const issue=draft.models.map(m=>({model:m,message:m.operations?operationsIssue(m,draft.endpoints,options?.adapters||[]):speechConfigurationIssue(endpoint(m.endpoint_id),m)})).find(v=>v.message);
  const saveIssue=projected?.models.map(m=>m.operations?operationsIssue(m,projected.endpoints,options?.adapters||[]):speechConfigurationIssue(projected.endpoints.find(e=>e.id===m.endpoint_id),m)).find(Boolean)|| (projected?catalogBindingsIssue(projected,options?.adapters||[],options?.role_invocations):'');
  const missingEndpoint=projected?.models.some(m=>!projected.endpoints.some(e=>e.id===m.endpoint_id));
  const saveReason=page==='apis'&&connectionPending?'还有未添加的连接参数，请先添加参数或清空输入':page==='models'&&operationError?operationError:page==='protocols'&&compatibilityError?compatibilityError:busy?'正在保存，请稍候':blocked?'请先处理配置同步提示':missingEndpoint?'新增服务尚未保存，请先到“服务连接与密钥”保存':saveIssue||(!pageDirty?'当前分类没有未保存的修改':'');
  const deletedItem=deleting?.kind==='apis'?endpoint(deleting.id):draft.models.find(m=>m.id===deleting?.id);
  // 删除前同时检查普通用途引用和全局路由顺序，避免留下指向不存在模型的配置。
  const dependencies=deleting?.kind==='apis'?endpointDependents(draft,deleting.id):null;
  const referencedRoles=deleting?.kind==='apis'?[...new Set([...(dependencies?.roles||[]),...endpointDependents(base!,deleting.id).roles])]:Object.entries(draft.bindings).filter(([,b])=>b.model_id===deleting?.id).map(([role])=>role);
  const removedIDs=new Set(deleting?.kind==='apis'?dependencies?.models.map(m=>m.id):[deleting?.id]);
  const routedRoles=deleting?modelRoleOrder.filter(role=>base?.global_routing?.orders?.[role]?.some(id=>removedIDs.has(id))):[];
  const deletionBlocked=routedRoles.length>0||referencedRoles.length>0||(deleting?.kind==='apis'&&draft.endpoints.length===1);
  const remove=()=>{
    if(!deleting||deletionBlocked)return;
    if(deleting.kind==='apis'){
      const remaining=draft.endpoints.filter(e=>e.id!==deleting.id);
      const oldEndpoint=endpoint(deleting.id);const keys=oldEndpoint?modelCredentialReferences(oldEndpoint):[];
      setDraft({...draft,endpoints:remaining,models:draft.models.filter(m=>!usesConnection(m,deleting.id))});
      // 只清理已不再被其他端点引用的本地密钥草稿，共用凭据仍须保留。
      discardSecrets(keys.filter(key=>!remaining.some(e=>modelCredentialReferences(e).includes(key))));
    }else setDraft({...draft,models:draft.models.filter(m=>m.id!==deleting.id)});
    setDeleting(null);setEditor(null);setNotice('已从草稿移除，保存后生效。已保存的密钥保留，共用密钥的其他服务不受影响。');
  };
  const selectedPreset = options?.models.find(p => p.id === presetID);
  // 复制服务预设时重新生成端点和模型标识，并同步修改引用，让同一预设可以多次添加。
  const addPreset = () => {
    if (!selectedPreset) return;
    if (draft.endpoints.length >= 40 || draft.models.length + selectedPreset.models.length > 64) { setError('API 或模型数量达到上限，请先移除不用的配置。'); return; }
    const id = `${selectedPreset.id}-${suffix()}`;
    const added = structuredClone(selectedPreset);
    added.endpoint.id = id;
    added.models = added.models.map(m => ({ ...m, id: `${m.id}-${suffix()}`, endpoint_id: id,operations:m.operations?Object.fromEntries(Object.entries(m.operations).map(([key,op])=>[key,{...op,connection_ref:id}])):undefined }));
    editAPI(id,{ ...draft, endpoints: [...draft.endpoints, added.endpoint], models: [...draft.models, ...added.models] });setShowPresets(false);
    setError(''); setNotice(`正在配置 ${added.name}，尚未添加。保存服务时会一并保存预设的 ${added.models.length} 个模型，再到功能模型选择用途。`);
  };
  // 保存以本次选定快照为准，重新校验目录及绑定，成功后再更新页面基准。
  const save=async(snapshot=draft)=>{
    const draft=snapshot;
    if(!base||!draft)return;setBusy(true);setError('');setNotice('');
    try{
      const latest=await api<ModelCatalog>('/admin/catalog');
      const scoped=projectCatalog(base,draft,page);const merged=mergeCatalog(base,scoped,latest);
      if(merged.conflicts.length){setNewer(latest);throw new Error('当前分类在其他位置也被修改，草稿已保留。请同步并检查后再保存。');}
      const invalid=merged.value.models.map(m=>m.operations?operationsIssue(m,merged.value.endpoints,options?.adapters||[]):speechConfigurationIssue(merged.value.endpoints.find(e=>e.id===m.endpoint_id),m)).find(Boolean);
      if(invalid)throw new Error(invalid);
      const bindingIssue=catalogBindingsIssue(merged.value,options?.adapters||[],options?.role_invocations);if(bindingIssue)throw new Error(bindingIssue);
      if(['apis','protocols'].includes(page))await beforeSave(pageSecretRefs);
      const value=await api<ModelCatalog>('/admin/catalog','PUT',merged.value);
      const remaining=rebaseCatalog(scoped,draft,value);
      setBase(remaining.base);setCatalogDraft(remaining.draft);finishEditor();setNewer(remaining.conflicts.length?value:null);saved();setNotice(pageName+'已保存，其他模型页的草稿继续保留。');
    }catch(e){setError((e as Error).message);}finally{setBusy(false);}
  };
  const importFile = async () => {
    setBusy(true); setError('');
    try { adopt(await api<ModelCatalog>('/admin/catalog/import', 'POST', { revision: draft.revision, file_revision: fileRevision })); saved(); setNotice('已校验并导入文件中的 API、普通模型、路由模型与功能绑定。'); }
    catch (e) { setError((e as Error).message); } finally { setBusy(false); }
  };
  const saveBar=<SaveControl name={pageName} dirty={pageDirty} busy={busy} reason={saveReason}
    error={error} inDialog={!!editor} save={()=>void save()}
    hint={page==='apis'?'保存服务及其新增预设模型，其他模型修改保留在草稿。':'只保存当前分类，其他分类的草稿保留。'}/>;
  const feedback=<>{error && <p className="form-error" role="alert">{error}</p>}{newer&&<div className="admin-conflict"><p>模型库发生了并行修改，草稿已保留。同步后请检查再保存。</p><button type="button" className="button secondary" onClick={()=>{if(editingDraft&&catalogDraft){const synced=synchronizeCatalogEditor(base!,catalogDraft,editingDraft,newer);setCatalogDraft(synced.outside);setEditingDraft(synced.edited);}else setDraft(mergeCatalog(base!,draft,newer).value);setBase(newer);setNewer(null);setError('');setNotice('已保留草稿并同步，请检查后保存。');}}>保留草稿并同步模型库</button></div>}{notice && <p className="catalog-notice" role="status">{notice}</p>}</>;
  return <div className="catalog-panel">
  {showArk&&base&&<ArkModelsDialog catalog={base} fileRevision={fileRevision} pendingSecrets={pendingSecrets}
    capacity={Math.max(0,64-Math.max(base.models.length,draft.models.length))} blocked={blocked||busy}
    close={()=>setShowArk(false)} imported={(value,count,report)=>{
      const remaining=rebaseCatalog(base,draft,value);
      setBase(remaining.base);setDraft(remaining.draft);setNewer(remaining.conflicts.length?value:null);
      setQuery('');setError('');setShowPresets(false);saved();
      const service=report.new_endpoint?'已保存「'+report.endpoint_name+'」及密钥':'已复用「'+report.endpoint_name+'」';
      setNotice(service+'，新增 '+count+' 个模型。原有功能分配不变。');
    }}/> }
    {!editor&&feedback}
    {issue&&!editor&&<div className="catalog-warning" role="alert"><strong>{issue.model.name}：连接配置不匹配</strong><p>{issue.message}</p>{page==='apis'&&<button type="button" className="button secondary" onClick={()=>editAPI(issue.model.endpoint_id)}>修复此服务连接</button>}</div>}
    {page==='protocols'&&<ProtocolCompatibilityPanel secretField={secretField} profiles={draft.protocol_compatibilities||[]} listedProfiles={listed.protocol_compatibilities||[]} editing={editor==='protocols'} dirty={editorDirty} begin={profiles=>beginEditor('protocols',{...draft,protocol_compatibilities:profiles})} close={cancelEditor} drivers={drivers} changed={profiles=>setDraft({...draft,protocol_compatibilities:profiles})} invalid={setCompatibilityError} footer={saveBar} busy={busy} feedback={feedback}/>}
    {page==='routers'&&base&&<GlobalRoutingPanel base={base} value={draft.global_routing} busy={busy||blocked}
      change={global_routing=>setDraft({...draft,global_routing})}
      openModels={()=>navigate('models')}
      openBinding={role=>{setBindingGroup(purposeGroup(role));setTargetRole(role);navigate('bindings');}}/>}
    {page === 'apis' && <>
      <div className="catalog-toolbar"><p className="hint">{listed.endpoints.length} 个服务连接 · 密钥保存在后端</p><div className="catalog-actions"><button type="button" className="button secondary" disabled={busy||blocked} onClick={()=>setShowArk(true)}>一键接入火山方舟</button><button type="button" className="button secondary" onClick={()=>setShowPresets(!showPresets)}>从预设添加</button><button type="button" className="button primary" disabled={draft.endpoints.length>=40} onClick={()=>{const id=`api-${suffix()}`;const ref=`PARTNER_MODEL_${suffix().toUpperCase()}`;editAPI(id,{...draft,endpoints:[...draft.endpoints,{id,name:'新的服务',adapter:'explicit',auth:{type:'bearer',secret_ref:ref},base_url:'',api_key_env:ref,enabled:true}]});}}>添加服务</button></div></div>
      {showPresets && <fieldset className="profile-fields"><legend>可选服务预设</legend>
        <label>选择服务<select value={presetID} onChange={event => setPresetID(event.target.value)}>{options?.models.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
        <p className="hint">{selectedPreset?.description} {selectedPreset && <a href={selectedPreset.docs_url} target="_blank" rel="noreferrer">查看官方文档</a>}</p>
        <div className="catalog-actions">
          {selectedPreset?.id==='volcengine-ark'&&<button type="button" className="button primary" disabled={busy||blocked} onClick={()=>setShowArk(true)}>填写 API Key 一键接入</button>}
          <button type="button" className="button secondary" disabled={busy || !selectedPreset} onClick={addPreset}><Plus size={16}/>{selectedPreset?.id==='volcengine-ark'?'手动配置预设':'配置此预设'}</button>
        </div>
        <p className="hint">填写并保存预设后再分配功能用途。模型和价格可能调整，请以服务控制台为准。</p>
      </fieldset>}
      <div className="catalog-picker" aria-label="服务列表">{listed.endpoints.map(e=><article key={e.id} className="catalog-service-card"><button type="button" className="catalog-service-open" onClick={()=>editAPI(e.id)}><strong>{e.name}</strong><small>{e.base_url||'待填写地址'}</small></button><div className="catalog-card-meta"><span>{e.auth?modelAuthNames[e.auth.type]:'兼容旧连接'}</span><span>{e.enabled?'启用':'停用'} · {draft.models.filter(m=>usesConnection(m,e.id)).length} 个模型</span></div><div className="catalog-card-actions"><button type="button" className="text-button" onClick={()=>editAPI(e.id)}><Pencil size={15}/>编辑连接</button><button type="button" className="text-button danger" aria-label={`删除服务 ${e.name}`} disabled={busy} onClick={()=>setDeleting({kind:'apis',id:e.id})}><Trash2 size={15}/>删除</button></div></article>)}</div>
      {editor==='apis'&&draft.endpoints.filter(e=>e.id===activeAPI?.id).map(e => <CatalogDialog key={e.id} title={`编辑服务 · ${e.name||'新的服务'}`} description="填写后点击保存；未保存的内容在关闭前会提示确认。" busy={busy} dirty={editorDirty} close={cancelEditor} footer={saveBar}>
        {feedback}
        <fieldset className="profile-fields" disabled={busy}><legend>连接信息</legend>
        <div className="two-columns"><label>连接名称<input maxLength={64} value={e.name} onChange={event => updateAPI(e.id, { name: event.target.value })} /></label><label>服务地址<input type="url" placeholder="https://provider.example/v1" value={e.base_url} onChange={event => updateAPI(e.id, { base_url: event.target.value })} /></label></div>
        {e.auth?.type!=='none'&&secretField(e.auth?.secret_ref||e.api_key_env, `${e.name}的 ${e.auth?.type==='oauth2_client_credentials'?'Client Secret':e.auth?.type==='aws_sigv4'?'Secret Access Key':e.auth?.type==='hmac'?'签名密钥':'API 密钥'}`)}
        {e.api_key_env&&draft.endpoints.some(item=>item.id!==e.id&&item.api_key_env===e.api_key_env)&&<p className="hint">此密钥也被其他服务连接引用，替换或清除密钥会同时影响它们。只删除服务连接会保留密钥。</p>}
        <label>鉴权方式<select value={e.auth?.type||'legacy'} onChange={event=>updateAPI(e.id,{auth:selectModelAuth(e,event.target.value as NonNullable<ModelEndpoint['auth']>['type'])})}>{!e.auth&&<option value="legacy">保留原协议鉴权（{e.adapter}）</option>}<option value="bearer">Authorization: Bearer</option><option value="header_api_key">指定 Header 的 API Key</option><option value="none">无需鉴权</option><option value="query_api_key">查询参数 API Key</option><option value="body_api_key">JSON 正文 API Key</option><option value="oauth2_client_credentials">OAuth2 客户端凭据（自动刷新）</option><option value="aws_sigv4">AWS Signature V4</option><option value="hmac">HMAC 签名</option></select></label>
        {(e.auth?.type==='query_api_key'||e.auth?.type==='body_api_key')&&<label>鉴权字段位置<input value={e.auth.name||''} placeholder={e.auth.type==='body_api_key'?'/api_key':'api_key'} onChange={event=>updateAPI(e.id,{auth:{...e.auth!,name:event.target.value}})}/></label>}
        {e.auth?.type==='header_api_key'&&<label>鉴权 Header 名称<input value={e.auth.header||''} placeholder="X-Api-Key / xi-api-key" onChange={event=>updateAPI(e.id,{auth:{...e.auth!,header:event.target.value}})}/></label>}
        {e.auth&&e.auth.type!=='none'&&e.auth.type!=='aws_sigv4'&&<label>密钥前缀<input value={e.auth.prefix||''} placeholder={e.auth.type==='bearer'?'Bearer（默认）':'可留空，例如 Token '} onChange={event=>updateAPI(e.id,{auth:{...e.auth!,prefix:event.target.value}})}/></label>}
        <label>密钥引用名称<input list="catalog-key-references" value={e.auth?.secret_ref||e.api_key_env} placeholder="选择已有引用，或填写新的引用名称" onChange={event=>updateAPI(e.id,{api_key_env:event.target.value,auth:{...(e.auth||{type:'bearer'}),secret_ref:event.target.value}})}/><span className="hint">地址和鉴权由连接维护；协议与调用方式在每个模型操作中选择。豆包语音需使用语音专用 Key。</span></label><datalist id="catalog-key-references">{[...new Set([...keyReferences,...draft.endpoints.flatMap(modelCredentialReferences)].filter(Boolean))].map(name=><option key={name} value={name}/>)}</datalist>
        {e.auth&&<DynamicAuthFields auth={e.auth} changed={auth=>updateAPI(e.id,{auth})} secretField={secretField}/>}
        <BillingConnection endpoint={e} endpoints={draft.endpoints} configured={ref=>secretDraft[ref]===undefined?billingReferences.includes(ref):!!secretDraft[ref]} secretField={secretField} change={billing=>updateAPI(e.id,{billing})}/>
        <ConnectionParameters headers={e.headers||{}} query={e.query||{}} pendingChanged={setConnectionPending} changed={patch=>updateAPI(e.id,patch)}/><details className="advanced-fields"><summary>兼容旧配置的信息</summary><p className="hint">旧默认协议：{e.adapter}。原有路径会在迁移中保留；新配置请在模型操作中维护协议和路径。</p></details>
        <div className="catalog-row"><label className="catalog-check"><input type="checkbox" checked={e.enabled} onChange={event => updateAPI(e.id, { enabled: event.target.checked })} />启用此 API</label>
          <span className="hint">删除请在关闭编辑后使用列表中的删除按钮。</span>
        </div>
      </fieldset></CatalogDialog>)}

    </>}
    {page === 'models' && <>
	<div className="catalog-actions"><button type="button" className="button secondary" disabled={busy||blocked} onClick={()=>setShowArk(true)}>火山探测与批量添加</button></div>
      <div className="catalog-toolbar"><label className="catalog-search"><Search size={17}/><input aria-label="搜索模型" placeholder="搜索模型名称、ID 或服务" value={query} onChange={event=>setQuery(event.target.value)}/></label><button type="button" className="button primary" disabled={!base?.endpoints.length||draft.models.length>=64} onClick={()=>{const id=`model-${suffix()}`;editModel(id,{...draft,models:[...draft.models,{id,endpoint_id:base!.endpoints[0].id,name:'新的模型',kind:'generation',operations:{chat:blankOperation('chat',base!.endpoints[0].id)},model:'',enabled:true,adapter:'explicit',base_url:'',api_key_env:'',capabilities:['chat'],temperature:0.7,max_output_tokens:2048,context_window:32768,embedding_version:'1',voice:'',language:'',response_format:'mp3'}]});}}><Plus size={16}/>添加模型</button></div>
      <div className="catalog-table-wrap"><table className="catalog-table"><thead><tr><th>模型</th><th>默认服务连接</th><th>能力</th><th>状态</th><th>操作</th></tr></thead><tbody>{listed.models.filter(m=>`${m.name} ${operationModelName(m)} ${endpoint(m.endpoint_id)?.name||''}`.toLowerCase().includes(query.trim().toLowerCase())).map(m => <tr key={m.id}><td><button type="button" className="model-select" onClick={()=>editModel(m.id)}>{m.name}</button><small>{operationModelName(m) || '尚未填写模型或资源标识'}</small></td><td>{endpoint(m.endpoint_id)?.name || 'API 已移除'}</td><td>{m.capabilities.map(c => capabilityNames[c]).join('、')}</td><td><span className={`catalog-state ${m.enabled?'enabled':''}`}>{m.enabled ? '已启用' : '已暂停'}</span></td><td><div className="catalog-table-actions"><button type="button" className="text-button" aria-label={`编辑模型 ${m.name}`} onClick={()=>editModel(m.id)}><Pencil size={15}/>编辑</button><button type="button" className="text-button danger" aria-label={`删除模型 ${m.name}`} disabled={busy} onClick={()=>setDeleting({kind:'models',id:m.id})}><Trash2 size={15}/>删除</button></div></td></tr>)}</tbody></table>{!listed.models.some(m=>`${m.name} ${operationModelName(m)} ${endpoint(m.endpoint_id)?.name||''}`.toLowerCase().includes(query.trim().toLowerCase()))&&<p className="catalog-empty">没有找到匹配的模型。</p>}</div>
      {editor==='models'&&draft.models.filter(m=>m.id===activeModel?.id).map(m => <CatalogDialog key={m.id} title={`编辑模型 · ${m.name||'新的模型'}`}
        description={modelSwitchHint(projected??draft,m)} busy={busy} dirty={editorDirty} close={cancelEditor} footer={saveBar}
        headerAction={<button type="button" role="switch" aria-label="启用模型" aria-checked={m.enabled} className="catalog-model-switch"
          disabled={busy} onClick={()=>updateModel(m.id,{enabled:!m.enabled})}>
          {m.enabled?'已启用':'已暂停'}<span aria-hidden="true"/>
        </button>}>
        {feedback}
        {!m.operations&&speechConfigurationIssue(endpoint(m.endpoint_id),m)&&<div className="catalog-warning" role="alert"><p>{speechConfigurationIssue(endpoint(m.endpoint_id),m)}</p><p>请先在“服务连接与密钥”修复连接，再核对本模型的资源 ID。</p></div>}
        <fieldset className="profile-fields" disabled={busy}><legend>模型信息</legend>
        <label>显示名称<input maxLength={64} value={m.name} onChange={event=>updateModel(m.id,{name:event.target.value})}/></label>
        <ModelOperationsEditor inUse={base?modelInvocationUsers(base,m.id):{}} model={m} endpoints={base?.endpoints||[]} options={options} names={capabilityNames} invalid={setOperationError} changed={patch=>updateModel(m.id,patch)}/>
        <ModelBilling model={m} endpoints={base?.endpoints||[]} change={billing_targets=>updateModel(m.id,{billing_targets})}/>
        <ModelDiagnostics protocols={options?.adapters||[]} key={`${m.id}:${base?.revision}`} model={m} names={capabilityNames} endpoints={base?.endpoints||[]} disabled={dirty || blocked || busy || !m.enabled} />
      </fieldset></CatalogDialog>)}
    </>}
    {page === 'bindings' && base&&<PurposeBindings catalog={base} bindings={draft.bindings} protocols={options?.adapters||[]} rules={options?.role_invocations} group={bindingGroup} groupChanged={setBindingGroup} busy={busy} changed={(role,binding)=>setDraft({...draft,bindings:{...draft.bindings,[role]:binding}})}/>}
    {active && !editor && saveBar}
    {deleting&&deletedItem&&<CatalogDialog compact title={`删除${deleting.kind==='apis'?'服务':'模型'} · ${deletedItem.name}`} description="确认后从草稿移除，保存当前页面后生效。" busy={busy} close={()=>setDeleting(null)} footer={<div className="catalog-delete-actions"><button type="button" className="button secondary" onClick={()=>setDeleting(null)}>取消</button><button type="button" className="button danger" disabled={deletionBlocked||busy} onClick={remove}><Trash2 size={16}/>{dependencies?.models.length?'移除服务及关联模型':'从草稿移除'}</button></div>}>
      {dependencies&&<><p>此服务关联 {dependencies.models.length} 个模型，移除服务时会一起移除。</p><ul>{dependencies.models.map(m=><li key={m.id}>{m.name}</li>)}</ul><p className="hint">已保存的密钥保留，共用此密钥的其他服务不受影响。</p></>}
      {routedRoles.length>0&&<div className="catalog-warning" role="alert"><strong>指定顺序中仍在使用</strong><p>请先到「模型路由」调整{routedRoles.map(role=>modelRoleDefinitions[role].name).join('、')}的顺序并保存。</p></div>}
      {referencedRoles.length>0&&<div className="catalog-warning" role="alert"><strong>请先替换功能模型</strong><p>正在使用：{referencedRoles.map(role=>modelRoleDefinitions[role as ModelRole]?.name||role).join('、')}。到“功能模型”改用其他模型并保存后，再删除。</p></div>}
      {deleting.kind==='apis'&&draft.endpoints.length===1&&<p className="form-error" role="alert">至少保留一个服务连接，请先添加替代服务。</p>}
    </CatalogDialog>}
    <details className="advanced-fields"><summary>同步与文件导入</summary><p className="hint">版本 {base?.revision}。刷新和导入前，请先保存各页的模型草稿。</p><div className="catalog-actions"><button type="button" className="button secondary" disabled={busy||dirty||blocked} onClick={()=>void load()}><RefreshCw size={16}/>刷新模型目录</button><button type="button" className="button secondary" disabled={busy||dirty||blocked} onClick={()=>void importFile()}>从 YAML 导入模型目录</button></div></details>
  </div>;
}
