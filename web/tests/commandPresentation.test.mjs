import test from 'node:test'
import assert from 'node:assert/strict'
import { previewReply, replyVariables, jsonErrorPosition } from '../src/features/servers/commandPresentation.ts'

test('回复预览只替换运行时支持的变量并保留未提供参数', () => {
  assert.equal(previewReply('{sender} {arg1} {arg2} {unknown}'), '示例玩家 示例参数 {arg2} {unknown}')
  assert.equal(replyVariables.length, 36)
  assert.equal(replyVariables.at(-1).value, '{arg32}')
})
test('高级 JSON 错误提供位置且有效内容不报错', () => {
  assert.equal(jsonErrorPosition('{"keyword":"hello"}'), '')
  assert.match(jsonErrorPosition('{\n"keyword": invalid}'), /第 2 行/)
})
