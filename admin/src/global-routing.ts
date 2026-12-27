import { modelRoleDefinitions } from '../../shared/model-framework.ts';
import { declaredModes, purposeModeIssue } from '../../shared/model-invocations.ts';
import type { GlobalRouting, ModelBinding, ModelRole, ModelCatalog } from '../../shared/contracts.ts';
export const defaultRouting: GlobalRouting = {
  enabled: false,
  failures: 3,
  cooldown: 60,
  log_days: 7,
  retry: ['rate_limit', 'timeout', 'unavailable'],
  threshold: 0.8,
  classifier_ms: 2500,
  classifier_chars: 512,
};
// 保存时清除旧排序参数。旧服务白名单和排除项仍生效，避免扩大请求发送范围。
export function orderPolicy(value?: GlobalRouting): GlobalRouting {
  const policy = { ...defaultRouting, ...value, retry: value?.retry ?? defaultRouting.retry };
  if (policy.strategy !== 'privacy') delete policy.strategy;
  delete policy.weights;
  delete policy.attempts;
  return policy;
}
export const modeLabels: Record<string, string> = {
  auto: '跟随全局',
  prefer: '首选后降级',
  fixed: '固定使用',
  off: '停用',
};
// 将用途绑定转换成页面使用的调度模式，切换全局开关时保留可恢复的手工选择。
export function routingMode(role: ModelRole, b: ModelBinding) {
  return b.mode || (b.router_id || role === 'embedding' ? 'fixed' : 'auto');
}
export function withMode(binding: ModelBinding, mode: string): ModelBinding {
  if (mode === 'off') return { model_id: '', mode: 'off' };
  if (mode === 'fixed') return { ...binding, mode: 'fixed', strategy: undefined };
  const source = binding.router_id ? { model_id: '' } : binding;
  return { ...source, mode: mode === 'prefer' ? 'prefer' : undefined };
}
export const toggleID = (ids: string[] | undefined, id: string) =>
  ids?.includes(id) ? ids.filter((x) => x !== id) : [...(ids || []), id];

export const purposeGroups: Record<string, ModelRole[]> = {
  chat: ['chat', 'vision', 'image', 'video_understanding', 'video'],
  voice: ['stt', 'tts', 'audio_generation', 'realtime_stt', 'realtime_tts'],
  memory: ['information', 'memory', 'summary', 'embedding', 'rerank'],
  helpers: ['tools'],
};
export function purposeGroup(role: ModelRole) {
  return Object.keys(purposeGroups).find((group) => purposeGroups[group].includes(role)) || 'chat';
}

// 每个用途独立保存，清除顺序后重新使用该用途的功能绑定。
export function orderFor(g: GlobalRouting, role: ModelRole, ids?: string[]) {
  const orders = { ...g.orders };
  if (ids) orders[role] = [...new Set(ids)];
  else delete orders[role];
  return Object.keys(orders).length ? orders : undefined;
}
// Picking an already selected model swaps the two positions instead of
// duplicating a provider call or dropping the old selection.
export function replacePosition(ids: string[], index: number, id: string) {
  const next = ids.slice();
  const before = ids.indexOf(id);
  if (before >= 0) next[before] = ids[index];
  next[index] = id;
  return next;
}

function usableEndpoint(base: ModelCatalog, g: GlobalRouting, id: string) {
  return base.endpoints.find((e) => e.id === id && e.enabled && (!g.allowed?.length || g.allowed.includes(e.id)));
}
// 从已有模型库筛选能承担该用途的模型，结合协议、端点状态和能力匹配判断。
export function libraryChoices(base: ModelCatalog, g: GlobalRouting, role: ModelRole, matches?: string[]) {
  const cap = modelRoleDefinitions[role].capability;
  return base.models.filter((m) => {
    if (!m.enabled || g.excluded?.includes(m.id)) return false;
    // 服务端同时验证上下文、实际协议与资源标识；空数组表示确实没有匹配项。
    if (matches) return matches.includes(m.id);
    if (!m.operations) return m.capabilities.includes(cap) && !!usableEndpoint(base, g, m.endpoint_id);
    return Object.values(m.operations).some(
      (op) =>
        op.capability === cap &&
        usableEndpoint(base, g, op.connection_ref || m.endpoint_id) &&
        declaredModes(op).some((mode) => !purposeModeIssue(role, mode)),
    );
  });
}

// 仅列出适合承担决策任务的候选，决策模型用于分流请求，不负责最终业务回复。
export function classifierChoices(base: ModelCatalog, g: GlobalRouting) {
  return base.models
    .filter((m) => m.enabled && !g.excluded?.includes(m.id))
    .flatMap((m) => {
      const operations = Object.entries(m.operations || {}).flatMap(([key, op]) => {
        const endpoint = usableEndpoint(base, g, op.connection_ref || m.endpoint_id);
        if (
          !endpoint ||
          !['chat', 'embedding'].includes(op.capability) ||
          !declaredModes(op).includes('request_response')
        )
          return [];
        const vendorID = op.parameters.model_id || op.parameters.resource_id || m.model;
        const name = [m.name, endpoint.name, vendorID !== m.name ? vendorID : ''].filter(Boolean).join(' · ');
        return [{ id: m.id + '.' + key, cap: op.capability, name, key }];
      });
      return operations.map((c) => ({
        ...c,
        name: operations.some((o) => o !== c && o.cap === c.cap && o.name === c.name) ? c.name + ' · ' + c.key : c.name,
      }));
    });
}
