<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { RouterLink } from 'vue-router'
import { Activity, ArrowUpRight, Plus, RadioTower, Server } from '@lucide/vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import LogMessage from '../../shared/ui/LogMessage.vue'
import { useAction } from '../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../shared/ui/relativeTime'
import { api } from '../../shared/api'
const refresh = useAction()
const dashboard = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard })
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const onlineServers = computed(() => (servers.data.value ?? []).filter(server => server.bridge.state === 'online').length)
function reload() { return refresh.run('刷新概览', () => Promise.all([dashboard.refetch({ throwOnError: true }), servers.refetch({ throwOnError: true }), adapters.refetch({ throwOnError: true })])) }
function stateLabel(state: string) { return ({ online: '在线', offline: '离线', unavailable: '未连接', connected: '已连接', stopped: '已停止', failed: '异常', reconnecting: '重连中', starting: '启动中' } as Record<string, string>)[state] ?? state }
</script>

<template>
  <section class="page overview-page">
    <header class="page-heading">
      <div>
        <span class="eyebrow">Control room</span>
        <h1>概览</h1>
        <p>查看接入状态与需要关注的服务器。</p>
      </div>
      <RouterLink to="/servers" class="button button-primary"><Plus :size="16" aria-hidden="true" />添加服务器</RouterLink>
    </header>
    <div v-if="dashboard.isError.value || servers.isError.value" class="inline-error" role="alert">{{ (dashboard.error.value || servers.error.value)?.message }} <ActionButton :busy="refresh.pending.value" @click="reload">重试</ActionButton></div>
    <div class="summary-strip">
      <div><span>服务器</span><strong>{{ servers.data.value?.length ?? '—' }}</strong><small>{{ onlineServers }} 台已接入</small></div>
      <div><span>适配器</span><strong>{{ adapters.data.value?.length ?? '—' }}</strong><small>平台连接配置</small></div>
      <div><span>服务运行</span><strong class="uptime">{{ dashboard.data.value?.uptime ?? '—' }}</strong><small>当前进程运行时间</small></div>
      <div><span>近期事件</span><strong>{{ dashboard.data.value?.recent?.length ?? '—' }}</strong><small>最新运行记录</small></div>
    </div>
    <div class="overview-columns">
      <section class="sheet server-overview">
        <header class="section-heading">
          <div><h2>服务器</h2><p>Bridge 状态与最近连接情况</p></div>
          <RouterLink to="/servers" class="text-link">全部服务器 <ArrowUpRight :size="15" aria-hidden="true" /></RouterLink>
        </header>
        <div v-if="servers.isPending.value" class="loading-line">正在读取服务器状态…</div>
        <div v-else-if="!servers.data.value?.length" class="empty-state">
          <Server :size="22" aria-hidden="true" />
          <b>尚未添加服务器</b>
          <p>添加服务器后，可在详情中配置群组、命令和绑定策略。</p>
          <RouterLink to="/servers" class="button button-secondary">添加第一台服务器</RouterLink>
        </div>
        <ul v-else class="server-summary-list">
          <li v-for="item in servers.data.value" :key="item.id">
            <RouterLink :to="`/servers/${item.id}/overview`" class="server-row">
              <span class="server-glyph" aria-hidden="true"><Server :size="17" /></span>
              <span class="server-name"><b>{{ item.name }}</b><small>{{ item.groupCount }} 个群组 · {{ item.bridge.state === 'online' && item.bridge.playersKnown ? `${item.bridge.onlinePlayers} 位在线玩家` : '玩家人数未知' }}</small></span>
              <span class="status-pill" :class="`tone-${item.bridge.state}`"><i />{{ stateLabel(item.bridge.state) }}</span>
              <ArrowUpRight :size="15" class="row-arrow" aria-hidden="true" />
            </RouterLink>
          </li>
        </ul>
      </section>
      <section class="sheet activity-sheet">
        <header class="section-heading">
          <div><h2>最近活动</h2><p>来自服务日志的最新事件</p></div>
          <RouterLink to="/logs" class="text-link">运行日志 <ArrowUpRight :size="15" aria-hidden="true" /></RouterLink>
        </header>
        <ul v-if="dashboard.data.value?.recent?.length" class="activity-list">
          <li v-for="(log, index) in dashboard.data.value.recent" :key="`${log.time}-${index}`" class="activity-row">
            <i :class="`level-${log.level.toLowerCase()}`" aria-hidden="true"></i>
            <div><b><LogMessage :text="log.message" /></b><small>{{ log.source }}</small></div>
            <time :datetime="log.time" :title="absoluteTime(log.time)">{{ relativeTime(log.time) || absoluteTime(log.time) }}</time>
          </li>
        </ul>
        <div v-else class="empty-state"><Activity :size="22" aria-hidden="true" /><b>暂时没有新事件</b><p>服务事件会显示在这里。</p></div>
      </section>
    </div>
    <RouterLink to="/adapters" class="adapter-shortcut"><span><RadioTower :size="19" aria-hidden="true" /></span><div><b>适配器 / 群组</b><small>管理平台连接，查看已发现的群组和频道</small></div><ArrowUpRight :size="17" aria-hidden="true" /></RouterLink>
  </section>
</template>
