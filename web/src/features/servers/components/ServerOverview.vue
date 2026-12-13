<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, useTemplateRef, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { RefreshCw } from '@lucide/vue'
import { api, type BridgeSnapshot, type ServerView } from '../../../shared/api'
import { useAction } from '../../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../../shared/ui/relativeTime'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StatusPill from '../../../shared/ui/StatusPill.vue'
import LogMessage from '../../../shared/ui/LogMessage.vue'
import { tokenizeLog } from '../../../shared/ui/logHighlight'

import { createConsoleHistory } from '../consoleHistory'

const props = defineProps<{ server: ServerView; snapshot?: BridgeSnapshot }>()
const paused = ref(false)
const follow = ref(true)
const output = ref<HTMLElement>()
const commandInput = useTemplateRef<HTMLInputElement>('commandInput')
const history = createConsoleHistory()
const sideOpen = shallowRef(false)
const clearedAt = shallowRef(0)
const refresh = useAction()
const copy = useAction()
const consoleAction = useAction()

const connection = computed(() => props.snapshot?.connection ?? props.server.bridge)
const online = computed(() => connection.value.state === 'online')
// 只取本服务器的事件；插件未接入时停止轮询，控制台保持为空。
const logs = useQuery({
  queryKey: computed(() => ['server-events', props.server.id]),
  queryFn: () => api.logs(`serverId=${encodeURIComponent(props.server.id)}`),
  refetchInterval: computed(() => paused.value || !online.value ? false : 5000),
  retry: false,
})
const playerCount = computed(() =>
  online.value ? (props.snapshot?.players.summary.online ?? (connection.value.playersKnown ? connection.value.onlinePlayers : null)) : null,
)
const events = computed(() => [...(logs.data.value?.items ?? [])].filter(log => !clearedAt.value || Date.parse(log.time) > clearedAt.value).reverse())
const profile = computed(() => props.snapshot?.profile.data ?? {})
// 心跳用相对时间显示，完整时间保留在 title 与读屏文案中。
const heartbeatRelative = computed(() => relativeTime(connection.value.lastSeenAt) || '尚无心跳')
const heartbeatAbsolute = computed(() => absoluteTime(connection.value.lastSeenAt, '尚无心跳'))
const playerList = computed(() => props.snapshot?.players.items ?? [])

// 控制台输入与本地回显：指令与结果只保留在页面内存，不写入持久日志。
const command = ref('')
const consoleEntries = ref<{ id: number; tone: 'input' | 'output' | 'error'; text: string; at: string }[]>([])
let entryId = 0
const commandSupport = computed(() => field('command_supported', 'is_command_supported'))
const commandHint = computed(() => {
  if (!online.value) return '插件未接入，暂不能执行服务器指令。'
  if (commandSupport.value === '否') return '当前插件未上报指令执行能力，发送可能被拒绝。'
  return ''
})

function pushEntry(tone: 'input' | 'output' | 'error', text: string) {
  consoleEntries.value = [
    ...consoleEntries.value.slice(-49),
    { id: ++entryId, tone, text, at: new Date().toLocaleTimeString('zh-CN', { hour12: false }) },
  ]
}

async function submitCommand() {
  const text = command.value.trim()
  if (!text || !online.value || consoleAction.pending.value) return
  history.add(text)
  pushEntry('input', text)
  const result = await consoleAction.run('执行服务器指令', () => api.serverConsole(props.server.id, text), '指令已执行')
  if (result.ok) {
    command.value = ''
    pushEntry('output', result.value.output || '（插件未返回输出）')
    await logs.refetch()
  } else {
    pushEntry('error', consoleAction.error.value || '指令执行失败')
  }
  await nextTick()
  if (commandInput.value?.getClientRects().length) commandInput.value.focus()
  if (follow.value) output.value?.scrollTo({ top: output.value.scrollHeight, behavior: 'auto' })
}

