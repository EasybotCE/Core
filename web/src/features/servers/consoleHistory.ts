export function createConsoleHistory(limit = 100) {
  let entries: string[] = []
  let index = -1
  let draft = ''
  return {
    add(value: string) {
      const text = value.trim()
      if (text && entries.at(-1) !== text) entries = [...entries, text].slice(-limit)
      index = -1
      draft = ''
    },
    move(direction: 'previous' | 'next', current: string) {
      if (!entries.length) return current
      if (direction === 'previous') {
        if (index === -1) { draft = current; index = entries.length }
        index = Math.max(0, index - 1)
      } else {
        if (index === -1) return current
        index++
        if (index >= entries.length) { index = -1; return draft }
      }
      return entries[index] ?? current
    },
  }
}
