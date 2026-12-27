import { test } from 'node:test';
import assert from 'node:assert/strict';
import { makeRouter, makeMember, addMember, removeMember, makeRouteOperation } from '../src/router-config.ts';
import { projectCatalog, rebaseCatalog } from '../src/catalog-draft.ts';
import { effectiveBinding, routerChoices, catalogBindingsIssue, bindModel } from '../../shared/model-invocations.ts';
import type { ModelCatalog } from '../../shared/contracts.ts';

function sample() {
  const route = makeRouter('知栖');
  const m = makeMember('轻聊', 'saved', 'chat');
  m.operations!.chat.invocation = 'server_stream';
  const other = makeMember('分析', 'saved', 'chat');
  other.operations!.chat.invocation = 'server_stream';
  route.draft = addMember(route.draft, m, route.draft.operations[0].id);
  route.draft = addMember(route.draft, other, route.draft.operations[0].id);
  return {
    route,
    source: m,
    cat: { revision: 1, endpoints: [], models: [], routers: [route], bindings: {} } as ModelCatalog,
  };
}
// 路由成员复制后可以独立编辑，不能反向修改模型库记录或自动加入所有能力。
test('private members are deep copies and only selected operations are changed', () => {
  const { route, source, cat } = sample();
  assert.equal(cat.models.length, 0);
  assert.equal(route.draft.operations[0].targets.length, 2);
  assert.notEqual(route.draft.members[0].id, source.id);
  route.draft.members[0].operations!.chat.invocation = 'request_response';
  assert.equal(source.operations!.chat.invocation, 'server_stream');
  const key = route.draft.members[1].id;
  route.draft.operations[0].rules = [{ member: key, contains: '分析' }];
  route.draft.operations[0].classifier = key + '.chat';
  const next = removeMember(route.draft, key);
  assert.deepEqual(next.operations[0].rules, []);
  assert.equal(next.operations[0].targets.length, 1);
  assert.equal(next.operations[0].classifier, undefined);
});
test('only compatible published operations appear and follow bindings apply consistently', () => {
  const { route, cat } = sample();
  assert.equal(routerChoices(cat, 'chat').length, 0);
  const op = route.draft.operations[0];
  route.versions = [{ ...structuredClone(route.draft), version: 1 }];
  route.active = 1;
  op.name = '本地修改';
  assert.equal(routerChoices(cat, 'chat')[0].operation.name, '对话回复');
  assert.equal(routerChoices(cat, 'vision').length, 0);
  cat.bindings.chat = { model_id: '', router_id: route.id, operation: op.id, invocation: 'server_stream' };
  assert.equal(effectiveBinding(cat, 'tools').router_id, route.id);
  assert.equal(catalogBindingsIssue(cat, []), '');
  route.versions[0].operations[0].purposes = ['chat'];
  assert.match(catalogBindingsIssue(cat, []), /跟随/);
  assert.equal(bindModel('chat', undefined, cat.bindings.chat, [], []).router_id, undefined);
  route.enabled = false;
  assert.equal(routerChoices(cat, 'chat').length, 0);
});
test('saving router page preserves ordinary model edits as local drafts', () => {
  const { cat, source } = sample();
  const draft = structuredClone(cat);
  draft.models.push(source);
  draft.routers![0].name = '新名';
  const saved = projectCatalog(cat, draft, 'routers');
  assert.equal(saved.models.length, 0);
  assert.equal(saved.routers![0].name, '新名');
  assert.deepEqual(projectCatalog(cat, draft, 'models').routers, cat.routers);
  assert.deepEqual(rebaseCatalog(saved, draft, {...saved, revision:cat.revision+1}).draft.models, draft.models);
});
test('first non-stream member selects the compatible contract, never doubles the embedding space', () => {
  const { draft } = makeRouter('向量');
  const m = makeMember('向量', 'endpoint', 'embedding');
  const cfg = addMember(draft, m, draft.operations[0].id);
  assert.equal(cfg.operations[0].capability, 'embedding');
  const next = addMember(cfg, m, cfg.operations[0].id);
  assert.equal(next.operations[0].targets.length, 1);
  assert.equal(makeRouteOperation('video', 'async_poll').attempts, 1);
});

