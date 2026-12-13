import test from 'node:test'
import assert from 'node:assert/strict'
import { newIdentityRule, legacyIdentityAtLimit, legacyIdentityRule, countIdentityRules, readIdentityRule } from '../src/features/servers/identityRules.ts'
test('旧成员列表按 OR 转为规则树，每条成员保留 AND 条件', () => {
  const rule = legacyIdentityRule([{ adapterId: 'a', platform: 'qq', userId: 'u', role: 'admin' }, { adapterId: 'b', platform: 'qqbot', role: 'owner' }])
  assert.equal(rule.type, 'any')
  assert.deepEqual(rule.children[0], { type: 'member', adapterId: 'a', platform: 'qq', userId: 'u', role: 'admin' })
  assert.equal(countIdentityRules(rule), 3)
})
test('已有 1000 条成员规则的身份仍可保存并保留扩展字段', () => {
  const members = Array.from({ length: 1000 }, (_, index) => ({ adapterId: 'a', platform: 'qq', userId: String(index), role: '', note: '保留' }))
  assert.deepEqual(legacyIdentityAtLimit(legacyIdentityRule(members)), { members })
  assert.equal(legacyIdentityAtLimit(newIdentityRule('all')), undefined)
})
test('高级 JSON 中格式错误的规则不进入递归编辑器', () => {
  for (const value of [null, [], { type: 'unknown' }, { type: 'all', children: 'invalid' }, { type: 'member', userId: 42 }, { type: 'all', children: [null] }]) assert.equal(readIdentityRule(value), undefined)
  assert.ok(readIdentityRule({ type: 'all', children: [] }))
})
test('新条件独立创建，逻辑组默认不为空', () => {
  const first = newIdentityRule('all'), second = newIdentityRule('all')
  first.children[0].userId = 'first'
  assert.equal(second.children[0].userId, '')
  assert.deepEqual(newIdentityRule('bound'), { type: 'bound' })
})
