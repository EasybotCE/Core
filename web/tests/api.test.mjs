import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createApiClient } from '../src/api.ts'

test('平台 401 不清除管理员会话；管理会话 401 才退出', async () => {
  const original = globalThis.fetch
  let loggedOut = 0
  const api = createApiClient(() => { loggedOut++ })
  try {
    globalThis.fetch = async () => new Response(JSON.stringify({ code: 'adapter_auth_failed', message: '平台令牌错误' }), { status: 401 })
    await assert.rejects(api('/api/v1/adapter/a/test'), /平台令牌错误/)
    assert.equal(loggedOut, 0)
    globalThis.fetch = async () => new Response(JSON.stringify({ message: '管理会话过期' }), { status: 401 })
    await assert.rejects(api('/api/v1/adapter/list'), /管理会话过期/)
    assert.equal(loggedOut, 1)
  } finally { globalThis.fetch = original }
})
