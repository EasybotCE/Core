import test from 'node:test'
import assert from 'node:assert/strict'
import { tokenizeLog } from '../src/shared/ui/logHighlight.ts'

const visible = text => tokenizeLog(text).map(part => part.text).join('')

test('日志隐藏普通、JSON、URL和Bearer中的凭据', () => {
  const inputs = [
    'token=plain-secret after',
    '{"token":"json-secret","password":"pw-secret","proof":"proof-secret"}',
    'Authorization: Bearer bearer-secret',
    'https://example.test/path?access_token=url-secret&count=2',
    'https://user:basic-secret@example.test/path',
  ]
  for (const input of inputs) {
    const output = visible(input)
    assert.doesNotMatch(output, /(?:plain|json|pw|proof|bearer|url|basic)-secret/)
    assert.match(output, /已隐藏/)
  }
  assert.match(visible(inputs[3]), /&count=2/)
})

test('日志剥除ANSI控制序列，保留普通中文内容', () => {
  assert.equal(visible('\u001b[31m玩家加入\u001b[0m'), '玩家加入')
  assert.equal(visible('\u001b]0;外部标题\u0007事件'), '事件')
})

test('只有HTTP和HTTPS被识别为可点击链接', () => {
  const parts = tokenizeLog('HTTP://example.test/ok https://example.test javascript:alert(1) data:text/html,x')
  const urls = parts.filter(part => part.kind === 'url')
  assert.equal(urls.length, 2)
  for (const url of urls) assert.match(url.text, /^https?:\/\//i)
})

test('HTML、玩家名和标签保持为纯文本片段', () => {
  const input = '[Bridge] <Steve> <script>alert(1)</script>'
  const parts = tokenizeLog(input)
  assert.equal(parts.map(part => part.text).join(''), input)
  assert.ok(parts.some(part => part.kind === 'player' && part.text === '<Steve>'))
  assert.ok(parts.some(part => part.kind === 'tag' && part.text === '[Bridge]'))
})

test('空日志和命令高亮不丢失文本', () => {
  assert.deepEqual(tokenizeLog(''), [])
  const text = '执行 /say hello world'
  assert.equal(visible(text), text)
  assert.ok(tokenizeLog(text).some(part => part.kind === 'command'))
})
