import test from 'node:test'
import assert from 'node:assert/strict'
import { createConsoleHistory } from '../src/features/servers/consoleHistory.ts'

test('控制台历史去重并保留未提交输入', () => {
  const history = createConsoleHistory()
  history.add('list'); history.add('list'); history.add('say hello')
  assert.equal(history.move('previous', 'draft'), 'say hello')
  assert.equal(history.move('previous', ''), 'list')
  assert.equal(history.move('previous', ''), 'list')
  assert.equal(history.move('next', ''), 'say hello')
  assert.equal(history.move('next', ''), 'draft')
  assert.equal(history.move('next', 'new draft'), 'new draft')
})

test('控制台历史有界且不同服务器实例互不共享', () => {
  const first = createConsoleHistory(2), second = createConsoleHistory()
  first.add('one'); first.add('two'); first.add('three')
  assert.equal(first.move('previous', ''), 'three')
  assert.equal(first.move('previous', ''), 'two')
  assert.equal(first.move('previous', ''), 'two')
  assert.equal(second.move('previous', 'draft'), 'draft')
})
