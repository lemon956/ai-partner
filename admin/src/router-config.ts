import type {
  Capability,
  InvocationMode,
  ModelProfile,
  ModelRouter,
  ProtocolDefinition,
  RouterConfig,
  RouterOperation,
} from '../../shared/contracts.ts';
import { declaredModes, purposeModeIssue } from '../../shared/model-invocations.ts';
import { capabilityNames, modelRoleDefinitions, modelRoleOrder } from '../../shared/model-framework.ts';
import { blankOperation, capabilityKind, makeOperation } from './model-operations.ts';

const id = (prefix: string) =>
  prefix +
  '-' +
  Array.from(crypto.getRandomValues(new Uint8Array(8)), (n) => n.toString(16).padStart(2, '0')).join('');
// 将后端策略标识映射为界面名称，实际排序逻辑由服务端执行。
export const strategies: Record<string, string> = {
  priority: '按成员顺序',
  weighted: '按权重分流',
  round_robin: '轮询分配',
  least_busy: '最少并发',
  latency: '优先低延迟',
  quality: '优先高质量',
  cost: '预估费用最低',
  fit: '最小够用窗口',
};
export const statusNames: Record<string, string> = {
  ok: '成功',
  rate_limit: '限流',
  unavailable: '连接或服务异常',
  timeout: '超时',
  invalid: '输出无效',
  cancelled: '取消',
  stopped: '没有可用成员',
  rejected: '请求被拒绝',
  interrupted: '已有输出后中断',
};
export const makeRouter = (name: string): ModelRouter => ({
  id: id('route'),
  name,
  enabled: true,
  draft: { members: [], operations: [makeRouteOperation('chat', 'server_stream')] },
});
export const makeRouteOperation = (capability: Capability, invocation: InvocationMode): RouterOperation => {
  const single = capability === 'image' || invocation.startsWith('async_') || invocation === 'duplex_stream';
  return {
    id: id('op'),
    name: capability === 'chat' ? '对话回复' : capabilityNames[capability],
    capability,
    invocation,
    targets: [],
    strategy: 'priority',
    threshold: 0.8,
    classifier_chars: 512,
    classifier_ms: 2500,
    attempts: single ? 1 : 2,
    retry: single ? [] : ['rate_limit', 'unavailable', 'timeout'],
    backoff_ms: 200,
    timeout_ms: single ? 0 : 90000,
    concurrency: 4,
    failures: 3,
    cooldown: 60,
    log_days: 7,
  };
};
export const makeMember = (
  name: string,
  endpoint_id: string,
  cap: Capability,
  protocol?: ProtocolDefinition,
): ModelProfile => ({
  id: id('member'),
  name,
  endpoint_id,
  kind: capabilityKind(cap),
  operations: { [cap]: protocol ? makeOperation(cap, protocol, endpoint_id) : blankOperation(cap, endpoint_id) },
  model: '',
  enabled: true,
  adapter: 'explicit',
  base_url: '',
  api_key_env: '',
  capabilities: [cap],
  temperature: 0.7,
  max_output_tokens: 2048,
  context_window: 32768,
  embedding_version: '1',
  voice: '',
  language: '',
  response_format: 'mp3',
});
export const compatibleEntries = (m: ModelProfile, o: RouterOperation) =>
  Object.entries(m.operations || {}).filter(
    ([, op]) => op.capability === o.capability && declaredModes(op).includes(o.invocation),
  );
export const availableRoles = (o: RouterOperation) =>
  modelRoleOrder.filter(
    (role) => modelRoleDefinitions[role].capability === o.capability && !purposeModeIssue(role, o.invocation),
  );
// 添加成员时同时维护关联操作可用的目标，避免配置里只增加成员却无法选用。
export function addMember(cfg: RouterConfig, m: ModelProfile, operationID?: string): RouterConfig {
  const member = { ...structuredClone(m), id: id('member'), base_url: '', api_key_env: '' };
  const first = Object.values(member.operations || {})[0];
  const empty = cfg.members.length === 0 && cfg.operations.length === 1 && !cfg.operations[0].targets.length;
  // A full-response, audio or image member should work on the first add, too.
  if (
    first &&
    empty &&
    cfg.operations[0].capability === 'chat' &&
    cfg.operations[0].name === '对话回复' &&
    !compatibleEntries(member, cfg.operations[0]).length
  ) {
    const initial = { ...makeRouteOperation(first.capability, first.invocation), id: cfg.operations[0].id };
    cfg = { ...cfg, operations: [initial] };
  }
  return {
    ...cfg,
    members: [...cfg.members, member],
    operations: cfg.operations.map((o) => {
      const entry = compatibleEntries(member, o)[0];
      return o.id === operationID && entry && !(o.capability === 'embedding' && o.targets.length)
        ? { ...o, targets: [...o.targets, { member: member.id, operation: entry[0], weight: 1 }] }
        : o;
    }),
  };
}
// 移除成员时同步处理对应目标与规则引用，避免保留悬空的模型标识。
export function removeMember(cfg: RouterConfig, member: string): RouterConfig {
  return {
    ...cfg,
    members: cfg.members.filter((m) => m.id !== member),
    operations: cfg.operations.map((o) => ({
      ...o,
      targets: o.targets.filter((t) => t.member !== member),
      rules: o.rules?.filter((r) => r.member !== member),
      classifier: o.classifier?.startsWith(member + '.') ? undefined : o.classifier,
    })),
  };
}
export function move<T>(items: T[], from: number, to: number) {
  const list = items.slice();
  if (to >= 0 && to < list.length) list.splice(to, 0, ...list.splice(from, 1));
  return list;
}
