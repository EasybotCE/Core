<script setup lang="ts">
import { computed } from 'vue'
import type { BridgeSnapshot, ServerView, SnapshotBlock } from '../../../shared/api'

const props = defineProps<{ server: ServerView; snapshot?: BridgeSnapshot }>()
const snapshot = computed(() => props.snapshot?.serverId === props.server.id ? props.snapshot : undefined)
const profileSchema = [
  { key: 'serverName', label: '服务器名称', aliases: ['server_name', 'serverName'] },
  { key: 'serverVersion', label: '服务器版本', aliases: ['server_version', 'serverVersion'] },
  { key: 'pluginVersion', label: '插件版本', aliases: ['plugin_version', 'pluginVersion'] },
  { key: 'commandSupported', label: '命令支持', aliases: ['is_command_supported', 'command_supported', 'isCommandSupported', 'commandSupported'] },
  { key: 'papiSupported', label: 'PlaceholderAPI 支持', aliases: ['is_papi_supported', 'papi_supported', 'isPapiSupported', 'papiSupported'] },
  { key: 'hasGeyser', label: 'Geyser', aliases: ['has_geyser', 'hasGeyser'] },
  { key: 'hasFloodgate', label: 'Floodgate', aliases: ['has_floodgate', 'hasFloodgate'] },
  { key: 'hasSkinsRestorer', label: 'SkinsRestorer', aliases: ['has_skins_restorer', 'hasSkinsRestorer'] },
  { key: 'onlineMode', label: '正版验证', aliases: ['is_online_mode', 'online_mode', 'isOnlineMode', 'onlineMode'] },
  { key: 'debug', label: '调试模式', aliases: ['debug'] },
  { key: 'syncMessageMode', label: '消息同步模式', aliases: ['sync_message_mode', 'syncMessageMode'] },
]
const profileKeys = new Set(profileSchema.flatMap(field => field.aliases))
const stateLabels: Record<string, string> = {
  ready: '已取得数据', partial: '部分数据可用', offline: '等待插件接入',
  unavailable: '暂不可用', unknown: '等待插件上报', unsupported: '插件不支持',
  error: '读取失败', timeout: '请求超时', stale: '最近缓存', cached: '最近缓存',
  loading: '正在读取', pending: '等待插件上报', empty: '暂无数据',
}
function stateLabel(state?: string) {
  return state ? stateLabels[state] ?? `状态：${state}` : '等待快照数据'
}
function blockNote(block?: { state: string; error: string | null }) {
  if (!block) return '尚未取得快照，等待 Core 提供插件上报结果。'
  if (block.state === 'offline') return '插件离线，等待插件接入；已有数据仅表示最近取得的结果。'
  if (block.state === 'unsupported') return '游戏插件未提供此查询。'
  if (block.state === 'error' || block.state === 'timeout') return '本项读取失败，其他数据块仍可独立查看。'
  if (block.state === 'partial') return '目前仅有部分数据，以插件实际返回的字段为准。'
  if (block.state === 'cached' || block.state === 'stale') return '显示最近缓存，当前实时结果尚不可用。'
  if (block.state === 'unavailable') return '当前无法取得此项数据。'
  if (block.state !== 'ready') return '等待插件上报，以插件实际返回的结果为准。'
  return ''
}
function displayValue(value: unknown) {
  if (value === null || value === undefined) return '等待插件上报'
  if (value === true) return '是'
  if (value === false) return '否'
  if (typeof value === 'object') return JSON.stringify(value, null, 2)
  if (value === '') return '空字符串'
  return String(value)
}
const profileFields = computed(() => {
  const data = snapshot.value?.profile.data
  const known = profileSchema.map(field => ({
    key: field.key,
    label: field.label,
    value: displayValue(field.aliases.map(key => data?.[key]).find(value => value !== null && value !== undefined)),
  }))
  const extra = Object.entries(data ?? {}).filter(([key]) => !profileKeys.has(key))
    .map(([key, value]) => ({ key, label: key, value: displayValue(value) }))
  return [...known, ...extra]
})
const collections = computed<{ id: string; title: string; description: string; block: SnapshotBlock | undefined }[]>(() => [
  { id: 'extensions', title: '扩展', description: '插件返回的扩展条目。', block: snapshot.value?.extensions },
  { id: 'installed-plugins', title: '已安装插件', description: '游戏服务器插件列表，查询支持状态单独展示。', block: snapshot.value?.installedPlugins },
])
const capabilityLabels: Record<string, string> = { supported: '支持', unsupported: '不支持', unknown: '未知' }
const capabilities = computed(() => (snapshot.value?.capabilities.items ?? []).map(item => ({
  ...item, stateLabel: capabilityLabels[item.state] ?? `状态：${item.state}`,
})))
</script>

