import { readonly, ref } from 'vue'

export type FeedbackTone = 'pending' | 'success' | 'error' | 'info'
export type Feedback = { id: number; tone: FeedbackTone; title: string; detail?: string }
const messages = ref<Feedback[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let nextId = 0

export function dismissFeedback(id: number) {
  clearTimeout(timers.get(id))
  timers.delete(id)
  messages.value = messages.value.filter(item => item.id !== id)
}

export function notify(title: string, tone: FeedbackTone = 'info', detail?: string) {
  const id = ++nextId
  messages.value.push({ id, title, tone, detail })
  schedule(id, tone)
  return id
}

function schedule(id: number, tone: FeedbackTone) {
  clearTimeout(timers.get(id))
  timers.delete(id)
  // 失败提示保留到用户关闭，避免看漏诊断信息；后台轮询不触发通知。
  if (tone === 'success' || tone === 'info') {
    timers.set(id, setTimeout(() => dismissFeedback(id), 5000))
  }
}

export function updateFeedback(id: number, title: string, tone: FeedbackTone, detail?: string) {
  const item = messages.value.find(item => item.id === id)
  if (!item) return
  Object.assign(item, { title, tone, detail })
  schedule(id, tone)
}

export const feedbackMessages = readonly(messages)

// 可用于已有 useMutation：保留调用方的 pending / error 和缓存刷新生命周期。
export async function reportAction<T>(label: string, task: () => Promise<T>, success = `${label}完成`) {
  const id = notify(`正在${label}…`, 'pending')
  try {
    const result = await task()
    updateFeedback(id, success, 'success')
    return result
  } catch (cause) {
    updateFeedback(id, `${label}失败`, 'error', cause instanceof Error ? cause.message : '请求失败，请重试')
    throw cause
  }
}

// 每个工作流拥有自己的锁和错误状态，不能用全局 busy 阻止无关页面操作。
export function useAction() {
  const pending = ref(false)
  const error = ref('')
  async function run<T>(label: string, task: () => Promise<T>, success = `${label}完成`) {
    if (pending.value) return { ok: false as const }
    pending.value = true
    error.value = ''
    const id = notify(`正在${label}…`, 'pending')
    try {
      const value = await task()
      updateFeedback(id, success, 'success')
      return { ok: true as const, value }
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '请求失败，请重试'
      updateFeedback(id, `${label}失败`, 'error', error.value)
      return { ok: false as const }
    } finally {
      pending.value = false
    }
  }
  return { pending: readonly(pending), error: readonly(error), run }
}

type Confirmation = { title: string; detail: string; confirmLabel: string }
const confirmation = ref<Confirmation | null>(null)
let resolveConfirmation: ((accepted: boolean) => void) | undefined
export const activeConfirmation = readonly(confirmation)
export function confirmAction(title: string, detail: string, confirmLabel = '确认') {
  // 同时出现多个确认时不遗留未解决的 promise。
  resolveConfirmation?.(false)
  confirmation.value = { title, detail, confirmLabel }
  return new Promise<boolean>(resolve => { resolveConfirmation = resolve })
}
export function answerConfirmation(accepted: boolean) {
  confirmation.value = null
  resolveConfirmation?.(accepted)
  resolveConfirmation = undefined
}