function clearOutput() { clearedAt.value = Date.now(); consoleEntries.value = [] }
function recall(direction: 'previous' | 'next') { command.value = history.move(direction, command.value) }
function commandKey(event: KeyboardEvent) {
  if (event.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  if (event.key === 'ArrowUp' || event.key === 'ArrowDown') { event.preventDefault(); recall(event.key === 'ArrowUp' ? 'previous' : 'next') }
}

function time(value?: string) {
  return absoluteTime(value, '尚未上报')
}

function field(...names: string[]) {
  for (const key of names) {
    const value = profile.value[key]
    if (value !== undefined && value !== null) {
      return typeof value === 'boolean' ? (value ? '是' : '否') : String(value)
    }
  }
  return '未上报'
}

function playerLabel(value: unknown) {
  if (typeof value === 'string') return value
  if (value && typeof value === 'object') {
    const item = value as Record<string, unknown>
    return String(item.player_name ?? item.name ?? item.playerName ?? item.player_uuid ?? item.uuid ?? '未命名玩家')
  }
  return '未命名玩家'
}

watch(events, async () => {
  if (follow.value) {
    await nextTick()
    output.value?.scrollTo({ top: output.value.scrollHeight, behavior: 'auto' })
  }
})

function copyEvents() {
  return copy.run('复制服务器事件', async () => {
    if (!navigator.clipboard) throw new Error('当前浏览器不支持剪贴板，请手动复制')
    await navigator.clipboard.writeText(
      events.value.map(log => `${time(log.time)} [${log.level}] ${tokenizeLog(log.message).map(part => part.text).join('')}`).join('\n'),
    )
  }, '事件已复制')
}
</script>

<template>
  <div class="instance-overview">
    <div class="instance-status-line">
      <span>在线玩家 <b>{{ playerCount ?? '未知' }}</b></span>
      <RouterLink :to="`/servers/${server.id}/groups`">关联会话 <b>{{ server.groupCount }}</b></RouterLink>
      <span>插件 <b>{{ connection.pluginVersion || '未上报' }}</b></span>
      <span :title="heartbeatAbsolute">心跳 <time v-if="connection.lastSeenAt" :datetime="connection.lastSeenAt">{{ heartbeatRelative }}</time><span v-else>未上报</span></span>
      <ActionButton size="sm" :aria-expanded="sideOpen" aria-controls="server-side" @click="sideOpen = !sideOpen">{{ sideOpen ? '收起玩家与画像' : '玩家与画像' }}</ActionButton>
    </div>

    <div class="instance-grid" :class="{ 'console-expanded': !sideOpen }">
      <section class="work-card instance-journal">
        <header class="card-heading">
          <div>
            <h2>服务器控制台</h2>
            <p>只显示本服务器的 Minecraft 事件；插件未上报时为空</p>
          </div>
          <ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refresh.run('刷新服务器事件', () => logs.refetch({ throwOnError: true }))">
            <RefreshCw :size="14" aria-hidden="true" />刷新
          </ActionButton>
        </header>

        <div class="journal-toolbar">
          <StatusPill :label="online ? '插件已接入' : '插件离线'" :tone="online ? 'online' : 'offline'" />
          <div class="row-actions">
            <ActionButton :aria-pressed="paused" @click="paused = !paused">{{ paused ? '恢复更新' : '暂停更新' }}</ActionButton>
            <ActionButton :aria-pressed="follow" @click="follow = !follow">{{ follow ? '跟随末尾：开' : '跟随末尾：关' }}</ActionButton>
            <ActionButton :disabled="consoleAction.pending.value || (!events.length && !consoleEntries.length)" @click="clearOutput">清空显示</ActionButton>
            <ActionButton :busy="copy.pending.value" :disabled="!events.length" @click="copyEvents">复制</ActionButton>
          </div>
        </div>

        <div ref="output" class="journal-output" aria-label="服务器控制台输出" :aria-busy="logs.isFetching.value">
          <p v-if="logs.isPending.value && online" class="journal-placeholder">正在读取事件…</p>
          <p v-else-if="logs.isError.value" class="inline-error" role="alert">{{ logs.error.value?.message }}</p>
          <p v-else-if="!events.length && !consoleEntries.length" class="journal-placeholder">
            {{ online ? '插件已接入，尚未上报 Minecraft 服务器日志。' : '插件未接入，暂无 Minecraft 服务器日志。' }}
          </p>
          <div v-for="(log, index) in events" :key="log.id || index" class="journal-line">
            <time :datetime="log.time" :title="absoluteTime(log.time)">{{ new Date(log.time).toLocaleTimeString('zh-CN', { hour12: false }) }}</time>
            <span :class="`level-${log.level.toLowerCase()}`">{{ log.level.toUpperCase() }}</span>
            <p><LogMessage :text="log.message" /></p>
          </div>
          <div v-for="entry in consoleEntries" :key="`console-${entry.id}`" class="journal-line console-line" :class="`is-${entry.tone}`">
            <time>{{ entry.at }}</time>
            <span class="console-kind">{{ entry.tone === 'input' ? '指令' : entry.tone === 'error' ? '错误' : '输出' }}</span>
            <p>{{ entry.text }}</p>
          </div>
        </div>

        <form class="console-command" @submit.prevent="submitCommand">
          <span class="console-prompt" aria-hidden="true">›</span>
          <input
            ref="commandInput"
            v-model="command"
            @keydown="commandKey"
            :disabled="!online || consoleAction.pending.value"
            :placeholder="online ? '输入服务器指令，例如 say 你好 或 list' : '插件未接入，无法执行指令'"
            aria-label="服务器控制台指令"
            autocomplete="off"
            spellcheck="false"
            maxlength="1000"
          >
          <ActionButton type="submit" variant="primary" :busy="consoleAction.pending.value" :disabled="!online || !command.trim()">发送</ActionButton>
        </form>
        <div class="console-history-controls">
          <ActionButton size="sm" :disabled="!online || consoleAction.pending.value" @click="recall('previous')">上一条</ActionButton>
          <ActionButton size="sm" :disabled="!online || consoleAction.pending.value" @click="recall('next')">下一条</ActionButton>
          <small>↑ ↓ 回溯指令，清空显示保留持久日志</small>
        </div>
        <p v-if="commandHint" class="console-hint">{{ commandHint }}</p>
        <footer class="journal-footer">
          <span role="status">{{ paused ? '自动更新已暂停' : online ? '每 5 秒自动更新' : '等待插件接入' }}</span>
          <RouterLink :to="{ path: '/logs', query: { serverId: server.id } }" class="text-link">完整日志 →</RouterLink>
        </footer>
      </section>

      <aside v-show="sideOpen" id="server-side" class="instance-side">
        <section class="work-card">
          <header class="card-heading"><h2>插件上报画像</h2></header>
          <p v-if="snapshot?.profile.error" class="inline-error" role="status">{{ snapshot.profile.error }}</p>
          <dl class="instance-facts">
            <div><dt>游戏版本</dt><dd>{{ field('server_version') }}</dd></div>
            <div><dt>命令执行</dt><dd>{{ field('command_supported', 'is_command_supported') }}</dd></div>
            <div><dt>正版验证</dt><dd>{{ field('online_mode', 'is_online_mode') }}</dd></div>
            <div><dt>PlaceholderAPI</dt><dd>{{ field('papi_supported', 'is_papi_supported') }}</dd></div>
            <div><dt>Geyser</dt><dd>{{ field('has_geyser') }}</dd></div>
            <div><dt>配置状态</dt><dd>{{ server.enabled ? '已启用' : '已停用' }}</dd></div>
          </dl>
        </section>

        <section class="work-card">
          <header class="card-heading">
            <h2>在线玩家</h2>
            <span class="muted">{{ playerCount === null ? '人数未知' : `${playerCount} 位` }}</span>
          </header>
          <p v-if="snapshot?.players.error" class="inline-error" role="status">{{ snapshot.players.error }}</p>
          <template v-if="snapshot?.players.summary.listKnown">
            <ul v-if="playerList.length" class="player-list">
              <li v-for="(player, index) in playerList" :key="index">{{ playerLabel(player) }}</li>
            </ul>
            <p v-else class="player-empty">当前没有在线玩家。</p>
          </template>
          <p v-else class="player-empty">{{ online ? '插件尚未提供完整玩家列表。' : '等待插件接入后获取玩家信息。' }}</p>
        </section>

        <section class="work-card">
          <header class="card-heading"><h2>快捷配置</h2></header>
          <div class="quick-links">
            <RouterLink :to="`/servers/${server.id}/credentials`">接入与凭据<span>→</span></RouterLink>
            <RouterLink :to="`/servers/${server.id}/commands`">命令与权限<span>→</span></RouterLink>
            <RouterLink :to="`/servers/${server.id}/bindings`">玩家绑定<span>→</span></RouterLink>
          </div>
        </section>
      </aside>
    </div>
  </div>
</template>
