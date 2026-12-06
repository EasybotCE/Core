<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { Plus } from '@lucide/vue'
import { api } from '../../../shared/api'
import type { Entry } from '../../../models'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { useUnsavedChanges } from '../../../shared/ui/useUnsavedChanges'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import CommandEditor from './CommandEditor.vue'
import CommandTools from './CommandTools.vue'
const props = defineProps<{ serverId: string }>()
const client = useQueryClient(), remove = useAction(), refresh = useAction()
const commands = useQuery({ queryKey: computed(() => ['commands', props.serverId]), queryFn: () => api.commands(props.serverId) })
const groups = useQuery({ queryKey: computed(() => ['server-groups', props.serverId]), queryFn: () => api.groups(props.serverId) })
const editing = ref<Entry | null>(null), selected = ref<Entry | null>(null)
const editorOpen = shallowRef(false), editorSession = shallowRef(0), commandDirty = shallowRef(false), identityDirty = shallowRef(false)
const detail = shallowRef(''), enabled = shallowRef(true), contextName = shallowRef(''), contextDraft = shallowRef(false)
const tools = ref<InstanceType<typeof CommandTools> | null>(null)
const permissionLabels: Record<string, string> = { all: '所有人', admin: '管理员 / 群主', owner: '仅群主', custom: '自定义身份' }
function parse(item: Entry): Record<string, unknown> | null {
  try { const value = JSON.parse(item.detail); return value && typeof value === 'object' && !Array.isArray(value) ? value : null } catch { return null }
}
function inScope(value: unknown, id: string) { return !Array.isArray(value) || !value.length || value.includes(id) }
const commandCards = computed(() => (commands.data.value ?? []).map(item => {
  const config = parse(item)
  const scope = groups.data.value?.filter(group => group.linked && inScope(config?.adapterIds, group.adapterId) && inScope(config?.peerTypes, group.peerType) && inScope(config?.peerIds, group.peerId)) ?? []
  return { item, keyword: typeof config?.keyword === 'string' ? `${typeof config.prefix === 'string' ? config.prefix : ''}${config.keyword}` : '关键词未设置', permission: config ? permissionLabels[String(config.permission)] ?? '权限配置无效' : '配置格式无效', scopeLabel: !config ? '请修正命令 JSON' : groups.isPending.value ? '读取关联会话…' : groups.isError.value ? '关联会话读取失败' : scope.length ? scope.map(group => group.name || group.peerId).join('、') : '范围内无已关联会话', preview: config?.schemaVersion !== undefined }
}))
function setContext(item: Entry | null) {
  selected.value = item
  detail.value = item?.detail ?? ''
  enabled.value = item?.enabled ?? true
  contextName.value = item?.name ?? ''
  contextDraft.value = false
}
function resetEditors() {
  editorOpen.value = false
  commandDirty.value = false
  identityDirty.value = false
  tools.value?.discardDraft()
  setContext(null)
}
useUnsavedChanges(() => commandDirty.value || identityDirty.value, { serverId: () => props.serverId, onLeave: resetEditors })
async function openEditor(item: Entry | null) {
  if (commandDirty.value && !await confirmAction('放弃当前命令修改？', '打开另一条命令会丢弃当前未保存的修改。', '放弃并继续')) return
  commandDirty.value = false
  editing.value = item
  setContext(item)
  contextDraft.value = true
  editorSession.value++
  editorOpen.value = true
}
function closeEditor() {
  editorOpen.value = false
  commandDirty.value = false
  setContext(editing.value)
}
function saved(item: Entry) {
  editorOpen.value = false
  commandDirty.value = false
  editing.value = item
  setContext(item)
}
function updateDraft(value: string, commandEnabled: boolean, name: string) {
  detail.value = value
  enabled.value = commandEnabled
  contextName.value = name
  contextDraft.value = true
}
async function selectContext(item: Entry) {
  if (editorOpen.value) {
    if (commandDirty.value && !await confirmAction('切换模拟上下文？', '切换后会关闭编辑并丢弃当前未保存的命令修改。', '切换上下文')) return
    editorOpen.value = false
    commandDirty.value = false
  }
  setContext(item)
}
async function deleteCommand(item: Entry) {
  if (!await confirmAction('删除命令？', `将删除“${item.name}”，此操作不可撤销。`, '删除命令')) return
  const serverId = props.serverId
  const result = await remove.run('删除命令', () => api.deleteRecord(serverId, 'commands', item.id), '命令已删除')
  if (result.ok) { if (selected.value?.id === item.id) setContext(null); await client.invalidateQueries({ queryKey: ['commands', serverId] }) }
}
async function reload() { await refresh.run('刷新命令列表', () => Promise.all([commands.refetch({ throwOnError: true }), groups.refetch({ throwOnError: true })])) }
</script>

