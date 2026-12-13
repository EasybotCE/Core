<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ item: unknown }>()
const data = computed(() => props.item && typeof props.item === 'object' && !Array.isArray(props.item) ? props.item as Record<string, unknown> : null)
function text(value: unknown) { return typeof value === 'string' || typeof value === 'number' ? String(value) : '' }
const name = computed(() => text(data.value?.name) || text(data.value?.identifier) || '未命名扩展')
const dependencies = computed(() => Array.isArray(data.value?.required_plugins) ? data.value.required_plugins.filter(value => typeof value === 'string') : [])
const methods = computed<(Record<string, unknown> & { key: string })[]>(() => {
  const rpc = data.value?.rpc
  if (!rpc || typeof rpc !== 'object' || Array.isArray(rpc)) return []
  return Object.entries(rpc).flatMap(([key, value]) => value && typeof value === 'object' && !Array.isArray(value) ? [{ key, ...(value as Record<string, unknown>) }] : [])
})
</script>

<template>
  <article class="reported-extension">
    <template v-if="data">
      <header class="section-heading"><b>{{ name }}</b><span v-if="text(data.version)" class="badge-chip">v{{ text(data.version) }}</span></header>
      <small class="muted">{{ text(data.identifier) }}<template v-if="text(data.author)"> · {{ text(data.author) }}</template></small>
      <p v-if="text(data.description)">{{ text(data.description) }}</p>
      <p v-if="dependencies.length" class="muted">声明依赖 {{ dependencies.join('、') }}。此处未校验游戏服安装状态。</p>
      <details v-if="methods.length"><summary>RPC 方法（{{ methods.length }}）</summary><dl class="rpc-methods"><div v-for="method in methods" :key="method.key"><dt>{{ text(method.displayName) || text(method.method) || method.key }}</dt><dd><code>{{ text(method.identifier) }} / {{ text(method.method) }}</code><p v-if="text(method.description)">{{ text(method.description) }}</p></dd></div></dl></details>
    </template>
    <details><summary>原始上报数据</summary><pre class="reported-item">{{ JSON.stringify(item, null, 2) }}</pre></details>
  </article>
</template>

<style scoped>
.reported-extension { padding: 14px; display: grid; gap: 10px; min-width: 0; overflow-wrap: anywhere; }
.reported-extension p { margin: 0; }
.reported-extension summary { cursor: pointer; }
.rpc-methods { display: grid; gap: 10px; }
.rpc-methods dd { margin: 4px 0 0; }
</style>
