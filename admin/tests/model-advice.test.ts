import { test } from 'node:test';
import assert from 'node:assert/strict';
import { modelRoleOrder } from '../../shared/model-framework.ts';
import { modelAdvice } from '../src/model-advice.ts';
import { purposeGroups } from '../src/global-routing.ts';

test('所有手动绑定与路由用途都有独立的选型建议，包括语义决策和无模型的场景', () => {
  const roles = [...modelRoleOrder, 'classifier' as const];
  assert.deepEqual(new Set(Object.values(purposeGroups).flat()), new Set(modelRoleOrder));
  assert.deepEqual(new Set(Object.keys(modelAdvice)), new Set(roles));
  assert.equal(new Set(roles.map(role => modelAdvice[role].detail)).size, roles.length);
  for (const role of roles) assert.ok(modelAdvice[role].focus && modelAdvice[role].detail);
});
