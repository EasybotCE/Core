export type LogSegment = { kind: 'text' | 'url' | 'command' | 'player' | 'tag' | 'redacted'; text: string }

/** Plain text only: never interpret ANSI or HTML from an external plugin. */
export function tokenizeLog(message: string): LogSegment[] {
  const text = message
    .replace(/\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g, '')
    .replace(/\x1b\[[0-?]*[ -/]*[@-~]/g, '')
    .replace(/((?:["']?)(?:access_token|refresh_token|token|password|authorization|proof)(?:["']?)\s*[=:]\s*)(?:"[^"\r\n]*"|'[^'\r\n]*'|Bearer\s+[^\s,;"'&]+|[^\s,;"'&}]+)/gi, '$1[已隐藏]')
    .replace(/(https?:\/\/)[^\s/@]+:[^\s/@]+@/gi, '$1[已隐藏]@')
  const pattern = /https?:\/\/[^\s<>"']+|\[已隐藏\]|\[[^\]\r\n]{1,60}\]|(?:^|\s)\/[a-z][\w:-]*(?:\s[^\r\n]*)?|<[^<>\r\n]{1,32}>/gi
  const segments: LogSegment[] = []
  let position = 0
  for (const match of text.matchAll(pattern)) {
    const start = match.index!
    if (start > position) segments.push({ kind: 'text', text: text.slice(position, start) })
    const value = match[0]
    const kind = value === '[已隐藏]' ? 'redacted' : /^https?:/i.test(value) ? 'url' : value.trimStart().startsWith('/') ? 'command' : value.startsWith('<') ? 'player' : 'tag'
    segments.push({ kind, text: value })
    position = start + value.length
  }
  if (position < text.length) segments.push({ kind: 'text', text: text.slice(position) })
  return segments
}
