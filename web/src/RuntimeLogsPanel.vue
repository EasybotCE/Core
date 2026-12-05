<script setup lang="ts">
import { Activity, Check, Search, X } from '@lucide/vue'
import type { LogEntry, LogStatus } from './models'

const props = defineProps<{
  loading: boolean
  error: string
  logs: LogEntry[]
  logsTotal: number
  logsOffset: number
  logStatus: LogStatus | null
  savingLogSettings: boolean
  servers: { id: string; name: string }[]
  adapters: { id: string; name: string }[]
}>()

const serverId = defineModel<string>('serverId', { required: true })
const adapterId = defineModel<string>('adapterId', { required: true })
const query = defineModel<string>('query', { required: true })
const level = defineModel<string>('level', { required: true })
const component = defineModel<string>('component', { required: true })
const requestId = defineModel<string>('requestId', { required: true })
const from = defineModel<string>('from', { required: true })
const to = defineModel<string>('to', { required: true })
const persistence = defineModel<boolean>('persistence', { required: true })
const persistLevel = defineModel<string>('persistLevel', { required: true })
const retentionDays = defineModel<number>('retentionDays', { required: true })
const maxRows = defineModel<number>('maxRows', { required: true })

const emit = defineEmits<{
  refresh: []
  filter: []
  page: [offset: number]
  saveSettings: []
  clearError: []
}>()
</script>

<template>
  <section>
    <div class="mb-4 flex flex-wrap items-end justify-between gap-3"><div><div class="mb-1.5 text-[13px] text-[#89959a]">系统</div><h1 class="text-2xl font-semibold tracking-normal">运行日志</h1><p class="mt-1 text-[13px] text-[#7d898e]">{{ logStatus?.persistent ? '持久化已启用' : '仅保留内存日志' }} · 丢弃 {{ logStatus?.droppedWrites ?? 0 }} / 写入失败 {{ logStatus?.failedWrites ?? 0 }}</p></div><button class="btn-secondary" @click="emit('refresh')"><Activity :size="15" />刷新</button></div>
    <details class="log-settings" open>
      <summary>日志保存策略 <span class="summary-note">{{ logStatus?.persistent ? '持久化已开启' : '仅保留内存' }}</span></summary>
      <div class="log-settings-grid">
        <label class="flex h-9 items-center gap-2 text-[13px]"><input v-model="persistence" type="checkbox" class="accent-[#315f4a]" />持久化日志</label>
        <label class="field">保存最低级别<select v-model="persistLevel"><option value="debug">DEBUG</option><option value="info">INFO</option><option value="warn">WARN</option><option value="error">ERROR</option></select></label>
        <label class="field">保留天数<input v-model.number="retentionDays" type="number" min="1" max="3650" /></label>
        <label class="field">最大记录数<input v-model.number="maxRows" type="number" min="1000" max="10000000" step="1000" /></label>
        <button class="btn-primary compact" :disabled="savingLogSettings" @click="emit('saveSettings')"><Check :size="14" />{{ savingLogSettings ? '保存中…' : '保存策略' }}</button>
      </div>
    </details>
    <div class="log-filters">
      <div class="log-filter-main">
        <input v-model="query" placeholder="搜索日志内容" @keyup.enter="emit('filter')" />
        <select v-model="serverId" aria-label="服务器筛选"><option value="">全部服务器</option><option v-for="server in servers" :key="server.id" :value="server.id">{{ server.name }}</option></select>
        <select v-model="adapterId" aria-label="适配器筛选"><option value="">全部适配器</option><option v-for="adapter in adapters" :key="adapter.id" :value="adapter.id">{{ adapter.name }}</option></select>
        <select v-model="level" aria-label="日志级别"><option value="">全部级别</option><option value="error">错误</option><option value="warn">警告</option><option value="info">信息</option><option value="debug">调试</option></select>
        <button class="btn-secondary compact" @click="emit('filter')"><Search :size="14" />筛选</button>
      </div>
      <details>
        <summary>高级筛选：模块、Request ID、时间范围</summary>
        <div class="log-filter-advanced">
          <input v-model="component" placeholder="模块" />
          <input v-model="requestId" placeholder="Request ID" />
          <label>从<input v-model="from" type="datetime-local" /></label>
          <label>至<input v-model="to" type="datetime-local" /></label>
        </div>
      </details>
    </div>
    <div v-if="error" class="mb-3 flex items-center gap-2 rounded border border-[#f0d8d3] bg-[#fcf0ee] p-2 text-[13px] text-[#a94f45]"><X :size="15" />{{ error }}<button class="ml-auto" @click="emit('clearError')"><X :size="14" /></button></div>
    <div v-if="loading" class="empty">正在读取日志…</div>
    <div v-else-if="logs.length" class="log-table overflow-x-auto rounded-md border bg-white"><table class="w-full min-w-160 border-collapse text-left"><thead class="bg-[#fafbfb] text-[13px] text-[#879398]"><tr><th>时间</th><th>级别</th><th>来源</th><th>事件</th></tr></thead><tbody><tr v-for="(item, index) in logs" :key="`${item.time}-${index}`" class="border-t border-[#edf0f1]"><td class="whitespace-nowrap text-[13px] text-[#89959a]">{{ new Date(item.time).toLocaleString('zh-CN') }}</td><td><span class="log-level" :class="`level-${item.level}`">{{ item.level.toUpperCase() }}</span></td><td class="text-[13px] text-[#718087]">{{ item.source }}</td><td class="font-mono text-[13px] text-[#48565c]">{{ item.message }}</td></tr></tbody></table></div>
    <div v-else class="empty"><b>暂无运行日志</b><p>API 操作和服务生命周期事件会显示在这里。</p></div>
    <div class="mt-3 flex items-center justify-between text-[13px] text-[#7d898e]"><span>共 {{ logsTotal.toLocaleString() }} 条</span><div class="flex gap-2"><button class="btn-secondary compact" :disabled="logsOffset === 0" @click="emit('page', Math.max(0, logsOffset - 100))">上一页</button><button class="btn-secondary compact" :disabled="logsOffset + logs.length >= logsTotal" @click="emit('page', logsOffset + 100)">下一页</button></div></div>
    <p class="mt-3 text-[12px] text-[#9ba5a8]">日志正文不会默认记录。关闭持久化后，新事件仅留在内存尾部，既有日志仍按保留策略清理。</p>
  </section>
</template>
