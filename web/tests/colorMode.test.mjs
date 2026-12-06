import test from 'node:test'
import assert from 'node:assert/strict'
// 先加载真实 Vue 运行时，浏览器替身只提供主题所需的 API。
import 'vue'

const storageKey = 'easybot-color-mode'
let moduleId = 0

function loadColorMode() {
  // 每个用例独立加载模块，隔离应用级单例和初始化标记。
  const url = new URL('../src/shared/ui/colorMode.ts', import.meta.url)
  url.searchParams.set('test', String(++moduleId))
  return import(url.href)
}

function replaceGlobals(t, values) {
  for (const [key, value] of Object.entries(values)) {
    const original = Object.getOwnPropertyDescriptor(globalThis, key)
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value })
    t.after(() => {
      if (original) Object.defineProperty(globalThis, key, original)
      else delete globalThis[key]
    })
  }
}

function createBrowser(t, options = {}) {
  const root = { dataset: { ...options.dataset }, style: {} }
  const systemListeners = []
  const windowListeners = new Map()
  const writes = []
  let stored = options.stored ?? null
  const media = { matches: options.dark ?? false }
  if (options.legacyMedia) {
    media.addListener = listener => systemListeners.push(listener)
  } else {
    media.addEventListener = (type, listener) => {
      assert.equal(type, 'change')
      systemListeners.push(listener)
    }
  }
  const storage = {
    getItem(key) {
      assert.equal(key, storageKey)
      if (options.storageError === 'read') throw new Error('Storage read denied')
      return stored
    },
    setItem(key, value) {
      assert.equal(key, storageKey)
      if (options.storageError === 'write') throw new Error('Storage write denied')
      stored = value
      writes.push([key, value])
    },
  }
  const browserWindow = {
    get localStorage() {
      if (options.storageError === 'access') throw new Error('Storage access denied')
      return storage
    },
    addEventListener(type, listener) {
      const listeners = windowListeners.get(type) ?? []
      listeners.push(listener)
      windowListeners.set(type, listeners)
    },
  }
  if (!options.noMatchMedia) {
    browserWindow.matchMedia = query => {
      assert.equal(query, '(prefers-color-scheme: dark)')
      return media
    }
  }
  replaceGlobals(t, { window: browserWindow, document: { documentElement: root } })
  return {
    root,
    writes,
    systemListeners,
    windowListeners,
    systemChange(dark) {
      media.matches = dark
      for (const listener of systemListeners) listener({ matches: dark })
    },
    storageChange(newValue, key = storageKey) {
      for (const listener of windowListeners.get('storage') ?? []) listener({ key, newValue })
    },
  }
}

function assertTheme(theme, browser, preference, resolved) {
  assert.equal(theme.mode.value, preference)
  assert.equal(theme.resolvedMode.value, resolved)
  assert.equal(theme.isDark.value, resolved === 'dark')
  assert.equal(browser.root.dataset.colorMode, preference)
  assert.equal(browser.root.dataset.theme, resolved)
  assert.equal(browser.root.style.colorScheme, resolved)
}

test('默认 system，实时跟随系统明暗变化', async t => {
  const browser = createBrowser(t)
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  assertTheme(theme, browser, 'system', 'light')
  browser.systemChange(true)
  assertTheme(theme, browser, 'system', 'dark')
  browser.systemChange(false)
  assertTheme(theme, browser, 'system', 'light')
  assert.deepEqual(browser.writes, [])
})

for (const preference of ['system', 'light', 'dark']) {
  test(`恢复持久化偏好 ${preference}`, async t => {
    const browser = createBrowser(t, { stored: preference, dark: true })
    const { useColorMode } = await loadColorMode()
    assertTheme(useColorMode(), browser, preference, preference === 'light' ? 'light' : 'dark')
    assert.deepEqual(browser.writes, [])
  })
}

test('显式 light/dark 不受系统变化影响，返回 system 使用最新系统状态', async t => {
  const browser = createBrowser(t)
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  theme.setMode('light')
  browser.systemChange(true)
  assertTheme(theme, browser, 'light', 'light')
  theme.setMode('system')
  assertTheme(theme, browser, 'system', 'dark')
  theme.setMode('dark')
  browser.systemChange(false)
  assertTheme(theme, browser, 'dark', 'dark')
  theme.setMode('system')
  assertTheme(theme, browser, 'system', 'light')
  assert.deepEqual(browser.writes, [
    [storageKey, 'light'], [storageKey, 'system'], [storageKey, 'dark'], [storageKey, 'system'],
  ])
})

