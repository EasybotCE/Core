import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { stripTypeScriptTypes } from 'node:module'

// 加载生产 shared API 的真实接线，只解析 Node 不支持的省略扩展名导入。
const source = stripTypeScriptTypes(await readFile(new URL('../src/shared/api/index.ts', import.meta.url), 'utf8'))
  .replaceAll("'../../api'", JSON.stringify(new URL('../src/api.ts', import.meta.url).href))
const { api } = await import(`data:text/javascript;base64,${Buffer.from(source).toString('base64')}`)

test('实际控制台 API 在管理会话失效时立即跳转，平台与登录失败留在当前页面', async t => {
  const previousFetch = globalThis.fetch
  const previousWindow = Object.getOwnPropertyDescriptor(globalThis, 'window')
  const navigations = []
  Object.defineProperty(globalThis, 'window', { configurable: true, value: { location: { assign: url => navigations.push(url) } } })
  t.after(() => {
    globalThis.fetch = previousFetch
    if (previousWindow) Object.defineProperty(globalThis, 'window', previousWindow)
    else delete globalThis.window
  })
  let code = 'unauthorized'
  globalThis.fetch = async () => new Response(JSON.stringify({ code, message: '认证失败' }), { status: 401 })
  await assert.rejects(api.servers())
  assert.deepEqual(navigations, ['/login'])
  await assert.rejects(api.login('invalid'))
  assert.equal(navigations.length, 1)
  code = 'adapter_auth_failed'
  await assert.rejects(api.adapterStatus('a1'))
  assert.equal(navigations.length, 1)
})
