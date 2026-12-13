<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'
import StatusPill from '../../../shared/ui/StatusPill.vue'
import CommandIdentityEditor from './CommandIdentityEditor.vue'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { absoluteTime, relativeTime } from '../../../shared/ui/relativeTime'
import { api } from '../../../shared/api'
import type { Entry } from '../../../models'
const props = defineProps<{ serverId: string; commandDetail: string; commandEnabled: boolean; commandName?: string; activeTab?: 'simulate' | 'identities' | 'audit' }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()
const tab = shallowRef<'simulate' | 'identities' | 'audit'>('identities')
watch(() => props.activeTab, value => { if (value) tab.value = value }, { immediate: true })
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const groups = useQuery({ queryKey: computed(() => ['server-groups', props.serverId]), queryFn: () => api.groups(props.serverId) })
const identities = useQuery({ queryKey: computed(() => ['command-identities', props.serverId]), queryFn: () => api.commandRecords(props.serverId, 'command-identities') })
const audits = useQuery({ queryKey: computed(() => ['command-audit', props.serverId]), queryFn: () => api.commandAudit(props.serverId), enabled: computed(() => tab.value === 'audit') })
const identityOpen = shallowRef(false), editing = ref<Entry | null>(null)
const simulateAction = useAction(), diagnoseAction = useAction(), removeAction = useAction(), refresh = useAction()
const senderId = shallowRef('demo-user'), senderName = shallowRef('测试用户'), senderRole = shallowRef('member'), platform = shallowRef('qq'), message = shallowRef('/hello'), conversation = shallowRef('')
const auditSearch = shallowRef(''), auditState = shallowRef('')
const linkedGroups = computed(() => groups.data.value?.filter(group => group.linked) ?? [])
const groupKey = (group: { adapterId: string; peerType: string; peerId: string }) => JSON.stringify([group.adapterId, group.peerType, group.peerId])
const selectedGroup = computed(() => linkedGroups.value.find(group => groupKey(group) === conversation.value))
const typeLabels: Record<string, string> = { group: '群组', private: '私聊', channel: '频道' }
watch(linkedGroups, rows => { if (!rows.some(group => groupKey(group) === conversation.value)) conversation.value = rows[0] ? groupKey(rows[0]) : '' }, { immediate: true })
watch([selectedGroup, adapters.data], ([group, rows]) => {
  const adapter = rows?.find(item => item.id === group?.adapterId)
  try { const kind = JSON.parse(adapter?.detail ?? '{}').adapterType; if (typeof kind === 'string') platform.value = kind.toLowerCase().includes('qqbot') ? 'qqbot' : 'qq' } catch { /* 保留手动填写的平台。 */ }
}, { immediate: true })
const target = computed(() => ({ serverId: props.serverId, platform: platform.value, adapterId: selectedGroup.value?.adapterId ?? '', senderRole: senderRole.value, isBot: false, id: 'simulation-1', type: 'message', messageType: selectedGroup.value?.peerType ?? '', peerId: selectedGroup.value?.peerId ?? '', senderId: senderId.value, senderName: senderName.value, content: message.value }))
const signature = computed(() => JSON.stringify([props.serverId, props.commandDetail, props.commandEnabled, target.value]))
type Decision = { matched?: boolean; allowed?: boolean; reason?: string; reply?: string; args?: string[] }
type Diagnostics = { matched?: number; allowed?: number; invalid?: number; disabled?: number; unsupported?: number; conflict?: boolean; firstMatchId?: string; items?: { id: string; name: string; error?: string; result?: Decision }[] }
const simResult = ref<Decision | null>(null), diagnoseResult = ref<Diagnostics | null>(null)
const reasonLabels: Record<string, string> = { binding_required: '发送者尚未绑定当前服务器', binding_check_unavailable: '绑定校验不可用', binding_check_failed: '绑定校验失败', no_match: '关键词未匹配', invalid_config: '命令配置无效', invalid_event: '消息上下文无效', server_disabled: '服务器已停用', group_commands_disabled: '会话或命令开关已关闭', group_command_not_allowed: '会话白名单未允许此命令', scope_denied: '不在作用范围内', denied: '未通过执行策略', capacity_limited: '限流容量已满', reserved: '已预留执行', rejected: '已拒绝执行', accepted: '平台已接收', platform_accepted: '平台已接收消息', send_failed_or_unconfirmed: '发送失败或尚未确认', concurrency_limited: '达到并发执行上限', allowed: '允许执行', matched: '匹配成功', permission_denied: '权限不足', invalid_arguments: '参数数目不符合要求', disabled: '命令已停用', not_matched: '关键词未匹配', out_of_scope: '不在作用范围内', user_cooldown: '用户仍在冷却中', peer_cooldown: '会话仍在冷却中', rate_limited: '达到每分钟限额', reply_too_long: '生成的回复过长', succeeded: '执行成功', failed: '执行失败', pending: '执行中' }
const reasonLabel = (reason?: string) => reason ? reasonLabels[reason] ?? reason : '无附加原因'
watch(signature, () => { simResult.value = null; diagnoseResult.value = null })
async function simulate() {
  const current = signature.value
  simResult.value = null
  const result = await simulateAction.run('模拟命令草稿', () => api.simulateCommand(props.serverId, { detail: props.commandDetail, enabled: props.commandEnabled, event: target.value }), '模拟完成，请查看评估结果')
  if (result.ok && current === signature.value) simResult.value = result.value.result as Decision
}
async function diagnose() {
  const current = signature.value
  diagnoseResult.value = null
  const result = await diagnoseAction.run('诊断服务器命令', () => api.diagnoseCommands(props.serverId, target.value), '诊断完成，请查看结果')
  if (result.ok && current === signature.value) diagnoseResult.value = result.value as Diagnostics
}
function edit(item: Entry) { editing.value = item; identityOpen.value = true }
function newIdentity() { editing.value = null; identityOpen.value = true }
function discardDraft() { identityOpen.value = false; emit('dirty', false) }
defineExpose({ discardDraft })
async function remove(item: Entry) {
  if (!await confirmAction('删除命令身份？', `删除“${item.name}”后，引用此身份的命令将拒绝执行。`, '删除身份')) return
  const result = await removeAction.run('删除命令身份', () => api.deleteRecord(props.serverId, 'command-identities', item.id), '命令身份已删除')
  if (result.ok) await identities.refetch()
}
function memberCount(item: Entry) { try { const config = JSON.parse(item.detail); if (config.rule) return '组合权限规则'; const members = config.members; return Array.isArray(members) ? `${members.length} 条成员规则` : '配置需修正' } catch { return '配置需修正' } }
async function reload(kind: 'identities' | 'audit' | 'context') {
  await refresh.run('刷新命令工具', async () => {
    if (kind === 'identities') await identities.refetch({ throwOnError: true })
    else if (kind === 'audit') await audits.refetch({ throwOnError: true })
    else await Promise.all([groups.refetch({ throwOnError: true }), adapters.refetch({ throwOnError: true })])
  })
}
const auditStates = computed(() => [...new Set(audits.data.value?.map(row => row.state) ?? [])])
const filteredAudits = computed(() => {
  const query = auditSearch.value.trim().toLowerCase()
  return audits.data.value?.filter(row => (!auditState.value || row.state === auditState.value) && (!query || [row.commandId, row.senderId, row.peerId, row.reason, row.eventId].some(value => value.toLowerCase().includes(query)))) ?? []
})
</script>

