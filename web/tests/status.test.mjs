import test from 'node:test'
import assert from 'node:assert/strict'
import { resolveStatus } from '../src/shared/ui/status.ts'

test('resolveStatus maps known states to semantic tones and Chinese labels', () => {
  assert.deepEqual(resolveStatus('online'), { label: '在线', tone: 'online' })
  assert.deepEqual(resolveStatus('connected'), { label: '已连接', tone: 'online' })
  assert.deepEqual(resolveStatus('offline'), { label: '离线', tone: 'offline' })
  assert.deepEqual(resolveStatus('failed'), { label: '异常', tone: 'danger' })
  assert.deepEqual(resolveStatus('unavailable'), { label: '不可用', tone: 'warning' })
  assert.deepEqual(resolveStatus('reconnecting'), { label: '重连中', tone: 'warning' })
  assert.deepEqual(resolveStatus('installed'), { label: '已安装', tone: 'accent' })
})

test('resolveStatus provides safe fallback for missing or unknown states', () => {
  assert.deepEqual(resolveStatus(undefined, '未知状态'), { label: '未知状态', tone: 'neutral' })
  assert.deepEqual(resolveStatus('custom_state'), { label: 'custom_state', tone: 'neutral' })
})
