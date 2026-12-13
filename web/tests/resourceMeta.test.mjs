import test from 'node:test'
import assert from 'node:assert/strict'
import { formatDurationNs, getPermissionMeta, PERMISSION_META, resourceStatusMeta } from '../src/features/resources/resourceMeta.ts'

test('getPermissionMeta covers all 10 host permissions and handles unknown ones', () => {
  const expectedKeys = ['config', 'events', 'http', 'log', 'storage', 'ui', 'command', 'player', 'binding', 'query']
  for (const key of expectedKeys) {
    assert.ok(PERMISSION_META[key], `missing permission ${key}`)
    assert.ok(getPermissionMeta(key).label.length > 0)
    assert.ok(getPermissionMeta(key).description.length > 0)
  }
  assert.deepEqual(getPermissionMeta('future_cap'), {
    label: 'future_cap',
    description: '插件声明的宿主权限',
  })
})

test('resourceStatusMeta formats plugin and template status cleanly', () => {
  assert.deepEqual(resourceStatusMeta('failed', false), { label: '熔断隔离', tone: 'danger' })
  assert.deepEqual(resourceStatusMeta('enabled', true), { label: '已启用', tone: 'online' })
  assert.deepEqual(resourceStatusMeta('disabled', false), { label: '已停用', tone: 'neutral' })
  assert.deepEqual(resourceStatusMeta('installed', undefined), { label: '已安装', tone: 'accent' })
})

test('formatDurationNs renders readable microsecond/millisecond/second durations', () => {
  assert.equal(formatDurationNs(undefined), '—')
  assert.equal(formatDurationNs(500_000), '500 µs')
  assert.equal(formatDurationNs(25_400_000), '25.4 ms')
  assert.equal(formatDurationNs(2_500_000_000), '2.50 s')
})
