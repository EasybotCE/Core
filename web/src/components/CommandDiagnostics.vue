<script setup lang="ts">
import { ref, watch } from 'vue'
type Report = { conflict: boolean; matched: number; allowed: number; invalid: number; disabled: number; unsupported: number; firstMatchId?: string; items: { id: string; name: string; error?: string; result?: { matched: boolean; allowed: boolean; reason: string; reply?: string } }[] }
const props = defineProps<{ revision: string; event: Record<string, unknown>; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const busy = ref(false), error = ref(''), report = ref<Report | null>(null)
let generation = 0
watch([() => props.event, () => props.revision], () => { generation++; report.value = null; error.value = ''; busy.value = false }, { deep: true })
async function diagnose() {
  const current = ++generation
  busy.value = true; error.value = ''; report.value = null
  try {
    const result = await props.api<Report>('/api/v1/commands/diagnose', { method: 'POST', body: JSON.stringify({ event: props.event }) })
    if (current === generation) report.value = result
  } catch (e) { if (current === generation) error.value = e instanceof Error ? e.message : '诊断失败' }
  finally { if (current === generation) busy.value = false }
}
</script>
<template>
  <section class="panel command-section">
    <h2>多命令冲突诊断</h2>
    <p>使用上方模拟事件，按实际文本命令的配置、群开关、范围与身份规则检查。按 ID 排序的首个匹配命令决定实际处理，即使它拒绝授权。模拟不发送消息、不消耗冷却、不写审计。</p>
    <button type="button" class="btn-secondary" :disabled="busy" @click="diagnose">{{ busy ? '诊断中…' : '诊断已保存文本命令' }}</button>
    <p v-if="error" role="alert" class="social-error">{{ error }}</p>
    <div v-if="report" role="status">
      <p>{{ report.conflict ? '发现多个匹配命令，请检查重叠关键词。' : '未发现多个匹配命令。' }}</p>
      <p>匹配 {{ report.matched }} · 分别授权通过 {{ report.allowed }} · 无效 {{ report.invalid }} · 停用 {{ report.disabled }} · 跳过旧预览 {{ report.unsupported }} · 实际执行 0</p>
      <p v-if="report.firstMatchId">运行时首个匹配：{{ report.items.find(item => item.id === report?.firstMatchId)?.name }}（{{ report.firstMatchId }}）</p>
      <article v-for="item in report.items" :key="item.id"><b>{{ item.name }}</b> · {{ item.error || item.result?.reason }}<pre v-if="item.result?.reply">{{ item.result.reply }}</pre></article>
      <p v-if="!report.items.length">没有可诊断的已启用文本命令。</p>
    </div>
  </section>
</template>
