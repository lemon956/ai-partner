import type { ModelBinding, ModelCatalog, ModelRole, ProtocolDefinition } from './api';
import { modelRoleDefinitions, modelRoleOrder, invocationDefinitions } from '../../shared/model-framework.ts';
import {
  routerChoices,
  bindModel,
  bindingInvocationChoices,
  bindingOperation,
  effectiveBinding,
  selectedBindingChoice,
  type RoleInvocationRules,
} from '../../shared/model-invocations.ts';
import { purposeGroups, routingMode, routingStrategies, withMode } from './global-routing';
import InvocationSelect from './InvocationSelect';

// 功能模型页按用途分组。每项选择同时指定模型和能够满足该用途的具体调用操作。
export default function PurposeBindings({
  catalog,
  bindings,
  protocols,
  rules,
  group,
  groupChanged,
  changed,
  busy,
}: {
  catalog: ModelCatalog;
  bindings: ModelCatalog['bindings'];
  protocols: ProtocolDefinition[];
  rules?: RoleInvocationRules;
  group: string;
  groupChanged: (group: string) => void;
  changed: (role: ModelRole, binding: ModelBinding) => void;
  busy: boolean;
}) {
  const global = !!catalog.global_routing?.enabled;
  return (
    <>
      <nav className="catalog-nav" aria-label="用途类别">
        {[
          ['chat', '日常聊天'],
          ['voice', '语音与音频'],
          ['memory', '记忆'],
          ['helpers', '辅助任务'],
        ].map(([id, label]) => (
          <button key={id} type="button" aria-pressed={group === id} onClick={() => groupChanged(id)}>
            {label}
          </button>
        ))}
      </nav>
      <p className="hint">
        {global
          ? '全局路由已开启。固定使用仅调用选中的模型，首选后降级允许切换到同能力候选。'
          : '全局路由已关闭，使用手动设置。可在「模型路由」开启。'}
      </p>
      <div className="catalog-bindings">
        {modelRoleOrder
          .filter((role) => (purposeGroups[group] || []).includes(role))
          .map((role) => {
            const definition = modelRoleDefinitions[role],
              binding = bindings[role] ?? { model_id: '' };
            const order = catalog.global_routing?.orders?.[role],
              mode = routingMode(role, binding),
              auto = global && mode === 'auto',
              showSelector = mode !== 'off';
            const models = catalog.models.filter(
              (m) =>
                m.enabled &&
                (m.operations
                  ? Object.values(m.operations).some(
                      (op) =>
                        op.capability === definition.capability &&
                        catalog.endpoints.some((e) => e.id === (op.connection_ref || m.endpoint_id) && e.enabled),
                    )
                  : m.capabilities.includes(definition.capability) &&
                    catalog.endpoints.some((e) => e.id === m.endpoint_id && e.enabled)),
            );
            const chosen = catalog.models.find((m) => m.id === binding.model_id),
              missing = binding.model_id && !models.some((m) => m.id === binding.model_id);
            const selected = chosen && bindingOperation(chosen, role, binding),
              operation = selected?.[1],
              protocol = protocols.find((p) => p.id === operation?.protocol_adapter),
              endpoint = catalog.endpoints.find((e) => e.id === (operation?.connection_ref || chosen?.endpoint_id));
            const temperature = protocol?.fields?.find((f) => f.path === 'parameters.generation.temperature'),
              tokens = protocol?.fields?.find((f) => f.path === 'parameters.generation.max_output_tokens');
            const fallbackRole = role === 'tools' ? 'chat' : role === 'summary' ? 'memory' : undefined;
            const routes = routerChoices(catalog, role, rules);
            const route = routes.find((r) => r.router.id === binding.router_id && r.operation.id === binding.operation);
            const inherited =
              fallbackRole && !binding.model_id && !binding.router_id
                ? effectiveBinding({ ...catalog, bindings }, role)
                : undefined;
            const inheritedModel = inherited && catalog.models.find((m) => m.id === inherited.model_id),
              inheritedOperation = inheritedModel && inherited && bindingOperation(inheritedModel, role, inherited);
            return (
              <fieldset id={'binding-' + role} tabIndex={-1} className="profile-fields" key={role} disabled={busy}>
                <legend>{definition.name}</legend>
                <p className="hint">{definition.description}</p>
                {(global || mode !== 'auto') && role !== 'embedding' && (
                  <label>
                    调度方式
                    <select value={mode} onChange={(e) => changed(role, withMode(binding, e.target.value))}>
                      <option value="auto">{global ? '跟随全局' : '手动选择'}</option>
                      <option value="fixed">固定使用</option>
                      {(global || mode === 'prefer') && <option value="prefer">首选模型，失败后降级</option>}
                      {!['chat', 'memory'].includes(role) && <option value="off">停用</option>}
                    </select>
                  </label>
                )}
                {global && role === 'embedding' && <p className="hint">为保持向量空间一致，向量化始终使用固定模型。</p>}
                {global && order && (auto || mode === 'prefer') && (
                  <p className="hint">
                    已在「模型路由」指定{auto ? '' : '备用'}顺序，自动评分和条件规则暂停。
                    {[
                      ...(mode === 'prefer' ? [binding.model_id] : []),
                      ...order.filter((id) => mode !== 'prefer' || id !== binding.model_id),
                    ]
                      .map((id) => catalog.models.find((m) => m.id === id)?.name || id)
                      .join(' → ')}
                  </p>
                )}
                {global && !order && (mode === 'auto' || mode === 'prefer') && (
                  <label>
                    {auto ? '用途策略' : '降级策略'}
                    <select
                      value={binding.strategy || ''}
                      onChange={(e) => changed(role, { ...binding, strategy: e.target.value || undefined })}
                    >
                      <option value="">
                        沿用全局 · {routingStrategies[catalog.global_routing?.strategy || 'balanced']?.[0]}
                      </option>
                      {Object.entries(routingStrategies)
                        .filter(
                          ([id]) =>
                            id !== 'privacy' && (id !== 'custom' || catalog.global_routing?.weights?.length === 4),
                        )
                        .map(([id, [name]]) => (
                          <option value={id} key={id}>
                            {name}
                          </option>
                        ))}
                    </select>
                  </label>
                )}
                {showSelector && (
                  <details open={!auto} key={String(auto)} className="routing-manual">
                    {auto ? (
                      <summary>原手动设置 · {chosen?.name || '未指定'}{chosen?.enabled===false?'（已暂停）':''}</summary>
                    ) : (
                      <summary>模型与调用方式</summary>
                    )}
                    <label>
                      {auto
                        ? order
                          ? '关闭全局后使用'
                          : '同分首选 / 关闭全局后使用'
                        : mode === 'prefer'
                          ? '首选模型'
                          : '使用模型'}
                      <select
                        value={route?.value ?? (binding.router_id ? 'unavailable:route' : binding.model_id)}
                        onChange={(e) => {
                          if (!global && !e.target.value) {
                            changed(
                              role,
                              bindModel(
                                role,
                                undefined,
                                { ...binding, mode: undefined, strategy: undefined },
                                catalog.endpoints,
                                protocols,
                                rules,
                              ),
                            );
                            return;
                          }
                          const selected = routes.find((v) => v.value === e.target.value);
                          changed(
                            role,
                            selected
                              ? {
                                  ...binding,
                                  model_id: '',
                                  router_id: selected.router.id,
                                  operation: selected.operation.id,
                                  invocation: selected.operation.invocation,
                                }
                              : bindModel(
                                  role,
                                  catalog.models.find((m) => m.id === e.target.value),
                                  binding,
                                  catalog.endpoints,
                                  protocols,
                                  rules,
                                ),
                          );
                        }}
                      >
                        <option value="">
                          {role === 'summary'
                            ? '跟随记忆提取模型'
                            : role === 'tools'
                              ? '跟随日常对话模型'
                              : role === 'chat' || role === 'memory'
                                ? '请选择模型'
                                : '暂不启用'}
                        </option>
                        {missing && (
                          <option value={binding.model_id} disabled>
                            {chosen?.enabled===false?chosen.name+'（已暂停）':'当前模型不可用，请替换'}
                          </option>
                        )}
                        {binding.router_id && !route && (
                          <option disabled value="unavailable:route">
                            路由操作不可用
                          </option>
                        )}
                        {!auto && mode !== 'prefer' && !!routes.length && (
                          <optgroup label="旧版绑定">
                            {routes.map((v) => (
                              <option key={v.value} value={v.value}>
                                {v.router.name} · {v.operation.name}
                              </option>
                            ))}
                          </optgroup>
                        )}
                        <optgroup label="模型库">
                          {models.map((m) => (
                            <option key={m.id} value={m.id}>
                              {m.name}
                            </option>
                          ))}
                        </optgroup>
                      </select>
                    </label>
                    {route && (
                      <p className="catalog-binding-detail">
                        路由版本 {route.router.active} · {invocationDefinitions[route.operation.invocation].name} ·{' '}
                        {route.operation.targets.length} 个成员
                      </p>
                    )}
                    {inherited?.router_id && (
                      <p className="catalog-binding-detail">
                        跟随{modelRoleDefinitions[fallbackRole!].name} ·{' '}
                        {catalog.routers?.find((r) => r.id === inherited.router_id)?.name}
                      </p>
                    )}
                    {chosen?.enabled===false && <p className="hint">{global && (auto||mode==='prefer')?'调度时跳过此模型。':'在模型库中启用即可恢复此绑定。'}</p>}
                    {chosen?.enabled && (
                      <InvocationSelect
                        label="调用方式"
                        value={selectedBindingChoice(role, chosen, binding)}
                        choices={bindingInvocationChoices(role, chosen, catalog.endpoints, protocols, rules)}
                        disabled={busy}
                        changed={(choice) => {
                          if (!choice.reason)
                            changed(role, { ...binding, operation: choice.operation, invocation: choice.mode });
                        }}
                      />
                    )}
                    {chosen && (
                      <p className="catalog-binding-detail">
                        {operation?.parameters.model_id ||
                          operation?.parameters.resource_id ||
                          chosen.model ||
                          '尚未填写模型或资源 ID'}
                        <br />
                        {endpoint?.name} · {protocol?.name || operation?.protocol_adapter || '兼容旧配置'}
                      </p>
                    )}
                    {inheritedModel && (
                      <p className="catalog-binding-detail">
                        跟随{modelRoleDefinitions[fallbackRole!].name}：{inheritedModel.name}
                        {inheritedOperation
                          ? ` · ${invocationDefinitions[inherited?.invocation ?? inheritedOperation[1].invocation]?.name || inherited?.invocation || inheritedOperation[1].invocation}`
                          : ''}
                      </p>
                    )}
                  </details>
                )}
                {showSelector && definition.capability === 'chat' && (
                  <details className="advanced-fields">
                    <summary>用途参数（可选）</summary>
                    <div className="two-columns">
                      <label>
                        用途温度（留空使用默认）
                        <input
                          type="number"
                          min={temperature?.min}
                          max={temperature?.max}
                          step={temperature?.step || 0.1}
                          value={binding.temperature ?? ''}
                          onChange={(e) =>
                            changed(role, {
                              ...binding,
                              temperature: e.target.value === '' ? undefined : Number(e.target.value),
                            })
                          }
                        />
                      </label>
                      <label>
                        用途输出上限
                        <input
                          type="number"
                          min={tokens?.min}
                          max={tokens?.max}
                          value={binding.max_output_tokens ?? ''}
                          onChange={(e) =>
                            changed(role, {
                              ...binding,
                              max_output_tokens: e.target.value === '' ? undefined : Number(e.target.value),
                            })
                          }
                        />
                      </label>
                    </div>
                  </details>
                )}
              </fieldset>
            );
          })}
      </div>
    </>
  );
}
