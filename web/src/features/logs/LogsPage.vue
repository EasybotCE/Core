<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'
import { Clock3, RefreshCw, ScrollText, SlidersHorizontal } from '@lucide/vue'
import { api } from '../../shared/api'
import { useAction } from '../../shared/ui/feedback'
import { absoluteTime } from '../../shared/ui/relativeTime'
import ActionButton from '../../shared/ui/ActionButton.vue'
import LogMessage from '../../shared/ui/LogMessage.vue'
import PageHeader from '../../shared/ui/PageHeader.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import UiModal from '../../shared/ui/UiModal.vue'

const route = useRoute()
const router = useRouter()
const client = useQueryClient()
const save = useAction()
const refresh = useAction()
const serverId = computed({
  get: () => String(route.query.serverId ?? ''),
  set: value => {
    void router.replace({ query: { ...route.query, serverId: value || undefined } })
  },
})
const level = ref('')
const source = ref('')
const search = ref('')
const settingsOpen = ref(false)
const adapterId = computed({
  get: () => String(route.query.adapterId ?? ''),
  set: value => { void router.replace({ query: { ...route.query, adapterId: value || undefined } }) },
})
const component = ref('')
const from = ref('')
const to = ref('')
const fromInvalid = ref(false)
const toInvalid = ref(false)
const settings = ref({ level: 'debug', persistent: true, retentionDays: 30, maxRows: 100000 })
const logSettings = useQuery({ queryKey: ['log-settings'], queryFn: api.logStatus })
watch(
  logSettings.data,
  value => {
    if (value) settings.value = { level: value.level, persistent: value.persistent, retentionDays: value.retentionDays, maxRows: value.maxRows }
  },
  { immediate: true },
)
let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(source, value => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    search.value = value.trim()
  }, 300)
})
onBeforeUnmount(() => clearTimeout(searchTimer))

function updateTime(bound: 'from' | 'to', event: Event) {
  const input = event.currentTarget as HTMLInputElement
  const value = bound === 'from' ? from : to
  const invalid = bound === 'from' ? fromInvalid : toInvalid
  value.value = input.value
  // datetime-local 的未完成输入可能读作空字符串，需要同时检查原生有效性。
  invalid.value = !input.validity.valid
}

function toIso(value: string) {
  if (!value) return ''
  const date = new Date(value)
  return Number.isFinite(date.getTime()) ? date.toISOString() : null
}

const fromIso = computed(() => toIso(from.value))
const toIsoValue = computed(() => toIso(to.value))
const fromError = computed(() => (fromInvalid.value || fromIso.value === null ? '请输入有效的开始时间。' : ''))
const toError = computed(() => {
  if (toInvalid.value || toIsoValue.value === null) return '请输入有效的结束时间。'
  if (!fromError.value && fromIso.value && toIsoValue.value && Date.parse(fromIso.value) > Date.parse(toIsoValue.value)) {
    return '结束时间不能早于开始时间。'
  }
  return ''
})
const timeRangeValid = computed(() => !fromError.value && !toError.value)
const query = computed(() => {
  if (!timeRangeValid.value) return null
  const params = new URLSearchParams()
  if (serverId.value) params.set('serverId', serverId.value)
  if (level.value) params.set('level', level.value)
  if (search.value) params.set('q', search.value)
  if (adapterId.value) params.set('adapterId', adapterId.value)
  if (component.value.trim()) params.set('component', component.value.trim())
  if (fromIso.value) params.set('from', fromIso.value)
  if (toIsoValue.value) params.set('to', toIsoValue.value)
  return params.toString()
})
const logs = useQuery({
  queryKey: computed(() => ['logs', query.value]),
  enabled: timeRangeValid,
  queryFn: () => {
    // 手动 refetch 会绕过 enabled，因此在请求边界也校验。
    if (query.value === null) throw new Error('请先修正时间范围。')
    return api.logs(query.value)
  },
  refetchInterval: computed(() => (timeRangeValid.value ? 5000 : false)),
})
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })

async function saveSettings() {
  const result = await save.run('保存日志设置', () => api.saveLogSettings(settings.value), '日志设置已保存')
  if (result.ok) {
    settingsOpen.value = false
    await client.invalidateQueries({ queryKey: ['log-settings'] })
  }
}

function refreshLogs() {
  if (!timeRangeValid.value) return
  return refresh.run('刷新日志', () => logs.refetch({ throwOnError: true }))
}
</script>

