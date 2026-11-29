<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { Entry } from '../models'
import CommandEditor from './CommandEditor.vue'
import CommandDiagnostics from './CommandDiagnostics.vue'

const items = ref<Entry[]>([]), editing = ref<string | null>(null), name = ref(''), enabled = ref(true), detail = ref(''), busy = ref(false), error = ref('')
const defaults = () => JSON.stringify({ schemaVersion: 1, prefix: '/', match: 'exact', triggers: ['帮助', 'help'], permission: 'all', identity: '', action: 'text', reply: '你好，{sender_name}' }, null, 2)
async function load() {
  const records = await api<Entry[]>('/api/v1/records?kind=commands')
  items.value = records.filter(item => { try { return 'schemaVersion' in JSON.parse(item.detail) } catch { return false } })
}
async function run(action: () => Promise<void>) { if (busy.value) return; busy.value = true; error.value = ''; try { await action() } catch (e) { error.value = e instanceof Error ? e.message : String(e) } finally { busy.value = false } }
function edit(item?: Entry) { editing.value = item?.id || ''; name.value = item?.name || ''; enabled.value = item?.enabled ?? true; detail.value = item?.detail || defaults() }
async function save() { await run(async () => {
  await api('/api/v1/commands/validate', { method: 'POST', body: JSON.stringify({ detail: detail.value }) })
  const body = JSON.stringify({ kind: 'commands', name: name.value, enabled: enabled.value, detail: detail.value })
  await api(editing.value ? `/api/v1/records/commands/${editing.value}` : '/api/v1/records', { method: editing.value ? 'PUT' : 'POST', body })
  editing.value = null; await load()
}) }
async function remove(item: Entry) { if (!confirm(`删除预览配置“${item.name}”？`)) return; await run(async () => { await api(`/api/v1/records/commands/${item.id}`, { method: 'DELETE' }); await load() }) }
onMounted(() => { void run(load) })
</script>

<template>
  <section class="mt-6 rounded border border-[#e4e9ea] bg-white p-4">
    <h2 class="text-lg font-semibold">版本 1 命令预览配置</h2>
    <p class="my-3 text-[13px] text-[#7d898e]">仅保存和模拟匹配、假设权限与回复，不参与上方文本命令运行。两种格式不会自动转换。</p>
    <div class="mb-3 flex gap-2"><button class="btn-secondary" :disabled="busy" @click="edit()">新建预览配置</button><button class="btn-secondary" :disabled="busy" @click="run(load)">刷新</button></div>
    <p v-if="error" role="alert" class="text-[#a94f45]">{{ error }}</p>
    <ul class="mb-4 divide-y divide-[#edf0f1]"><li v-for="item in items" :key="item.id" class="flex items-center gap-3 py-2"><span>{{ item.name }} · {{ item.enabled ? '启用预览' : '停用' }}</span><button class="text-link" :disabled="busy" @click="edit(item)">编辑与模拟</button><button class="text-link" :disabled="busy" @click="remove(item)">删除</button></li></ul>
    <form v-if="editing !== null" class="mb-5 flex flex-col gap-3" @submit.prevent="save">
      <label class="field">预览配置名称<input v-model="name" required maxlength="120" /></label>
      <CommandEditor v-model="detail" :enabled="enabled" />
      <label class="flex justify-between text-[13px]">参与预览诊断<input v-model="enabled" type="checkbox" /></label>
      <div class="flex gap-2"><button class="btn-primary" :disabled="busy">保存预览配置</button><button type="button" class="btn-secondary" :disabled="busy" @click="editing = null">取消</button></div>
    </form>
    <CommandDiagnostics :revision="items.map(item => item.id + item.updatedAt).join(',')" />
  </section>
</template>
