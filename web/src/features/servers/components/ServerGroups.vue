<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { RefreshCw } from '@lucide/vue'
import { api, type Group } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'
const props = defineProps<{ serverId: string }>()
const client = useQueryClient(), change = useAction(), refresh = useAction()
const groups = useQuery({ queryKey: computed(() => ['server-groups', props.serverId]), queryFn: () => api.groups(props.serverId) })
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const selected = shallowRef('')
watch(adapters.data, rows => { if (!selected.value && rows?.length) selected.value = rows[0].id }, { immediate: true })
const directory = useQuery({ queryKey: computed(() => ['adapter-groups', selected.value]), queryFn: () => api.socialGroups(selected.value), enabled: computed(() => !!selected.value) })
const discovered = computed<Group[]>(() => (directory.data.value?.items ?? []).map((raw: any) => {
  const id = String(raw.group_id ?? raw.groupId ?? raw.peerId ?? raw.id ?? '')
  const peerType = String(raw.peerType ?? raw.peer_type ?? (raw.group_id || raw.groupId ? 'group' : 'channel'))
  const linked = groups.data.value?.find(group => group.adapterId === selected.value && group.peerType === peerType && group.peerId === id)
  return { adapterId: selected.value, peerType, peerId: id, name: String(raw.group_name ?? raw.groupName ?? raw.name ?? raw.guild_name ?? id), linked: !!linked, enabled: linked?.enabled ?? true, commandsEnabled: linked?.commandsEnabled ?? false, allowedCommands: linked?.allowedCommands ?? [] }
}).filter(group => group.peerId))
async function refreshDirectory() { await refresh.run('刷新会话目录', () => Promise.all([directory.refetch({ throwOnError: true }), groups.refetch({ throwOnError: true }), adapters.refetch({ throwOnError: true })]), '会话目录已更新') }
async function save(group: Group, changes: Partial<Group>, success: string) {
  const result = await change.run(success, async () => { await api.saveGroup(props.serverId, { ...group, ...changes }); await client.invalidateQueries({ queryKey: ['server-groups', props.serverId] }) })
  return result.ok
}
async function toggleLink(group: Group) {
  if (group.linked && !await confirmAction('解除服务器会话关联？', `“${group.name}”将不再参与此服务器的功能处理。其他服务器的关联不会改变。`, '解除关联')) return
  await save(group, { linked: !group.linked, enabled: group.linked ? group.enabled : true }, group.linked ? '会话已解除关联' : '会话已关联到当前服务器')
}
async function toggleEnabled(group: Group, event: Event) { (event.target as HTMLInputElement).checked = group.enabled; await save(group, { linked: true, enabled: !group.enabled }, group.enabled ? '会话已停用' : '会话已启用') }
async function toggleCommands(group: Group, event: Event) { (event.target as HTMLInputElement).checked = group.commandsEnabled; await save(group, { linked: true, commandsEnabled: !group.commandsEnabled }, group.commandsEnabled ? '已关闭会话命令' : '已开启会话命令') }
</script>

<template>
  <div class="instance-grid single-grid"><section class="work-card"><header class="card-heading"><div><h2>群组与频道</h2><p>平台目录由适配器发现；关联状态只属于当前服务器。</p></div><div class="row-actions"><label class="compact-select">适配器<select v-model="selected" aria-label="选择适配器"><option v-for="adapter in adapters.data.value ?? []" :key="adapter.id" :value="adapter.id">{{ adapter.name }}</option></select></label><ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refreshDirectory"><RefreshCw :size="14" />刷新</ActionButton></div></header>
    <div v-if="groups.isError.value || adapters.isError.value || directory.isError.value" class="inline-error" role="alert">{{ groups.error.value?.message || adapters.error.value?.message || directory.error.value?.message }}<ActionButton @click="refreshDirectory" :busy="refresh.pending.value">重试</ActionButton></div><div v-else-if="groups.isPending.value || adapters.isPending.value || (selected && directory.isPending.value)" class="loading-card">读取平台会话…</div><div v-else-if="!discovered.length" class="empty-state">{{ adapters.data.value?.length ? '该适配器尚未发现群组或频道。' : '请先添加并连接一个适配器。' }}</div>
    <div v-else class="session-list"><article v-for="group in discovered" :key="`${group.adapterId}:${group.peerType}:${group.peerId}`" class="session-card"><div class="session-avatar">{{ group.peerType === 'channel' ? '▤' : '#' }}</div><div class="session-info"><b>{{ group.name }}</b><small>{{ group.peerType }} · {{ group.peerId }}</small><span class="session-state" :class="group.linked ? (group.enabled ? 'text-success' : 'muted') : 'muted'"><i />{{ group.linked ? (group.enabled ? '已关联并启用' : '已关联但停用') : '未关联' }}</span></div><div class="session-controls"><template v-if="group.linked"><label class="switch-compact"><input type="checkbox" role="switch" :checked="group.enabled" :disabled="change.pending.value" @change="toggleEnabled(group, $event)"><span>会话处理</span></label><label class="switch-compact"><input type="checkbox" role="switch" :checked="group.commandsEnabled" :disabled="change.pending.value || !group.enabled" @change="toggleCommands(group, $event)"><span>命令</span></label></template><ActionButton :variant="group.linked ? 'danger' : 'secondary'" :busy="change.pending.value" @click="toggleLink(group)">{{ group.linked ? '解除关联' : '关联到服务器' }}</ActionButton></div></article></div>
  </section></div>
</template>
