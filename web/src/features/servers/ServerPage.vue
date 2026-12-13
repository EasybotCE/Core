<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { Server, ArrowLeft, RefreshCw, ScrollText, Gauge, PlugZap, MessagesSquare, SquareTerminal, Users, Boxes, Settings2 } from '@lucide/vue'
import { api } from '../../shared/api'
import { useAction } from '../../shared/ui/feedback'
import ActionButton from '../../shared/ui/ActionButton.vue'
import ServerOverview from './components/ServerOverview.vue'
import ServerGroups from './components/ServerGroups.vue'
import ServerCommands from './components/ServerCommands.vue'
import ServerSettings from './components/ServerSettings.vue'
import ServerCredentials from './components/ServerCredentials.vue'
import ServerCapabilities from './components/ServerCapabilities.vue'
import ServerResources from './components/ServerResources.vue'
import BindingsPanel from './components/BindingsPanel.vue'
const route = useRoute()
const serverId = computed(() => String(route.params.serverId ?? ''))
const tabs = [
  { id: 'overview', title: '概况', icon: Gauge, component: ServerOverview },
  { id: 'credentials', title: '接入与凭据', icon: PlugZap, component: ServerCredentials },
  { id: 'groups', title: '会话关联', icon: MessagesSquare, component: ServerGroups },
  { id: 'commands', title: '命令与权限', icon: SquareTerminal, component: ServerCommands },
  { id: 'bindings', title: '玩家绑定', icon: Users, component: BindingsPanel },
  { id: 'capabilities', title: '能力与扩展', icon: Boxes, component: ServerCapabilities },
  { id: 'resources', title: '模板与插件', icon: Boxes, component: ServerResources },
  { id: 'settings', title: '服务器设置', icon: Settings2, component: ServerSettings },
]
const section = computed(() => tabs.find(tab => tab.id === route.params.section) ?? tabs[0]!)
const server = useQuery({ queryKey: computed(() => ['server', serverId.value]), queryFn: () => api.server(serverId.value), refetchInterval: 10000 })
const snapshot = useQuery({ queryKey: computed(() => ['bridge-snapshot', serverId.value]), queryFn: () => api.bridgeSnapshot(serverId.value), refetchInterval: 10000, retry: false })
const refresh = useAction()
async function refreshState() {
  await refresh.run('刷新服务器状态', async () => {
    const [data] = await Promise.all([api.bridgeSnapshot(serverId.value, true), server.refetch({ throwOnError: true })])
    snapshotClient.setQueryData(['bridge-snapshot', serverId.value], data)
  }, '服务器状态已更新')
}
const snapshotClient = useQueryClient()
const address = computed(() => { try { const config = JSON.parse(server.data.value?.detail ?? '{}'); return config.address || [config.host, config.port].filter(Boolean).join(':') || '未设置地址' } catch { return '未设置地址' } })
const state = computed(() => snapshot.data.value?.connection.state ?? server.data.value?.bridge.state ?? 'unavailable')
const statusLabel = computed(() => ({ online: '插件已接入', offline: '等待插件接入', unavailable: 'Bridge 状态不可用' })[state.value] ?? '连接异常')
const positions = new Map<string, number>()
const scrollKey = computed(() => `${serverId.value}:${section.value.id}`)
watch(scrollKey, (_current, previous) => { positions.set(previous, window.scrollY) }, { flush: 'sync' })
function restoreScroll() {
  window.scrollTo({ top: positions.get(scrollKey.value) ?? 0, behavior: 'instant' })
}
// 窄屏分区导航是横向滚动的；分区变化或导航首次渲染后把当前分区滚到可见区域。
const instanceNav = useTemplateRef<HTMLElement>('instanceNav')
async function revealActiveSection() {
  await nextTick()
  const nav = instanceNav.value
  const active = nav?.querySelector<HTMLElement>('a.active')
  if (!nav || !active || nav.scrollWidth <= nav.clientWidth + 1) return
  nav.scrollTo({ left: Math.max(0, active.offsetLeft - 12), behavior: 'smooth' })
}
// immediate 覆盖直达分区链接；server 数据到达后导航才渲染，需要再执行一次。
watch([() => section.value.id, () => server.data.value?.id], revealActiveSection, { immediate: true, flush: 'post' })
</script>

<template>
  <section class="page server-detail instance-workspace">
    <RouterLink to="/servers" class="back-link"><ArrowLeft :size="14" />服务器列表</RouterLink>
    <header class="instance-heading">
      <div class="instance-identity"><span class="instance-icon"><Server :size="25" /></span><div><h1>{{ server.data.value?.name ?? '服务器详情' }}</h1><p><code>{{ address }}</code><span class="status-pill" :class="`tone-${state}`"><i />{{ statusLabel }}</span></p></div></div>
      <div class="row-actions"><ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refreshState"><RefreshCw :size="15" />刷新状态</ActionButton><RouterLink :to="{ path: '/logs', query: { serverId } }" class="button button-secondary"><ScrollText :size="15" />运行日志</RouterLink></div>
    </header>
    <div v-if="server.isError.value" class="inline-error" role="alert">{{ server.error.value?.message }}<ActionButton :busy="refresh.pending.value" @click="refreshState">重试</ActionButton></div>
    <div v-else-if="server.isPending.value" class="loading-card" role="status" aria-label="正在读取服务器工作区"><span class="skeleton skeleton-title"></span><span class="skeleton skeleton-row"></span><span class="skeleton skeleton-row"></span></div>
    <div v-else-if="server.data.value" class="instance-body">
      <nav ref="instanceNav" class="instance-nav" aria-label="服务器功能"><RouterLink v-for="tab in tabs" :key="tab.id" :to="`/servers/${serverId}/${tab.id}`" :class="{ active: section.id === tab.id }" :aria-current="section.id === tab.id ? 'page' : undefined"><component :is="tab.icon" :size="15" aria-hidden="true" />{{ tab.title }}</RouterLink></nav>
      <div class="instance-content">
        <p v-if="snapshot.isError.value" class="inline-error" role="alert">插件快照读取失败：{{ snapshot.error.value?.message }}。可刷新状态重试。</p>
        <Transition name="section" mode="out-in" @after-enter="restoreScroll"><KeepAlive><component :is="section.component" :key="`${serverId}:${section.id}`" :server="server.data.value" :server-id="serverId" :snapshot="snapshot.data.value" /></KeepAlive></Transition>
      </div>
    </div>
  </section>
</template>
