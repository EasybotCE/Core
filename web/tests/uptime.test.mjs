import test from 'node:test'
import assert from 'node:assert/strict'
import { elapsedSecondsSince, formatUptime, parseUptimeSeconds } from '../src/shared/ui/uptime.ts'

test('parseUptimeSeconds parses Go duration strings', () => {
  assert.equal(parseUptimeSeconds('0s'), 0)
  assert.equal(parseUptimeSeconds('42s'), 42)
  assert.equal(parseUptimeSeconds('5m9s'), 309)
  assert.equal(parseUptimeSeconds('2h3m4s'), 7384)
  assert.equal(parseUptimeSeconds('25h0m0s'), 90000)
  assert.equal(parseUptimeSeconds(''), null)
  assert.equal(parseUptimeSeconds('invalid'), null)
})

test('formatUptime formats seconds into clean live counter strings', () => {
  assert.equal(formatUptime(0), '0s')
  assert.equal(formatUptime(42), '42s')
  assert.equal(formatUptime(309), '5m 09s')
  assert.equal(formatUptime(7384), '2:03:04')
  assert.equal(formatUptime(90065), '1d 01:01:05')
  assert.equal(formatUptime(-1), '—')
})

test('elapsed uptime includes time passed since cached dashboard data was fetched', () => {
  const fetchedAt = 1_000_000
  assert.equal(elapsedSecondsSince(fetchedAt + 12_900, fetchedAt), 12)
  assert.equal(elapsedSecondsSince(fetchedAt - 1000, fetchedAt), 0)
})
