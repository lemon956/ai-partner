import { useEffect, useState } from 'react';
import { GitBranch, ArrowUp, Plus, ArrowRight } from 'lucide-react';
import { api, type GlobalRouting, type ModelCatalog, type ModelRole, type RouterRule } from './api';
import { modelRoleDefinitions, modelRoleOrder } from '../../shared/model-framework.ts';
import {
  classifierChoices,
  defaultRouting,
  libraryChoices,
  orderFor,
  routingMode,
  routingStrategies,
  toggleID,
} from './global-routing';
import { statusNames, move } from './router-config';
import PurposeOrder, { type RouteOverview } from './PurposeOrder';
import './router.css';
import './global-routing.css';

type Preview = { roles: Record<ModelRole, RouteOverview> };
type Props = {
  base: ModelCatalog;
  value?: GlobalRouting;
  busy: boolean;
  change: (g: GlobalRouting) => void;
  openModels: () => void;
  openBinding: (role: ModelRole) => void;
};
const tabs = ['调度策略', '规则与决策', '降级设置'];
const semantic = (role: ModelRole) =>
  ['chat', 'vision', 'video_understanding', 'rerank'].includes(modelRoleDefinitions[role].capability);
const previewPath = '/admin/routing/preview';
// 编辑全局模型选择和降级策略，候选引用现有模型库，可按用途切换自动或手动选择。
export default function GlobalRoutingPanel({ base, value, busy, change, openModels, openBinding }: Props) {
  const g = { ...defaultRouting, ...value, retry: value?.retry ?? defaultRouting.retry };
  const [tab, setTab] = useState(0);
  const [preview, setPreview] = useState<Preview>(),
    [issue, setIssue] = useState('');
  const changePolicy = (patch: Partial<GlobalRouting>) => change({ ...g, ...patch });
  const policy = JSON.stringify(g);
  // 延迟提交策略预览，输入继续变化时取消上一轮请求，避免旧候选覆盖新配置的预览结果。
  useEffect(() => {
    const abort = new AbortController();
    setIssue('');

    const timer = setTimeout(() => {
      api<Preview>(previewPath, 'POST', { policy: JSON.parse(policy) }, abort.signal)
        .then((v) => {
          if (!abort.signal.aborted) setPreview(v);
        })
        .catch((e) => {
          if (!abort.signal.aborted) {
            setPreview(undefined);
            setIssue(e.message);
          }
        });
    }, 230);
    return () => {
      clearTimeout(timer);
      abort.abort();
    };
  }, [policy, base.revision]);
  const rules = g.rules || [],
    strategy = g.strategy || 'balanced';
  const patchRule = (i: number, patch: Partial<RouterRule>) =>
    changePolicy({ rules: rules.map((r, j) => (j === i ? { ...r, ...patch } : r)) });
  const classifiers = classifierChoices(base, g);
  // 各用途的可选范围由模型库兼容性和当前路由约束共同决定。
  const modelsFor = (role: ModelRole) => libraryChoices(base, g, role);
  const automatic = (role: ModelRole) =>
    !g.orders?.[role] && ['auto', 'prefer'].includes(routingMode(role, base.bindings[role] || { model_id: '' }));
  const eligible = modelRoleOrder.filter((role) => automatic(role) && modelsFor(role).length);
  const excluded = g.excluded || [];
  const numberField = (field: keyof GlobalRouting, label: string, min: number, max: number, step = 1) => (
    <label>
      {label}
      <input
        type="number"
        min={min}
        max={max}
        step={step}
        value={Number(g[field] ?? 0)}
        onChange={(e) => changePolicy({ [field]: Number(e.target.value) })}
      />
    </label>
  );
  const check = (ids: string[] | undefined, id: string, label: string, set: (v: string[]) => void) => (
    <label key={id} className="catalog-check">
      <input type="checkbox" checked={!!ids?.includes(id)} onChange={() => set(toggleID(ids, id))} />
      {label}
    </label>
  );
  const weights = g.weights || [45, 25, 15, 15];
  return (
    <fieldset className="router-area central" disabled={busy}>
      <div className="central-head">
        <div className="router-header">
          <span className="router-mark">
            <GitBranch size={22} />
          </span>
          <div>
            <strong>全局模型路由</strong>
            <small>
              {!!base.global_routing?.enabled !== g.enabled
                ? '切换待保存'
                : g.enabled
                  ? '已开启 · 自动排序的用途会纳入新模型'
                  : '已关闭 · 下方可编辑开启后的调度顺序'}
            </small>
          </div>
          <button
            type="button"
            className="central-toggle"
            role="switch"
            aria-label="全局模型路由"
            aria-checked={g.enabled}
            onClick={() => changePolicy({ enabled: !g.enabled })}
          >
            <span />
            {g.enabled ? '开启' : '关闭'}
          </button>
        </div>
      </div>
      <nav className="catalog-nav router-tabs" aria-label="全局路由配置">
        {tabs.map((name, i) => (
          <button key={name} type="button" aria-pressed={i === tab} onClick={() => setTab(i)}>
            {name}
          </button>
        ))}
      </nav>
      {issue && (
        <p role="alert" className="form-error">
          配置检查 · {issue}
        </p>
      )}
      {tab === 0 && (
        <section className="router-part">
          <div className="central-strategy">
            <label>
              默认策略
              <select
                value={strategy}
                onChange={(e) =>
                  changePolicy({ strategy: e.target.value, weights: e.target.value === 'custom' ? weights : g.weights })
                }
              >
                {Object.entries(routingStrategies).map(([k, [name]]) => (
                  <option value={k} key={k}>
                    {name}
                  </option>
                ))}
              </select>
            </label>
            {numberField('attempts', '最多尝试次数（含首选）', 1, 8)}
            <small>{routingStrategies[strategy]?.[1]}</small>
          </div>
          {strategy === 'custom' && (
            <div className="router-fields">
              {['能力匹配', '响应速度', '预估成本', '成功率'].map((label, i) => (
                <label key={label}>
                  {label} %
                  <input
                    type="number"
                    min="0"
                    max="100"
                    value={weights[i]}
                    onChange={(e) =>
                      changePolicy({ weights: weights.map((v, j) => (i === j ? Number(e.target.value) : v)) })
                    }
                  />
                </label>
              ))}
            </div>
          )}
          <details className="router-basics" open={strategy === 'privacy' || undefined}>
            <summary>
              范围限制 · {g.allowed?.length ? g.allowed.length + ' 个服务' : '全部已启用服务'}
              {excluded.length ? ' · 已排除 ' + excluded.length + ' 个模型' : ''}
            </summary>
            <div className="router-checks">
              {base.endpoints.map((e) => check(g.allowed, e.id, e.name, (v) => changePolicy({ allowed: v })))}
            </div>
            {g.allowed
              ?.filter((id) => !base.endpoints.some((e) => e.id === id))
              .map((id) => check(g.allowed, id, id + '（已删除）', (v) => changePolicy({ allowed: v })))}
            <small>不勾选时允许所有已启用服务。隐私优先必须指定服务，也会检查固定绑定。</small>
            <select
              value=""
              aria-label="全局排除模型"
              onChange={(e) => changePolicy({ excluded: [...excluded, e.target.value] })}
            >
              <option value="" disabled>
                选择不参与全局调度的模型
              </option>
              {base.models
                .filter((m) => !excluded.includes(m.id))
                .map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
            </select>
            <div className="router-checks">
              {excluded.map((id) => (
                <button
                  type="button"
                  key={id}
                  className="text-button"
                  onClick={() => changePolicy({ excluded: toggleID(excluded, id) })}
                >
                  恢复 {base.models.find((m) => m.id === id)?.name || id}
                </button>
              ))}
            </div>
          </details>
          <div className="central-title">
            <div className="router-bar">
              <strong>首选与降级顺序</strong>
              <button type="button" className="text-button" onClick={openModels}>
                管理模型库
                <ArrowRight size={15} />
              </button>
            </div>
            <small>
              按已保存的模型库和功能绑定计算。自动顺序随请求变化，可逐项编辑锁定。
              {!g.retry?.length || g.attempts === 1 ? '当前已关闭故障降级。' : ''}
            </small>
          </div>
          <div className="central-list">
            {modelRoleOrder.map((role) => (
              <PurposeOrder
                key={role}
                role={role}
                base={base}
                g={g}
                row={preview?.roles[role]}
                saveOrder={(ids) => changePolicy({ orders: orderFor(g, role, ids) })}
                openBinding={() => openBinding(role)}
                openModels={openModels}
              />
            ))}
          </div>
        </section>
      )}
      {tab === 1 && (
        <section className="router-part">
          <label>
            语义决策模型（可选）
            <select
              value={g.classifier || ''}
              onChange={(e) => {
                const classifier = e.target.value;
                changePolicy({
                  classifier,
                  rules: classifier ? g.rules : g.rules?.map((r) => (r.label ? { ...r, disabled: true } : r)),
                });
              }}
            >
              <option value="">关闭 · 只用条件和策略</option>
              {g.classifier && !classifiers.some((x) => x.id === g.classifier) && (
                <option value={g.classifier} disabled>{base.models.find(m=>!m.enabled&&g.classifier?.startsWith(m.id+'.'))?.name?.concat('（已暂停）')||'不可用，请更换'}</option>
              )}
              {['chat', 'embedding'].map((cap) => {
                const options = classifiers.filter((c) => c.cap === cap);
                return (
                  options.length > 0 && (
                    <optgroup
                      key={cap}
                      label={cap === 'chat' ? '文本分类 · 判断语义标签' : '向量匹配 · 比较示例相似度'}
                    >
                      {options.map((c) => (
                        <option key={c.id} value={c.id}>
                          {cap === 'chat' ? '文本' : '向量'} · {c.name}
                        </option>
                      ))}
                    </optgroup>
                  )
                );
              })}
            </select>
          </label>
          <small>
            从模型库选择支持完整响应的模型。文本模型判断输入属于哪个标签，向量模型比较输入和示例的相似度。关闭时仍会按条件和策略调度。
          </small>
          {!classifiers.length && (
            <small>暂无可选模型。请在模型库启用文字对话或文本向量化的完整响应方式，并检查服务范围。</small>
          )}
          {!g.classifier && rules.some((r) => r.label) && (
            <small>语义规则已暂停，标签与示例会保留。选择决策模型后可重新勾选。</small>
          )}
          {g.classifier && (
            <small>
              仅在有语义标签、多个可用候选且未命中明确条件或用途首选时，向此服务发送输入节选与示例，可能产生费用。失败或低于阈值时按策略排序。
            </small>
          )}
          {g.classifier && (
            <div className="router-fields">
              {numberField(
                'threshold',
                classifiers.find((c) => c.id === g.classifier)?.cap === 'embedding' ? '最低相似度' : '最低置信度',
                0.01,
                1,
                0.01,
              )}
              {numberField('classifier_ms', '超时（毫秒）', 1, 60000)}
              {numberField('classifier_chars', '输入字符上限', 1, 8000)}
            </div>
          )}
          <div className="router-bar">
            <strong>用途规则 · 按顺序匹配</strong>
            <button
              type="button"
              className="button secondary"
              disabled={!eligible.length || rules.length >= 40}
              onClick={() =>
                changePolicy({ rules: [...rules, { role: eligible[0], member: modelsFor(eligible[0])[0].id }] })
              }
            >
              <Plus size={16} />
              添加规则
            </button>
          </div>
          {!eligible.length ? (
            <small>暂无可用的自动排序用途。可在「调度策略」恢复自动排序，并检查模型能力和服务范围。</small>
          ) : (
            !rules.length && <small>规则只用于自动排序。先匹配输入条件，再判断语义，最后按策略选择。</small>
          )}
          {rules.map((r, i) => {
            const role = r.role || 'chat';
            const models = modelsFor(role);
            return (
              <div key={i} className="router-step">
                <div className="router-bar">
                  <label className="catalog-check">
                    <input
                      type="checkbox"
                      checked={!r.disabled}
                      disabled={!!r.label && !g.classifier}
                      onChange={() => patchRule(i, { disabled: !r.disabled })}
                    />
                    规则 {i + 1}
                  </label>
                  <button
                    type="button"
                    className="text-button"
                    disabled={!i}
                    onClick={() => changePolicy({ rules: move(rules, i, i - 1) })}
                  >
                    <ArrowUp size={15} />
                    上移
                  </button>
                  <button
                    type="button"
                    className="text-button"
                    onClick={() => changePolicy({ rules: rules.filter((_, j) => j !== i) })}
                  >
                    移除
                  </button>
                </div>
                {automatic(role) && base.bindings[role]?.mode === 'prefer' && (
                  <small>此用途有首选绑定，仅在首选不满足调用条件时匹配规则。</small>
                )}
                {!automatic(role) && <small>此用途已指定顺序、固定模型或停用，当前规则不参与调度。</small>}
                <div className="two-columns">
                  <label>
                    用途
                    <select
                      value={role}
                      onChange={(e) => {
                        const next = e.target.value as ModelRole;
                        patchRule(i, { role: next, member: modelsFor(next)[0].id, label: '', example: '' });
                      }}
                    >
                      {!eligible.includes(role) && (
                        <option value={role}>{modelRoleDefinitions[role].name}（未参与）</option>
                      )}
                      {eligible.map((x) => (
                        <option key={x} value={x}>
                          {modelRoleDefinitions[x].name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    优先模型
                    <select value={r.member} onChange={(e) => patchRule(i, { member: e.target.value })}>
                      {!models.some((m) => m.id === r.member) && <option value={r.member}>模型已移除或停用</option>}
                      {models.map((m) => (
                        <option value={m.id} key={m.id}>
                          {m.name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    输入包含
                    <input
                      value={r.contains || ''}
                      maxLength={160}
                      placeholder="不限"
                      onChange={(e) => patchRule(i, { contains: e.target.value })}
                    />
                  </label>
                  <label>
                    最少输入 Token
                    <input
                      type="number"
                      min={0}
                      max={2000000}
                      value={r.min_tokens || 0}
                      onChange={(e) => patchRule(i, { min_tokens: Number(e.target.value) })}
                    />
                  </label>
                  {semantic(role) && (g.classifier || r.label) && (
                    <>
                      <label>
                        语义标签
                        <input
                          value={r.label || ''}
                          placeholder="留空仅使用以上条件"
                          maxLength={60}
                          onChange={(e) => patchRule(i, { label: e.target.value })}
                        />
                      </label>
                      <label>
                        示例语句
                        <input
                          maxLength={300}
                          value={r.example || ''}
                          onChange={(e) => patchRule(i, { example: e.target.value })}
                        />
                      </label>
                    </>
                  )}
                </div>
              </div>
            );
          })}
        </section>
      )}
      {tab === 2 && (
        <section className="router-part">
          <div className="router-bar">
            <strong>满足哪些条件时切换到备用模型</strong>
            <button type="button" className="text-button" onClick={() => setTab(0)}>
              编辑首选与降级顺序
              <ArrowRight size={15} />
            </button>
          </div>
          <div className="router-fields">
            {numberField('attempts', '最多尝试次数（含首选）', 1, 8)}
            {numberField('attempt_ms', '单次超时（毫秒）', 0, 600000)}
            {numberField('timeout_ms', '总超时（毫秒）', 0, 600000)}
          </div>
          <div className="router-checks">
            {['rate_limit', 'timeout', 'unavailable', 'invalid'].map((k) =>
              check(g.retry || [], k, statusNames[k], (v) => changePolicy({ retry: v })),
            )}
          </div>
          <small>
            最多尝试 1
            次或不勾选任何条件时关闭降级。仅在尚未输出时尝试其他模型。取消、鉴权失败、已输出内容、通话流及图片和异步任务不会自动重放。
          </small>
          <strong>健康与流量</strong>
          <div className="router-fields">
            {numberField('failures', '连续失败次数', 1, 100)}
            {numberField('cooldown', '冷却（秒）', 1, 86400)}
            {numberField('concurrency', '每用途最大并发', 0, 512)}
            {numberField('rpm', '每用途每分钟请求数', 0, 100000)}
            {numberField('log_days', '记录保留天数', 0, 90)}
          </div>
          <small>并发、请求数和超时填 0 不额外限制。保留天数填 0 关闭新记录。记录只保留选择和执行结果。</small>
        </section>
      )}
    </fieldset>
  );
}
