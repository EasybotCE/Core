<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RefreshCw, Save, Server } from '@lucide/vue'
import CommandsPanel from './CommandsPanel.vue'
import PlayerBindingsPanel from './PlayerBindingsPanel.vue'
import type { BridgeStatus, Entry } from './models'

type Group = { adapterId: string; peerType: string; peerId: string; name: string; linked: boolean; enabled: boolean; commandsEnabled: boolean; allowedCommands: string[] }
type CommandAudit = { id: string; commandId: string; peerId: string; senderId: string; state: string; reason: string; updatedAt: string; durationMs: number }
const props = defineProps<{ serverId: string; servers: Entry[]; adapters: Entry[]; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const emit = defineEmits<{ openLogs: [serverId: string] }>()
const tabs = [{ id: 'overview', label: '概况' }, { id: 'groups', label: '群组与频道' }, { id: 'commands', label: '命令与权限' }, { id: 'bindings', label: '玩家绑定' }, { id: 'settings', label: '服务器设置' }] as const
const active = ref<typeof tabs[number]['id']>('overview')
const server = computed(() => props.servers.find(item => item.id === props.serverId))
const bridge = ref<BridgeStatus | null>(null)
const groups = ref<Group[]>([])
const commands = ref<Entry[]>([])
const recentAudit = ref<CommandAudit[]>([])
const busy = ref(false), saving = ref(false), error = ref(''), notice = ref('')
const draftName = ref('')
const settings = reactive({ host: '', port: 25565, requireBinding: false, kickMessage: '请先完成账号绑定后再进入服务器。', tokenConfigured: false })
const groupPath = (g: Group) => `/api/v1/servers/${encodeURIComponent(props.serverId)}/groups/${encodeURIComponent(g.adapterId)}/${encodeURIComponent(g.peerType)}/${encodeURIComponent(g.peerId)}`
async function load() {
  if (!props.serverId) return
  busy.value = true; error.value = ''
  try {
    const [detail, directory, commandList, audit] = await Promise.all([
      props.api<Entry & { bridge?: BridgeStatus }>(`/api/v1/servers/${encodeURIComponent(props.serverId)}`),
      props.api<Group[]>(`/api/v1/servers/${encodeURIComponent(props.serverId)}/groups`),
      props.api<Entry[]>(`/api/v1/servers/${encodeURIComponent(props.serverId)}/commands`),
      props.api<CommandAudit[]>(`/api/v1/servers/${encodeURIComponent(props.serverId)}/commands/audit`),
    ])
    draftName.value = detail.name; try { const saved = JSON.parse(detail.detail || '{}'); settings.host = saved.host ?? ''; settings.port = Number(saved.port || 25565); settings.requireBinding = Boolean(saved.requireBinding); settings.kickMessage = saved.kickMessage ?? '请先完成账号绑定后再进入服务器。'; settings.tokenConfigured = Boolean(saved.token) } catch { settings.host = ''; settings.port = 25565; settings.requireBinding = false; settings.tokenConfigured = false } bridge.value = detail.bridge ?? null; groups.value = directory; commands.value = commandList; recentAudit.value = audit.slice(0, 5)
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '服务器详情加载失败' }
  finally { busy.value = false }
}
async function saveSettings() {
  if (!server.value || saving.value) return
  saving.value = true; error.value = ''; notice.value = ''
  try {
    await props.api(`/api/v1/servers/${encodeURIComponent(props.serverId)}`, { method: 'PUT', body: JSON.stringify({ name: draftName.value, detail: JSON.stringify({ host: settings.host.trim(), port: Number(settings.port), requireBinding: settings.requireBinding, kickMessage: settings.kickMessage }), enabled: server.value.enabled }) })
    notice.value = '服务器设置已保存'; await load()
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '保存服务器设置失败' }
  finally { saving.value = false }
}
async function toggleGroup(group: Group, field: 'linked' | 'enabled' | 'commandsEnabled') {
  const next = { ...group, [field]: !group[field] }
  error.value = ''
  try { await props.api(groupPath(group), { method: 'PUT', body: JSON.stringify(next) }); Object.assign(group, next) }
  catch (cause) { error.value = cause instanceof Error ? cause.message : '更新群组关联失败' }
}
async function updateAllowedCommands(group: Group, event: Event) {
  const select = event.target as HTMLSelectElement
  const next = { ...group, allowedCommands: Array.from(select.selectedOptions, option => option.value) }
  error.value = ''
  try { await props.api(groupPath(group), { method: 'PUT', body: JSON.stringify(next) }); group.allowedCommands = next.allowedCommands }
  catch (cause) { error.value = cause instanceof Error ? cause.message : '更新群组命令范围失败' }
}
function commandLabel(item: Entry) { try { const detail = JSON.parse(item.detail || '{}'); return `${item.name || detail.keyword || item.id} · ${detail.prefix ?? '/'}${detail.keyword ?? ''}` } catch { return item.name || item.id } }
function bridgeLabel() { return bridge.value?.state === 'online' ? '在线' : bridge.value?.state === 'offline' ? '离线' : '运行时不可用' }
function adapterName(id: string) { return props.adapters.find(item => item.id === id)?.name ?? id }
function address() { try { const d = JSON.parse(server.value?.detail || '{}'); return [d.host, d.port].filter(Boolean).join(':') || '未配置地址' } catch { return '未配置地址' } }
watch(() => props.serverId, () => { active.value = 'overview'; void load() })
onMounted(() => { void load() })
</script>

<template>
  <section v-if="server" class="server-workspace">
    <header class="server-head">
      <div><span class="eyebrow">SERVER</span><h1>{{ server.name }}</h1><p>{{ address() }} <span class="separator">·</span> <span :class="bridge?.state === 'online' ? 'online' : 'offline'">{{ `Bridge ${bridgeLabel()}` }}</span><span v-if="bridge?.state === 'online'"> · {{ bridge.onlinePlayers }} 名玩家</span></p></div>
      <div class="flex gap-2"><button class="btn-secondary" @click="emit('openLogs', serverId)">查看日志</button><button class="btn-secondary" :disabled="busy" @click="load"><RefreshCw :size="14" />刷新</button></div>
    </header>
    <nav class="server-tabs" aria-label="服务器功能"><button v-for="tab in tabs" :key="tab.id" :class="{ active: active === tab.id }" @click="active = tab.id">{{ tab.label }}<span v-if="tab.id === 'groups'">{{ groups.filter(group => group.linked).length }}</span></button></nav>
    <p v-if="error" class="server-alert" role="alert">{{ error }}</p><p v-if="notice" class="server-notice" role="status">{{ notice }}</p>
    <div v-if="busy" class="server-empty">正在读取服务器配置…</div>
    <template v-else>
      <section v-if="active === 'overview'" class="server-grid">
        <article class="server-card"><span class="card-label">Bridge 连接</span><b :class="bridge?.state === 'online' ? 'online' : 'offline'">{{ bridgeLabel() }}</b><small>插件版本 {{ bridge?.pluginVersion || '—' }}</small></article>
        <article class="server-card"><span class="card-label">在线玩家</span><b>{{ bridge?.onlinePlayers ?? 0 }}</b><small>最近心跳 {{ bridge?.lastSeenAt ? new Date(bridge.lastSeenAt).toLocaleString('zh-CN') : '暂无' }}</small></article>
        <article class="server-card"><span class="card-label">群组关联</span><b>{{ groups.filter(group => group.linked).length }}</b><small>仅对本服务器生效</small></article>
        <article class="server-card"><span class="card-label">服务器地址</span><b class="address">{{ address() }}</b><small>{{ server.enabled ? '已启用' : '已停用' }}</small></article>
      </section>
      <section v-if="active === 'overview'" class="server-card audit-card"><div class="card-title"><div><h2>最近命令活动</h2><p>当前服务器最近处理的命令事件。</p></div><button class="text-link" @click="active = 'commands'">命令与审计</button></div><div v-if="recentAudit.length" class="audit-list"><article v-for="audit in recentAudit" :key="audit.id"><span class="audit-state" :class="audit.state === 'accepted' ? 'ok' : 'off'">{{ audit.state }}</span><span class="audit-main"><b>{{ audit.peerId }}</b><small>{{ audit.reason || audit.senderId }} · {{ audit.durationMs }} ms</small></span><time>{{ new Date(audit.updatedAt).toLocaleString('zh-CN') }}</time></article></div><div v-else class="server-empty">暂无命令执行记录。</div></section>
      <section v-else-if="active === 'groups'" class="server-card group-card">
        <div class="card-title"><div><h2>群组与频道</h2><p>为此服务器单独设置关联和命令开关；其他服务器的配置不会改变。</p></div></div>
        <div v-if="groups.length" class="group-list"><article v-for="group in groups" :key="`${group.adapterId}:${group.peerType}:${group.peerId}`"><div class="group-main"><b>{{ group.name || group.peerId }}</b><small>{{ adapterName(group.adapterId) }} · {{ group.peerType }} · {{ group.peerId }}</small></div><label class="switch-label"><input type="checkbox" :checked="group.linked" @change="toggleGroup(group, 'linked')" /><span>关联</span></label><label class="switch-label"><input type="checkbox" :checked="group.enabled" :disabled="!group.linked" @change="toggleGroup(group, 'enabled')" /><span>启用功能</span></label><label class="switch-label"><input type="checkbox" :checked="group.commandsEnabled" :disabled="!group.linked || !group.enabled" @change="toggleGroup(group, 'commandsEnabled')" /><span>允许命令</span></label><label v-if="group.linked && group.commandsEnabled" class="command-scope">命令范围<select multiple :value="group.allowedCommands || []" :disabled="!commands.length" @change="updateAllowedCommands(group, $event)"><option v-for="command in commands" :key="command.id" :value="command.id">{{ commandLabel(command) }}</option></select><small>不选择特定命令时，允许此服务器的全部命令。</small></label></article></div>
        <div v-else class="server-empty">暂无已发现群组。请先在“适配器 / 群组”中启动适配器并发现会话。</div>
      </section>
      <CommandsPanel v-else-if="active === 'commands'" :server-id="serverId" :adapters="adapters" :api="api" />
      <PlayerBindingsPanel v-else-if="active === 'bindings'" :server-id="serverId" :api="api" />
      <section v-else-if="active === 'settings'" class="server-card settings-card"><div class="card-title"><div><h2>服务器设置</h2><p>基础连接和绑定校验设置。</p></div></div><label class="field">服务器名称<input v-model.trim="draftName" required maxlength="255" /></label><label class="field">主机地址<input v-model.trim="settings.host" required placeholder="127.0.0.1" /></label><label class="field">Minecraft 端口<input v-model.number="settings.port" type="number" min="1" max="65535" required /></label><label class="switch-label"><input v-model="settings.requireBinding" type="checkbox" /><span>强制要求账号绑定</span></label><label v-if="settings.requireBinding" class="field">未绑定拒绝提示<input v-model.trim="settings.kickMessage" maxlength="255" required /></label><div class="token-state"><span>Bridge token</span><b>{{ settings.tokenConfigured ? "已生成（不会回显）" : "未生成" }}</b><small>token 可在服务器列表中重新生成。</small></div><button class="btn-primary" :disabled="saving || !draftName.trim()" @click="saveSettings"><Save :size="14" />{{ saving ? '保存中…' : '保存设置' }}</button></section>
    </template>
  </section>
  <section v-else class="server-empty"><Server :size="20" />服务器不存在或已删除。</section>
</template>

<style scoped>
.server-workspace{display:grid;gap:16px;color:#34434a}.server-head{display:flex;align-items:center;justify-content:space-between;gap:12px}.server-head h1{margin:4px 0;font-size:25px;font-weight:650}.server-head p{margin:0;color:#7d898e;font-size:13px}.separator{padding:0 5px;color:#bbc4c4}.online{color:#43815d}.offline{color:#aa6d59}.server-tabs{display:flex;gap:4px;overflow:auto;border-bottom:1px solid #e3e9e6}.server-tabs button{display:flex;align-items:center;gap:7px;white-space:nowrap;padding:11px 13px;border:0;border-bottom:2px solid transparent;background:transparent;color:#77858a;font-size:13px}.server-tabs button.active{border-color:#537d63;color:#315d43;font-weight:600}.server-tabs button span{border-radius:10px;background:#edf2ef;padding:1px 6px;font-size:10px}.server-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.server-card{min-width:0;border:1px solid #e4e9e7;border-radius:7px;background:#fff;padding:17px}.server-card .card-label{display:block;color:#849095;font-size:11px}.server-card>b{display:block;margin:8px 0;font-size:20px}.server-card .address{font-size:16px;overflow-wrap:anywhere}.server-card small{display:block;color:#879397;font-size:11px}.card-title{display:flex;justify-content:space-between;margin-bottom:12px}.card-title h2{margin:0 0 5px;font-size:15px}.card-title p{margin:0;color:#879397;font-size:12px}.group-list article{display:flex;align-items:center;gap:20px;padding:13px 0;border-top:1px solid #edf0ef}.group-main{display:grid;flex:1;gap:4px;min-width:0}.group-main b{font-size:13px}.group-main small{font-size:11px;color:#899497;overflow-wrap:anywhere}.switch-label{display:flex;gap:7px;align-items:center;white-space:nowrap;font-size:11px;color:#69777b}.settings-card{display:grid;gap:14px;max-width:780px}.settings-card .switch-label{display:flex;align-items:center;gap:8px;font-size:12px}.settings-card .token-state{display:grid;gap:4px;border-top:1px solid #edf0ef;padding-top:12px;font-size:12px}.settings-card .token-state b{color:#56745f}.settings-card .token-state small{color:#899497}.settings-card .field{display:grid;gap:6px;font-size:12px}.settings-card input,.settings-card textarea{width:100%;border:1px solid #dce5e1;border-radius:5px;padding:8px;font:12px ui-monospace,monospace}.settings-card small{color:#899497}.settings-card .btn-primary{justify-self:start}.audit-card{grid-column:1/-1}.audit-list article{display:flex;align-items:center;gap:12px;padding:10px 0;border-top:1px solid #edf0ef}.audit-state{border-radius:10px;padding:2px 7px;background:#f8efea;color:#9e6655;font-size:10px}.audit-state.ok{background:#edf5ef;color:#4b7958}.audit-main{display:grid;flex:1;gap:4px;font-size:12px}.audit-main small,.audit-list time{color:#899497;font-size:11px}.command-scope{display:grid;flex-basis:100%;gap:5px;margin-left:12px;font-size:11px;color:#69777b}.command-scope select{min-height:64px;max-width:420px;border:1px solid #dce5e1;border-radius:4px;padding:5px;background:#fff;font-size:11px}.command-scope small{color:#899497}.server-alert,.server-notice{margin:0;padding:10px;border-radius:5px;font-size:12px}.server-alert{background:#fcf0ee;color:#a94f45}.server-notice{background:#eff7f1;color:#4f785a}.server-empty{display:flex;align-items:center;justify-content:center;gap:8px;min-height:120px;color:#909da0;font-size:13px}@media(max-width:700px){.server-grid{grid-template-columns:1fr}.group-list article{align-items:flex-start;flex-wrap:wrap;gap:10px}.group-main{flex-basis:100%}.server-head{align-items:flex-start}}
</style>