<template>
  <section class="work-card command-tools">
    <header v-if="!activeTab" class="card-heading">
      <div>
        <h2>命令身份与执行验证</h2>
        <p>维护当前服务器的身份规则，评估命令并查看执行记录。</p>
      </div>
    </header>
    <nav v-if="!activeTab" class="section-tabs" aria-label="命令工具分区">
      <button type="button" :class="{ active: tab === 'identities' }" :aria-pressed="tab === 'identities'" @click="tab = 'identities'">命令身份</button>
      <button type="button" :class="{ active: tab === 'simulate' }" :aria-pressed="tab === 'simulate'" @click="tab = 'simulate'">模拟与诊断</button>
      <button type="button" :class="{ active: tab === 'audit' }" :aria-pressed="tab === 'audit'" @click="tab = 'audit'">执行审计</button>
    </nav>

    <div v-show="tab === 'identities'" class="card-body tool-panel">
      <header class="section-heading">
        <div>
          <h3>服务器命令身份</h3>
          <p class="muted">在命令权限中选择“自定义命令身份”即可引用。</p>
        </div>
        <div class="row-actions">
          <ActionButton :busy="refresh.pending.value" @click="reload('identities')">刷新</ActionButton>
          <ActionButton variant="primary" @click="newIdentity">新建身份</ActionButton>
        </div>
      </header>
      <StateBlock
        :loading="identities.isPending.value"
        :error="identities.isError.value ? (identities.error.value?.message || '读取命令身份失败') : ''"
        :empty="!identities.data.value?.length"
        loading-text="读取命令身份…"
        empty-title="尚无命令身份"
        empty-description="点击“新建身份”，组合账号、平台角色、会话与绑定条件。"
        :retrying="refresh.pending.value"
        @retry="reload('identities')"
      >
        <div class="data-list">
          <article v-for="item in identities.data.value" :key="item.id" class="data-row">
            <div>
              <b>{{ item.name }}</b>
              <small>{{ item.enabled ? '已启用' : '已停用，引用命令将拒绝执行' }} · {{ memberCount(item) }}</small>
              <small class="mono">{{ item.id }}</small>
            </div>
            <div class="row-actions">
              <StatusPill :label="item.enabled ? '已启用' : '已停用'" :tone="item.enabled ? 'online' : 'neutral'" />
              <ActionButton @click="edit(item)">编辑</ActionButton>
              <ActionButton variant="danger" :busy="removeAction.pending.value" @click="remove(item)">删除</ActionButton>
            </div>
          </article>
        </div>
      </StateBlock>
      <p v-if="removeAction.error.value" class="inline-error" role="alert">{{ removeAction.error.value }}</p>
    </div>

    <div v-show="tab === 'simulate'" class="card-body tool-panel">
      <header>
        <h3>评估消息上下文</h3>
        <p class="muted">模拟和诊断都只读评估：不发送消息、不消耗冷却、不新增执行审计。</p>
      </header>
      <p v-if="groups.isPending.value || adapters.isPending.value" class="loading-line" role="status">读取服务器会话与适配器…</p>
      <div v-if="groups.isError.value || adapters.isError.value" class="inline-error" role="alert">
        <span>{{ groups.error.value?.message || adapters.error.value?.message }}</span>
        <ActionButton size="sm" :busy="refresh.pending.value" @click="reload('context')">重试</ActionButton>
      </div>
      <p v-else-if="!groups.isPending.value && !linkedGroups.length" class="empty-state">请先在“会话关联”中为当前服务器关联会话，再进行评估。</p>
      <form class="simulation-form" @submit.prevent="diagnose">
        <fieldset :disabled="simulateAction.pending.value || diagnoseAction.pending.value" class="simulation-grid">
          <label class="conversation-field">当前服务器已关联会话
            <select v-model="conversation" required>
              <option value="">请选择会话</option>
              <option v-for="group in linkedGroups" :key="groupKey(group)" :value="groupKey(group)">{{ group.name || group.peerId }} · {{ typeLabels[group.peerType] ?? group.peerType }} {{ group.peerId }} · {{ group.adapterId }}{{ group.enabled && group.commandsEnabled ? '' : '（会话或命令开关已关闭）' }}</option>
            </select>
          </label>
          <label>平台
            <select v-model="platform">
              <option value="qq">qq</option>
              <option value="qqbot">qqbot</option>
            </select>
          </label>
          <label>发送者 ID<input v-model="senderId" required maxlength="128"></label>
          <label>发送者名称<input v-model="senderName" maxlength="512"></label>
          <label>平台角色
            <select v-model="senderRole">
              <option value="member">普通成员</option>
              <option value="admin">管理员</option>
              <option value="owner">群主</option>
              <option value="unknown">未知</option>
            </select>
          </label>
          <label class="message-field">消息正文<input v-model="message" required maxlength="8192" placeholder="/hello"></label>
        </fieldset>
        <div class="evaluation-grid">
          <section class="evaluation-card">
            <h4>模拟当前命令</h4>
            <p class="muted">{{ commandDetail ? `当前上下文：${commandName || '未命名命令'}` : '先在命令配置中打开一条命令，即可评估其草稿。' }}</p>
            <p v-if="commandDetail && !commandEnabled" class="muted">此命令已停用，评估将保留停用状态。</p>
            <ActionButton :busy="simulateAction.pending.value" :disabled="simulateAction.pending.value || !selectedGroup || !commandDetail || !senderId.trim() || !message.trim() || diagnoseAction.pending.value" @click="simulate">模拟{{ commandName ? '当前命令' : '命令草稿' }}</ActionButton>
            <p v-if="simulateAction.error.value" class="inline-error" role="alert">{{ simulateAction.error.value }}</p>
            <div v-if="simResult" class="evaluation-result" aria-live="polite">
              <b>{{ simResult.allowed ? '允许执行' : simResult.matched ? '匹配但未获允许' : '未匹配' }}</b>
              <p>{{ reasonLabel(simResult.reason) }}</p>
              <p v-if="simResult.args?.length">参数：{{ simResult.args.join('、') }}</p>
              <pre v-if="simResult.reply" class="reply-preview">{{ simResult.reply }}</pre>
              <details>
                <summary class="muted">查看原始评估</summary>
                <pre class="test-result">{{ JSON.stringify(simResult, null, 2) }}</pre>
              </details>
            </div>
          </section>
          <section class="evaluation-card">
            <h4>诊断服务器命令</h4>
            <p class="muted">使用这条消息评估当前服务器已保存的所有命令，检查匹配冲突和无效配置。</p>
            <ActionButton type="submit" :busy="diagnoseAction.pending.value" :disabled="diagnoseAction.pending.value || !selectedGroup || !senderId.trim() || !message.trim() || simulateAction.pending.value">诊断已保存命令</ActionButton>
            <p v-if="diagnoseAction.error.value" class="inline-error" role="alert">{{ diagnoseAction.error.value }}</p>
            <div v-if="diagnoseResult" class="evaluation-result" aria-live="polite">
              <p>匹配 {{ diagnoseResult.matched ?? 0 }} · 允许 {{ diagnoseResult.allowed ?? 0 }} · 无效 {{ diagnoseResult.invalid ?? 0 }}</p>
              <p class="muted">停用 {{ diagnoseResult.disabled ?? 0 }} · 不支持 {{ diagnoseResult.unsupported ?? 0 }}</p>
              <p v-if="diagnoseResult.conflict" class="inline-error">多条命令同时匹配。首个匹配命令：{{ diagnoseResult.firstMatchId }}</p>
              <ul class="diagnostic-items">
                <li v-for="item in diagnoseResult.items" :key="item.id">
                  <b>{{ item.name }}</b>
                  <span>{{ item.error || (item.result?.allowed ? '允许执行' : reasonLabel(item.result?.reason)) }}</span>
                </li>
              </ul>
              <details>
                <summary class="muted">查看原始诊断</summary>
                <pre class="test-result">{{ JSON.stringify(diagnoseResult, null, 2) }}</pre>
              </details>
            </div>
          </section>
        </div>
      </form>
    </div>

    <div v-show="tab === 'audit'" class="card-body tool-panel">
      <header class="section-heading">
        <div>
          <h3>命令执行审计</h3>
          <p class="muted">这里展示实际执行链路记录；模拟与诊断不会产生记录。</p>
        </div>
        <ActionButton :busy="refresh.pending.value" @click="reload('audit')">刷新审计</ActionButton>
      </header>
      <StateBlock
        :loading="audits.isPending.value"
        :error="audits.isError.value ? (audits.error.value?.message || '读取执行审计失败') : ''"
        :empty="!audits.data.value?.length"
        loading-text="读取执行审计…"
        empty-title="尚无命令执行记录"
        empty-description="该服务器尚无命令执行记录。可先模拟评估，再通过已接入的平台会话验证真实执行。"
        :retrying="refresh.pending.value"
        @retry="reload('audit')"
      >
        <div class="audit-filters">
          <label>查找记录<input v-model="auditSearch" type="search" placeholder="命令 / 发送者 / 会话 ID / 原因"></label>
          <label>执行状态
            <select v-model="auditState">
              <option value="">全部状态</option>
              <option v-for="state in auditStates" :key="state" :value="state">{{ reasonLabel(state) }}</option>
            </select>
          </label>
        </div>
        <p class="list-summary">显示 {{ filteredAudits.length }} / {{ audits.data.value?.length ?? 0 }} 条</p>
        <p v-if="!filteredAudits.length" class="empty-state">没有符合筛选条件的执行记录。</p>
        <div v-else class="data-list">
          <article v-for="row in filteredAudits" :key="row.id" class="audit-entry">
            <header>
              <b>{{ reasonLabel(row.state) }}</b>
              <time :datetime="row.updatedAt" :title="absoluteTime(row.updatedAt)">{{ relativeTime(row.updatedAt) || absoluteTime(row.updatedAt) }}</time>
            </header>
            <p>{{ reasonLabel(row.reason) }}</p>
            <dl>
              <div><dt>命令 ID</dt><dd>{{ row.commandId }}</dd></div>
              <div><dt>来源会话</dt><dd>{{ typeLabels[row.peerType] ?? row.peerType }} {{ row.peerId }}</dd></div>
              <div><dt>发送者</dt><dd>{{ row.senderId }}</dd></div>
              <div><dt>耗时</dt><dd>{{ row.durationMs }} ms</dd></div>
            </dl>
            <details>
              <summary class="muted">记录详情</summary>
              <pre class="test-result">{{ JSON.stringify(row, null, 2) }}</pre>
            </details>
          </article>
        </div>
      </StateBlock>
    </div>

    <p v-if="refresh.error.value" class="inline-error" role="alert">{{ refresh.error.value }}</p>
    <CommandIdentityEditor :server-id="serverId" :open="identityOpen" :entry="editing" @close="identityOpen = false" @dirty="emit('dirty', $event)" />
  </section>
</template>
