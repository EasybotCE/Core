import test from 'node:test'
import assert from 'node:assert/strict'
import { relativeTime, absoluteTime } from '../src/shared/ui/relativeTime.ts'

const now = Date.parse('2026-12-06T12:00:00+08:00')
const at = (offsetSeconds) => new Date(now - offsetSeconds * 1000).toISOString()

test('相对时间：缺失或非法输入返回空字符串', () => {
  assert.equal(relativeTime(undefined, now), '')
  assert.equal(relativeTime(null, now), '')
  assert.equal(relativeTime('not-a-date', now), '')
})

test('相对时间：一分钟内显示刚刚', () => {
  assert.equal(relativeTime(at(0), now), '刚刚')
  assert.equal(relativeTime(at(44), now), '刚刚')
})

test('相对时间：分钟、小时、天分级显示', () => {
  assert.equal(relativeTime(at(60), now), '1 分钟前')
  assert.equal(relativeTime(at(59 * 60), now), '59 分钟前')
  assert.equal(relativeTime(at(60 * 60), now), '1 小时前')
  assert.equal(relativeTime(at(23 * 3600), now), '23 小时前')
  assert.equal(relativeTime(at(24 * 3600), now), '1 天前')
  assert.equal(relativeTime(at(20 * 24 * 3600), now), '20 天前')
})

test('相对时间：超过 30 天回退到日期', () => {
  const value = relativeTime(at(40 * 24 * 3600), now)
  assert.match(value, /^\d{4}\//)
})

test('相对时间：未来时间不出现负数', () => {
  assert.equal(relativeTime(new Date(now + 120_000).toISOString(), now), '刚刚')
})

test('完整时间：缺失与非法输入有稳定文案', () => {
  assert.equal(absoluteTime(undefined), '暂无记录')
  assert.equal(absoluteTime(null, '尚未上报'), '尚未上报')
  assert.equal(absoluteTime('not-a-date'), '时间不可用')
  assert.match(absoluteTime('2026-12-06T12:00:00+08:00'), /^2026\/12\/6/)
})
