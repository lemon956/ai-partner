import { useState } from 'react';
import { ArrowUp, CirclePlay, Plus, RefreshCw } from 'lucide-react';
import {
  api,
  type ModelEndpoint,
  type ModelRole,
  type RouterConfig,
  type RouterOperation,
  type RouterRule,
  type ModelRouter,
} from './api';
import { capabilityNames, invocationDefinitions, modelRoleDefinitions } from '../../shared/model-framework.ts';
import { declaredModes } from '../../shared/model-invocations.ts';
import { availableRoles, compatibleEntries, move, statusNames, strategies } from './router-config';

type Props = {
  op: RouterOperation;
  cfg: RouterConfig;
  tab: number;
  endpoints: ModelEndpoint[];
  update: (patch: Partial<RouterOperation>) => void;
  remove: () => void;
  duplicate: () => void;
};
function toggle<T>(values: T[] | undefined, x: T) {
  return values?.includes(x) ? values.filter((i) => i !== x) : [...(values || []), x];
}
function Numeric({
  label,
  value,
  onChange,
  max = 2000000,
  min = 0,
  step = 1,
  hint = '继承默认值',
}: {
  label: string;
  value?: number;
  onChange: (n?: number) => void;
  max?: number;
  min?: number;
  step?: number;
  hint?: string;
}) {
  return (
    <label>
      {label}
      <input
        type="number"
        value={value ?? ''}
        min={min}
        max={max}
        step={step}
        placeholder={hint}
        onChange={(e) => onChange(e.target.value === '' ? undefined : Number(e.target.value))}
      />
    </label>
  );
}
// 单项能力下分别编辑成员优先级、匹配规则和失败处理，操作之间的限制互不混用。
export function RouteEditor({ op: o, cfg, tab, endpoints, update, remove, duplicate }: Props) {
  const roles = availableRoles(o),
    rules = o.rules || [],
    members = cfg.members;
  const memberName = (id: string) => members.find((m) => m.id === id)?.name || '缺少成员';
  const rule = (idx: number, delta: Partial<RouterRule>) =>
    update({ rules: rules.map((r, i) => (idx === i ? { ...r, ...delta } : r)) });
  const limit = (key: keyof RouterOperation, label: string, max: number, step = 1, hint = '0') => (
    <Numeric
      label={label}
      value={o[key] as number | undefined}
      max={max}
      step={step}
      hint={hint}
      onChange={(n) => update({ [key]: n })}
    />
  );
  const single = o.invocation.startsWith('async_') || o.invocation === 'duplex_stream' || o.capability === 'image';
  const text = ['chat', 'vision', 'video_understanding'].includes(o.capability);
  // 用成员支持的操作筛选决策模型，避免把纯音频或向量模型放进文本分类入口。
  const classifiers = members.flatMap((m) =>
    Object.entries(m.operations || {})
      .filter(
        ([, a]) => ['chat', 'embedding'].includes(a.capability) && declaredModes(a).includes('request_response'),
      )
      .map(([id, a]) => ({
        name: m.name + ' · ' + capabilityNames[a.capability] + ' / ' + id,
        id: m.id + '.' + id,
      })),
  );
  if (tab === 1)
    return (
      <section className="router-part">
        <div className="router-bar">
          <strong>
            {capabilityNames[o.capability]} · {invocationDefinitions[o.invocation].name}
          </strong>
          <button type="button" className="text-button" disabled={cfg.operations.length >= 24} onClick={duplicate}>
            复制操作
          </button>
          <button type="button" className="text-button danger" onClick={remove}>
            移除操作
          </button>
        </div>
        <label>
          操作名称
          <input value={o.name} maxLength={64} onChange={(e) => update({ name: e.target.value })} />
        </label>
        <strong>允许绑定的功能</strong>
        <div className="router-checks">
          {roles.map((role) => (
            <label key={role} className="catalog-check">
              <input
                type="checkbox"
                checked={!o.purposes?.length || o.purposes.includes(role)}
                disabled={(o.purposes?.length === 1 && o.purposes.includes(role)) || roles.length === 1}
                onChange={() => update({ purposes: toggle(o.purposes?.length ? o.purposes : roles, role) })}
              />
              {modelRoleDefinitions[role].name}
            </label>
          ))}
        </div>
        <p className="hint">工具和摘要可能跟随对话和记忆模型，取消用途前请先检查「功能模型」中的跟随设置。</p>
        <strong>成员映射</strong>
        {o.targets.map((t, i) => {
          const m = members.find((m) => m.id === t.member),
            entries = m ? compatibleEntries(m, o) : [];
          const patch = (delta: Partial<typeof t>) =>
            update({ targets: o.targets.map((item) => (item === t ? { ...item, ...delta } : item)) });
          return (
            <div key={t.member} className="route-box">
              <div className="router-bar">
                <strong>
                  {i + 1} · {memberName(t.member)}
                  {!m?.enabled ? '（停用）' : ''}
                </strong>
                <button
                  type="button"
                  className="text-button"
                  disabled={i === 0}
                  onClick={() => update({ targets: move(o.targets, i, i - 1) })}
                >
                  <ArrowUp size={14} />
                  上移
                </button>
                <button
                  className="text-button danger"
                  type="button"
                  onClick={() =>
                    update({
                      targets: o.targets.filter((item) => item !== t),
                      rules: rules.filter((r) => r.member !== t.member),
                    })
                  }
                >
                  移出此操作
                </button>
              </div>
              <div className="router-fields">
                <label>
                  成员操作
                  <select value={t.operation} onChange={(e) => patch({ operation: e.target.value })}>
                    {!entries.some(([id]) => id === t.operation) && (
                      <option value={t.operation} disabled>
                        不兼容，请更换
                      </option>
                    )}
                    {entries.map(([id]) => (
                      <option key={id} value={id}>
                        {id}
                      </option>
                    ))}
                  </select>
                </label>
                <Numeric
                  label="流量权重"
                  min={1}
                  max={10000}
                  value={t.weight}
                  hint="1"
                  onChange={(weight) => patch({ weight })}
                />

              </div>
            </div>
          );
        })}
        {members
          .filter((m) => !o.targets.some((t) => t.member === m.id))
          .map((m) => {
            const entry = compatibleEntries(m, o)[0];
            return (
              <div className="router-bar" key={m.id}>
                <span>{m.name}</span>
                <button
                  type="button"
                  className="text-button"
                  disabled={!entry || (o.capability === 'embedding' && !!o.targets.length)}
                  onClick={() =>
                    update({ targets: [...o.targets, { member: m.id, operation: entry[0], weight: 1 }] })
                  }
                >
                  {entry ? '加入此操作' : '能力或调用方式不兼容'}
                </button>
              </div>
            );
          })}
        {text && (
          <details className="router-basics">
            <summary>生成参数覆盖</summary>
            <div className="two-columns">
              {limit('temperature', '温度', 2, 0.01, '使用成员设置')}
              {limit('max_output', '输出 Token 上限', 2000000, 1, '使用成员设置')}
            </div>
            <p className="hint">功能模型中的用途参数优先级最高。</p>
          </details>
        )}
      </section>
    );
  if (tab === 2)
    return (
      <section className="router-part">
        <div className="router-step">
          <strong>1　成员准入</strong>
          <p className="hint">先检查操作、密钥、上下文、预算与冷却状态。默认允许已选成员使用各自的服务连接。</p>
          <details className="router-basics">
            <summary>限制服务范围 · {o.allowed?.length ? o.allowed.length + ' 个连接' : '全部成员连接'}</summary>
            <div className="router-checks">
              {endpoints.map((e) => (
                <label key={e.id} className="catalog-check">
                  <input
                    type="checkbox"
                    checked={!o.allowed?.length || o.allowed.includes(e.id)}
                    disabled={endpoints.length === 1 || (o.allowed?.length === 1 && o.allowed.includes(e.id))}
                    onChange={() =>
                      update({ allowed: toggle(o.allowed?.length ? o.allowed : endpoints.map((v) => v.id), e.id) })
                    }
                  />
                  {e.name}
                </label>
              ))}
            </div>
          </details>
        </div>
        {(text || o.capability === 'rerank') && (
          <div className="router-step">
            <strong>2　任务识别</strong>
            <label>
              语义分类器
              <select
                value={o.classifier || ''}
                onChange={(e) => update({ classifier: e.target.value || undefined })}
              >
                <option value="">仅用显式条件，不额外调用模型</option>
                {classifiers.map((m) => (
                  <option value={m.id} key={m.id}>
                    {m.name}
                  </option>
                ))}
              </select>
            </label>
            {!classifiers.length && <p className="hint">增加支持完整响应的文本或向量成员后，可以开启语义分类。</p>}
            {o.classifier && (
              <>
                <p className="catalog-warning">
                  显式规则未命中且有多个候选时，分类器会接收最后一条用户输入的节选和标签样例，可能产生额外费用。低置信度时使用默认策略。
                </p>
                {members.find((m) => o.classifier?.startsWith(m.id + '.'))?.operations?.[o.classifier.split('.')[1]]
                  ?.capability === 'chat' && (
                  <label>
                    分类提示词
                    <textarea
                      rows={2}
                      maxLength={3000}
                      placeholder="只判断任务类型，区分普通陪伴与复杂分析"
                      value={o.prompt || ''}
                      onChange={(e) => update({ prompt: e.target.value })}
                    />
                  </label>
                )}
                <div className="router-fields">
                  {limit('threshold', '最低置信度', 1, 0.01)}
                  {limit('classifier_ms', '分类超时（毫秒）', 60000, 1, '2500')}
                  {limit('classifier_chars', '输入字符上限', 8000, 1, '512')}
                  
                </div>
              </>
            )}
          </div>
        )}
        <div className="router-step">
          <div className="router-bar">
            <strong>条件分支</strong>
            <button
              className="text-button"
              type="button"
              disabled={!o.targets.length || rules.length >= 40}
              onClick={() => update({ rules: [...rules, { member: o.targets[0].member }] })}
            >
              <Plus size={15} />
              添加规则
            </button>
          </div>
          <p className="hint">
            一条规则的条件需全部满足。先匹配无标签规则，再匹配语义标签，组内从上往下取第一条可用规则。
          </p>
          {rules.map((r, i) => (
            <div className="route-box" key={i}>
              <div className="router-bar">
                <label className="catalog-check">
                  <input
                    type="checkbox"
                    checked={!r.disabled}
                    onChange={(e) => rule(i, { disabled: !e.target.checked })}
                  />
                  规则 {i + 1}
                </label>
                <button
                  type="button"
                  className="text-button"
                  disabled={!i}
                  onClick={() => update({ rules: move(rules, i, i - 1) })}
                >
                  ↑ 上移
                </button>
                <button
                  type="button"
                  className="text-button danger"
                  onClick={() => update({ rules: rules.filter((_, j) => i !== j) })}
                >
                  删除
                </button>
              </div>
              <div className="two-columns">
                <label>
                  功能用途
                  <select
                    value={r.role || ''}
                    onChange={(e) => rule(i, { role: (e.target.value as ModelRole) || undefined })}
                  >
                    <option value="">所有兼容用途</option>
                    {roles.map((role) => (
                      <option key={role} value={role}>
                        {modelRoleDefinitions[role].name}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  首选成员
                  <select value={r.member} onChange={(e) => rule(i, { member: e.target.value })}>
                    {o.targets.map((t) => (
                      <option key={t.member} value={t.member}>
                        {memberName(t.member)}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  输入包含
                  <input
                    value={r.contains || ''}
                    maxLength={160}
                    onChange={(e) => rule(i, { contains: e.target.value })}
                    placeholder="可选"
                  />
                </label>
                <Numeric
                  label="最低预估 Token"
                  value={r.min_tokens}
                  hint="不限"
                  onChange={(min_tokens) => rule(i, { min_tokens })}
                />
                {(o.classifier || r.label) && (
                  <>
                    <label>
                      语义标签
                      <input
                        value={r.label || ''}
                        maxLength={60}
                        onChange={(e) => rule(i, { label: e.target.value })}
                        placeholder="如 复杂分析"
                      />
                    </label>
                    <label>
                      分类示例
                      <input
                        value={r.example || ''}
                        maxLength={300}
                        onChange={(e) => rule(i, { example: e.target.value })}
                      />
                    </label>
                  </>
                )}
              </div>
              {r.label && !o.classifier && <p className="form-error">分类器已关闭，语义标签规则不会触发。</p>}
            </div>
          ))}
        </div>
        <div className="router-step">
          <strong>默认与备用策略</strong>
          <label>
            选择方式
            <select value={o.strategy} onChange={(e) => update({ strategy: e.target.value })}>
              {Object.entries(strategies).filter(([k])=>k===o.strategy||!['quality','cost'].includes(k)).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          {['weighted', 'round_robin'].includes(o.strategy) && (
            <label className="catalog-check">
              <input type="checkbox" checked={!!o.sticky} onChange={(e) => update({ sticky: e.target.checked })} />
              同一会话尽量使用同一成员
            </label>
          )}
          <p className="hint">成员顺序与权重在「对外操作」中设置。全局路由可根据实际调用和计价表调度。</p>
        </div>
      </section>
    );
  return (
    <section className="router-part">
      <strong>请求限制</strong>
      <div className="router-fields">
        {limit('concurrency', '最大并发', 512)}
        {limit('rpm', '每分钟请求上限', 100000)}
        {limit('queue_ms', '排队等待（毫秒）', 60000)}
        {!!o.max_cost && <button type="button" className="text-button" onClick={()=>update({max_cost:0})}>清除旧版预算（{o.max_cost} 元）</button>}
      </div>
      <p className="hint">填 0 表示不限制，排队为 0 时立即拒绝。</p>
      {o.invocation !== 'duplex_stream' && (
        <div className="two-columns">
          {limit('timeout_ms', '总超时（毫秒）', 600000)}
          {limit('attempt_ms', '单次尝试超时（毫秒）', 600000)}
        </div>
      )}
      <strong>失败处理</strong>
      {single ? (
        <p className="hint">当前操作只分配一次，避免重复提交生成任务或中途切换通话流。</p>
      ) : (
        <>
          <div className="router-fields">
            {limit('attempts', '总尝试次数（含首次）', 8, 1, '1')}
            {limit('retry_same', '原成员重试次数', 3)}
            {limit('backoff_ms', '重试间隔（毫秒）', 30000)}
          </div>
          <div className="router-checks">
            {['rate_limit', 'timeout', 'unavailable', 'invalid'].map((k) => (
              <label key={k} className="catalog-check">
                <input
                  type="checkbox"
                  checked={!!o.retry?.includes(k)}
                  onChange={() => update({ retry: toggle(o.retry, k) })}
                />
                {statusNames[k]}
              </label>
            ))}
          </div>
          {o.capability === 'chat' && (
            <label className="catalog-check">
              <input
                type="checkbox"
                checked={!!o.validate_json}
                onChange={(e) => update({ validate_json: e.target.checked })}
              />
              缓存完整回复并校验 JSON 对象或数组
            </label>
          )}
          <p className="hint">只有勾选的错误允许重试。已输出内容、权限拒绝或用户取消时立即停止。</p>
        </>
      )}
      <strong>健康检查与记录</strong>
      <div className="router-fields">
        {limit('failures', '连续失败后熔断', 100)}
        {limit('cooldown', '冷却时间（秒）', 86400)}
        {limit('log_days', '记录保留天数', 90)}
      </div>
      <p className="hint">失败阈值为 0 时关闭熔断。记录天数为 0 时关闭新记录，日志不保存对话原文。</p>
    </section>
  );
}
export type Trace = {
  selection?: string;
  operation: string;
  version: number;
  purpose: ModelRole;
  at: string;
  rule?: number;
  classifier?: string;
  order?: string[];
  skips?: string[];
  attempts?: { member: string; endpoint: string; duration_ms: number; status: string }[];
  result: string;
  duration_ms: number;
};
export function Decision({ trace: t }: { trace: Trace }) {
  return (
    <div className="route-box" aria-live="polite">
      <strong>
        {t.attempts?.map((a) => a.member).join(' → ') || '无可用成员'} · {statusNames[t.result] || t.result}
      </strong>
      <small>
        {t.selection || (t.rule ? '命中规则 ' + t.rule : '使用默认策略')}
        {t.classifier ? ' · ' + t.classifier : ''}
      </small>
      {t.order?.length && <span>候选顺序　{t.order.join(' → ')}</span>}
      {t.skips?.map((reason, i) => (
        <small key={i}>跳过 {reason}</small>
      ))}
      {t.attempts?.map((a, i) => (
        <small key={i}>
          {i + 1}　{a.member} · {a.endpoint} · {statusNames[a.status] || a.status}
          {a.duration_ms ? ' · ' + a.duration_ms + ' ms' : ''}
        </small>
      ))}
    </div>
  );
}
// 根据输入场景试算候选与选择依据，用户可在实际业务调用前核对路由顺序。
export function RouterSimulation({ router, op }: { router: ModelRouter; op: RouterOperation }) {
  const roles = availableRoles(op).filter((r) => !op.purposes?.length || op.purposes.includes(r));
  const [input, set] = useState({ role: roles[0], text: '', tokens: 0, label: '', confidence: 0.9, fault: '' });
  const [trace, result] = useState<Trace>(),
    [error, fail] = useState(''),
    [busy, working] = useState(false);
  const change = (v: Partial<typeof input>) => {
    set({ ...input, ...v });
    result(undefined);
    fail('');
  };
  async function simulate() {
    working(true);
    fail('');
    result(undefined);
    try {
      result(
        await api<Trace>('/admin/routers/simulate', 'POST', {
          id: router.id,
          config: router.draft,
          operation: op.id,
          ...input,
        }),
      );
    } catch (e) {
      fail((e as Error).message);
    } finally {
      working(false);
    }
  }
  return (
    <fieldset disabled={busy} className="router-part">
      <strong>离线试算 · 当前草稿</strong>
      <p className="hint">不调用模型，不产生用量。用模拟标签与故障验证规则，延迟和负载按初始状态处理。</p>
      <div className="two-columns">
        <label>
          用途
          <select value={input.role} onChange={(e) => change({ role: e.target.value as ModelRole })}>
            {roles.map((r) => (
              <option key={r} value={r}>
                {modelRoleDefinitions[r].name}
              </option>
            ))}
          </select>
        </label>
        <label>
          首选故障
          <select value={input.fault} onChange={(e) => change({ fault: e.target.value })}>
            <option value="">正常响应</option>
            {['rate_limit', 'timeout', 'unavailable', 'invalid', 'interrupted'].map((k) => (
              <option key={k} value={k}>
                {statusNames[k]}
              </option>
            ))}
          </select>
        </label>
        <label>
          模拟用户输入
          <input value={input.text} onChange={(e) => change({ text: e.target.value })} />
        </label>
        <Numeric
          label="预计输入 Token"
          value={input.tokens}
          onChange={(tokens) => change({ tokens: tokens || 0 })}
        />
        {op.classifier && (
          <>
            <label>
              模拟分类结果
              <select value={input.label} onChange={(e) => change({ label: e.target.value })}>
                <option value="">未识别</option>
                {op.rules?.map(
                  (r, i) =>
                    r.label && (
                      <option key={i} value={r.label}>
                        {r.label}
                      </option>
                    ),
                )}
              </select>
            </label>
            <Numeric
              label="模拟置信度"
              max={1}
              step={0.01}
              value={input.confidence}
              onChange={(confidence) => change({ confidence: confidence || 0 })}
            />
          </>
        )}
      </div>
      <div className="router-bar">
        <button type="button" disabled={!roles.length} className="button primary" onClick={() => void simulate()}>
          <CirclePlay size={16} />
          运行试算
        </button>
      </div>
      {error && (
        <p role="alert" className="form-error">
          {error}
        </p>
      )}
      {trace && <Decision trace={trace} />}
    </fieldset>
  );
}
// 按路由查询真实执行历史，和当前草稿的模拟结果分开呈现。
export function RouterLogs({ id }: { id: string }) {
  const [traces, set] = useState<Trace[]>(),
    [error, fail] = useState('');
  async function load() {
    fail('');
    try {
      set(await api<Trace[]>('/admin/routers/' + encodeURIComponent(id) + '/traces'));
    } catch (e) {
      fail((e as Error).message);
    }
  }
  return (
    <section className="router-part">
      <div className="router-bar">
        <strong>最近 50 次调用</strong>
        <button className="text-button" type="button" onClick={() => void load()}>
          <RefreshCw size={15} />
          读取记录
        </button>
      </div>
      {error && <p className="form-error">{error}</p>}
      {traces?.length === 0 && <p className="hint">暂无记录。发布并绑定后，实际请求会在此显示。</p>}
      {traces?.map((t, i) => (
        <details key={i} className="router-basics">
          <summary>
            v{t.version} · {modelRoleDefinitions[t.purpose]?.name || t.purpose} · {statusNames[t.result]} ·{' '}
            {t.duration_ms} ms · {new Date(t.at).toLocaleString()}
          </summary>
          <Decision trace={t} />
        </details>
      ))}
    </section>
  );
}
