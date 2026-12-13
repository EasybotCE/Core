import test from 'node:test'
import assert from 'node:assert/strict'
import { configFields, configObject, configFieldErrors } from '../src/features/resources/pluginConfig.ts'
const schema = { type: 'object', required: ['limit'], properties: { limit: { title: '上限', type: 'integer', minimum: 1, maximum: 5 }, enabled: { type: 'boolean' }, mode: { type: 'string', enum: ['a', 'b'] }, nested: { type: 'object' } } }
test('插件表单仅处理支持的基础字段，保留高级数据', () => {
  assert.equal(configFields(schema).length, 3)
  assert.deepEqual(configObject('{"nested":{"keep":true}}'), { nested: { keep: true } })
  assert.equal(configObject('[]'), null)
  assert.equal(configObject('null'), null)
  assert.equal(configObject('invalid'), null)
})
test('插件基础参数校验必填、类型、数值范围与枚举', () => {
  assert.deepEqual(configFieldErrors('{"limit":2,"enabled":false,"mode":"a"}', schema), [])
  for (const value of [{}, { limit: 1.5 }, { limit: 0 }, { limit: 6 }, { limit: 2, enabled: 'false' }, { limit: 2, mode: 'c' }]) assert.ok(configFieldErrors(JSON.stringify(value), schema).length)
})
