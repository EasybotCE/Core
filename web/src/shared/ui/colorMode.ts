import { computed, readonly, shallowRef } from 'vue'

export type ColorMode = 'system' | 'light' | 'dark'
type ResolvedColorMode = Exclude<ColorMode, 'system'>

const mode = shallowRef<ColorMode>('system')
const systemIsDark = shallowRef(false)
const resolvedMode = computed<ResolvedColorMode>(() => mode.value === 'system' ? (systemIsDark.value ? 'dark' : 'light') : mode.value)
const storageKey = 'easybot-color-mode'
let initialized = false

function isColorMode(value: unknown): value is ColorMode {
  return value === 'system' || value === 'light' || value === 'dark'
}

function applyTheme() {
  if (typeof document === 'undefined') return
  document.documentElement.dataset.colorMode = mode.value
  document.documentElement.dataset.theme = resolvedMode.value
  document.documentElement.style.colorScheme = resolvedMode.value
}

export function initializeColorMode() {
  if (initialized || typeof window === 'undefined' || typeof document === 'undefined') return
  initialized = true

  const root = document.documentElement
  const explicit = root.dataset.colorMode ?? root.dataset.theme
  let stored: string | null = null
  try {
    stored = window.localStorage.getItem(storageKey)
  } catch {
    // 禁用存储时仍可使用系统主题与本次会话的选择。
  }
  mode.value = isColorMode(explicit) ? explicit : isColorMode(stored) ? stored : 'system'

  const media = typeof window.matchMedia === 'function' ? window.matchMedia('(prefers-color-scheme: dark)') : undefined
  systemIsDark.value = media?.matches ?? false
  const onSystemChange = (event: MediaQueryListEvent) => {
    systemIsDark.value = event.matches
    applyTheme()
  }
  // 订阅随应用存活；初始化幂等，多个页面共享同一个监听器。
  if (media?.addEventListener) media.addEventListener('change', onSystemChange)
  else media?.addListener?.(onSystemChange)

  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key !== storageKey && event.key !== null) return
    if (event.newValue !== null && !isColorMode(event.newValue)) return
    mode.value = isColorMode(event.newValue) ? event.newValue : 'system'
    applyTheme()
  })
  applyTheme()
}

function setMode(value: ColorMode) {
  if (!isColorMode(value)) return
  initializeColorMode()
  mode.value = value
  applyTheme()
  try {
    if (typeof window !== 'undefined') window.localStorage.setItem(storageKey, value)
  } catch {
    // 写入失败不影响当前页面的主题选择。
  }
}

export function useColorMode() {
  initializeColorMode()
  function toggle() {
    setMode(mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system')
  }
  return { mode: readonly(mode), resolvedMode, isDark: computed(() => resolvedMode.value === 'dark'), setMode, toggle }
}
