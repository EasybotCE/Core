<script setup lang="ts">
import { ref, watch } from 'vue'
import type { Entry } from './models'
type Group = { activationBlocked?: boolean; adapterId: string; peerType: string; peerId: string; name: string; enabled: boolean; commandsEnabled: boolean; allowedCommands: string[] | null; updatedAt: string }
type Directory = { items: Group[]; discoveryError?: string; notice?: string }
const props = defineProps<{ adapters: Entry[]; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const commands = ref<Entry[]>([])
const adapterId = ref(''), groups = ref<Group[]>([]), loading = ref(false), saving = ref(''), error = ref(''), warning = ref(''), notice = ref('')
let generation = 0
async function refresh() {
  const request = ++generation, selected = adapterId.value
  if (!selected) { groups.value = []; return }
  loading.value = true; error.value = ''; warning.value = ''
  try {
    const result = await props.api<Directory>(`/api/v1/social/groups?adapterId=${encodeURIComponent(selected)}`)
    if (request !== generation) return
    groups.value = result.items.map(g => ({ ...g, allowedCommands: g.allowedCommands || [] })); warning.value = result.discoveryError || ''; notice.value = result.notice || ''
  } catch (e) { if (request === generation) error.value = e instanceof Error ? e.message : String(e) }
  finally { if (request === generation) loading.value = false }
}
async function toggle(group: Group, field: 'enabled' | 'commandsEnabled' | 'allowedCommands' = 'enabled') {
  if (saving.value) return
  const selected = adapterId.value, key = `${group.peerType}:${group.peerId}`
  saving.value = key; error.value = ''
  try {
    const result = await props.api<Group>(`/api/v1/social/groups/${encodeURIComponent(selected)}/${group.peerType}/${encodeURIComponent(group.peerId)}`, { method: 'PUT', body: JSON.stringify({ name: group.name, enabled: field === 'enabled' ? !group.enabled : group.enabled, commandsEnabled: field === 'commandsEnabled' ? !group.commandsEnabled : group.commandsEnabled, allowedCommands: group.allowedCommands || [] }) })
    if (selected === adapterId.value) groups.value = groups.value.map(g => g.peerId === group.peerId && g.peerType === group.peerType ? result : g)
  } catch (e) { if (selected === adapterId.value) error.value = e instanceof Error ? e.message : String(e) }
  finally { saving.value = '' }
}
watch(() => props.adapters, items => { if (!items.some(a => a.id === adapterId.value)) adapterId.value = items[0]?.id || '' }, { immediate: true })
watch(adapterId, () => { groups.value = []; void refresh(); void props.api<Entry[]>('/api/v1/records?kind=commands').then(items => commands.value = items).catch(() => {}) }, { immediate: true })
</script>
<template>
  <section class="social-settings">
    <header><h1>群组与频道</h1><p>从平台发现或从接收事件中观测会话，按适配器和会话类型独立保存开关。</p></header>
    <div class="social-actions"><label class="field">适配器<select v-model="adapterId" :disabled="Boolean(saving)"><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label><button :disabled="loading || !adapterId || Boolean(saving)" class="btn-secondary" @click="refresh">重新发现</button></div>
    <p v-if="notice" class="scope-note">{{ notice }}</p>
    <p v-if="warning" role="status" class="scope-note">{{ warning }}</p>
    <p v-if="error" role="alert" class="social-error">{{ error }}；请重试。</p>
    <p v-if="loading">正在发现会话…</p>
    <p v-else-if="!adapters.length">尚未配置适配器，请先添加并连接社交平台。</p>
    <p v-else-if="!groups.length">尚未发现会话。OneBot 需要群列表权限；QQ 普通群在首次收到群消息后出现，频道发现需要频道权限。</p>
    <article v-for="g in groups" :key="`${g.peerType}:${g.peerId}`" class="social-group">
      <div><b>{{ g.name }}</b><p>{{ g.peerType === 'channel' ? '频道子频道' : '普通群' }} · {{ g.peerId }}</p><small>群命令需要同时打开会话开关与命令开关。</small><p v-if="g.activationBlocked" class="scope-note">管理台已停用此群，群内指令不能重新开启，请使用右侧启用按钮。</p><label class="field">允许的命令（不选为全部）<select v-model="g.allowedCommands" multiple :disabled="Boolean(saving) || loading"><option v-for="c in commands" :key="c.id" :value="c.id">{{ c.name }}</option></select></label><button class="btn-secondary" :disabled="Boolean(saving) || loading" @click="toggle(g, 'allowedCommands')">保存命令范围</button></div>
      <div class="social-actions"><button class="btn-secondary" :disabled="Boolean(saving) || loading || !g.enabled" @click="toggle(g, 'commandsEnabled')">{{ g.commandsEnabled ? '命令已开放' : '命令已关闭' }}</button><button class="btn-secondary" :disabled="Boolean(saving) || loading" @click="toggle(g)">{{ g.enabled ? '已启用 · 点击停用' : '已停用 · 点击启用' }}</button></div>
    </article>
  </section>
</template>
