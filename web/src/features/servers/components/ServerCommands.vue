<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { Plus, RefreshCw, SquareTerminal } from '@lucide/vue'
import { api } from '../../../shared/api'
import type { Entry } from '../../../models'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { useUnsavedChanges } from '../../../shared/ui/useUnsavedChanges'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'
import StatusPill from '../../../shared/ui/StatusPill.vue'
import CommandEditor from './CommandEditor.vue'
import CommandTools from './CommandTools.vue'
const view = shallowRef<'commands' | 'identities' | 'simulate' | 'audit'>('commands')
const search = shallowRef(''), permissionFilter = shallowRef(''), actionFilter = shallowRef(''), statusFilter = shallowRef('')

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
  return { item, action: (config?.action as Record<string, unknown> | undefined)?.type === 'image-template' ? 'image-template' : 'text', permissionKey: String(config?.permission ?? 'all'), bound: config?.requireBinding === true, keyword: typeof config?.keyword === 'string' ? `${typeof config.prefix === 'string' ? config.prefix : ''}${config.keyword}` : '关键词未设置', permission: config ? permissionLabels[String(config.permission)] ?? '权限配置无效' : '配置格式无效', scopeLabel: !config ? '请修正命令 JSON' : groups.isPending.value ? '读取关联会话…' : groups.isError.value ? '关联会话读取失败' : scope.length ? scope.map(group => group.name || group.peerId).join('、') : '范围内无已关联会话', preview: config?.schemaVersion !== undefined }
}))
const filteredCards = computed(() => commandCards.value.filter(card => (!search.value.trim() || [card.item.name, card.keyword, card.scopeLabel].some(value => value.toLowerCase().includes(search.value.trim().toLowerCase()))) && (!permissionFilter.value || card.permissionKey === permissionFilter.value) && (!actionFilter.value || card.action === actionFilter.value) && (!statusFilter.value || card.item.enabled === (statusFilter.value === 'enabled'))))
function manageIdentities() { view.value = 'identities' }
function simulateDraft() { view.value = 'simulate' }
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
  view.value = 'commands'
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
    <nav class="section-tabs" aria-label="命令工作区">
      <button type="button" :class="{ active: view === 'commands' }" :aria-pressed="view === 'commands'" @click="view = 'commands'">命令配置{{ commandDirty ? ' · 未保存' : '' }}</button>
      <button type="button" :class="{ active: view === 'identities' }" :aria-pressed="view === 'identities'" @click="view = 'identities'">权限身份</button>
      <button type="button" :class="{ active: view === 'simulate' }" :aria-pressed="view === 'simulate'" @click="view = 'simulate'">模拟与诊断</button>
      <button type="button" :class="{ active: view === 'audit' }" :aria-pressed="view === 'audit'" @click="view = 'audit'">执行审计</button>
    </nav>
    <div v-show="view === 'commands'" class="command-split" :class="{ 'is-editing': editorOpen }">
    <section class="work-card command-index">
      <header class="card-heading">
        <div>
          <h2>命令策略</h2>
          <p>命令、权限和会话范围按当前服务器独立维护。</p>
        </div>
        <div class="row-actions">
          <ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="reload"><RefreshCw :size="14" aria-hidden="true" />刷新</ActionButton>
          <ActionButton variant="primary" @click="openEditor(null)"><Plus :size="15" aria-hidden="true" />新建命令</ActionButton>
        </div>
      </header>
      <div class="card-body command-filters">
        <label>搜索命令<input v-model="search" type="search" placeholder="名称、触发词、会话"></label>
        <div class="field-grid">
          <label>动作<select v-model="actionFilter"><option value="">全部动作</option><option value="text">文本回复</option><option value="image-template">图片模板</option></select></label>
          <label>权限<select v-model="permissionFilter"><option value="">全部权限</option><option v-for="(label, key) in permissionLabels" :key="key" :value="key">{{ label }}</option></select></label>
          <label>状态<select v-model="statusFilter"><option value="">全部状态</option><option value="enabled">已启用</option><option value="disabled">已停用</option></select></label>
        </div>
        <small class="muted" role="status">显示 {{ filteredCards.length }} / {{ commandCards.length }} 条</small>
      </div>
      <StateBlock
        :loading="commands.isPending.value"
        :skeleton="true"
        :error="commands.isError.value ? (commands.error.value?.message || '读取命令配置失败') : ''"
        :empty="!commands.data.value?.length"
        loading-text="读取命令配置…"
        empty-title="尚无命令"
        empty-description="点击“新建命令”，设置关键词、权限和回复内容。"
        :retrying="refresh.pending.value"
        @retry="reload"
      >
        <template #empty-icon>
          <SquareTerminal :size="24" aria-hidden="true" />
        </template>
        <template #empty-action>
          <ActionButton variant="primary" @click="openEditor(null)"><Plus :size="15" aria-hidden="true" />新建命令</ActionButton>
        </template>
        <p v-if="!filteredCards.length" class="empty-state">没有符合筛选条件的命令。</p>
        <div v-else class="command-table">
          <article v-for="card in filteredCards" :key="card.item.id" class="command-table-row" :class="{ 'is-selected': editorOpen && editing?.id === card.item.id }">
            <button type="button" class="command-row-main" @click="openEditor(card.item)">
              <b>{{ card.item.name }}</b><code>{{ card.keyword }}</code>
              <span class="command-row-meta">{{ card.action === 'image-template' ? '图片模板' : '文本回复' }} · {{ card.permission }}{{ card.bound ? ' · 需要绑定' : '' }}</span>
              <small :title="card.scopeLabel">{{ card.scopeLabel }}</small>
              <small v-if="card.preview" class="inline-error">旧版预览配置，需重新配置</small>
            </button>
            <div class="command-row-actions"><StatusPill :label="card.item.enabled ? '已启用' : '已停用'" :tone="card.item.enabled ? 'online' : 'neutral'" /><ActionButton size="sm" variant="danger" :busy="remove.pending.value" :disabled="editorOpen && editing?.id === card.item.id" @click="deleteCommand(card.item)">删除</ActionButton></div>
          </article>
        </div>
      </StateBlock>
      <p v-if="remove.error.value || refresh.error.value" class="inline-error" role="alert">{{ remove.error.value || refresh.error.value }}</p>
    </section>
    <CommandEditor :key="editorSession" :server-id="serverId" :entry="editing" :open="editorOpen" @close="closeEditor" @saved="saved" @dirty="commandDirty = $event" @draft="updateDraft" @manage-identities="manageIdentities" @simulate="simulateDraft" />
    </div>
    <p v-if="view === 'simulate' && detail" class="command-context" role="status">{{ contextName || '未命名命令' }} · {{ contextDraft ? '当前编辑草稿' : '已保存配置' }}</p>
    <CommandTools v-show="view !== 'commands'" ref="tools" :active-tab="view === 'commands' ? 'simulate' : view" :server-id="serverId" :command-detail="detail" :command-enabled="enabled" :command-name="contextName" @dirty="identityDirty = $event" />
  </div>
</template>

<style scoped>
.command-split { display: grid; gap: 16px; align-items: start; }
.command-split.is-editing { grid-template-columns: minmax(250px, .8fr) minmax(0, 1.4fr); }
.command-index { min-width: 0; }
.command-filters { display: grid; gap: 10px; }
.command-table-row { display: flex; gap: 12px; padding: 12px 16px; border-top: 1px solid var(--line-soft); align-items: center; }
.command-table-row.is-selected { background: var(--accent-soft); }
.command-row-main { display: grid; gap: 5px; min-width: 0; flex: 1; text-align: left; border: 0; background: transparent; color: var(--text-primary); cursor: pointer; padding: 0; }
.command-row-main code, .command-row-main small { overflow-wrap: anywhere; }
.command-row-main small, .command-row-meta { font-size: var(--text-caption); color: var(--text-subtle); }
.command-row-actions { display: grid; justify-items: end; gap: 8px; flex: none; }
@media (max-width: 1180px) { .command-split.is-editing { grid-template-columns: minmax(0, 1fr); } .command-split.is-editing .command-index { max-height: 340px; overflow: auto; } }
</style>
