// @vitest-environment jsdom
import { afterEach, expect, test, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { Renderer } from './Assets'
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})
test('installation requires a click and reports progress, pause and retry', async () => {
  let state = 'idle'
  const methods: string[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init: RequestInit) => {
      if (url.endsWith('/runtime')) return Response.json({ available: false })
      expect(url).toBe('/api/v1/templates/runtime/download')
      if (init.method !== 'GET') methods.push(init.method!)
      if (init.method === 'POST') state = state === 'paused' ? 'failed' : 'downloading'
      if (init.method === 'DELETE') state = 'paused'
      return Response.json({
        state,
        total: 1024,
        bytes: state === 'idle' ? 0 : 512,
        speed: 100,
        error: state === 'failed' ? 'verification failed' : '',
      })
    }),
  )
  render(<Renderer />)
  const button = await screen.findByText(/下载 Chromium|Download Chromium/)
  expect(methods).toEqual([])
  fireEvent.click(button)
  await screen.findByText(/512 B .*1.0 KiB/)
  fireEvent.click(await screen.findByText(/Cancel|取消/))
  fireEvent.click(await screen.findByText(/Resume|继续下载/))
  await screen.findByText('verification failed')
  expect(screen.getByText(/重试|Retry/)).toBeTruthy()
  expect(methods).toEqual(['POST', 'DELETE', 'POST'])
})

test('an installed browser is probed once and never downloaded automatically', async () => {
  const fetch = vi.fn(async (url: string, init: RequestInit) => {
    expect(init.method).toBe('GET')
    return Response.json(
      url.endsWith('/runtime')
        ? { available: true, executable: 'local-chromium' }
        : { state: 'ready', total: 1024, bytes: 1024, speed: 0 },
    )
  })
  vi.stubGlobal('fetch', fetch)
  render(<Renderer />)
  await screen.findByText('local-chromium')
  expect(screen.queryByText(/下载 Chromium|Download Chromium/)).toBeNull()
  expect(fetch).toHaveBeenCalledTimes(2)
})
