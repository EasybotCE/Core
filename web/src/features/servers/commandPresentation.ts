export const replyVariables = [
  { value: '{sender}', label: '发送者名称' },
  { value: '{senderId}', label: '发送者 ID' },
  { value: '{peerId}', label: '会话 ID' },
  { value: '{args}', label: '全部参数' },
  ...Array.from({ length: 32 }, (_, index) => ({ value: `{arg${index + 1}}`, label: `第 ${index + 1} 个参数` })),
]

export function previewReply(text: string) {
  const samples: Record<string, string> = { '{sender}': '示例玩家', '{senderId}': '123456', '{peerId}': '100001', '{args}': '示例参数', '{arg1}': '示例参数' }
  return text.replace(/\{(?:sender|senderId|peerId|args|arg\d+)\}/g, value => samples[value] ?? value)
}

export function jsonErrorPosition(raw: string): string {
  try { JSON.parse(raw); return '' } catch (error) {
    const message = error instanceof Error ? error.message : 'JSON 格式无效'
    const position = /position (\d+)/.exec(message)
    if (position) {
      const before = raw.slice(0, Number(position[1])).split('\n')
      return `第 ${before.length} 行，第 ${(before.at(-1)?.length ?? 0) + 1} 列 · ${message}`
    }
    const unexpected = /Unexpected token '(.+?)'/.exec(message)
    if (unexpected) {
      const offset = raw.indexOf(unexpected[1] ?? '', raw.indexOf(':') + 1)
      if (offset >= 0) {
        const before = raw.slice(0, offset).split('\n')
        return `第 ${before.length} 行，第 ${(before.at(-1)?.length ?? 0) + 1} 列附近 · ${message}`
      }
    }
    return message
  }
}
