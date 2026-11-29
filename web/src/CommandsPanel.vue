<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import CommandDiagnostics from './components/CommandDiagnostics.vue'
import type { Entry } from './models'
const props = defineProps<{ adapters: Entry[]; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
type Command = { keyword: string; aliases: string[]; prefix: string; match: string; reply: string; permission: string; identityId: string; adapterIds: string[]; peerTypes: string[]; peerIds: string[]; userIds: string[]; minArgs: number; maxArgs: number; userCooldown: number; peerCooldown: number; perMinute: number }
type Member = { adapterId: string; platform: string; userId: string; role: string }
type Audit = { id: string; commandId: string; adapterId: string; peerType: string; peerId: string; senderId: string; eventId: string; state: string; reason: string; durationMs: number; updatedAt: string }
type Decision = { matched: boolean; allowed: boolean; reason: string; args: string[]; reply?: string }
const items = ref<Entry[]>([]), identities = ref<Entry[]>([]), audits = ref<Audit[]>([]), busy = ref(false), error = ref(''), notice = ref('')
const legacyPreviews = ref<Entry[]>([])
const editing = ref<string | null>(null), name = ref(''), enabled = ref(true), command = ref<Command>(defaults()), aliases = ref(''), peerIds = ref(''), userIds = ref('')
const identityID = ref(''), identityName = ref(''), identityEnabled = ref(true), members = ref<Member[]>([])
const simulation = ref({ commandId: '', adapterId: '', platform: 'qq', messageType: 'group', peerId: '', senderId: '', senderName: '测试用户', senderRole: 'unknown', content: '' }), decision = ref<Decision | null>(null)
const diagnosticEvent = computed(() => ({ ...simulation.value, platform: platformOf(simulation.value.adapterId), type: 'message' }))
watch([simulation, command, enabled], () => { decision.value = null }, { deep: true })
function defaults(): Command { return { keyword: '', aliases: [], prefix: '/', match: 'exact', reply: '', permission: 'all', identityId: '', adapterIds: [], peerTypes: [], peerIds: [], userIds: [], minArgs: 0, maxArgs: 0, userCooldown: 3, peerCooldown: 1, perMinute: 30 } }
function split(s: string) { return s.split(/[\s,，]+/).filter(Boolean) }
function platformOf(id: string) { try { return JSON.parse(props.adapters.find(a => a.id === id)?.detail || '{}').adapterType === 'QQBot' ? 'qqbot' : 'qq' } catch { return 'qq' } }
async function load() {
  const [commands, roles, history] = await Promise.all([props.api<Entry[]>('/api/v1/records?kind=commands'), props.api<Entry[]>('/api/v1/records?kind=command-identities'), props.api<Audit[]>('/api/v1/commands/audit')])
  const isPreview = (item: Entry) => { try { return 'schemaVersion' in JSON.parse(item.detail) } catch { return false } }
  items.value = commands.filter(item => !isPreview(item)); legacyPreviews.value = commands.filter(isPreview); identities.value = roles; audits.value = history
}
async function run(action: () => Promise<void>) { if (busy.value) return; busy.value = true; error.value = ''; notice.value = ''; try { await action() } catch (e) { error.value = e instanceof Error ? e.message : String(e) } finally { busy.value = false } }
function edit(item?: Entry) {
  try { command.value = item ? { ...defaults(), ...JSON.parse(item.detail) } : defaults(); name.value = item?.name || ''; enabled.value = item?.enabled ?? true; aliases.value = command.value.aliases?.join(', ') || ''; peerIds.value = command.value.peerIds?.join(', ') || ''; userIds.value = command.value.userIds?.join(', ') || ''; editing.value = item?.id || '' } catch { error.value = '旧配置格式无效，请删除后重建。' }
}
async function save() { await run(async () => {
  command.value.aliases = split(aliases.value); command.value.peerIds = split(peerIds.value); command.value.userIds = split(userIds.value)
  const body = JSON.stringify({ kind: 'commands', name: name.value, enabled: enabled.value, detail: JSON.stringify(command.value) })
  await props.api(editing.value ? `/api/v1/records/commands/${editing.value}` : '/api/v1/records', { method: editing.value ? 'PUT' : 'POST', body }); editing.value = null; await load(); notice.value = '命令已保存，群/频道还需在会话设置中启用命令。'
}) }
async function remove(item: Entry) { if (!confirm(`删除“${item.name}”？`)) return; await run(async () => { await props.api(`/api/v1/records/${item.kind}/${item.id}`, { method: 'DELETE' }); await load() }) }
async function toggle(item: Entry) { await run(async () => { await props.api(`/api/v1/records/${item.kind}/${item.id}`, { method: 'PUT', body: JSON.stringify({ ...item, enabled: !item.enabled }) }); await load() }) }
function editIdentity(item?: Entry) { try { identityID.value = item?.id || ''; identityName.value = item?.name || ''; identityEnabled.value = item?.enabled ?? true; members.value = item ? JSON.parse(item.detail).members : []; } catch { error.value = '身份配置格式无效' } }
function addMember() { const id = props.adapters[0]?.id || ''; members.value.push({ adapterId: id, platform: platformOf(id), userId: '', role: '' }) }
async function saveIdentity() { await run(async () => { await props.api(identityID.value ? `/api/v1/records/command-identities/${identityID.value}` : '/api/v1/records', { method: identityID.value ? 'PUT' : 'POST', body: JSON.stringify({ kind: 'command-identities', name: identityName.value, enabled: identityEnabled.value, detail: JSON.stringify({ members: members.value }) }) }); editIdentity(); await load(); notice.value = '命令身份已保存，立即生效。' }) }
async function simulate() { decision.value = null; await run(async () => { decision.value = await props.api<Decision>(`/api/v1/commands/${simulation.value.commandId}/simulate`, { method: 'POST', body: JSON.stringify({ ...simulation.value, platform: platformOf(simulation.value.adapterId), type: 'message' }) }) }) }
async function simulateDraft() { decision.value = null; await run(async () => {
  const detail = JSON.stringify({ ...command.value, aliases: split(aliases.value), peerIds: split(peerIds.value), userIds: split(userIds.value) })
  const result = await props.api<{ result: Decision }>('/api/v1/commands/simulate', { method: 'POST', body: JSON.stringify({ detail, enabled: enabled.value, event: diagnosticEvent.value }) })
  decision.value = result.result
}) }
onMounted(() => { void run(load) })
</script>
<template>
  <section class="social-settings command-settings">
    <details v-if="legacyPreviews.length" class="panel"><summary>旧版预览数据（{{ legacyPreviews.length }}）</summary><p>这些配置保留原始数据，但不参与命令运行或冲突诊断。请使用文本命令表单手动重新配置。</p><article v-for="item in legacyPreviews" :key="item.id"><b>{{ item.name }}</b><pre>{{ item.detail }}</pre><button class="btn-secondary" :disabled="busy" @click="remove(item)">删除旧预览</button></article></details>
    <header><h1>文本命令与权限</h1><p>支持关键词、别名、RE2 正则及原会话回复。规则按 ID 排序，首个匹配命令处理后即停止。游戏命令和绑定权限暂未开放。</p></header>
    <p v-if="error" class="social-error" role="alert">{{ error }}</p><p v-if="notice" role="status">{{ notice }}</p>
    <div class="social-actions"><button class="btn-primary" :disabled="busy" @click="edit()">新建命令</button><button class="btn-secondary" :disabled="busy" @click="run(load)">刷新配置与审计</button></div>
    <article v-for="item in items" :key="item.id" class="social-group"><div><b>{{ item.name }}</b><small>{{ item.id }}</small></div><div class="social-actions"><button class="btn-secondary" :disabled="busy" @click="toggle(item)">{{ item.enabled ? '已启用' : '已停用' }}</button><button class="btn-secondary" :disabled="busy" @click="edit(item)">编辑</button><button class="btn-secondary" :disabled="busy" @click="remove(item)">删除</button></div></article>
    <p v-if="!items.length && !busy">尚无命令，创建一条文本回复开始使用。</p>
    <form v-if="editing !== null" class="command-form" @submit.prevent="save">
      <fieldset class="form-section"><legend>基本信息</legend>
        <label class="field">名称<input v-model="name" required maxlength="120" /></label>
        <label class="field">匹配方式<select v-model="command.match"><option value="exact">关键词 + 参数</option><option value="regex">整条正文正则（捕获组作为参数）</option></select></label>
        <label class="field">前缀<input v-model="command.prefix" maxlength="32" placeholder="可留空" /></label>
        <label class="field">关键词 / 正则<input v-model="command.keyword" required maxlength="256" /></label>
        <label v-if="command.match === 'exact'" class="field">别名<input v-model="aliases" placeholder="逗号或空格分隔" /></label>
      </fieldset>
      <fieldset class="form-section"><legend>适用范围与权限</legend>
        <label class="field">权限<select v-model="command.permission"><option value="all">全员</option><option value="admin">群管理员或群主</option><option value="owner">仅群主</option><option value="custom">自定义身份</option></select></label>
        <label v-if="command.permission === 'custom'" class="field">命令身份<select v-model="command.identityId" required><option value="">请选择</option><option v-for="i in identities" :key="i.id" :value="i.id">{{ i.name }}{{ i.enabled ? '' : '（停用）' }}</option></select></label>
        <label class="field">适配器范围（不选为全部）<select v-model="command.adapterIds" multiple><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label>
        <label class="field">会话类型（不选为全部）<select v-model="command.peerTypes" multiple><option value="group">普通群</option><option value="channel">频道</option><option value="private">私聊</option></select></label>
        <label class="field">会话 ID 范围<input v-model="peerIds" placeholder="逗号分隔，留空为全部；建议同时指定适配器" /></label>
        <label class="field">用户 ID 范围<input v-model="userIds" placeholder="逗号分隔，留空为全部" /></label>
      </fieldset>
      <fieldset class="form-section"><legend>参数与限流</legend>
        <label class="field">最少参数<input v-model.number="command.minArgs" type="number" min="0" max="32" required /></label>
        <label class="field">最多参数<input v-model.number="command.maxArgs" type="number" :min="command.minArgs" max="32" required /></label>
        <label class="field">用户冷却（秒）<input v-model.number="command.userCooldown" type="number" min="0" max="86400" required /></label>
        <label class="field">会话冷却（秒）<input v-model.number="command.peerCooldown" type="number" min="0" max="86400" required /></label>
        <label class="field">每适配器每分钟限额<input v-model.number="command.perMinute" type="number" min="1" max="600" required /></label>
      </fieldset>
      <fieldset class="form-section"><legend>回复内容</legend>
        <label class="field command-wide">文本回复<textarea v-model="command.reply" required rows="4" maxlength="4000" /><small>变量：{sender}、{senderId}、{peerId}、{args}、{arg1}…；变量只进行文本替换。</small></label>
      </fieldset>
      <div class="form-actions"><label><input v-model="enabled" type="checkbox" /> 启用命令</label><div><button class="btn-primary" :disabled="busy">保存</button><button type="button" class="btn-secondary" :disabled="busy" @click="editing=null">取消</button></div></div>
    </form>
    <details class="panel command-section"><summary>命令身份管理</summary><p>每条成员规则指定适配器与平台；同一条中的用户和角色条件同时满足，多条规则任一满足即可。未知角色不会获得管理权限。</p>
      <article v-for="i in identities" :key="i.id" class="social-group"><b>{{ i.name }}</b><div class="social-actions"><button class="btn-secondary" :disabled="busy" @click="toggle(i)">{{ i.enabled ? '已启用' : '已停用' }}</button><button class="btn-secondary" :disabled="busy" @click="editIdentity(i)">编辑</button><button class="btn-secondary" :disabled="busy" @click="remove(i)">删除</button></div></article>
      <form @submit.prevent="saveIdentity"><label class="field">身份名称<input v-model="identityName" required maxlength="120" /></label><label><input v-model="identityEnabled" type="checkbox" /> 启用身份</label>
        <div v-for="(m, index) in members" :key="index" class="command-form"><label class="field">适配器<select v-model="m.adapterId" required @change="m.platform=platformOf(m.adapterId)"><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label><label class="field">用户 ID<input v-model="m.userId" maxlength="128" placeholder="可留空，但须选管理角色" /></label><label class="field">角色条件<select v-model="m.role"><option value="">任意角色（须填用户 ID）</option><option value="admin">管理员</option><option value="owner">群主</option></select></label><button type="button" class="btn-secondary" @click="members.splice(index,1)">移除规则</button></div>
        <div class="social-actions"><button type="button" class="btn-secondary" :disabled="busy || !adapters.length" @click="addMember">添加成员规则</button><button class="btn-primary" :disabled="busy || !members.length">保存身份</button><button type="button" class="btn-secondary" :disabled="busy" @click="editIdentity()">新建 / 清空</button></div>
      </form>
    </details>
    <details class="panel command-section"><summary>模拟解析（不会发送消息或消耗冷却）</summary><form class="command-form" @submit.prevent="simulate">
      <label class="field">命令<select v-model="simulation.commandId" required><option value="">请选择</option><option v-for="c in items" :key="c.id" :value="c.id">{{ c.name }}</option></select></label><label class="field">适配器<select v-model="simulation.adapterId" required><option value="">请选择</option><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label>
      <label class="field">会话类型<select v-model="simulation.messageType"><option value="group">普通群</option><option value="channel">频道</option><option value="private">私聊</option></select></label><label class="field">会话 ID<input v-model="simulation.peerId" required /></label><label class="field">用户 ID<input v-model="simulation.senderId" required /></label><label class="field">角色<select v-model="simulation.senderRole"><option value="unknown">未知</option><option value="member">普通成员</option><option value="admin">管理员</option><option value="owner">群主</option></select></label><label class="field command-wide">消息正文<input v-model="simulation.content" required maxlength="8192" /></label><button class="btn-primary" :disabled="busy">模拟解析</button>
    </form><button v-if="editing !== null" type="button" class="btn-secondary" :disabled="busy" @click="simulateDraft">使用上述事件模拟当前编辑草稿</button><div v-if="decision" role="status"><p>匹配：{{ decision.matched ? '是' : '否' }} · 授权：{{ decision.allowed ? '通过' : '拒绝' }} · {{ decision.reason }}</p><p>参数：{{ decision.args.join(' | ') }}</p><pre>{{ decision.reply }}</pre><small>此结果仅检查配置、范围、参数与权限，不代表真实平台已送达；实际执行还受冷却、限流与并发限制。</small></div><CommandDiagnostics :api="api" :event="diagnosticEvent" :revision="items.map(item => item.id + item.updatedAt).join(',') + identities.map(item => item.id + item.updatedAt).join(',')" /></details>
    <details class="panel command-section"><summary>最近 200 条命令审计</summary><p>accepted 表示平台接受；reserved 表示执行被中断，发送结果未知，系统不会自动重发。</p><div class="command-audit"><article v-for="a in audits" :key="a.id"><b>{{ items.find(c=>c.id===a.commandId)?.name || a.commandId }} · {{ a.state }}</b><p>{{ a.reason }} · {{ a.durationMs }} ms · {{ new Date(a.updatedAt).toLocaleString('zh-CN') }}</p><small>{{ a.adapterId }} / {{ a.peerType }} / {{ a.peerId }} · 用户 {{ a.senderId }} · 事件 {{ a.eventId }}</small></article></div><p v-if="!audits.length">暂无执行记录。</p></details>
  </section>
</template>
