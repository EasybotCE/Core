<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { RouterLink } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api } from '../api'
import { absoluteTime } from './relativeTime'
import { useAction } from './feedback'
import ActionButton from './ActionButton.vue'
import LogMessage from './LogMessage.vue'
const props = defineProps<{ adapterId: string }>()
const paused = shallowRef(false), refresh = useAction()
const logs = useQuery({
  queryKey: computed(() => ['adapter-context-logs', props.adapterId]),
  queryFn: () => api.logs(`adapterId=${encodeURIComponent(props.adapterId)}`),
  refetchInterval: computed(() => paused.value ? false : 3000),
})
const rows = computed(() => [...(logs.data.value?.items ?? [])].reverse())
</script>

<template>
  <section class="context-logs" aria-label="当前适配器运行日志">
    <header class="section-heading"><div><h3>连接与运行日志</h3><small class="muted">仅显示当前适配器记录，连接结果以运行状态为准</small></div><div class="row-actions"><ActionButton size="sm" :aria-pressed="paused" @click="paused = !paused">{{ paused ? '恢复更新' : '暂停更新' }}</ActionButton><ActionButton size="sm" :busy="refresh.pending.value" @click="refresh.run('刷新适配器日志', () => logs.refetch({ throwOnError: true }))">刷新</ActionButton><RouterLink :to="{ path: '/logs', query: { adapterId } }" class="text-link">完整日志</RouterLink></div></header>
    <p v-if="logs.isError.value || refresh.error.value" class="inline-error" role="alert">{{ logs.error.value?.message || refresh.error.value }}</p>
    <div class="context-log-output" tabindex="0" aria-label="适配器日志内容"><p v-if="!rows.length" class="muted">{{ logs.isPending.value ? '正在读取日志…' : '暂无此适配器的运行日志，等待连接过程写入。' }}</p><div v-for="row in rows" :key="row.id" class="context-log-row"><time :datetime="row.time" :title="absoluteTime(row.time)">{{ new Date(row.time).toLocaleTimeString('zh-CN', { hour12: false }) }}</time><span :class="`level-${row.level.toLowerCase()}`">{{ row.level }}</span><LogMessage :text="row.message" /></div></div>
  </section>
</template>

<style scoped>
.context-logs { display: grid; gap: 10px; margin-block: 16px; }
.context-log-output { max-height: 320px; overflow: auto; padding: 12px; border: 1px solid var(--line-soft); border-radius: var(--radius-control); font: var(--text-caption)/1.7 var(--font-mono); background: var(--surface-raised); }
.context-log-row { display: grid; grid-template-columns: 70px 50px minmax(0, 1fr); gap: 8px; overflow-wrap: anywhere; }
.context-log-row time { color: var(--text-subtle); }
@media (max-width: 540px) { .context-log-row { grid-template-columns: 1fr; gap: 0; margin-bottom: 12px; } }
</style>
