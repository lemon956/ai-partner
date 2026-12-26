import type { ModelCatalog, ModelEndpoint, ModelProfile } from '../../shared/contracts.ts';
import { at, mergeDraft, put } from './config-draft.ts';
import {usesConnection} from './model-operations.ts';
import {modelCredentialReferences} from '../../shared/model-auth.ts';

export type CatalogPage = 'apis' | 'models' | 'routers' | 'bindings' | 'protocols';
// 根据目录页和正在编辑的连接收集密钥引用，同一凭据可以被多个服务复用。
export function catalogPageSecretReferences(base:ModelCatalog,draft:ModelCatalog,page:CatalogPage):string[]{
 const refs=page==='apis'?[...base.endpoints,...draft.endpoints].flatMap(modelCredentialReferences):page==='protocols'?[...(base.protocol_compatibilities||[]),...(draft.protocol_compatibilities||[])].map(p=>p.task?.callback?.secret_ref||''):[];
 return [...new Set(refs.filter(Boolean))];
}
const indexed = (value: ModelCatalog) => ({ ...value,
  endpoints: Object.fromEntries(value.endpoints.map(item => [item.id, item])),
  models: Object.fromEntries(value.models.map(item => [item.id, item])),
});
const listed = (value: ReturnType<typeof indexed>): ModelCatalog => ({ ...value,
  endpoints: Object.values(value.endpoints), models: Object.values(value.models),
});
export function mergeCatalog(base: ModelCatalog, local: ModelCatalog, remote: ModelCatalog) {
  const merged = mergeDraft(indexed(base), indexed(local), indexed(remote));
  return { value: listed(merged.value), conflicts: merged.conflicts };
}
// 远端目录变化后重新应用未提交修改，避免保存其他页面时覆盖模型编辑器中的草稿。
export function rebaseCatalog(base: ModelCatalog, local: ModelCatalog, remote: ModelCatalog) {
  const merged = mergeDraft(indexed(base), indexed(local), indexed(remote));
  let baseline = indexed(remote);
  for (const path of merged.conflicts) baseline = put(baseline, path, at(indexed(base), path));
  return { draft: listed(merged.value), base: listed(baseline), conflicts: merged.conflicts };
}
/** Synchronize both views without publishing an unsaved editor item to the list. */
export function synchronizeCatalogEditor(base:ModelCatalog,outside:ModelCatalog,edited:ModelCatalog,remote:ModelCatalog){
  return {outside:mergeCatalog(base,outside,remote).value,edited:mergeCatalog(base,edited,remote).value};
}
// 生成当前目录页面的提交内容，服务预设可能同时添加端点和一组依赖它的模型。
/** A preset service and its new models form one save scope. Unrelated model edits stay local. */
export function projectCatalog(base: ModelCatalog, draft: ModelCatalog, page: CatalogPage): ModelCatalog {
  if(page==='routers')return {...base,routers:structuredClone(draft.routers),global_routing:structuredClone(draft.global_routing)};
  if(page==='protocols'){const profiles=draft.protocol_compatibilities;const changed=new Map((profiles||[]).filter(p=>(base.protocol_compatibilities||[]).find(b=>b.id===p.id)?.version!==p.version).map(p=>[p.id,p.version]));return {...base,protocol_compatibilities:profiles===undefined?base.protocol_compatibilities:structuredClone(profiles),models:base.models.map(model=>{const pending=draft.models.find(m=>m.id===model.id);if(!pending?.operations||!model.operations)return model;const operations={...model.operations};for(const [id,op]of Object.entries(operations)){const next=pending.operations[id];const version=changed.get(op.protocol_adapter);if(version&&next?.protocol_adapter===op.protocol_adapter&&next.adapter_version===version)operations[id]={...op,adapter_version:version};}return {...model,operations};})};}
  if (page !== 'apis') return { ...base, [page === 'models' ? 'models' : 'bindings']: structuredClone(draft[page === 'models' ? 'models' : 'bindings']) };
  const oldIDs = new Set(base.endpoints.map(e => e.id));
  const currentIDs = new Set(draft.endpoints.map(e => e.id));
  return { ...base, endpoints: structuredClone(draft.endpoints), models: [
    ...base.models.filter(m => currentIDs.has(m.endpoint_id)&&Object.values(m.operations||{}).every(op=>!op.connection_ref||currentIDs.has(op.connection_ref))),
    ...draft.models.filter(m => !oldIDs.has(m.endpoint_id) && currentIDs.has(m.endpoint_id)),
  ] };
}
// 删除服务前找出受影响的模型及用途，向用户展示还需要解除的绑定。
export function endpointDependents(catalog: ModelCatalog, id: string) {
  const models = catalog.models.filter(m => usesConnection(m,id));
  const ids = new Set(models.map(m => m.id));
  return { models, roles: Object.entries(catalog.bindings).filter(([, b]) => ids.has(b.model_id)).map(([role]) => role) };
}
// Provider-specific requirements are declared in compatibility profiles.
export function speechConfigurationIssue(_endpoint?:ModelEndpoint,_model?:Pick<ModelProfile,'model'>):string{return '';}
