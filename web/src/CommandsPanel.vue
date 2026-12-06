<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Check, Pencil, Plus, RefreshCw, Trash2, X } from '@lucide/vue'
import CommandDiagnostics from './components/CommandDiagnostics.vue'
import MultiSelect from './components/MultiSelect.vue'
import type { Entry } from './models'
const props = defineProps<{ adapters: Entry[]; serverId?: string; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
function scoped(path: string, init?: RequestInit) {
  if (!props.serverId) return path
  const base = `/api/v1/servers/${encodeURIComponent(props.serverId)}`
  if (path === '/api/v1/records?kind=commands') return `${base}/commands`
  if (path === '/api/v1/records?kind=command-identities') return `${base}/records/command-identities`
  if (path === '/api/v1/commands/audit') return `${base}/commands/audit`
  if (path === '/api/v1/commands/diagnose') return `${base}/commands/diagnose`
  if (path === '/api/v1/commands/simulate') return `${base}/commands/simulate`
  const commandMatch = path.match(/^\/api\/v1\/commands\/([^/]+)\/simulate$/)
  if (commandMatch) return `${base}/commands/${commandMatch[1]}/simulate`
  const recordMatch = path.match(/^\/api\/v1\/records\/(commands|command-identities)\/([^/?]+)$/)
  if (recordMatch) return recordMatch[1] === 'commands' ? `${base}/commands/${recordMatch[2]}` : `${base}/records/command-identities/${recordMatch[2]}`
  if (path === '/api/v1/records') {
    const body = typeof init?.body === 'string' ? JSON.parse(init.body) as { kind?: string } : {}
    return body.kind === 'commands' ? `${base}/commands` : `${base}/records/command-identities`
  }
  if (path.startsWith('/api/v1/records/')) return path.replace('/api/v1/records/', `${base}/records/`)
  return path
}
function request<T>(path: string, init?: RequestInit) { return props.api<T>(scoped(path, init), init) }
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
  const [commands, roles, history] = await Promise.all([request<Entry[]>('/api/v1/records?kind=commands'), request<Entry[]>('/api/v1/records?kind=command-identities'), request<Audit[]>('/api/v1/commands/audit')])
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
  await request(editing.value ? `/api/v1/records/commands/${editing.value}` : '/api/v1/records', { method: editing.value ? 'PUT' : 'POST', body }); editing.value = null; await load(); notice.value = '命令已保存，群组开关可在当前服务器的“群组与频道”中调整。'
}) }
async function remove(item: Entry) { if (!confirm(`删除“${item.name}”？`)) return; await run(async () => { await request(`/api/v1/records/${item.kind}/${item.id}`, { method: 'DELETE' }); await load() }) }
async function toggle(item: Entry) { await run(async () => { await request(`/api/v1/records/${item.kind}/${item.id}`, { method: 'PUT', body: JSON.stringify({ ...item, enabled: !item.enabled }) }); await load() }) }
function editIdentity(item?: Entry) { try { identityID.value = item?.id || ''; identityName.value = item?.name || ''; identityEnabled.value = item?.enabled ?? true; members.value = item ? JSON.parse(item.detail).members : []; } catch { error.value = '身份配置格式无效' } }
function addMember() { const id = props.adapters[0]?.id || ''; members.value.push({ adapterId: id, platform: platformOf(id), userId: '', role: '' }) }
async function saveIdentity() { await run(async () => { await request(identityID.value ? `/api/v1/records/command-identities/${identityID.value}` : '/api/v1/records', { method: identityID.value ? 'PUT' : 'POST', body: JSON.stringify({ kind: 'command-identities', name: identityName.value, enabled: identityEnabled.value, detail: JSON.stringify({ members: members.value }) }) }); editIdentity(); await load(); notice.value = '命令身份已保存，立即生效。' }) }
async function simulate() { decision.value = null; await run(async () => { decision.value = await request<Decision>(`/api/v1/commands/${simulation.value.commandId}/simulate`, { method: 'POST', body: JSON.stringify({ ...simulation.value, platform: platformOf(simulation.value.adapterId), type: 'message' }) }) }) }
async function simulateDraft() { decision.value = null; await run(async () => {
  const detail = JSON.stringify({ ...command.value, aliases: split(aliases.value), peerIds: split(peerIds.value), userIds: split(userIds.value) })
  const result = await request<{ result: Decision }>('/api/v1/commands/simulate', { method: 'POST', body: JSON.stringify({ detail, enabled: enabled.value, event: diagnosticEvent.value }) })
  decision.value = result.result
}) }
function summaryOf(item: Entry) {
  try {
    const detail = JSON.parse(item.detail) as Command
    const scope = detail.adapterIds?.length ? `${detail.adapterIds.length} 个适配器` : '全部适配器'
    const permission = ({ all: '全员', admin: '管理员', owner: '群主', custom: '自定义身份' } as Record<string, string>)[detail.permission] ?? detail.permission
    return `${detail.prefix ?? ''}${detail.keyword} · ${permission} · ${scope}`
  } catch { return '配置格式无效' }
}
onMounted(() => { void run(load) })
watch(() => props.serverId, () => { void run(load) })
const adapterOptions = computed(() => props.adapters.map(a => ({ value: a.id, label: a.name })))
const peerTypeOptions = [
  { value: 'group', label: '普通群' },
  { value: 'channel', label: '频道' },
  { value: 'private', label: '私聊' },
]
</script>
<template>
  <section class="command-page">
    <header class="command-header">
      <div>
        <span class="eyebrow">COMMANDS &amp; PERMISSIONS</span>
        <h1>文本命令与权限</h1>
        <p>支持关键词、别名、RE2 正则及原会话回复。规则按 ID 排序，首个匹配命令处理后即停止。</p>
      </div>
      <div class="command-header-actions">
        <button class="btn-secondary" :disabled="busy" @click="run(load)"><RefreshCw :size="14" />刷新</button>
        <button class="btn-primary" :disabled="busy" @click="edit()"><Plus :size="15" />新建命令</button>
      </div>
    </header>

    <p v-if="error" class="command-notice is-error" role="alert">{{ error }}</p>
    <p v-if="notice" class="command-notice is-ok" role="status">{{ notice }}</p>

    <details v-if="legacyPreviews.length" class="command-legacy">
      <summary>旧版预览数据（{{ legacyPreviews.length }}）</summary>
      <p>这些配置保留原始数据，但不参与命令运行或冲突诊断。请使用文本命令表单手动重新配置。</p>
      <article v-for="item in legacyPreviews" :key="item.id"><b>{{ item.name }}</b><pre>{{ item.detail }}</pre><button class="btn-secondary compact" :disabled="busy" @click="remove(item)">删除旧预览</button></article>
    </details>

    <!-- 命令列表 -->
    <section class="command-list-card">
      <header class="command-list-head">
        <h2>已配置命令</h2>
        <span>{{ items.length }} 条</span>
      </header>
      <div v-if="items.length" class="command-rows">
        <article v-for="item in items" :key="item.id" class="command-row">
          <span class="command-row-state" :class="item.enabled ? 'is-on' : 'is-off'" :title="item.enabled ? '已启用' : '已停用'"><i></i></span>
          <div class="command-row-main">
            <b>{{ item.name }}</b>
            <small>{{ summaryOf(item) }}</small>
          </div>
          <button class="command-row-toggle" :class="{ 'is-on': item.enabled }" :disabled="busy" @click="toggle(item)">{{ item.enabled ? '已启用' : '已停用' }}</button>
          <button class="icon-btn" :disabled="busy" title="编辑" @click="edit(item)"><Pencil :size="15" /></button>
          <button class="icon-btn is-danger" :disabled="busy" title="删除" @click="remove(item)"><Trash2 :size="15" /></button>
        </article>
      </div>
      <div v-else class="command-empty">
        <b>还没有命令</b>
        <p>创建第一条文本回复开始使用。</p>
        <button class="btn-primary" @click="edit()"><Plus :size="15" />新建命令</button>
      </div>
    </section>

    <!-- 命令编辑表单 -->
    <transition name="command-editor">
      <form v-if="editing !== null" class="command-editor" @submit.prevent="save">
        <header class="command-editor-head">
          <div><h2>{{ editing ? '编辑命令' : '新建命令' }}</h2><p>保存后需在群组设置中同时开启该群的命令开关才会生效。</p></div>
          <button type="button" class="icon-btn" title="关闭" @click="editing = null"><X :size="17" /></button>
        </header>

        <fieldset class="form-section"><legend>基本信息</legend>
          <label class="field">名称<input v-model="name" required maxlength="120" placeholder="例如：签到" /></label>
          <label class="field">匹配方式<select v-model="command.match"><option value="exact">关键词 + 参数</option><option value="regex">整条正文正则（捕获组作为参数）</option></select></label>
          <label class="field">前缀<input v-model="command.prefix" maxlength="32" placeholder="可留空" /></label>
          <label class="field">关键词 / 正则<input v-model="command.keyword" required maxlength="256" placeholder="例如：签到" /></label>
          <label v-if="command.match === 'exact'" class="field">别名<input v-model="aliases" placeholder="逗号或空格分隔" /><small>同一命令的其他触发词。</small></label>
        </fieldset>

        <fieldset class="form-section"><legend>适用范围与权限</legend>
          <label class="field">权限<select v-model="command.permission"><option value="all">全员</option><option value="admin">群管理员或群主</option><option value="owner">仅群主</option><option value="custom">自定义身份</option></select></label>
          <label v-if="command.permission === 'custom'" class="field">命令身份<select v-model="command.identityId" required><option value="">请选择</option><option v-for="i in identities" :key="i.id" :value="i.id">{{ i.name }}{{ i.enabled ? '' : '（停用）' }}</option></select></label>
          <div class="field multi-field">
            <span>适配器范围</span>
            <MultiSelect v-model="command.adapterIds" :options="adapterOptions" placeholder="全部适配器" hint="不选表示在所有适配器生效。" />
          </div>
          <div class="field multi-field">
            <span>会话类型</span>
            <MultiSelect v-model="command.peerTypes" :options="peerTypeOptions" placeholder="全部会话类型" hint="不选表示群、频道与私聊都生效。" />
          </div>
          <label class="field">会话 ID 范围<input v-model="peerIds" placeholder="逗号分隔，留空为全部" /><small>限定命令只在指定群或频道响应。</small></label>
          <label class="field">用户 ID 范围<input v-model="userIds" placeholder="逗号分隔，留空为全部" /><small>限定只有指定平台用户可以使用。</small></label>
        </fieldset>

        <fieldset class="form-section"><legend>参数与限流</legend>
          <label class="field">最少参数<input v-model.number="command.minArgs" type="number" min="0" max="32" required /><small>0 表示允许无参数触发。</small></label>
          <label class="field">最多参数<input v-model.number="command.maxArgs" type="number" :min="command.minArgs" max="32" required /><small>0 表示不限制参数数量。</small></label>
          <label class="field">用户冷却（秒）<input v-model.number="command.userCooldown" type="number" min="0" max="86400" required /><small>同一用户两次触发的最小间隔。</small></label>
          <label class="field">会话冷却（秒）<input v-model.number="command.peerCooldown" type="number" min="0" max="86400" required /><small>同一群或频道两次触发的最小间隔。</small></label>
          <label class="field">每适配器每分钟限额<input v-model.number="command.perMinute" type="number" min="1" max="600" required /><small>防止刷屏的硬性上限。</small></label>
        </fieldset>

        <fieldset class="form-section"><legend>回复内容</legend>
          <label class="field command-wide">文本回复<textarea v-model="command.reply" required rows="4" maxlength="4000" placeholder="例如：{sender}，签到成功！" /><small>变量：{sender}、{senderId}、{peerId}、{args}、{arg1}…；变量只进行文本替换。</small></label>
        </fieldset>

        <div class="command-editor-foot">
          <label class="command-switch"><input v-model="enabled" type="checkbox" /><span>启用命令</span></label>
          <div>
            <button type="button" class="btn-secondary" :disabled="busy" @click="editing = null">取消</button>
            <button class="btn-primary" :disabled="busy"><Check :size="15" />保存命令</button>
          </div>
        </div>
      </form>
    </transition>

    <!-- 折叠区 -->
    <details class="command-section">
      <summary>命令身份管理<span class="summary-note">{{ identities.length }} 个身份</span></summary>
      <p>每条成员规则指定适配器与平台；同一条中的用户和角色条件同时满足，多条规则任一满足即可。未知角色不会获得管理权限。</p>
      <div v-if="identities.length" class="identity-rows">
        <article v-for="i in identities" :key="i.id" class="identity-row">
          <span class="command-row-state" :class="i.enabled ? 'is-on' : 'is-off'"><i></i></span>
          <b>{{ i.name }}</b>
          <div class="command-row-actions">
            <button class="btn-secondary compact" :disabled="busy" @click="toggle(i)">{{ i.enabled ? '已启用' : '已停用' }}</button>
            <button class="btn-secondary compact" :disabled="busy" @click="editIdentity(i)">编辑</button>
            <button class="btn-secondary compact" :disabled="busy" @click="remove(i)">删除</button>
          </div>
        </article>
      </div>
      <form class="identity-form" @submit.prevent="saveIdentity">
        <div class="identity-basics">
          <label class="field">身份名称<input v-model="identityName" required maxlength="120" placeholder="例如：服主" /></label>
          <label class="command-switch"><input v-model="identityEnabled" type="checkbox" /><span>启用身份</span></label>
        </div>
        <div v-for="(m, index) in members" :key="index" class="member-row">
          <span class="member-row-index">{{ index + 1 }}</span>
          <label class="field">适配器<select v-model="m.adapterId" required @change="m.platform=platformOf(m.adapterId)"><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label>
          <label class="field">用户 ID<input v-model="m.userId" maxlength="128" placeholder="可留空，但须选管理角色" /></label>
          <label class="field">角色条件<select v-model="m.role"><option value="">任意角色（须填用户 ID）</option><option value="admin">管理员</option><option value="owner">群主</option></select></label>
          <button type="button" class="icon-btn is-danger" title="移除规则" @click="members.splice(index,1)"><X :size="15" /></button>
        </div>
        <div v-if="!members.length" class="identity-empty">还没有成员规则，添加一条后即可保存。</div>
        <div class="identity-foot">
          <button type="button" class="btn-secondary" :disabled="busy || !adapters.length" @click="addMember"><Plus :size="14" />添加成员规则</button>
          <div>
            <button type="button" class="btn-secondary" :disabled="busy" @click="editIdentity()">新建 / 清空</button>
            <button class="btn-primary" :disabled="busy || !members.length"><Check :size="14" />保存身份</button>
          </div>
        </div>
      </form>
    </details>

    <details class="command-section">
      <summary>模拟解析<span class="summary-note">不会发送消息或消耗冷却</span></summary>
      <form class="simulation-form" @submit.prevent="simulate">
        <label class="field">命令<select v-model="simulation.commandId" required><option value="">请选择</option><option v-for="c in items" :key="c.id" :value="c.id">{{ c.name }}</option></select></label>
        <label class="field">适配器<select v-model="simulation.adapterId" required><option value="">请选择</option><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label>
        <label class="field">会话类型<select v-model="simulation.messageType"><option value="group">普通群</option><option value="channel">频道</option><option value="private">私聊</option></select></label>
        <label class="field">会话 ID<input v-model="simulation.peerId" required /></label>
        <label class="field">用户 ID<input v-model="simulation.senderId" required /></label>
        <label class="field">角色<select v-model="simulation.senderRole"><option value="unknown">未知</option><option value="member">普通成员</option><option value="admin">管理员</option><option value="owner">群主</option></select></label>
        <label class="field command-wide">消息正文<input v-model="simulation.content" required maxlength="8192" placeholder="例如：/签到" /></label>
        <div class="simulation-foot">
          <button type="submit" class="btn-primary" :disabled="busy">模拟解析</button>
          <button v-if="editing !== null" type="button" class="btn-secondary" :disabled="busy" @click="simulateDraft">模拟当前编辑草稿</button>
        </div>
      </form>
      <div v-if="decision" class="decision-box" role="status">
        <div class="decision-head">
          <span class="decision-pill" :class="decision.matched && decision.allowed ? 'is-ok' : decision.matched ? 'is-warn' : 'is-off'">
            {{ decision.matched ? (decision.allowed ? '已授权' : '已拒绝') : '未匹配' }}
          </span>
          <b>{{ decision.reason }}</b>
        </div>
        <p v-if="decision.args.length">参数：<code>{{ decision.args.join(' | ') }}</code></p>
        <pre v-if="decision.reply">{{ decision.reply }}</pre>
        <small>此结果仅检查配置、范围、参数与权限，不代表真实平台已送达；实际执行还受冷却、限流与并发限制。</small>
      </div>
      <CommandDiagnostics :api="request" :event="diagnosticEvent" :revision="items.map(item => item.id + item.updatedAt).join(',') + identities.map(item => item.id + item.updatedAt).join(',')" />
    </details>

    <details class="command-section">
      <summary>命令审计<span class="summary-note">最近 200 条</span></summary>
      <p>accepted 表示平台接受；reserved 表示执行被中断，发送结果未知，系统不会自动重发。</p>
      <div class="command-audit">
        <article v-for="a in audits" :key="a.id">
          <span class="audit-state" :class="a.state === 'accepted' ? 'is-ok' : 'is-warn'">{{ a.state }}</span>
          <b>{{ items.find(c => c.id === a.commandId)?.name || a.commandId }}</b>
          <span class="audit-meta">{{ a.reason }} · {{ a.durationMs }} ms</span>
          <time>{{ new Date(a.updatedAt).toLocaleString('zh-CN') }}</time>
          <small>{{ a.adapterId }} / {{ a.peerType }} / {{ a.peerId }} · 用户 {{ a.senderId }}</small>
        </article>
      </div>
      <p v-if="!audits.length" class="identity-empty">暂无执行记录。</p>
    </details>
  </section>
