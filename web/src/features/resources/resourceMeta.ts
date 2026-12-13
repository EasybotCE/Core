import type { StatusTone } from '../../shared/ui/status'

export interface PermissionMeta {
  label: string
  description: string
}

export const PERMISSION_META: Record<string, PermissionMeta> = {
  config: { label: '读取/写入自身配置', description: '访问绑定命名空间中的插件配置与默认值' },
  events: { label: '订阅服务器事件', description: '监听加入、离开、聊天与命令生命周期事件' },
  http: { label: '发起受限网络请求', description: '仅限向管理员在白名单中放行的主机发起请求' },
  log: { label: '写入插件日志', description: '向受限插件日志通道输出诊断信息' },
  storage: { label: '读写插件私有存储', description: '在当前服务器隔离空间内持久保存键值数据' },
  ui: { label: '注册控制台页面', description: '在服务器工作台挂载动态表单或 HTML 页面' },
  command: { label: '注册聊天命令', description: '在当前服务器关联会话中拦截并响应命令' },
  player: { label: '读取在线与绑定玩家', description: '查询当前在线玩家及触发者绑定信息' },
  binding: { label: '查询玩家绑定状态', description: '验证平台账号是否已绑定当前服务器玩家' },
  query: { label: '只读查询服务器数据', description: '读取服务器名称与在线人数等基础信息' },
}

export function getPermissionMeta(permission: string): PermissionMeta {
  return PERMISSION_META[permission] ?? { label: permission, description: '插件声明的宿主权限' }
}

export function resourceStatusMeta(status?: string, enabled?: boolean): { label: string; tone: StatusTone } {
  if (status === 'failed') return { label: '熔断隔离', tone: 'danger' }
  if (status === 'enabled' || enabled === true) return { label: '已启用', tone: 'online' }
  if (status === 'disabled' || enabled === false) return { label: '已停用', tone: 'neutral' }
  if (status === 'installed') return { label: '已安装', tone: 'accent' }
  return { label: status || '已安装', tone: 'neutral' }
}

export function formatDurationNs(ns?: number): string {
  if (ns === undefined || ns === null || !Number.isFinite(ns)) return '—'
  if (ns < 1_000_000) return `${Math.round(ns / 1000)} µs`
  if (ns < 1_000_000_000) return `${(ns / 1_000_000).toFixed(1)} ms`
  return `${(ns / 1_000_000_000).toFixed(2)} s`
}
