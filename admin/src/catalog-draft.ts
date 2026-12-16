import type { ModelCatalog, ModelEndpoint, ModelProfile } from '../../shared/contracts.ts';
import { at, mergeDraft, put } from './config-draft.ts';
import {usesConnection} from './model-operations.ts';
import {modelCredentialReferences} from '../../shared/model-auth.ts';

export type CatalogPage = 'apis' | 'models' | 'routers' | 'bindings' | 'protocols';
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
export function rebaseCatalog(base: ModelCatalog, local: ModelCatalog, remote: ModelCatalog) {
  const merged = mergeDraft(indexed(base), indexed(local), indexed(remote));
  let baseline = indexed(remote);
  for (const path of merged.conflicts) baseline = put(baseline, path, at(indexed(base), path));
  return { draft: listed(merged.value), base: listed(baseline), conflicts: merged.conflicts };
}
/** Keep the list and the editor's undo checkpoint in sync without publishing an unsaved new item. */
export function synchronizeCatalogEditor(base:ModelCatalog,outside:ModelCatalog,edited:ModelCatalog,checkpoint:ModelCatalog,remote:ModelCatalog){
  return {outside:mergeCatalog(base,outside,remote).value,edited:mergeCatalog(base,edited,remote).value,checkpoint:mergeCatalog(base,checkpoint,remote).value};
}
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
export function discardCatalogPage(base: ModelCatalog, draft: ModelCatalog, page: CatalogPage): ModelCatalog {
  if(page==='routers')return {...draft,routers:structuredClone(base.routers),global_routing:structuredClone(base.global_routing)};
  if(page==='protocols')return {...draft,protocol_compatibilities:structuredClone(base.protocol_compatibilities||[])};
  if (page === 'bindings') return { ...draft, bindings: structuredClone(base.bindings) };
  if (page === 'models') return { ...draft, models: [...structuredClone(base.models), ...draft.models.filter(m => !base.endpoints.some(e => e.id === m.endpoint_id))] };
  const baseIDs = new Set(base.endpoints.map(e => e.id));
  const existing = new Set(draft.models.map(m => m.id));
  return { ...draft, endpoints: structuredClone(base.endpoints), models: [
    ...draft.models.filter(m => baseIDs.has(m.endpoint_id)),
    ...structuredClone(base.models.filter(m => !existing.has(m.id) && base.endpoints.some(e=>usesConnection(m,e.id)&&!draft.endpoints.some(d=>d.id===e.id)))),
  ] };
}
export function endpointDependents(catalog: ModelCatalog, id: string) {
  const models = catalog.models.filter(m => usesConnection(m,id));
  const ids = new Set(models.map(m => m.id));
  return { models, roles: Object.entries(catalog.bindings).filter(([, b]) => ids.has(b.model_id)).map(([role]) => role) };
}
// Provider-specific requirements are declared in compatibility profiles.
export function speechConfigurationIssue(_endpoint?:ModelEndpoint,_model?:Pick<ModelProfile,'model'>):string{return '';}
