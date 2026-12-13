<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { computed, onBeforeUnmount, shallowRef, watch } from 'vue'
import { useRoute, useRouter, RouterLink, RouterView } from 'vue-router'
import { ChevronRight, CircleDot, ExternalLink, GitBranch, Image, LayoutDashboard, LogOut, Monitor, Moon, Puzzle, RadioTower, ScrollText, Server, Sun } from '@lucide/vue'
import { useAuthStore } from '../app/auth'
import { useAction } from '../shared/ui/feedback'
import { useColorMode } from '../shared/ui/colorMode'
import type { ColorMode } from '../shared/ui/colorMode'
import { api } from '../shared/api'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const logoutAction = useAction()
const colorMode = useColorMode()
const drawer = shallowRef(false)
const serversExpanded = shallowRef(true)
const selectedServer = computed(() => String(route.params.serverId ?? ''))
const serverList = computed(() => servers.data.value ?? [])
const sectionTitles: Record<string, string> = { overview: '概况', credentials: '接入与凭据', groups: '会话关联', commands: '命令与权限', bindings: '玩家绑定', capabilities: '能力与扩展', resources: '模板与插件', settings: '服务器设置' }
const pageTitle = computed(() => route.meta.title ?? (route.path.includes('/servers/') ? '服务器工作区' : route.path.includes('adapters') ? '适配器 / 群组' : route.path.includes('templates') ? '图片模板' : route.path.includes('plugins') ? '插件' : route.path.includes('logs') ? '运行日志' : route.path.includes('servers') ? '服务器列表' : '概览'))
const documentTitle = computed(() => {
  if (!selectedServer.value) return `${pageTitle.value} · EasybotCE`
  const serverName = serverList.value.find(item => item.id === selectedServer.value)?.name ?? '服务器'
  return `${sectionTitles[String(route.params.section ?? 'overview')] ?? '服务器工作区'} · ${serverName} · EasybotCE`
})
watch(documentTitle, title => { document.title = title }, { immediate: true })
const themeOptions = [
  { value: 'system', label: '跟随系统', icon: Monitor },
  { value: 'light', label: '白天', icon: Sun },
  { value: 'dark', label: '暗夜', icon: Moon },
] satisfies { value: ColorMode; label: string; icon: typeof Monitor }[]

watch(() => route.fullPath, () => {
  drawer.value = false
  if (selectedServer.value) serversExpanded.value = true
})
// 移动端抽屉打开时锁定页面滚动，关闭后恢复。
watch(drawer, open => {
  document.body.style.overflow = open ? 'hidden' : ''
})
// 抽屉只在窄屏生效；放大到桌面宽度时必须复位，否则页面滚动会一直被锁住。
const narrow = window.matchMedia('(max-width: 640px)')
function onViewportChange(event: MediaQueryListEvent) {
  if (!event.matches) drawer.value = false
}
narrow.addEventListener('change', onViewportChange)
onBeforeUnmount(() => {
  narrow.removeEventListener('change', onViewportChange)
  document.body.style.overflow = ''
})
async function logout() {
  await logoutAction.run('退出登录', async () => {
    await auth.logout()
    await router.replace('/login')
  }, '已退出登录')
}
</script>