for (const storageError of ['read', 'write', 'access']) {
  test(`localStorage ${storageError} 抛错仍能初始化、切换并跟随系统`, async t => {
    const browser = createBrowser(t, { dark: true, storageError })
    const { useColorMode } = await loadColorMode()
    const theme = useColorMode()
    assertTheme(theme, browser, 'system', 'dark')
    theme.setMode('light')
    assertTheme(theme, browser, 'light', 'light')
    theme.setMode('dark')
    assertTheme(theme, browser, 'dark', 'dark')
    theme.setMode('system')
    browser.systemChange(false)
    assertTheme(theme, browser, 'system', 'light')
  })
}

test('无效持久化值回退 system', async t => {
  const browser = createBrowser(t, { stored: 'invalid', dark: true })
  const { useColorMode } = await loadColorMode()
  assertTheme(useColorMode(), browser, 'system', 'dark')
})

for (const dataset of [{ colorMode: 'light', theme: 'dark' }, { theme: 'light' }]) {
  test(`根元素显式 ${Object.keys(dataset)[0]} 优先于存储和系统`, async t => {
    const browser = createBrowser(t, { dataset, stored: 'dark', dark: true })
    const { useColorMode } = await loadColorMode()
    const theme = useColorMode()
    assertTheme(theme, browser, 'light', 'light')
    browser.systemChange(false)
    assertTheme(theme, browser, 'light', 'light')
  })
}

test('重复初始化共享状态，只注册一组系统和 storage 监听器', async t => {
  const browser = createBrowser(t)
  const { initializeColorMode, useColorMode } = await loadColorMode()
  initializeColorMode()
  initializeColorMode()
  const first = useColorMode()
  const second = useColorMode()
  assert.equal(browser.systemListeners.length, 1)
  assert.equal(browser.windowListeners.get('storage').length, 1)
  first.setMode('dark')
  assertTheme(second, browser, 'dark', 'dark')
  assert.deepEqual(browser.writes, [[storageKey, 'dark']])
})

test('缺少 matchMedia 时 system 回退 light，仍可显式选择 dark', async t => {
  const browser = createBrowser(t, { noMatchMedia: true })
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  assertTheme(theme, browser, 'system', 'light')
  theme.setMode('dark')
  assertTheme(theme, browser, 'dark', 'dark')
})

test('兼容旧版 matchMedia.addListener', async t => {
  const browser = createBrowser(t, { legacyMedia: true })
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  assert.equal(browser.systemListeners.length, 1)
  browser.systemChange(true)
  assertTheme(theme, browser, 'system', 'dark')
})

test('storage 同步有效偏好，删除偏好及清空存储恢复 system', async t => {
  const browser = createBrowser(t, { dark: true })
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  browser.storageChange('light')
  assertTheme(theme, browser, 'light', 'light')
  browser.storageChange('dark')
  assertTheme(theme, browser, 'dark', 'dark')
  browser.storageChange('system')
  assertTheme(theme, browser, 'system', 'dark')
  browser.storageChange('light')
  browser.storageChange(null)
  assertTheme(theme, browser, 'system', 'dark')
  browser.storageChange('light')
  browser.storageChange(null, null)
  assertTheme(theme, browser, 'system', 'dark')
  assert.deepEqual(browser.writes, [])
})

test('storage 忽略无效值及其他存储键', async t => {
  const browser = createBrowser(t, { stored: 'dark' })
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  browser.storageChange('invalid')
  assertTheme(theme, browser, 'dark', 'dark')
  browser.storageChange('light', 'unrelated-key')
  assertTheme(theme, browser, 'dark', 'dark')
  browser.storageChange(null, 'unrelated-key')
  assertTheme(theme, browser, 'dark', 'dark')
  assert.deepEqual(browser.writes, [])
})

test('toggle 按 system → light → dark → system 循环并持久化', async t => {
  const browser = createBrowser(t, { dark: true })
  const { useColorMode } = await loadColorMode()
  const theme = useColorMode()
  for (const [preference, resolved] of [['light', 'light'], ['dark', 'dark'], ['system', 'dark']]) {
    theme.toggle()
    assertTheme(theme, browser, preference, resolved)
  }
  assert.deepEqual(browser.writes, [[storageKey, 'light'], [storageKey, 'dark'], [storageKey, 'system']])
})

test('无 window/document 时可安全初始化和切换', async t => {
  replaceGlobals(t, { window: undefined, document: undefined })
  const { initializeColorMode, useColorMode } = await loadColorMode()
  initializeColorMode()
  const theme = useColorMode()
  assert.equal(theme.mode.value, 'system')
  assert.equal(theme.resolvedMode.value, 'light')
  theme.setMode('dark')
  assert.equal(theme.mode.value, 'dark')
  assert.equal(theme.isDark.value, true)
  theme.toggle()
  assert.equal(theme.mode.value, 'system')
  assert.equal(theme.resolvedMode.value, 'light')
})
