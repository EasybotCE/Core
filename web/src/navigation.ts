import { Activity, LayoutDashboard, MessageSquareText, Radio, Server, Users } from '@lucide/vue'
import type { Component } from 'vue'
import type { Kind } from './models'

export type NavigationItem = { id: string; label: string; icon: Component; group: string; kind?: Kind }

export const navigation: NavigationItem[] = [
  { id: 'overview', label: '概览', icon: LayoutDashboard, group: '概览' },
  { id: 'adapters', label: '平台适配器', icon: Radio, group: '接入', kind: 'adapters' },
  { id: 'servers', label: 'Minecraft 服务器', icon: Server, group: '接入', kind: 'servers' },
  { id: 'groups', label: '群组', icon: MessageSquareText, group: '消息', kind: 'groups' },
  { id: 'commands', label: '命令与权限', icon: MessageSquareText, group: '自动化' },
  { id: 'players', label: '玩家与绑定', icon: Users, group: '玩家', kind: 'players' },
  { id: 'logs', label: '运行日志', icon: Activity, group: '运维' },
]

export const navigationGroups = [...new Set(navigation.map(item => item.group))]