</template>

<style scoped>
.command-page { display: flex; flex-direction: column; gap: 16px; }

/* 页头 */
.command-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; }
.command-header h1 { margin: 6px 0 0; color: #1c262e; font-size: 24px; font-weight: 650; letter-spacing: -0.022em; }
.command-header p { margin: 6px 0 0; max-width: 52rem; color: #7a8591; font-size: 13px; line-height: 1.6; }
.command-header-actions { display: flex; flex: none; gap: 8px; }

/* 提示条 */
.command-notice { margin: 0; padding: 10px 13px; border: 1px solid transparent; border-radius: 6px; font-size: 12px; line-height: 1.6; }
.command-notice.is-error { border-color: #f0d9d4; background: #fcf1ef; color: #a25248; }
.command-notice.is-ok { border-color: #d3e7dc; background: #eef6f1; color: #3a7d5c; }

/* 旧版数据 */
.command-legacy { padding: 12px 16px; border: 1px solid #e3e8ea; border-radius: 6px; background: #fff; }
.command-legacy > summary { color: #2b3942; font-size: 13px; font-weight: 600; cursor: pointer; }
.command-legacy > p { margin: 8px 0; color: #7a8591; font-size: 12px; line-height: 1.6; }
.command-legacy article { padding: 10px 0; border-top: 1px solid #edf0f1; }
.command-legacy pre { max-height: 160px; overflow: auto; padding: 8px; border-radius: 4px; background: #fafbfb; font-size: 11px; }

/* 命令列表 */
.command-list-card { border: 1px solid #e3e8ea; border-radius: 8px; background: #fff; box-shadow: 0 1px 2px rgb(28 38 46 / 4%); }
.command-list-head { display: flex; align-items: center; justify-content: space-between; padding: 14px 18px; border-bottom: 1px solid #edf0f1; }
.command-list-head h2 { margin: 0; color: #2b3942; font-size: 14px; font-weight: 620; }
.command-list-head span { color: #9aa7ae; font-size: 12px; }
.command-rows { display: flex; flex-direction: column; }
.command-row { display: flex; align-items: center; gap: 12px; padding: 12px 18px; border-bottom: 1px solid #f1f4f5; transition: background 0.12s ease; }
.command-row:last-child { border-bottom: 0; }
.command-row:hover { background: #fafcfb; }
.command-row-main { min-width: 0; flex: 1; }
.command-row-main b { display: block; overflow: hidden; color: #2b3942; font-size: 13px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
.command-row-main small { display: block; overflow: hidden; margin-top: 2px; color: #9aa7ae; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.command-row-state { display: grid; width: 16px; height: 16px; flex: none; place-items: center; }
.command-row-state i { width: 7px; height: 7px; border-radius: 50%; background: #c6ced3; }
.command-row-state.is-on i { background: #3a7d5c; }
.command-row-state.is-off i { background: #c6ced3; }
.command-row-toggle { flex: none; padding: 3px 9px; border: 1px solid #e3e8ea; border-radius: 999px; background: #fff; color: #7a8591; font-size: 11px; cursor: pointer; transition: all 0.12s ease; }
.command-row-toggle.is-on { border-color: #d3e7dc; background: #eef6f1; color: #3a7d5c; }
.command-row-toggle:disabled { opacity: 0.5; cursor: not-allowed; }
.command-row .icon-btn { width: 28px; height: 28px; }
.command-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; padding: 40px 24px; text-align: center; }
.command-empty b { color: #2b3942; font-size: 13px; font-weight: 600; }
.command-empty p { margin: 4px 0 14px; color: #9aa7ae; font-size: 12px; }

/* 编辑器 */
.command-editor { display: flex; flex-direction: column; gap: 14px; padding: 18px; border: 1px solid #cfe2d8; border-radius: 8px; background: #fff; box-shadow: 0 6px 20px rgb(28 38 46 / 8%); }
.command-editor-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; padding-bottom: 12px; border-bottom: 1px solid #edf0f1; }
.command-editor-head h2 { margin: 0; color: #1c262e; font-size: 16px; font-weight: 620; }
.command-editor-head p { margin: 3px 0 0; color: #9aa7ae; font-size: 12px; line-height: 1.5; }
.command-editor-foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding-top: 4px; }
.command-editor-foot > div { display: flex; gap: 8px; }
.command-editor-enter-active, .command-editor-leave-active { transition: opacity 0.18s ease, transform 0.18s ease; }
.command-editor-enter-from, .command-editor-leave-to { opacity: 0; transform: translateY(-6px); }

/* 字段分组 */
.form-section { display: grid; grid-column: auto; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 14px; margin: 0; padding: 16px; border: 1px solid #edf0f1; border-radius: 6px; background: #fafbfb; }
.form-section legend { padding: 0 6px; color: #31705a; font-size: 11px; font-weight: 700; letter-spacing: 0.03em; }
.form-section .field { gap: 6px; }
.form-section .field > span { color: #3f4f5f; font-size: 12px; font-weight: 550; }
.form-section .field small { color: #9aa7ae; font-size: 11px; line-height: 1.5; }
.form-section .command-wide { grid-column: 1 / -1; }
.multi-field { gap: 6px; }

/* 开关 */
.command-switch { display: inline-flex; align-items: center; gap: 7px; color: #3f4f5f; font-size: 13px; cursor: pointer; }
.command-switch input { width: 15px; height: 15px; margin: 0; accent-color: #31705a; }

/* 折叠区 */
.command-section { padding: 0 16px 16px; border: 1px solid #e3e8ea; border-radius: 8px; background: #fff; }
.command-section > summary { display: flex; align-items: center; gap: 8px; padding: 14px 0 12px; color: #2b3942; font-size: 13px; font-weight: 600; cursor: pointer; list-style: none; }
.command-section > summary::-webkit-details-marker { display: none; }
.command-section > summary::before { content: '›'; color: #9aa7ae; font-size: 15px; line-height: 1; transition: transform 0.15s ease; }
.command-section[open] > summary::before { transform: rotate(90deg); }
.command-section > summary .summary-note { margin-left: auto; color: #9aa7ae; font-size: 11px; font-weight: 400; }
.command-section > p { margin: 0 0 12px; color: #7a8591; font-size: 12px; line-height: 1.6; }

/* 身份 */
.identity-rows { display: flex; flex-direction: column; margin-bottom: 14px; }
.identity-row { display: flex; align-items: center; gap: 10px; padding: 9px 0; border-bottom: 1px solid #f1f4f5; }
.identity-row b { flex: 1; color: #2b3942; font-size: 13px; font-weight: 550; }
.command-row-actions { display: flex; gap: 6px; }
.identity-form { display: flex; flex-direction: column; gap: 12px; }
.identity-basics { display: flex; flex-wrap: wrap; align-items: flex-end; gap: 14px; padding: 14px; border-radius: 6px; background: #fafbfb; }
.identity-basics .field { flex: 0 1 260px; gap: 6px; }
.member-row { display: grid; grid-template-columns: 20px repeat(3, minmax(140px, 1fr)) 28px; align-items: end; gap: 10px; padding: 12px; border: 1px solid #edf0f1; border-radius: 6px; background: #fafbfb; }
.member-row .field { gap: 5px; }
.member-row-index { display: grid; width: 20px; height: 20px; margin-bottom: 8px; place-items: center; border-radius: 4px; background: #eef5f1; color: #31705a; font-size: 11px; font-weight: 600; }
.identity-empty { padding: 20px; border: 1px dashed #e3e8ea; border-radius: 6px; color: #9aa7ae; font-size: 12px; text-align: center; }
.identity-foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.identity-foot > div { display: flex; gap: 8px; }

/* 模拟 */
.simulation-form { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; }
.simulation-form .field { gap: 6px; }
.simulation-form .command-wide { grid-column: 1 / -1; }
.simulation-foot { display: flex; grid-column: 1 / -1; gap: 8px; }
.decision-box { display: flex; flex-direction: column; gap: 8px; margin-top: 14px; padding: 14px; border: 1px solid #e3e8ea; border-radius: 6px; background: #fafbfb; }
.decision-head { display: flex; align-items: center; gap: 9px; }
.decision-head b { color: #2b3942; font-size: 13px; font-weight: 550; }
.decision-pill { flex: none; padding: 2px 9px; border-radius: 999px; font-size: 11px; font-weight: 600; }
.decision-pill.is-ok { background: #eef6f1; color: #3a7d5c; }
.decision-pill.is-warn { background: #fbf5e9; color: #8a6420; }
.decision-pill.is-off { background: #f3f5f6; color: #7a8591; }
.decision-box p { margin: 0; color: #495a63; font-size: 12px; }
.decision-box code { padding: 1px 5px; border-radius: 3px; background: #fff; font-size: 11px; }
.decision-box pre { margin: 0; padding: 10px 12px; border: 1px solid #edf0f1; border-radius: 4px; background: #fff; color: #2b3942; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px; white-space: pre-wrap; overflow-wrap: anywhere; }
.decision-box small { color: #9aa7ae; font-size: 11px; line-height: 1.6; }

/* 审计 */
.command-audit { display: flex; max-height: 360px; flex-direction: column; overflow-y: auto; }
.command-audit article { display: grid; grid-template-columns: 76px minmax(100px, 1fr) minmax(120px, 1fr) auto; align-items: center; gap: 10px; padding: 10px 0; border-bottom: 1px solid #f1f4f5; }
.command-audit article:last-child { border-bottom: 0; }
.command-audit b { color: #2b3942; font-size: 12px; font-weight: 550; }
.command-audit small { grid-column: 2 / -1; color: #9aa7ae; font-size: 11px; overflow-wrap: anywhere; }
.audit-state { padding: 2px 8px; border-radius: 999px; font-size: 10px; font-weight: 600; text-align: center; }
.audit-state.is-ok { background: #eef6f1; color: #3a7d5c; }
.audit-state.is-warn { background: #fbf5e9; color: #8a6420; }
.audit-meta { color: #7a8591; font-size: 11px; overflow-wrap: anywhere; }
.command-audit time { color: #9aa7ae; font-size: 11px; font-variant-numeric: tabular-nums; white-space: nowrap; }

@media (max-width: 900px) {
  .command-header { align-items: flex-start; flex-direction: column; gap: 12px; }
  .member-row { grid-template-columns: 20px 1fr 28px; }
  .member-row .field { grid-column: 2; }
  .command-audit article { grid-template-columns: 76px 1fr; }
  .command-audit time { grid-column: 2; }
}
</style>
