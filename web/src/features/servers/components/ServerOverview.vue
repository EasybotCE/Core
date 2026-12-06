<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { Users, RadioTower, Network, Clock3, RefreshCw } from '@lucide/vue'
import { api, type BridgeSnapshot, type ServerView } from '../../../shared/api'
import { useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import LogMessage from '../../../shared/ui/LogMessage.vue'
import { tokenizeLog } from '../../../shared/ui/logHighlight'
const props = defineProps<{ server: ServerView; snapshot?: BridgeSnapshot }>()
const paused = ref(false), follow = ref(true), output = ref<HTMLElement>()
const logs = useQuery({ queryKey: computed(() => ['server-events', props.server.id]), queryFn: () => api.logs(`serverId=${encodeURIComponent(props.server.id)}`), refetchInterval: computed(() => paused.value ? false : 5000) })
const refresh = useAction(), copy = useAction()
const connection = computed(() => props.snapshot?.connection ?? props.server.bridge)
const online = computed(() => connection.value.state === 'online')
const playerCount = computed(() => online.value ? (props.snapshot?.players.summary.online ?? (connection.value.playersKnown ? connection.value.onlinePlayers : null)) : null)
const events = computed(() => [...(logs.data.value?.items ?? [])].reverse())
const profile = computed(() => props.snapshot?.profile.data ?? {})
function time(value?: string) { return value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '尚未上报' }
function field(...names: string[]) { for (const key of names) { const value = profile.value[key]; if (value !== undefined && value !== null) return typeof value === 'boolean' ? (value ? '是' : '否') : String(value) }; return '未上报' }
function playerLabel(value: unknown) { if (typeof value === 'string') return value; if (value && typeof value === 'object') { const item = value as Record<string, unknown>; return String(item.player_name ?? item.name ?? item.playerName ?? item.player_uuid ?? item.uuid ?? '未命名玩家') }; return '未命名玩家' }
watch(events, async () => { if (follow.value) { await nextTick(); output.value?.scrollTo({ top: output.value.scrollHeight, behavior: 'auto' }) } })
function copyEvents() { return copy.run('复制服务器事件', () => navigator.clipboard.writeText(events.value.map(log => `${time(log.time)} [${log.level}] ${tokenizeLog(log.message).map(part => part.text).join('')}`).join('\n')), '事件已复制') }
</script>

<template>
  <div class="instance-overview">
    <div class="instance-metrics">
      <article class="metric-card"><Users :size="19" /><div><span>在线玩家</span><strong>{{ playerCount ?? '—' }}<small v-if="playerCount !== null">位</small></strong></div><i :class="online ? 'indicator-online' : 'indicator-offline'" /></article>
      <article class="metric-card"><Network :size="19" /><div><span>关联会话</span><strong>{{ server.groupCount }}<small>个</small></strong></div><RouterLink :to="`/servers/${server.id}/groups`" class="text-link">管理</RouterLink></article>
      <article class="metric-card"><RadioTower :size="19" /><div><span>Bridge 插件</span><strong class="metric-version">{{ connection.pluginVersion || '尚未上报' }}</strong></div></article>
      <article class="metric-card"><Clock3 :size="19" /><div><span>最近心跳</span><strong class="metric-time">{{ time(connection.lastSeenAt) }}</strong></div></article>
    </div>
    <div class="instance-grid">
      <section class="work-card instance-journal"><header class="card-heading"><div><h2>服务器控制台</h2><p>当前服务器的只读事件流</p></div><ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refresh.run('刷新服务器事件', () => logs.refetch({ throwOnError: true }))"><RefreshCw :size="14" />刷新</ActionButton></header>
        <div class="journal-toolbar"><span><i :class="online ? 'indicator-online' : 'indicator-offline'" />{{ online ? '插件已接入' : '等待插件接入' }}</span><div class="row-actions"><ActionButton :aria-pressed="paused" @click="paused = !paused">{{ paused ? '恢复更新' : '暂停更新' }}</ActionButton><ActionButton :aria-pressed="follow" @click="follow = !follow">{{ follow ? '跟随末尾：开' : '跟随末尾：关' }}</ActionButton><ActionButton :busy="copy.pending.value" :disabled="!events.length" @click="copyEvents">复制</ActionButton></div></div>
        <div ref="output" class="journal-output" aria-label="服务器事件日志" :aria-busy="logs.isFetching.value"><p v-if="logs.isPending.value" class="journal-placeholder">正在读取事件…</p><p v-else-if="logs.isError.value" class="inline-error" role="alert">{{ logs.error.value?.message }}</p><p v-else-if="!events.length" class="journal-placeholder">当前服务器暂无日志记录。</p><div v-for="(log, index) in events" :key="log.id || index" class="journal-line"><time>{{ new Date(log.time).toLocaleTimeString('zh-CN', { hour12: false }) }}</time><span :class="`level-${log.level.toLowerCase()}`">{{ log.level.toUpperCase() }}</span><p><LogMessage :text="log.message" /></p></div></div>
        <footer class="journal-footer"><span role="status">{{ paused ? '自动更新已暂停' : '每 5 秒自动更新' }}</span><RouterLink :to="{ path: '/logs', query: { serverId: server.id } }" class="text-link">完整日志 →</RouterLink></footer>
      </section>
      <aside class="instance-side">
        <section class="work-card"><header class="card-heading"><h2>插件上报画像</h2></header><p v-if="snapshot?.profile.error" class="inline-error" role="status">{{ snapshot.profile.error }}</p><dl class="instance-facts"><div><dt>游戏版本</dt><dd>{{ field('server_version') }}</dd></div><div><dt>命令执行</dt><dd>{{ field('command_supported', 'is_command_supported') }}</dd></div><div><dt>正版验证</dt><dd>{{ field('online_mode', 'is_online_mode') }}</dd></div><div><dt>PlaceholderAPI</dt><dd>{{ field('papi_supported', 'is_papi_supported') }}</dd></div><div><dt>Geyser</dt><dd>{{ field('has_geyser') }}</dd></div><div><dt>配置状态</dt><dd>{{ server.enabled ? '已启用' : '已停用' }}</dd></div></dl></section>
        <section class="work-card"><header class="card-heading"><h2>在线玩家</h2><span class="muted">{{ playerCount === null ? '人数未知' : `${playerCount} 位` }}</span></header><p v-if="snapshot?.players.error" class="inline-error" role="status">{{ snapshot.players.error }}</p><div v-if="snapshot?.players.summary.listKnown" class="quick-links"><span v-for="(player, index) in snapshot.players.items" :key="index">{{ playerLabel(player) }}</span><p v-if="!snapshot.players.items?.length" class="muted">当前没有在线玩家。</p></div><p v-else class="muted">{{ online ? '插件尚未提供完整玩家列表。' : '等待插件接入后获取玩家信息。' }}</p></section>
        <section class="work-card"><header class="card-heading"><h2>快捷配置</h2></header><div class="quick-links"><RouterLink :to="`/servers/${server.id}/credentials`">接入与凭据<span>→</span></RouterLink><RouterLink :to="`/servers/${server.id}/commands`">命令与权限<span>→</span></RouterLink><RouterLink :to="`/servers/${server.id}/bindings`">玩家绑定<span>→</span></RouterLink></div></section>
      </aside>
    </div>
  </div>
</template>