<template>
  <div class="capabilities-workspace">
    <p class="capability-intro muted">以下为 {{ server.name }} 的插件上报结果。各项数据独立读取，能力状态以插件返回为准。</p>
    <section class="work-card" aria-labelledby="plugin-profile-title">
      <header class="card-heading"><div><h2 id="plugin-profile-title">插件画像</h2><p>服务器环境与插件支持情况。</p></div><span class="status-pill">{{ stateLabel(snapshot?.profile.state) }}</span></header>
      <div class="card-body capability-body">
        <p v-if="blockNote(snapshot?.profile)" class="muted" role="status">{{ blockNote(snapshot?.profile) }}</p>
        <p v-if="snapshot?.profile.error" class="inline-error" role="alert">{{ snapshot.profile.error }}</p>
        <dl class="profile-grid">
          <div v-for="field in profileFields" :key="field.key" class="profile-field"><dt>{{ field.label }}</dt><dd>{{ field.value }}</dd></div>
        </dl>
        <small class="source-label">来源：{{ snapshot?.profile.source || '尚未提供' }}</small>
      </div>
    </section>

    <section class="work-card" aria-labelledby="plugin-capabilities-title">
      <header class="card-heading"><div><h2 id="plugin-capabilities-title">能力</h2><p>插件上报的能力与查询支持状态。</p></div><span class="status-pill">{{ stateLabel(snapshot?.capabilities.state) }}</span></header>
      <div class="card-body capability-body">
        <p v-if="blockNote(snapshot?.capabilities)" class="muted" role="status">{{ blockNote(snapshot?.capabilities) }}</p>
        <p v-if="snapshot?.capabilities.error" class="inline-error" role="alert">{{ snapshot.capabilities.error }}</p>
        <ul v-if="capabilities.length" class="capability-list" aria-label="插件上报的能力列表">
          <li v-for="item in capabilities" :key="item.id" class="capability-row">
            <div class="capability-name"><b>{{ item.label || item.id }}</b><code>{{ item.id }}</code><small class="source-label">来源：{{ item.source || '尚未提供' }}</small></div>
            <span class="capability-state" :class="{ 'is-supported': item.state === 'supported' }">{{ item.stateLabel }}</span>
          </li>
        </ul>
        <p v-else class="muted">{{ snapshot?.capabilities.state === 'ready' ? '插件返回的能力列表为空。' : '暂无能力条目。' }}</p>
        <small class="source-label">来源：{{ snapshot?.capabilities.source || '尚未提供' }}</small>
      </div>
    </section>

    <section v-for="collection in collections" :key="collection.id" class="work-card" :aria-labelledby="`${collection.id}-title`">
      <header class="card-heading"><div><h2 :id="`${collection.id}-title`">{{ collection.title }}</h2><p>{{ collection.description }}</p></div><span class="status-pill">{{ stateLabel(collection.block?.state) }}</span></header>
      <div class="card-body capability-body">
        <p v-if="blockNote(collection.block)" class="muted" role="status">{{ blockNote(collection.block) }}</p>
        <p v-if="collection.block?.error" class="inline-error" role="alert">{{ collection.block.error }}</p>
        <ul v-if="collection.block?.items.length" class="reported-list" :aria-label="collection.title">
          <li v-for="(item, index) in collection.block.items" :key="index"><pre class="reported-item">{{ displayValue(item) }}</pre></li>
        </ul>
        <p v-else-if="collection.block?.state === 'unsupported'" class="muted">{{ collection.id === 'installed-plugins' ? '现有游戏插件未提供已安装插件查询，无法获取该列表。' : '游戏插件未提供此查询，无法获取该列表。' }}</p>
        <p v-else class="muted">{{ collection.block?.state === 'ready' ? `插件返回的${collection.title}列表为空。` : `暂无${collection.title}条目。` }}</p>
        <small class="source-label">来源：{{ collection.block?.source || '尚未提供' }}</small>
      </div>
    </section>
  </div>
</template>

<style scoped>
.capabilities-workspace { display: grid; gap: 18px; }
.capability-intro { margin: 0; line-height: 1.7; }
.capability-body { display: grid; gap: 16px; }
.capability-body p { margin: 0; line-height: 1.7; }
.profile-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px 24px; margin: 0; }
.profile-field { display: grid; align-content: start; gap: 7px; min-width: 0; }
.profile-field dt, .source-label { color: var(--text-subtle); font-size: 12px; }
.profile-field dd { margin: 0; overflow-wrap: anywhere; white-space: pre-wrap; }
.capability-list, .reported-list { list-style: none; margin: 0; padding: 0; }
.capability-row { display: flex; align-items: start; justify-content: space-between; gap: 20px; padding-block: 14px; border-bottom: 1px solid var(--line-soft); }
.capability-row:first-child { padding-top: 0; }
.capability-row:last-child { border-bottom: 0; padding-bottom: 0; }
.capability-name { display: grid; gap: 6px; min-width: 0; overflow-wrap: anywhere; }
.capability-name code { color: var(--text-subtle); font-size: 12px; }
.capability-state { white-space: nowrap; color: var(--text-subtle); }
.capability-state.is-supported { color: var(--accent-live); }
.reported-list { display: grid; gap: 10px; }
.reported-item { margin: 0; padding: 12px 14px; border: 1px solid var(--line-soft); border-radius: 6px; background: var(--surface-inset); font-size: 12px; white-space: pre-wrap; overflow-wrap: anywhere; line-height: 1.7; }
@media (max-width: 760px) { .profile-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 480px) { .profile-grid { grid-template-columns: minmax(0, 1fr); } .capability-row { flex-wrap: wrap; gap: 10px; } }
</style>
