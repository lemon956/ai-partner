import { useState } from 'react';
import { GitBranch, Plus, Copy, Trash2, ArrowRight, PenLine, Check, Rocket } from 'lucide-react';
import ModelDiagnostics from './ModelDiagnostics';
import {
  type ModelCatalog,
  type ModelRouter,
  type ModelProfile,
  type RouterConfig,
  type RouterOperation,
  type ServiceOptions,
  type Capability,
} from './api';
import { modelRoleDefinitions, capabilityNames, invocationDefinitions } from '../../shared/model-framework.ts';
import { declaredModes, effectiveBinding } from '../../shared/model-invocations.ts';
import {
  addMember,
  makeMember,
  makeRouter,
  makeRouteOperation,
  removeMember,
  compatibleEntries,
} from './router-config';
import { operationsIssue, operationModelName } from './model-operations';
import ModelOperationsEditor from './ModelOperationsEditor';
import CatalogDialog from './CatalogDialog';
import { RouteEditor, RouterSimulation, RouterLogs } from './RouterWorkflow';
import './router.css';

type Props = {
  catalog: ModelCatalog;
  base: ModelCatalog;
  options: ServiceOptions | null;
  busy: boolean;
  change: (routers: ModelRouter[]) => void;
  publish: (id: string) => void;
};
const sections = ['成员模型', '对外操作', '路由流程', '运行保护', '试算与记录'];
// 独立路由模型拥有自己的成员和可发布配置，与直接使用模型库的全局路由分别维护。
export default function RouterPanel({ catalog, base, options, busy, change, publish }: Props) {
  const routers = catalog.routers || [];
  const [selected, select] = useState(''),
    [tab, setTab] = useState(0),
    [opID, setOpID] = useState('');
  const [testing, test] = useState<ModelProfile>();
  const [member, setMember] = useState<ModelProfile>(),
    [invalid, setInvalid] = useState(''),
    [adding, setAdding] = useState(false);
  const [newOperation, setNewOperation] = useState(false);
  const [newCap, setNewCap] = useState<Capability>('chat');
  const r = routers.find((item) => item.id === selected) ?? routers[0];
  const cfg = r?.draft,
    op = cfg?.operations.find((o) => o.id === opID) ?? cfg?.operations[0];
  const newModes = Array.from(
    new Set(
      (cfg?.members || []).flatMap((m) =>
        Object.values(m.operations || {})
          .filter((o) => o.capability === newCap)
          .flatMap(declaredModes),
      ),
    ),
  );
  const open = (id: string) => {
    select(id);
    setTab(0);
    setOpID('');
  };
  // 新建或复制路由时先得到独立草稿，避免与原路由共享后续修改。
  function create(copy?: ModelRouter) {
    const next = makeRouter(copy ? copy.name.slice(0, 56) + ' 副本' : '新路由 ' + (routers.length + 1));
    if (copy) next.draft = structuredClone(copy.draft);
    change([...routers, next]);
    open(next.id);
  }
  const update = (patch: Partial<ModelRouter>) =>
    change(routers.map((item) => (item === r ? { ...r, ...patch } : item)));
  const edit = (draft: RouterConfig) => update({ draft });
  const updateOp = (patch: Partial<RouterOperation>) =>
    edit({ ...cfg, operations: cfg.operations.map((o) => (o === op ? { ...o, ...patch } : o)) });
  // 新增能力时从当前成员中选取兼容目标，单个成员可以支持多种不同操作。
  const addOp = (o: RouterOperation) => {
    const targets = cfg.members.flatMap((m) => {
      const entry = compatibleEntries(m, o)[0];
      return entry ? [{ member: m.id, operation: entry[0], weight: 1 }] : [];
    });
    if (!o.targets.length) o.targets = o.capability === 'embedding' ? targets.slice(0, 1) : targets;
    edit({ ...cfg, operations: [...cfg.operations, o] });
    setOpID(o.id);
    setTab(1);
  };
  const add = (cap: Capability = op?.capability || 'chat') => {
    const endpoint = base.endpoints.find((e) => e.enabled) ?? base.endpoints[0];
    if (!endpoint) return;
    const protocols = options?.adapters || [];
    const protocol =
      protocols.find((p) => p.id === 'openai.chat_completions' && ['chat', 'vision'].includes(cap)) ??
      protocols.find((p) => p.capabilities.includes(cap));
    setAdding(true);
    setInvalid('');
    setMember(makeMember('成员 ' + (cfg.members.length + 1), endpoint.id, cap, protocol));
  };
  const used = Object.entries(modelRoleDefinitions)
    .filter(([role]) => r && effectiveBinding(base, role as keyof typeof modelRoleDefinitions).router_id === r.id)
    .map(([, value]) => value.name);
  // 分开定位已保存的路由与当前发布版本，使未发布的修改不会混入生效信息。
  const saved = base.routers?.find((v) => v.id === r?.id);
  const released = saved?.versions?.find((v) => v.version === saved.active);
  const memberIssue =
    member &&
    (invalid ||
      (!member.name.trim() ? '请填写成员名称' : operationsIssue(member, base.endpoints, options?.adapters || [])));
  const err = !r
    ? ''
    : !r.name.trim()
      ? '请填写路由名称'
      : !r.enabled
        ? '请先启用路由'
        : !cfg.members.length
          ? '添加第一个成员后即可配置路由'
          : !cfg.operations.length
            ? '请添加对外操作'
            : cfg.operations.find((o) => !o.targets.length)
              ? '有操作未分配成员，请在「对外操作」中选择'
              : cfg.members.map((m) => operationsIssue(m, base.endpoints, options?.adapters || [])).find(Boolean);
  const newButton = (
    <button
      type="button"
      className="button primary"
      disabled={busy || routers.length >= 32}
      onClick={() => create()}
    >
      <Plus size={16} />
      新建路由模型
    </button>
  );
  if (!r)
    return (
      <section className="router-empty">
        <div className="router-mark">
          <GitBranch size={26} />
        </div>
        <h3>创建你的第一个路由模型</h3>
        <p>为不同任务安排首选和备用模型。原有功能模型保持不变。</p>
        {newButton}
      </section>
    );
  return (
    <fieldset disabled={busy} className="router-area" key={r.id}>
      <div className="router-bar">
        <label className="router-switch">
          路由模型
          <select value={r.id} onChange={(e) => open(e.target.value)}>
            {routers.map((v) => (
              <option value={v.id} key={v.id}>
                {v.name || '未命名'}
              </option>
            ))}
          </select>
        </label>
        {newButton}
      </div>
      <div className="router-header">
        <span className="router-mark">
          <GitBranch size={21} />
        </span>
        <div>
          <strong>{r.name || '未命名'}</strong>
          <p>
            {r.active ? '生效版本 v' + r.active : '尚未发布'} · 草稿含 {cfg.members.length} 个成员 /{' '}
            {cfg.operations.length} 个操作
          </p>
        </div>
        <button
          type="button"
          className="button primary"
          disabled={!!err}
          onClick={() => {
            if (!used.length || window.confirm('发布后下列用途将使用新版本，是否继续？ ' + used.join('、')))
              publish(r.id);
          }}
        >
          <Rocket size={15} />
          保存并发布
        </button>
      </div>
      <details className="router-basics" open={(!r.active && !cfg.members.length) || undefined}>
        <summary>名称、版本与管理{used.length ? ' · 已用于' + used.join('、') : ''}</summary>
        <div className="two-columns">
          <label>
            路由名称
            <input maxLength={64} value={r.name} onChange={(e) => update({ name: e.target.value })} />
          </label>
          <label>
            用途说明
            <input
              maxLength={500}
              value={r.description || ''}
              onChange={(e) => update({ description: e.target.value })}
            />
          </label>
        </div>
        <div className="router-bar">
          <label className="catalog-check">
            <input
              type="checkbox"
              checked={r.enabled}
              disabled={!!used.length}
              onChange={(e) => update({ enabled: e.target.checked })}
            />
            启用路由
          </label>
          <button type="button" className="text-button" disabled={routers.length >= 32} onClick={() => create(r)}>
            <Copy size={15} />
            复制为新路由
          </button>
          <button
            type="button"
            className="text-button danger"
            disabled={!!used.length}
            onClick={() => {
              if (window.confirm('移除路由和历史版本？保存后生效。')) {
                change(routers.filter((item) => item !== r));
                open('');
              }
            }}
          >
            <Trash2 size={15} />
            删除路由
          </button>
        </div>
        {!!r.versions?.length && (
          <div className="router-bar">
            <label>
              生效版本
              <select value={r.active} onChange={(e) => update({ active: Number(e.target.value) })}>
                {r.versions.map((v) => (
                  <option key={v.version} value={v.version}>
                    版本 {v.version} · {v.members.length} 个成员
                  </option>
                ))}
              </select>
            </label>
            <button
              type="button"
              className="button secondary"
              onClick={() => {
                const selected = r.versions?.find((v) => v.version === r.active);
                if (selected && window.confirm('使用所选版本替换当前草稿？')) {
                  const { version, ...value } = structuredClone(selected);
                  edit(value);
                }
              }}
            >
              载入为草稿
            </button>
          </div>
        )}
        <p className="hint">
          保留最近 5
          次发布。切换版本后点击「保存路由模型」即可回滚。已绑定的路由需先在功能模型中解除绑定才能停用或删除。
        </p>
      </details>
      <nav className="catalog-nav router-tabs" aria-label="路由配置">
        {sections.map((name, i) => (
          <button key={name} type="button" aria-pressed={tab === i} onClick={() => setTab(i)}>
            {name}
          </button>
        ))}
      </nav>
      {tab === 0 ? (
        <section className="router-part">
          <div className="router-bar">
            <strong>专属成员</strong>
            <button
              type="button"
              className="button secondary"
              onClick={() => add()}
              disabled={!base.endpoints.length || cfg.members.length >= 32}
            >
              <Plus size={15} />
              添加新模型
            </button>
          </div>
          {!cfg.members.length && (
            <p className="hint">直接添加新的模型 ID，或从模型库复制配置。成员仅供本路由使用。</p>
          )}
          {cfg.members.map((m) => (
            <div key={m.id} className="router-member">
              <div>
                <strong>{m.name}</strong>
                <small>
                  {operationModelName(m)} · {base.endpoints.find((e) => e.id === m.endpoint_id)?.name} ·{' '}
                  {m.capabilities.map((k) => capabilityNames[k]).join('、')}
                </small>
              </div>
              <label className="catalog-check">
                <input
                  type="checkbox"
                  checked={m.enabled}
                  onChange={(e) =>
                    edit({
                      ...cfg,
                      members: cfg.members.map((v) => (v === m ? { ...v, enabled: e.target.checked } : v)),
                    })
                  }
                />
                启用
              </label>
              {saved?.enabled &&
                released?.members.some((old) => old.id === m.id && old.enabled) &&
                base.router_member_ids?.[r.id + '/' + m.id] && (
                  <button
                    type="button"
                    className="text-button"
                    onClick={() => {
                      const old = released.members.find((v) => v.id === m.id)!;
                      test({ ...old, id: base.router_member_ids![r.id + '/' + m.id] });
                    }}
                  >
                    测试已发布版
                  </button>
                )}
              <button
                type="button"
                className="text-button"
                onClick={() => {
                  setInvalid('');
                  setAdding(false);
                  setMember(structuredClone(m));
                }}
              >
                <PenLine size={14} />
                编辑
              </button>
              <button
                type="button"
                className="text-button danger"
                onClick={() => {
                  if (window.confirm('移除成员及指向它的规则？原模型库不受影响。')) edit(removeMember(cfg, m.id));
                }}
              >
                移除
              </button>
            </div>
          ))}
          <div className="router-bar">
            <label className="router-switch">
              从模型库复制
              <select
                aria-label="从模型库复制"
                value=""
                disabled={cfg.members.length >= 32}
                onChange={(e) => {
                  const model = base.models.find((m) => m.id === e.target.value);
                  if (model) edit(addMember(cfg, model, op?.id));
                }}
              >
                <option value="">选择一个模型</option>
                {base.models.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </select>
            </label>
            <button type="button" className="text-button" onClick={() => setTab(1)}>
              配置对外操作
              <ArrowRight size={16} />
            </button>
          </div>
        </section>
      ) : (
        <>
          <div className="router-bar">
            <label className="router-switch">
              当前操作
              <select value={op?.id || ''} onChange={(e) => setOpID(e.target.value)}>
                {cfg.operations.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name} · {invocationDefinitions[o.invocation]?.name}
                  </option>
                ))}
              </select>
            </label>
            {tab === 1 && (
              <button
                type="button"
                className="text-button"
                disabled={cfg.operations.length >= 24}
                onClick={() => {
                  setNewCap('chat');
                  setAdding(true);
                  setMember(undefined);
                  setNewOperation(true);
                }}
              >
                <Plus size={15} />
                添加操作
              </button>
            )}
          </div>
          {!op && tab < 4 && (
            <p className="hint">请在「对外操作」添加至少一个操作。新成员可以在编辑器中选择对应的模型类型和能力。</p>
          )}
          {op && tab < 4 && (
            <RouteEditor
              key={op.id}
              tab={tab}
              op={op}
              cfg={cfg}
              endpoints={base.endpoints}
              update={updateOp}
              duplicate={() =>
                addOp({
                  ...structuredClone(op),
                  name: op.name.slice(0, 56) + ' 副本',
                  id: makeRouteOperation(op.capability, op.invocation).id,
                })
              }
              remove={() => {
                if (window.confirm('从草稿移除此操作？')) {
                  edit({ ...cfg, operations: cfg.operations.filter((o) => o !== op) });
                  setOpID('');
                }
              }}
            />
          )}
          {tab === 4 && (
            <>
              {op && <RouterSimulation key={op.id} router={r} op={op} />}
              <RouterLogs id={r.id} />
            </>
          )}
        </>
      )}
      {err && <p className="hint">{err}</p>}
      {testing && (
        <CatalogDialog
          title={'测试成员 · ' + testing.name}
          description={'使用已发布的 v' + saved?.active + ' 配置。仅在点击具体测试时调用供应商，可能产生费用。'}
          busy={false}
          close={() => test(undefined)}
          footer={
            <button type="button" className="button secondary" onClick={() => test(undefined)}>
              关闭测试
            </button>
          }
        >
          <ModelDiagnostics
            protocols={options?.adapters || []}
            model={testing}
            names={capabilityNames}
            endpoints={base.endpoints}
            disabled={busy}
          />
        </CatalogDialog>
      )}
      {member && (
        <CatalogDialog
          title={adding ? '添加新模型' : '编辑成员'}
          description="使用已保存的服务连接，密钥仍由「服务与密钥」管理。"
          busy={busy}
          close={() => setMember(undefined)}
          footer={
            <div className="router-bar">
              {memberIssue && <span className="form-error">{memberIssue}</span>}
              <button className="button secondary" type="button" onClick={() => setMember(undefined)}>
                取消
              </button>
              <button
                type="button"
                className="button primary"
                disabled={!!memberIssue}
                onClick={() => {
                  const m = {
                    ...member,
                    endpoint_id: Object.values(member.operations || {})[0]?.connection_ref || member.endpoint_id,
                  };
                  edit(
                    adding
                      ? addMember(cfg, m, op?.id)
                      : { ...cfg, members: cfg.members.map((v) => (v.id === m.id ? m : v)) },
                  );
                  setMember(undefined);
                }}
              >
                <Check size={15} />
                {adding ? '加入路由' : '应用修改'}
              </button>
            </div>
          }
        >
          <fieldset className="profile-fields">
            {adding && (
              <label>
                新成员能力模板
                <select
                  value={Object.values(member.operations || {})[0]?.capability}
                  onChange={(e) => {
                    if (window.confirm('切换模板会重置本次尚未加入的成员参数，继续吗？'))
                      add(e.target.value as Capability);
                  }}
                >
                  {Object.entries(capabilityNames).map(([key, name]) => (
                    <option key={key} value={key}>
                      {name}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <label>
              成员名称
              <input
                data-dialog-autofocus
                maxLength={64}
                value={member.name}
                onChange={(e) => setMember({ ...member, name: e.target.value })}
              />
            </label>
            <ModelOperationsEditor
              key={member.id}
              model={member}
              endpoints={base.endpoints}
              options={options}
              names={capabilityNames}
              invalid={setInvalid}
              changed={(patch) => setMember({ ...member, ...patch })}
            />
          </fieldset>
        </CatalogDialog>
      )}
      {newOperation && (
        <CatalogDialog
          compact
          title="添加对外操作"
          description="从成员已经支持的调用方式中选择。每个操作独立设置策略。"
          busy={busy}
          close={() => setNewOperation(false)}
          footer={
            <button type="button" className="button secondary" onClick={() => setNewOperation(false)}>
              取消
            </button>
          }
        >
          <label>
            能力
            <select value={newCap} onChange={(e) => setNewCap(e.target.value as Capability)}>
              {Object.entries(capabilityNames).map(([cap, name]) => (
                <option value={cap} key={cap}>
                  {name}
                </option>
              ))}
            </select>
          </label>
          <div className="router-bar">
            {newModes.length ? (
              newModes.map((mode) => (
                <button
                  key={mode}
                  type="button"
                  className="button secondary"
                  onClick={() => {
                    addOp(makeRouteOperation(newCap, mode));
                    setNewOperation(false);
                  }}
                >
                  {invocationDefinitions[mode].name}
                  <ArrowRight size={14} />
                </button>
              ))
            ) : (
              <p>请先添加支持该能力的成员。</p>
            )}
          </div>
        </CatalogDialog>
      )}
    </fieldset>
  );
}
