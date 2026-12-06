/** 相对时间：服务器心跳、最近活动等列表用短文本，完整时间放在 title 里。 */
export function relativeTime(value?: string | null, now: number = Date.now()): string {
  if (!value) return ''
  const time = Date.parse(value)
  if (!Number.isFinite(time)) return ''
  const diff = now - time
  if (diff < 45_000) return '刚刚'
  const minutes = Math.round(diff / 60_000)
  if (minutes < 60) return `${Math.max(1, minutes)} 分钟前`
  const hours = Math.round(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  const days = Math.round(hours / 24)
  if (days < 30) return `${days} 天前`
  return new Date(time).toLocaleDateString('zh-CN')
}

/** 完整本地时间；缺失或非法时给出稳定文案，避免出现 “Invalid Date”。 */
export function absoluteTime(value?: string | null, fallback = '暂无记录'): string {
  if (!value) return fallback
  const time = new Date(value)
  return Number.isNaN(time.getTime()) ? '时间不可用' : time.toLocaleString('zh-CN', { hour12: false })
}