<template>
  <div class="console-layout">
  <a class="skip-link" href="#main-content">跳到主要内容</a>
  <div class="console-frame" @keydown.esc="drawer = false">
    <aside id="main-rail" class="rail" :class="{ 'rail-open': drawer }">
      <RouterLink to="/overview" class="brand"><span class="brand-mark"><img src="/brand.svg" alt="" class="brand-logo" /></span><span><b>EasybotCE</b><small>运营控制台</small></span></RouterLink>
      <nav aria-label="主导航">
        <span class="nav-caption">工作区</span>
        <RouterLink to="/overview" class="nav-link"><LayoutDashboard :size="17" aria-hidden="true" />概览</RouterLink>
        <RouterLink to="/adapters" class="nav-link"><RadioTower :size="17" aria-hidden="true" />适配器 / 群组</RouterLink>
        <RouterLink to="/templates" class="nav-link"><Image :size="17" aria-hidden="true" />图片模板</RouterLink>
        <RouterLink to="/plugins" class="nav-link"><Puzzle :size="17" aria-hidden="true" />插件</RouterLink>
        <div class="nav-caption nav-caption-row">
          <button type="button" class="nav-disclosure" :aria-expanded="serversExpanded" aria-controls="rail-servers" @click="serversExpanded = !serversExpanded"><ChevronRight :size="14" :class="{ expanded: serversExpanded }" aria-hidden="true" /><Server :size="13" aria-hidden="true" /><span>服务器</span><span v-if="servers.data.value" class="nav-count">{{ serverList.length }}</span></button>
          <RouterLink to="/servers" aria-label="管理服务器与添加服务器" title="管理 / 添加服务器" class="plus-link">＋</RouterLink>
        </div>
        <div id="rail-servers" class="nav-server-collapse" :class="{ expanded: serversExpanded }" :inert="!serversExpanded">
          <div class="nav-server-list">
            <p v-if="servers.isPending.value" class="nav-empty" role="status">正在读取服务器…</p>
            <div v-else-if="servers.isError.value" class="nav-empty" role="alert"><p>服务器列表读取失败</p><button type="button" class="text-link" :disabled="servers.isFetching.value" :aria-busy="servers.isFetching.value" @click="servers.refetch()">{{ servers.isFetching.value ? '正在重试…' : '重试' }}</button><RouterLink to="/servers" class="text-link">进入服务器管理 →</RouterLink></div>
            <div v-else-if="serverList.length === 0" class="nav-empty"><p>还没有服务器</p><RouterLink to="/servers" class="text-link">添加第一台服务器 →</RouterLink></div>
            <RouterLink v-for="server in serverList" :key="server.id" :to="`/servers/${server.id}/overview`" class="server-nav" :class="{ current: selectedServer === server.id }" :aria-current="selectedServer === server.id ? 'page' : undefined"><CircleDot :size="13" aria-hidden="true" /><span>{{ server.name }}</span><i :class="`state-${server.bridge.state}`" :title="server.bridge.state === 'online' ? 'Bridge 已连接' : 'Bridge 未连接'"></i></RouterLink>
            <RouterLink v-if="serverList.length" to="/servers" class="server-nav server-manage">管理全部服务器 →</RouterLink>
          </div>
        </div>
        <RouterLink to="/logs" class="nav-link nav-bottom"><ScrollText :size="17" aria-hidden="true" />运行日志</RouterLink>
      </nav>
      <a class="rail-repo" href="https://github.com/EasybotCE/Core" target="_blank" rel="noopener noreferrer" title="https://github.com/EasybotCE/Core" aria-label="在 GitHub 打开 EasybotCE/Core 仓库"><GitBranch :size="16" aria-hidden="true" /><span>github.com/EasybotCE/Core</span><ExternalLink :size="13" aria-hidden="true" /></a>
      <div class="rail-foot"><span>管理控制台</span><button type="button" :title="logoutAction.pending.value ? '正在退出…' : '退出登录'" aria-label="退出登录" :disabled="logoutAction.pending.value" :aria-busy="logoutAction.pending.value" @click="logout"><LogOut :size="16" /></button></div>
    </aside>
    <main id="main-content" class="workspace" tabindex="-1">
      <header class="topbar">
        <button type="button" class="menu-button" :aria-label="drawer ? '关闭导航' : '打开导航'" :aria-expanded="drawer" aria-controls="main-rail" @click="drawer = !drawer">☰</button>
        <div class="crumb">EasybotCE <ChevronRight :size="14" /> <span>{{ pageTitle }}</span></div>
        <div class="top-actions">
          <div class="theme-control" role="group" aria-label="外观主题">
            <button v-for="option in themeOptions" :key="option.value" type="button" class="theme-option" :class="{ active: colorMode.mode.value === option.value }" :aria-pressed="colorMode.mode.value === option.value" :aria-label="option.label" :title="option.label" @click="colorMode.setMode(option.value)"><component :is="option.icon" :size="15" aria-hidden="true" /><span>{{ option.label }}</span></button>
          </div>
        </div>
      </header>
      <RouterView v-slot="{ Component, route: childRoute }"><Transition name="page" mode="out-in"><component :is="Component" :key="childRoute.params.serverId ? `server:${childRoute.params.serverId}` : childRoute.path" /></Transition></RouterView>
    </main>
  </div>
  <Transition name="scrim"><button v-if="drawer" class="drawer-scrim" aria-label="关闭导航" @click="drawer = false"></button></Transition>
  </div>
</template>
