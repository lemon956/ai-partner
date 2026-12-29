export type ArkCandidate = {
  id:string; name:string; domain:string; status:string; capabilities:string[];
  context_window:number; max_output_tokens:number; already_added:boolean; addable:boolean; reason:string; permission:string;
};
export type ArkDiscovery = {
  discovery_id:string; endpoint_id:string; endpoint_name:string; new_endpoint?:boolean;
  revision:number; models:ArkCandidate[]; truncated:boolean;
};

// 快速接入不能按供应商目录顺序截断。超出容量时展示完整的可选范围，由用户决定取舍。
export function planArkImport(report:ArkDiscovery, capacity:number) {
  const ids=report.models.filter(m=>m.addable && !m.already_added).map(m=>m.id);
  const existing=report.models.filter(m=>m.already_added).length;
  let hint='';
  if(report.truncated) hint='目录超过展示上限，请从下方列表选择要添加的模型。';
  else if(!ids.length) hint=existing?'当前连接已添加所有可导入的模型。':'没有可导入的兼容模型，服务和密钥未变更。';
  else if(capacity<=0) hint='模型库已满，请先移除不用的模型。';
  else if(ids.length>capacity) hint='可添加 '+ids.length+' 个模型，剩余 '+capacity+' 个位置。请勾选需要的模型。';
  return {ids,existing,hint};
}

// 只有待创建的新连接才需要在保存时再次携带本次输入的 Key。已保存的连接始终由服务端读取原凭据。
export function arkImportRequest(report:ArkDiscovery, ids:string[], key:string) {
  return {discovery_id:report.discovery_id, revision:report.revision, ids,
    ...(report.new_endpoint ? {api_key:key.trim()} : {})};
}
