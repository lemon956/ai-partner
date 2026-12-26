import { useState } from 'react';
import { ArrowDown, ArrowUp, ArrowRight, ChevronDown, X } from 'lucide-react';
import { modelRoleDefinitions } from '../../shared/model-framework.ts';
import type { GlobalRouting, ModelCatalog, ModelRole } from './api';
import { libraryChoices, modeLabels, replacePosition, routingMode, routingStrategies } from './global-routing';
import { move } from './router-config';

export type RouteOverview = {
  mode: string;
  strategy?: string;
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
  openModels: () => void;
};

// 将固定首选和后续备用项按实际降级顺序展示，区分已保存设置和当前运行状态。
export default function PurposeOrder({ base, g, role, row, saveOrder, openBinding, openModels }: Props) {
  const [expanded, setExpanded] = useState(false);
  const binding = base.bindings[role] || { model_id: '' };
  const mode = routingMode(role, binding);
  const fixed = mode === 'fixed' || mode === 'off';
  const pinned = mode === 'prefer' ? binding.model_id : '';
  const custom = g.orders?.[role];
  const models = libraryChoices(base, g, role);
  const name = (id: string) => base.models.find((m) => m.id === id)?.name || id;
  const label = (id: string) => {
    const m = base.models.find((m) => m.id === id);
    return m && base.models.some((other) => other.id !== id && other.name === m.name) ? m.name + ' · ' + id : name(id);
  };
  // 模型临时冷却时保留原排序，恢复后仍可以回到用户指定的位置。
  // Keep the saved order intact even when one model is cooling down.
  const ids = (custom || row?.order || []).filter((id) => id !== pinned);
  const remaining = models.filter((m) => m.id !== pinned && !ids.includes(m.id));
  const limit = row?.limit ?? (g.retry?.length ? g.attempts || 2 : 1);
  const autoStrategy = binding.strategy || g.strategy || 'balanced';
  const title = modelRoleDefinitions[role].name;
  const showLimit = !!row && row.order.length > limit;
  const active = row?.order.slice(0, limit) || [];
  const legacy = base.routers?.find((r) => r.id === binding.router_id);
  const priority = (i: number) => (i === 0 ? '首选' : '备用 ' + i);
  const setOrder = (next: string[]) => saveOrder(pinned ? [pinned, ...next] : next);
  const position = (id: string) => row?.order.indexOf(id) ?? -1;
  const status = (id: string) => {
    if (!row) return '';
    if (position(id) < 0) return '当前跳过';
    return position(id) >= limit ? '仅候选' : '';
  };
  return (
    <details data-purpose={role} onToggle={(e) => setExpanded(e.currentTarget.open)}>
      <summary>
        <span className="order-purpose">
          {title}
          <small>
            {fixed
              ? modeLabels[mode]
              : custom
                ? pinned
                  ? '指定备用顺序'
                  : '指定顺序'
                : pinned
                  ? '首选后降级'
                  : routingStrategies[autoStrategy]?.[0]}
          </small>
        </span>
        <span className="order-line">
          {active.length ? (
            active.map((id, i) => (
              <span className="order-stop" key={id}>
                {i > 0 && <ArrowRight size={14} aria-hidden />}
                <span>
                  <small>{fixed ? '固定' : priority(i)}</small>
                  {legacy?.name || (fixed ? row?.candidates[i] : label(id))}
                </span>
              </span>
            ))
          ) : (
            <small>
              {mode === 'off' ? '已停用' : !row ? '等待检查' : !models.length ? '暂无匹配模型' : '当前无可用模型'}
            </small>
          )}
          {showLimit && <small>另有 {row.order.length - limit} 个候选</small>}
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
              <div className="router-bar">
                <strong>{custom ? '按指定顺序调用' : '自动排序'}</strong>
                {custom ? (
                  <button type="button" className="text-button" onClick={() => saveOrder()}>
                    恢复自动排序
                  </button>
                ) : (
                  (ids.length > 0 || !!pinned) && (
                    <button type="button" className="text-button" onClick={() => setOrder(ids)}>
                      使用当前顺序
                    </button>
                  )
                )}
              </div>
              <small>
                {custom
                  ? '只使用下列模型，跳过自动评分和条件规则。不可用时按序跳过。'
                  : '直接修改即锁定下列顺序。自动模式会按输入、规则和可用状态调整。'}
              </small>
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
                          {label(id)}{base.models.some(m=>m.id===id&&!m.enabled)?'（已暂停）':'（不可用）'}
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
                        disabled={ids.length === 1 && !pinned}
                        onClick={() => setOrder(ids.filter((m) => m !== id))}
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
              {!models.length && <small>模型库中没有匹配的可用模型。请检查能力、调用方式和服务范围。</small>}
              {!showLimit && active.length === 1 && <small>当前只有一个可用模型，没有可自动切换的备用模型。</small>}
              {showLimit && (
                <small>
                  {limit === 1 ? '此配置仅尝试一次。' : '含首选最多尝试 ' + limit + ' 次。'}
                  其余模型仅在前面的模型被跳过时递补。
                </small>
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
              {fixed ? '修改功能模型' : pinned ? '修改首选绑定' : '设置局部覆盖'}
              <ArrowRight size={14} />
            </button>
            <button type="button" className="text-button" onClick={openModels}>
              管理模型库
              <ArrowRight size={14} />
            </button>
          </div>
        </div>
      )}
    </details>
  );
}
