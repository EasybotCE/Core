<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { RouterLink } from 'vue-router'
import { Activity, ArrowUpRight, Image, Plus, Puzzle, RadioTower, RefreshCw, Server } from '@lucide/vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import LogMessage from '../../shared/ui/LogMessage.vue'
import PageHeader from '../../shared/ui/PageHeader.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import StatusPill from '../../shared/ui/StatusPill.vue'
import { useAction } from '../../shared/ui/feedback'
import { absoluteTime, relativeTime } from '../../shared/ui/relativeTime'
import { resolveStatus } from '../../shared/ui/status'
import { elapsedSecondsSince, formatUptime, parseUptimeSeconds } from '../../shared/ui/uptime'
import { api } from '../../shared/api'

const refresh = useAction()
const dashboard = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard, refetchInterval: 30_000 })
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const onlineServers = computed(() => (servers.data.value ?? []).filter(server => server.bridge.state === 'online').length)

const nowMs = ref(Date.now())
const syncedAtMs = ref(Date.now())
const baseUptimeSeconds = ref<number | null>(null)
let uptimeTimer: ReturnType<typeof setInterval> | undefined

watch(
  () => [dashboard.data.value?.uptimeSeconds, dashboard.data.value?.uptime, dashboard.dataUpdatedAt.value] as const,
  ([seconds, raw]) => {
    const parsed = typeof seconds === 'number' && Number.isFinite(seconds) ? Math.max(0, Math.floor(seconds)) : parseUptimeSeconds(raw)
    if (parsed !== null) {
      baseUptimeSeconds.value = parsed
      syncedAtMs.value = dashboard.dataUpdatedAt.value > 0 ? dashboard.dataUpdatedAt.value : Date.now()
      nowMs.value = syncedAtMs.value
    }
  },
  { immediate: true },
)