<template>
  <div class="command-workspace">
    <section class="work-card"><header class="card-heading"><div><h2>命令策略</h2><p>命令、权限和会话范围按当前服务器独立维护。</p></div><div class="row-actions"><ActionButton :busy="refresh.pending.value" @click="reload">刷新</ActionButton><ActionButton variant="primary" @click="openEditor(null)"><Plus :size="15" />新建命令</ActionButton></div></header>
      <div v-if="commands.isPending.value" class="loading-card" role="status">读取命令配置…</div>
      <div v-else-if="commands.isError.value" class="inline-error" role="alert">{{ commands.error.value?.message }}<ActionButton :busy="refresh.pending.value" @click="reload">重试</ActionButton></div>
      <div v-else-if="!commands.data.value?.length" class="empty-state">尚无命令。点击“新建命令”，设置关键词、权限和回复内容。</div>
      <div v-else class="command-list"><article v-for="card in commandCards" :key="card.item.id" class="command-card policy-card" :class="{ 'context-selected': selected?.id === card.item.id }">
        <span class="command-glyph" aria-hidden="true">/</span><div class="command-info"><b>{{ card.item.name }}</b><small><code>{{ card.keyword }}</code></small><div class="policy-meta"><span>{{ card.permission }}</span><span :class="card.item.enabled ? 'text-success' : 'muted'">{{ card.item.enabled ? '已启用' : '已停用' }}</span><span v-if="card.preview" class="muted">旧版预览配置，需重新配置</span></div><p class="policy-scope" :title="card.scopeLabel">关联会话：{{ card.scopeLabel }}</p></div>
        <div class="row-actions policy-actions"><ActionButton :aria-pressed="selected?.id === card.item.id" @click="selectContext(card.item)">{{ selected?.id === card.item.id ? '当前模拟上下文' : '设为模拟上下文' }}</ActionButton><ActionButton @click="openEditor(card.item)">编辑</ActionButton><ActionButton variant="danger" :busy="remove.pending.value" :disabled="editorOpen && editing?.id === card.item.id" @click="deleteCommand(card.item)">删除</ActionButton></div>
      </article></div>
      <p v-if="remove.error.value || refresh.error.value" class="inline-error" role="alert">{{ remove.error.value || refresh.error.value }}</p>
    </section>
    <CommandEditor :key="editorSession" :server-id="serverId" :entry="editing" :open="editorOpen" @close="closeEditor" @saved="saved" @dirty="commandDirty = $event" @draft="updateDraft" />
    <p v-if="detail" class="command-context" role="status">模拟上下文：{{ contextName || '未命名命令' }} · {{ contextDraft ? '当前编辑草稿' : '已保存配置' }}</p>
    <CommandTools ref="tools" :server-id="serverId" :command-detail="detail" :command-enabled="enabled" :command-name="contextName" @dirty="identityDirty = $event" />
  </div>
</template>

<style scoped>
.policy-card { align-items: flex-start; }
.policy-card.context-selected { background: var(--accent-soft); }
.policy-meta { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 9px; font-size: 12px; color: var(--text-secondary); }
.policy-scope { margin: 8px 0 0; font-size: 12px; color: var(--text-subtle); overflow-wrap: anywhere; }
.policy-actions { flex-wrap: wrap; justify-content: flex-end; }
.command-info { min-width: 0; }
.command-info code { overflow-wrap: anywhere; }
.command-context { padding: 14px 18px; margin: 20px 0 0; background: var(--surface-inset); border-left: 2px solid var(--accent-live); color: var(--text-secondary); font-size: 12px; }
@media (max-width: 800px) { .policy-card { flex-wrap: wrap; } .policy-actions { width: 100%; justify-content: flex-start; } .card-heading { align-items: flex-start; flex-wrap: wrap; gap: 12px; } }
</style>