<template>
  <section class="page logs-page">
    <PageHeader
      eyebrow="Process journal"
      title="运行日志"
      description="最近的程序事件与请求记录。"
    >
      <template #actions>
        <ActionButton @click="settingsOpen = true">
          <SlidersHorizontal :size="15" aria-hidden="true" />
          日志设置
        </ActionButton>
        <ActionButton
          :busy="refresh.pending.value"
          busy-label="刷新中…"
          :disabled="!timeRangeValid || refresh.pending.value"
          @click="refreshLogs"
        >
          <RefreshCw :size="15" aria-hidden="true" />
          立即刷新
        </ActionButton>
      </template>
    </PageHeader>

    <section class="work-card" aria-labelledby="log-filter-title">
      <header class="card-heading">
        <div>
          <h2 id="log-filter-title">筛选条件</h2>
          <p>组合条件筛选日志，留空表示不限。</p>
        </div>
      </header>
      <div class="log-filters">
        <label>服务器
          <select v-model="serverId">
            <option value="">全部服务器</option>
            <option v-for="s in servers.data.value" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </label>
        <label>适配器
          <select
            v-model="adapterId"
            :disabled="adapters.isPending.value"
            :aria-busy="adapters.isFetching.value"
            :aria-describedby="adapters.isError.value || adapters.data.value?.length === 0 ? 'log-adapter-hint' : undefined"
          >
            <option value="">{{ adapters.isPending.value ? '正在加载适配器…' : '全部适配器' }}</option>
            <option v-for="adapter in adapters.data.value" :key="adapter.id" :value="adapter.id">{{ adapter.name }}</option>
          </select>
          <span v-if="adapters.isError.value" id="log-adapter-hint" class="filter-error" role="alert">
            适配器列表读取失败。
            <button type="button" class="text-link" :disabled="adapters.isFetching.value" @click="adapters.refetch()">
              {{ adapters.isFetching.value ? '正在重试…' : '重试' }}
            </button>
          </span>
          <span v-else-if="adapters.data.value?.length === 0" id="log-adapter-hint" class="muted">暂无已配置的适配器。</span>
        </label>
        <label>组件
          <input v-model="component" placeholder="输入组件名称" type="text" />
        </label>
        <label>级别
          <select v-model="level">
            <option value="">全部级别</option>
            <option value="debug">DEBUG</option>
            <option value="info">INFO</option>
            <option value="warn">WARN</option>
            <option value="error">ERROR</option>
          </select>
        </label>
        <label>关键词
          <input v-model="source" placeholder="搜索日志内容或来源" type="search" />
        </label>
        <div class="filter-time-range" role="group" aria-labelledby="log-time-title">
          <p id="log-time-title" class="muted">时间范围（本机时区，可单独设置开始或结束时间）</p>
          <label>开始时间
            <input
              :value="from"
              type="datetime-local"
              step="1"
              :aria-invalid="!!fromError"
              :aria-describedby="fromError ? 'log-from-error' : undefined"
              @input="updateTime('from', $event)"
            />
            <span v-if="fromError" id="log-from-error" class="filter-error" role="alert">{{ fromError }}</span>
          </label>
          <label>结束时间
            <input
              :value="to"
              type="datetime-local"
              step="1"
              :aria-invalid="!!toError"
              :aria-describedby="toError ? 'log-to-error' : undefined"
              @input="updateTime('to', $event)"
            />
            <span v-if="toError" id="log-to-error" class="filter-error" role="alert">{{ toError }}</span>
          </label>
        </div>
      </div>
    </section>

    <section class="work-card" aria-labelledby="log-events-title">
      <header class="card-heading">
        <h2 id="log-events-title">事件记录</h2>
        <span class="muted" role="status">
          {{ !timeRangeValid ? '时间范围无效，已暂停刷新' : logs.isFetching.value ? '更新中…' : `${logs.data.value?.items.length ?? 0} 条记录 · 每 5 秒刷新` }}
        </span>
      </header>
      <Transition name="section" mode="out-in">
        <div :key="query ?? 'invalid-time-range'" :aria-busy="logs.isFetching.value">
          <div v-if="!timeRangeValid" class="empty-state">
            <Clock3 :size="22" aria-hidden="true" />
            <b>时间范围无效</b>
            <p>请修正上方时间范围后查看日志。</p>
          </div>
          <StateBlock
            v-else
            :loading="logs.isPending.value"
            loading-text="正在读取日志…"
            :error="logs.isError.value ? (logs.error.value?.message || '读取日志失败') : ''"
            :empty="!logs.data.value?.items.length"
            empty-title="没有符合条件的日志"
            empty-description="可尝试放宽筛选关键词、级别或时间范围。"
            :retrying="refresh.pending.value"
            @retry="refreshLogs"
          >
            <template #empty-icon><ScrollText :size="22" aria-hidden="true" /></template>
            <div class="log-table">
              <div v-for="(log, i) in logs.data.value?.items" :key="log.id || i" class="log-line">
                <time :datetime="log.time" :title="absoluteTime(log.time)">{{ absoluteTime(log.time) }}</time>
                <span class="log-level" :class="`level-${log.level.toLowerCase()}`">{{ log.level }}</span>
                <b>{{ log.source }}</b>
                <p><LogMessage :text="log.message" /></p>
              </div>
            </div>
          </StateBlock>
        </div>
      </Transition>
    </section>

    <UiModal
      :open="settingsOpen"
      title="日志采集与保留"
      description="级别影响后续写入，清理策略按服务端配置执行。"
      :busy="save.pending.value"
      @close="settingsOpen = false"
    >
      <form class="card-form" @submit.prevent="saveSettings">
        <fieldset :disabled="save.pending.value || !logSettings.data.value">
          <label>最低级别
            <select v-model="settings.level">
              <option value="debug">DEBUG</option>
              <option value="info">INFO</option>
              <option value="warn">WARN</option>
              <option value="error">ERROR</option>
            </select>
          </label>
          <label class="switch-field">
            <span><b>持久化到数据库</b></span>
            <input v-model="settings.persistent" type="checkbox" role="switch" />
          </label>
          <label>保留天数
            <input v-model.number="settings.retentionDays" required type="number" min="1" max="3650" />
          </label>
          <label>最多记录数
            <input v-model.number="settings.maxRows" required type="number" min="100" max="10000000" />
          </label>
        </fieldset>
        <p v-if="logSettings.error.value || save.error.value" class="inline-error" role="alert">
          {{ logSettings.error.value?.message || save.error.value }}
        </p>
        <footer class="form-footer">
          <ActionButton
            v-if="logSettings.isError.value"
            :busy="refresh.pending.value"
            @click="refresh.run('读取日志设置', () => logSettings.refetch({ throwOnError: true }))"
          >
            重试
          </ActionButton>
          <ActionButton
            type="submit"
            variant="primary"
            :disabled="!logSettings.data.value || save.pending.value"
            :busy="save.pending.value"
            busy-label="保存中…"
          >
            保存日志设置
          </ActionButton>
        </footer>
      </form>
    </UiModal>
  </section>
</template>
