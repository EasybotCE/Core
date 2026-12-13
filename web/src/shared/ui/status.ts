export type StatusTone = 'online' | 'offline' | 'warning' | 'danger' | 'info' | 'accent' | 'neutral'

const stateLabels: Record<string, { label: string; tone: StatusTone }> = {
  online: { label: '在线', tone: 'online' },
  connected: { label: '已连接', tone: 'online' },
  enabled: { label: '已启用', tone: 'online' },
  ready: { label: '就绪', tone: 'online' },
  installed: { label: '已安装', tone: 'accent' },
  offline: { label: '离线', tone: 'offline' },
  stopped: { label: '已停止', tone: 'neutral' },
  disabled: { label: '已停用', tone: 'neutral' },
  failed: { label: '异常', tone: 'danger' },
  error: { label: '失败', tone: 'danger' },
  unavailable: { label: '不可用', tone: 'warning' },
  starting: { label: '启动中', tone: 'warning' },
  reconnecting: { label: '重连中', tone: 'warning' },
  connecting: { label: '连接中', tone: 'warning' },
  stopping: { label: '停止中', tone: 'warning' },
}

export function resolveStatus(state?: string, fallbackLabel?: string): { label: string; tone: StatusTone } {
  if (!state) return { label: fallbackLabel ?? '未知', tone: 'neutral' }
  return stateLabels[state] ?? { label: fallbackLabel ?? state, tone: 'neutral' }
}
