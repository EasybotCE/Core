import { Activity, LayoutDashboard, Radio, Server } from '@lucide/vue'
import type { Component } from 'vue'
import type { Kind } from './models'

export type NavigationItem = { id: string; label: string; icon: Component; group: string; kind?: Kind }

export const navigation: NavigationItem[] = [
  { id: 'overview', label: '概览', icon: LayoutDashboard, group: '工作台' },
  { id: 'adapters', label: '适配器 / 群组', icon: Radio, group: '接入', kind: 'adapters' },
  { id: 'servers', label: '服务器列表', icon: Server, group: '服务器', kind: 'servers' },
  { id: 'logs', label: '运行日志', icon: Activity, group: '运维' },
]

export const navigationGroups = [...new Set(navigation.map(item => item.group))]