onMounted(() => {
  uptimeTimer = setInterval(() => {
    nowMs.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  clearInterval(uptimeTimer)
})

const liveUptime = computed(() => {
  if (baseUptimeSeconds.value === null) return dashboard.data.value?.uptime ?? '—'
  const delta = elapsedSecondsSince(nowMs.value, syncedAtMs.value)
  return formatUptime(baseUptimeSeconds.value + delta)
})

const startedAtText = computed(() => {
  const raw = dashboard.data.value?.startedAt
  return raw ? `启动于 ${absoluteTime(raw)}` : '当前进程运行时间'
})

function reload() {
  return refresh.run('刷新概览', () =>
    Promise.all([
      dashboard.refetch({ throwOnError: true }),
      servers.refetch({ throwOnError: true }),
      adapters.refetch({ throwOnError: true }),
    ]),
  )
}
</script>

<template>
  <section class="page overview-page">
    <PageHeader eyebrow="Control room" title="概览" description="查看接入状态与需要关注的服务器。">
      <template #actions>
        <ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="reload">
          <RefreshCw :size="15" aria-hidden="true" />
          刷新
        </ActionButton>
        <RouterLink to="/servers" class="button button-primary">
          <Plus :size="16" aria-hidden="true" />
          添加服务器
        </RouterLink>
      </template>
    </PageHeader>

    <div class="summary-strip">
      <div><span>服务器</span><strong>{{ servers.data.value?.length ?? '—' }}</strong><small>{{ onlineServers }} 台已接入</small></div>
      <div><span>适配器</span><strong>{{ adapters.data.value?.length ?? '—' }}</strong><small>平台连接配置</small></div>
      <div><span>服务运行</span><strong class="uptime" :title="startedAtText">{{ liveUptime }}</strong><small>{{ startedAtText }}</small></div>
      <div><span>近期事件</span><strong>{{ dashboard.data.value?.recent?.length ?? '—' }}</strong><small>最新运行记录</small></div>
    </div>

    <div class="overview-columns">
      <section class="sheet server-overview">
        <header class="section-heading">
          <div>
            <h2>服务器</h2>
            <p>Bridge 状态与最近连接情况</p>
          </div>
          <RouterLink to="/servers" class="text-link">
            全部服务器
            <ArrowUpRight :size="15" aria-hidden="true" />
          </RouterLink>
        </header>
        <StateBlock
          :loading="servers.isPending.value"
          :skeleton="true"
          loading-text="正在读取服务器状态…"
          :error="servers.isError.value ? (servers.error.value?.message || '读取服务器失败') : ''"
          :empty="!servers.data.value?.length"
          empty-title="尚未添加服务器"
          empty-description="添加服务器后，可在详情中配置群组、命令和绑定策略。"
          :retrying="servers.isFetching.value"
          @retry="servers.refetch()"
        >
          <template #empty-icon><Server :size="22" aria-hidden="true" /></template>
          <template #empty-action>
            <RouterLink to="/servers" class="button button-secondary">添加第一台服务器</RouterLink>
          </template>
          <ul class="server-summary-list">
            <li v-for="item in servers.data.value" :key="item.id">
              <RouterLink :to="`/servers/${item.id}/overview`" class="server-row">
                <span class="server-glyph" aria-hidden="true"><Server :size="17" /></span>
                <span class="server-name">
                  <b>{{ item.name }}</b>
                  <small>{{ item.groupCount }} 个群组 · {{ item.bridge.state === 'online' && item.bridge.playersKnown ? `${item.bridge.onlinePlayers} 位在线玩家` : '玩家人数未知' }}</small>
                </span>
                <StatusPill v-bind="resolveStatus(item.bridge.state)" />
                <ArrowUpRight :size="15" class="row-arrow" aria-hidden="true" />
              </RouterLink>
            </li>
          </ul>
        </StateBlock>
      </section>

      <section class="sheet activity-sheet">
        <header class="section-heading">
          <div>
            <h2>最近活动</h2>
            <p>来自服务日志的最新事件</p>
          </div>
          <RouterLink to="/logs" class="text-link">
            运行日志
            <ArrowUpRight :size="15" aria-hidden="true" />
          </RouterLink>
        </header>
        <StateBlock
          :loading="dashboard.isPending.value"
          :skeleton="true"
          loading-text="正在读取最近活动…"
          :error="dashboard.isError.value ? (dashboard.error.value?.message || '读取最近活动失败') : ''"
          :empty="!dashboard.data.value?.recent?.length"
          empty-title="暂时没有新事件"
          empty-description="服务事件会显示在这里。"
          :retrying="dashboard.isFetching.value"
          @retry="dashboard.refetch()"
        >
          <template #empty-icon><Activity :size="22" aria-hidden="true" /></template>
          <ul class="activity-list">
            <li v-for="(log, index) in dashboard.data.value?.recent" :key="`${log.time}-${index}`" class="activity-row">
              <i :class="`level-${log.level.toLowerCase()}`" aria-hidden="true"></i>
              <div>
                <b><LogMessage :text="log.message" /></b>
                <small>{{ log.source }}</small>
              </div>
              <time :datetime="log.time" :title="absoluteTime(log.time)">{{ relativeTime(log.time) || absoluteTime(log.time) }}</time>
            </li>
          </ul>
        </StateBlock>
      </section>
    </div>

    <div class="shortcut-grid">
      <RouterLink to="/adapters" class="adapter-shortcut">
        <span><RadioTower :size="19" aria-hidden="true" /></span>
        <div>
          <b>适配器 / 群组</b>
          <small>管理平台连接，查看已发现的群组和频道</small>
        </div>
        <ArrowUpRight :size="17" class="row-arrow" aria-hidden="true" />
      </RouterLink>
      <RouterLink to="/plugins" class="adapter-shortcut">
        <span><Puzzle :size="19" aria-hidden="true" /></span>
        <div>
          <b>插件</b>
          <small>导入与管理全局插件，按服务器授予权限与配置</small>
        </div>
        <ArrowUpRight :size="17" class="row-arrow" aria-hidden="true" />
      </RouterLink>
      <RouterLink to="/templates" class="adapter-shortcut">
        <span><Image :size="19" aria-hidden="true" /></span>
        <div>
          <b>图片模板</b>
          <small>导入与调试图片模板，支持预览、草稿与版本回滚</small>
        </div>
        <ArrowUpRight :size="17" class="row-arrow" aria-hidden="true" />
      </RouterLink>
    </div>
  </section>
</template>