import { defaultRouting, withMode, routingMode } from '../src/global-routing.ts';
test('global policy saves independently and retains the original manual binding', () => {
  const { cat } = sample();
  const draft = structuredClone(cat);
  draft.global_routing = { ...defaultRouting, enabled: true };
  draft.bindings.chat = { model_id: 'chat-1', mode: 'prefer' };
  const saved = projectCatalog(cat, draft, 'routers');
  assert.equal(saved.global_routing?.enabled, true);
  assert.deepEqual(saved.bindings, cat.bindings);
  assert.equal(projectCatalog(cat, draft, 'bindings').global_routing, undefined);
  assert.equal(cat.global_routing, undefined);
  assert.equal(withMode(draft.bindings.chat, 'auto').model_id, 'chat-1');
  assert.equal(routingMode('embedding', { model_id: 'fixed' }), 'fixed');
  assert.equal(routingMode('chat', { router_id: 'local', model_id: '' }), 'fixed');
  assert.equal(withMode({ router_id: 'local', model_id: '', operation: 'old' }, 'auto').router_id, undefined);
  assert.equal(withMode({ model_id: 'chat-1' }, 'off').model_id, '');
});
test('disabled roles do not inherit chat and local overrides need a target', () => {
  const { cat } = sample();
  cat.bindings.chat = { model_id: 'parent' };
  cat.bindings.tools = { mode: 'off', model_id: '' };
  assert.equal(effectiveBinding(cat, 'tools').model_id, '');
  cat.bindings.chat = { mode: 'prefer', model_id: '' };
  assert.match(catalogBindingsIssue(cat, []), /需要选择模型/);
});

import { classifierChoices, libraryChoices, orderFor, orderPolicy, replacePosition } from '../src/global-routing.ts';

test('editing call order removes legacy scoring and attempt limits without widening access', () => {
  const scope = { allowed: ['saved'], excluded: ['blocked'] };
  const saved = orderPolicy({ enabled: true, strategy: 'balanced', weights: [0, 0, 100, 0], attempts: 2, ...scope });
  assert.deepEqual(saved, { ...defaultRouting, enabled: true, ...scope });
  assert.equal(orderPolicy({ ...saved, strategy: 'privacy' }).strategy, 'privacy');
});

test('the preview can narrow model choices to an empty set and cannot enable a paused model', () => {
  const { cat } = sample();
  const first = makeMember('首选', 'saved', 'chat');
  const paused = { ...makeMember('暂停', 'saved', 'chat'), enabled: false };
  cat.models = [first, paused];
  cat.endpoints = [{ id: 'saved', enabled: true } as ModelCatalog['endpoints'][number]];
  assert.deepEqual(libraryChoices(cat, defaultRouting, 'chat'), [first]);
  assert.deepEqual(libraryChoices(cat, defaultRouting, 'chat', []), []);
  assert.deepEqual(libraryChoices(cat, defaultRouting, 'chat', [first.id, paused.id]), [first]);
});

test('route order is an isolated list of model library IDs and can return to the purpose binding', () => {
  const { cat } = sample();
  cat.models = [makeMember('模型一', 'saved', 'chat'), makeMember('模型二', 'saved', 'chat')];
  const [a, b] = cat.models.map((m) => m.id);
  const draft = structuredClone(cat);
  const ids = [a, b];
  draft.global_routing = { enabled: true, orders: orderFor(defaultRouting, 'chat', replacePosition(ids, 0, b)) };
  draft.global_routing.orders = orderFor(draft.global_routing, 'memory', [a]);
  draft.models[0].name = '尚未保存';
  const saved = projectCatalog(cat, draft, 'routers');
  assert.deepEqual(saved.models, cat.models);
  assert.deepEqual(saved.global_routing?.orders, { chat: [b, a], memory: [a] });
  assert.deepEqual(ids, [a, b]);
  assert.deepEqual(orderFor(saved.global_routing!, 'chat'), { memory: [a] });
  assert.equal(orderFor({ enabled: true, orders: { chat: [a] } }, 'chat'), undefined);
  assert.equal(rebaseCatalog(saved, draft, {...saved, revision:cat.revision+1}).draft.models[0].name, '尚未保存');
});

test('classifier choices require a complete text or vector response from a permitted and enabled service', () => {
  const { cat } = sample();
  cat.endpoints = [
    { id: 'saved', name: '服务甲', enabled: true },
    { id: 'off', enabled: false, name: '已停用' },
  ] as ModelCatalog['endpoints'];
  const chat = makeMember('文本分类', 'saved', 'chat'),
    embed = makeMember('向量', 'saved', 'embedding');
  const stream = makeMember('流式', 'saved', 'chat'),
    disabled = makeMember('停用', 'off', 'chat');
  chat.operations!.chat.invocation = 'request_response';
  chat.operations!.chat.parameters.model_id = 'vendor-model';
  embed.operations!.embedding.invocation = 'request_response';
  stream.operations!.chat.invocation = 'server_stream';
  disabled.operations!.chat.invocation = 'request_response';
  cat.models = [chat, embed, stream, disabled, makeMember('图片', 'saved', 'image')];
  const options = classifierChoices(cat, defaultRouting);
  assert.deepEqual(
    options.map((o) => o.id),
    [chat.id + '.chat', embed.id + '.embedding'],
  );
  assert.match(options[0].name, /文本分类 · 服务甲 · vendor-model/);
  assert.deepEqual(libraryChoices(cat, defaultRouting, 'chat'), [chat, stream]);
  assert.deepEqual(classifierChoices(cat, { enabled: true, allowed: ['off'] }), []);
  assert.deepEqual(libraryChoices(cat, { enabled: true, excluded: [chat.id] }, 'chat'), [stream]);
});
