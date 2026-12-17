export function parseUptimeSeconds(raw?: string): number | null {
  if (!raw) return null
  const text = raw.trim()
  if (!text) return null
  const pattern = /^(\d+(?:\.\d+)?)h(?:(\d+(?:\.\d+)?)m)?(?:(\d+(?:\.\d+)?)s)?$|^(\d+(?:\.\d+)?)m(?:(\d+(?:\.\d+)?)s)?$|^(\d+(?:\.\d+)?)s$/
  const match = text.match(pattern)
  if (!match) return null
  let total = 0
  if (match[1] !== undefined) {
    total += Number(match[1]) * 3600
    if (match[2] !== undefined) total += Number(match[2]) * 60
    if (match[3] !== undefined) total += Number(match[3])
  } else if (match[4] !== undefined) {
    total += Number(match[4]) * 60
    if (match[5] !== undefined) total += Number(match[5])
  } else if (match[6] !== undefined) {
    total += Number(match[6])
  }
  return Number.isFinite(total) ? Math.max(0, Math.floor(total)) : null
}

export function formatUptime(totalSeconds: number): string {
  if (!Number.isFinite(totalSeconds) || totalSeconds < 0) return '—'
  const seconds = Math.floor(totalSeconds)
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = seconds % 60
  const pad = (value: number) => String(value).padStart(2, '0')
  if (days > 0) return `${days}d ${pad(hours)}:${pad(minutes)}:${pad(secs)}`
  if (hours > 0) return `${hours}:${pad(minutes)}:${pad(secs)}`
  if (minutes > 0) return `${minutes}m ${pad(secs)}s`
  return `${secs}s`
}

export function elapsedSecondsSince(nowMs: number, syncedAtMs: number): number {
  return Math.max(0, Math.floor((nowMs - syncedAtMs) / 1000))
}
