import { useState } from 'react';
import { ArrowDown, ArrowUp, ArrowRight, ChevronDown, X } from 'lucide-react';
import { effectiveBinding } from '../../shared/model-invocations.ts';
import { modelRoleDefinitions } from '../../shared/model-framework.ts';
import type { GlobalRouting, ModelCatalog, ModelRole } from './api';
import { libraryChoices, modeLabels, replacePosition, routingMode } from './global-routing';
import { move } from './router-config';
import ModelAdvice from './ModelAdvice';

export type RouteOverview = {
  mode: string;
  matches?: string[];
  default_id?: string;
  candidates: string[];
  order: string[];
  limit: number;
  skips?: string[];
};

type Props = {
  base: ModelCatalog;
  g: GlobalRouting;
  role: ModelRole;
  row?: RouteOverview;
  saveOrder: (order?: string[]) => void;
  openBinding: () => void;
};

// 将固定首选和后续备用项按实际降级顺序展示，区分已保存设置和当前运行状态。
export default function PurposeOrder({ base, g, role, row, saveOrder, openBinding }: Props) {
  const [expanded, setExpanded] = useState(false);
  const binding = base.bindings[role] || { model_id: '' };
  const mode = routingMode(role, binding);
  const fixed = mode === 'fixed' || mode === 'off';
  const pinned = mode === 'prefer' ? binding.model_id : '';
  const custom = g.orders?.[role];
  const models = libraryChoices(base, g, role, row?.matches);
  const name = (id: string) => base.models.find((m) => m.id === id)?.name || id;
  const label = (id: string) => {
    const m = base.models.find((m) => m.id === id);
    return m && base.models.some((other) => other.id !== id && other.name === m.name) ? m.name + ' · ' + id : name(id);
  };
  // 只用绑定和已保存的顺序作为编辑源。运行时排除、冷却、密钥缺失都不能改写用户的列表。
  const fallback = row?.default_id || effectiveBinding(base, role).model_id;
  const inherited = role === 'information' && !custom && !binding.model_id && !binding.router_id && !g.rules?.some((r) => r.role === role && !r.disabled);
  const configured = custom ?? (inherited ? g.orders?.memory : undefined) ?? (fallback ? [fallback] : []);
  const ids = configured.filter((id) => id !== pinned);
  const remaining = models.filter((m) => m.id !== pinned && !ids.includes(m.id));
  const title = modelRoleDefinitions[role].name;
  const legacy = base.routers?.find((r) => r.id === binding.router_id);
  const hasRules = !custom && g.rules?.some((r) => r.role === role && !r.disabled);
  const selected = fixed ? (fallback ? [fallback] : []) : pinned ? [pinned, ...ids] : ids;
  const priority = (i: number) => (i === 0 ? '首选' : '备用 ' + i);
  const setOrder = (next: string[]) => saveOrder(pinned ? [pinned, ...next] : next);
  const status = (id: string) => {
    if (base.models.some((m) => m.id === id && !m.enabled)) return '已暂停';
    if (!models.some((m) => m.id === id)) return '不可用';
    const skipped = row?.skips?.some((s) => s.startsWith(name(id) + ' · '));
    return skipped && !hasRules && !row?.order.includes(id) ? '当前跳过' : '';
  };
  const empty = !models.length && !legacy;
  if (empty && !custom && mode !== 'off' && !fallback) return (
    <div className="order-empty" data-purpose={role}>
      <span className="order-purpose">{title}<ModelAdvice role={role} /></span>
      <span>暂无匹配模型</span>
    </div>
  );
  return (
    <details data-purpose={role} onToggle={(e) => setExpanded(e.currentTarget.open)}>
      <summary>
        <span className="order-purpose">
          {title}<ModelAdvice role={role} />
          {inherited ? <small>跟随长期记忆模型</small> : fixed || pinned || hasRules ? <small>{fixed ? modeLabels[mode] : pinned ? '功能模型指定首选' : '已配置规则'}</small> : null}
        </span>
        <span className="order-line">
          {empty ? <small>暂无匹配模型</small> : mode === 'off' ? <small>已停用</small> :
            legacy ? <span>{legacy.name}</span> : selected.length ? (
              selected.map((id, i) => (
                <span className="order-stop" key={id}>
                  {i > 0 && <ArrowRight size={14} aria-hidden />}
                  <span>
                    <small>{fixed ? '固定' : priority(i)}{status(id) && ' · ' + status(id)}</small>
                    {label(id)}
                  </span>
                </span>
              ))
            ) : <small>请选择首选模型</small>}
        </span>
        <span className="order-open">
          {fixed ? '设置' : '编辑'}
          <ChevronDown size={16} />
        </span>
      </summary>
      {expanded && (
        <div className="order-editor">
          {fixed ? (
            <small>
              {role === 'embedding'
                ? '为保持向量空间一致，记忆向量化只使用一个固定模型。'
                : legacy
                  ? '此用途沿用旧版绑定，可切换到跟随全局。'
                  : mode === 'off'
                    ? '该用途已停用。'
                    : '此用途已固定模型，跳过全局调度和降级。'}
            </small>
          ) : (
            <>
              {custom && (
                <div className="router-bar">
                  <strong>按以下顺序调用</strong>
                  <button type="button" className="text-button" onClick={() => saveOrder()}>
                    沿用功能模型
                  </button>
                </div>
              )}
              {hasRules && <small>为该场景指定顺序后，将暂停条件和语义规则。</small>}
              {pinned && (
                <div className="order-pin">
                  <strong>首选</strong>
                  <span>
                    {label(pinned)} · 功能模型指定 {status(pinned)}
                  </span>
                </div>
              )}
              {ids.map((id, i) => {
                const text = priority(i + Number(!!pinned));
                return (
                  <div className="order-entry" key={id}>
                    <span>
                      {text}
                      {status(id) && <small>{status(id)}</small>}
                    </span>
                    <select
                      aria-label={title + ' ' + text}
                      value={id}
                      onChange={(e) => setOrder(replacePosition(ids, i, e.target.value))}
                    >
                      {!models.some((m) => m.id === id) && (
                        <option value={id} disabled>
                          {label(id)}{status(id) === '已暂停' ? '（已暂停）' : '（不可用）'}
                        </option>
                      )}
                      {models
                        .filter((m) => m.id !== pinned)
                        .map((m) => (
                          <option value={m.id} key={m.id}>
                            {label(m.id)}
                          </option>
                        ))}
                    </select>
                    <div>
                      <button
                        type="button"
                        aria-label={'上移 ' + label(id)}
                        disabled={!i}
                        onClick={() => setOrder(move(ids, i, i - 1))}
                      >
                        <ArrowUp size={16} />
                      </button>
                      <button
                        type="button"
                        aria-label={'下移 ' + label(id)}
                        disabled={i === ids.length - 1}
                        onClick={() => setOrder(move(ids, i, i + 1))}
                      >
                        <ArrowDown size={16} />
                      </button>
                      <button
                        type="button"
                        aria-label={'移除 ' + label(id)}
                        disabled={ids.length === 1 && !pinned && !custom}
                        onClick={() =>
                          ids.length === 1 && !pinned ? saveOrder() : setOrder(ids.filter((m) => m !== id))
                        }
                      >
                        <X size={16} />
                      </button>
                    </div>
                  </div>
                );
              })}
              {remaining.length > 0 && (
                <select
                  aria-label={title + ' 从模型库添加'}
                  value=""
                  onChange={(e) => setOrder([...ids, e.target.value])}
                >
                  <option value="" disabled>
                    {ids.length || pinned ? '＋ 从模型库添加备用模型' : '从模型库选择首选模型'}
                  </option>
                  {remaining.map((m) => (
                    <option key={m.id} value={m.id}>
                      {label(m.id)}
                    </option>
                  ))}
                </select>
              )}
              {selected.length > 1 && row?.limit === 1 && row.order.length > 1 && (
                <small>此场景只发起一次请求。首选不可用时，后面的模型可在发送前递补。</small>
              )}
            </>
          )}
          {row?.skips?.map((s, i) => (
            <small key={i}>{s}</small>
          ))}
          {fixed && custom && (
            <button type="button" className="text-button" onClick={() => saveOrder()}>
              清除暂未使用的指定顺序
            </button>
          )}
          <div className="router-bar">
            <button type="button" className="text-button" onClick={openBinding}>
              {fixed ? '修改功能模型' : pinned ? '修改首选绑定' : '功能模型设置'}
              <ArrowRight size={14} />
            </button>
          </div>
        </div>
      )}
    </details>
  );
}
