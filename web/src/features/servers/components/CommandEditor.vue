<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import type { Entry } from '../../../models'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { RouterLink } from 'vue-router'
import CommandReplyEditor from './CommandReplyEditor.vue'
import { jsonErrorPosition } from '../commandPresentation'
import ActionButton from '../../../shared/ui/ActionButton.vue'

const props = defineProps<{ serverId: string; entry: Entry | null; open: boolean }>()
const emit = defineEmits<{ close: []; saved: [entry: Entry]; dirty: [value: boolean]; draft: [detail: string, enabled: boolean, name: string]; 'manage-identities': []; simulate: [] }>()
const client = useQueryClient()
const save = useAction()
const refresh = useAction()
const groups = useQuery({ queryKey: computed(() => ['server-groups', props.serverId]), queryFn: () => api.groups(props.serverId) })
const identities = useQuery({ queryKey: computed(() => ['command-identities', props.serverId]), queryFn: () => api.commandRecords(props.serverId, 'command-identities') })
const templates = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const linkedGroups = computed(() => groups.data.value?.filter(group => group.linked) ?? [])
const name = shallowRef('')
const enabled = shallowRef(true)
const raw = shallowRef('{}')
const baseline = shallowRef('')
const advanced = shallowRef(false)
const validationError = shallowRef('')
const identitySearch = shallowRef('')
const filteredIdentities = computed(() => (identities.data.value ?? []).filter(item => item.id === identityId.value || item.name.toLowerCase().includes(identitySearch.value.toLowerCase())))
const jsonError = computed(() => jsonErrorPosition(raw.value))
const permissionSummary = computed(() => `${({ all: '所有人', admin: '平台管理员或群主', owner: '仅平台群主', custom: '自定义身份' } as Record<string, string>)[permission.value] ?? '权限无效'}${requireBinding.value ? ' · 需要绑定' : ''}`)
const defaultDetail = { keyword: 'hello', aliases: [], prefix: '/', match: 'exact', reply: '你好，{sender}', permission: 'all', peerTypes: ['group'], minArgs: 0, maxArgs: 0, userCooldown: 0, peerCooldown: 0, perMinute: 30 }
const parsed = computed<Record<string, unknown> | null>(() => {
  try { const value = JSON.parse(raw.value); return value && typeof value === 'object' && !Array.isArray(value) ? value : null } catch { return null }
})
function patch(key: string, value: unknown) {
  if (parsed.value) raw.value = JSON.stringify({ ...parsed.value, [key]: value }, null, 2)
}
function textField(key: string, fallback = '') {
  return computed({ get: () => typeof parsed.value?.[key] === 'string' ? parsed.value[key] as string : fallback, set: (value: string) => patch(key, value) })
}
function listField(key: string) {
  return computed<string[]>({ get: () => Array.isArray(parsed.value?.[key]) ? parsed.value[key] as string[] : [], set: value => patch(key, value) })
}
function numberField(key: string, fallback = 0) {
  return computed<number | string>({ get: () => typeof parsed.value?.[key] === 'number' ? parsed.value[key] as number : fallback, set: value => patch(key, value === '' ? null : Number(value)) })
}
const keyword = textField('keyword'), prefix = textField('prefix'), match = textField('match', 'exact'), reply = textField('reply')
const permission = textField('permission', 'all'), identityId = textField('identityId')
const actionType = computed({ get: () => (parsed.value?.action as Record<string,unknown> | undefined)?.type === 'image-template' ? 'image-template' : 'text', set: (value:string) => { if(value==='text') patch('action',{type:'text'}); else patch('action',{type:'image-template',templateId:'',itemKey:'',fallbackOnFailure:true,textFallback:reply.value}) } })
const actionConfig = computed(() => parsed.value?.action as Record<string,unknown> | undefined)
const selectedTemplate = computed(() => String(actionConfig.value?.templateId ?? ''))
const selectedItem = computed({ get: () => String(actionConfig.value?.itemKey ?? ''), set: (value:string) => patch('action',{...actionConfig.value,type:'image-template',itemKey:value}) })
const fallbackEnabled = computed({ get: () => actionConfig.value?.fallbackOnFailure === true, set: (value:boolean) => patch('action',{...actionConfig.value,fallbackOnFailure:value}) })
const fallbackText = computed({ get: () => String(actionConfig.value?.textFallback ?? ''), set: (value:string) => patch('action',{...actionConfig.value,textFallback:value}) })
const requireBinding = computed({ get: () => parsed.value?.requireBinding === true, set: (value: boolean) => patch('requireBinding', value) })
const adapterIds = listField('adapterIds'), peerTypes = listField('peerTypes'), peerIds = listField('peerIds'), userIds = listField('userIds'), aliases = listField('aliases')
const aliasesText = computed({ get: () => aliases.value.join('\n'), set: (value: string) => { aliases.value = value.split(/[\n,，]/).map(item => item.trim()).filter(Boolean) } })
const usersText = computed({ get: () => userIds.value.join('\n'), set: (value: string) => { userIds.value = value.split(/[\n,，]/).map(item => item.trim()).filter(Boolean) } })
const minArgs = numberField('minArgs'), maxArgs = numberField('maxArgs'), userCooldown = numberField('userCooldown'), peerCooldown = numberField('peerCooldown'), perMinute = numberField('perMinute', 30)
const adapterOptions = computed(() => [...new Set(linkedGroups.value.map(group => group.adapterId))])
const typeLabels: Record<string, string> = { group: '群组', private: '私聊', channel: '频道' }
const typeOptions = computed(() => [...new Set(linkedGroups.value.map(group => group.peerType))])
const peerOptions = computed(() => [...new Map(linkedGroups.value.map(group => [group.peerId, group])).values()])
const effectiveGroups = computed(() => linkedGroups.value.filter(group => (!adapterIds.value.length || adapterIds.value.includes(group.adapterId)) && (!peerTypes.value.length || peerTypes.value.includes(group.peerType)) && (!peerIds.value.length || peerIds.value.includes(group.peerId))))
const staleScope = computed(() => [
  ...adapterIds.value.filter(id => !adapterOptions.value.includes(id)).map(id => `适配器 ${id}`),
  ...peerTypes.value.filter(id => !typeOptions.value.includes(id)).map(id => `会话类型 ${id}`),
  ...peerIds.value.filter(id => !peerOptions.value.some(group => group.peerId === id)).map(id => `会话 ${id}`),
])
const identityMissing = computed(() => identityId.value && !identities.data.value?.some(item => item.id === identityId.value))
const snapshot = () => JSON.stringify([name.value, enabled.value, raw.value])
const dirty = computed(() => props.open && snapshot() !== baseline.value)
const replyBytes = computed(() => new TextEncoder().encode(reply.value).length)
function resetDraft() {
  name.value = props.entry?.name ?? ''
  enabled.value = props.entry?.enabled ?? true
  raw.value = props.entry?.detail ?? JSON.stringify(defaultDetail, null, 2)
  advanced.value = !parsed.value || Boolean(parsed.value.schemaVersion)
  validationError.value = ''
  baseline.value = snapshot()
}
watch(() => [props.open, props.entry] as const, ([open]) => { if (open) resetDraft() }, { immediate: true })
watch(dirty, value => emit('dirty', value), { immediate: true })
watch([raw, enabled, name], () => { if (props.open) emit('draft', raw.value, enabled.value, name.value) }, { immediate: true })
async function close() {
  if (save.pending.value) return
  if (dirty.value && !await confirmAction('放弃命令修改？', '关闭编辑会丢弃本次未保存的命令修改。', '放弃修改')) return
  emit('close')
}
function revealInvalid(event: Event) {
  const field = event.target as HTMLElement
  const disclosure = field.closest('details')
  if (disclosure) disclosure.open = true
}
function clearStaleScope() {
  adapterIds.value = adapterIds.value.filter(id => adapterOptions.value.includes(id))
  peerTypes.value = peerTypes.value.filter(id => typeOptions.value.includes(id))
  peerIds.value = peerIds.value.filter(id => peerOptions.value.some(group => group.peerId === id))
}
async function submit() {
  validationError.value = ''
  if (!name.value.trim()) { validationError.value = '请填写命令名称。'; return }
  if (!parsed.value) { validationError.value = '高级 JSON 必须是一个有效对象。'; advanced.value = true; return }
  if (parsed.value.schemaVersion !== undefined) { validationError.value = '旧版预览配置不能直接运行，请按文本命令格式重新配置。原始字段仍保留在高级 JSON 中。'; return }
  if (match.value === 'regex' && aliases.value.length) { validationError.value = '正则命令不支持别名，请清空别名后保存。'; return }
  if (Number(maxArgs.value) < Number(minArgs.value)) { validationError.value = '最多参数数目不能小于最少参数数目。'; return }
  if (replyBytes.value > 4000) { validationError.value = '回复内容不能超过 4000 字节。'; return }
  if (permission.value === 'custom' && !identityId.value) { validationError.value = '请选择当前服务器的命令身份。'; return }
  const serverId = props.serverId
  const entry = props.entry
  const payload = { name: name.value.trim(), enabled: enabled.value, detail: JSON.stringify(parsed.value), kind: 'commands' }
  const result = await save.run(entry ? '更新命令' : '创建命令', () => entry ? api.updateRecord(serverId, 'commands', entry.id, payload) : api.createRecord(serverId, 'commands', payload), '命令配置已保存')
  if (result.ok) {
    baseline.value = snapshot()
    emit('saved', result.value)
    await client.invalidateQueries({ queryKey: ['commands', serverId] })
  }
}
async function reloadDependencies() {
  await refresh.run('刷新命令选项', () => Promise.all([groups.refetch({ throwOnError: true }), identities.refetch({ throwOnError: true })]))
}
</script>

<template>
  <section v-if="open" class="work-card editor-shell" aria-label="命令编辑器">
    <header class="card-heading">
      <div>
        <h2>{{ entry ? '编辑命令' : '新建命令' }}</h2>
        <p>{{ dirty ? '有未保存修改' : '按分区填写当前服务器的命令策略' }}</p>
      </div>
<div class="row-actions"><ActionButton @click="emit('simulate')">模拟草稿</ActionButton><ActionButton :disabled="save.pending.value" @click="close">关闭编辑</ActionButton></div>
    </header>
    <form class="card-form" @submit.prevent="submit" @invalid.capture="revealInvalid">
      <fieldset :disabled="save.pending.value" class="editor-fields">
        <section class="editor-section">
          <h3>基本信息</h3>
          <div class="field-grid">
            <label>命令名称<input v-model="name" required maxlength="100" placeholder="例如：服务器问候"></label>
            <label class="check-line"><input v-model="enabled" type="checkbox">启用此命令</label>
          </div>
          <fieldset :disabled="!parsed" class="field-grid">
            <label>关键词 / 正则表达式<input v-model="keyword" required placeholder="hello"></label>
            <label>命令前缀<input v-model="prefix" placeholder="/，留空表示无前缀"></label>
            <label>匹配方式
              <select v-model="match">
                <option value="exact">精确关键词</option>
                <option value="regex">正则表达式（Go RE2）</option>
              </select>
            </label>
            <label>别名（每行一个）
              <textarea v-model="aliasesText" rows="2" :aria-invalid="match === 'regex' && aliases.length > 0" placeholder="hi&#10;你好"></textarea>
              <small class="field-hint">{{ match === 'regex' ? '正则命令不支持别名，保存前请清空。' : '关键词和别名都不能包含空白字符，最多 32 个别名。' }}</small>
            </label>
          </fieldset>
        </section>

        <details class="editor-section command-disclosure"><summary>作用范围 · {{ effectiveGroups.length }} 个关联会话</summary>
          <p class="muted">仅列出当前服务器已关联的会话。每类不勾选表示不限，各类条件同时生效。</p>
          <fieldset :disabled="!parsed" class="editor-fields">
            <div v-if="groups.isPending.value" class="loading-line" role="status">读取已关联会话…</div>
            <div v-else-if="groups.isError.value" class="inline-error" role="alert">
              <span>{{ groups.error.value?.message }}</span>
              <ActionButton size="sm" :busy="refresh.pending.value" @click="reloadDependencies">重试</ActionButton>
            </div>
            <p v-else-if="!linkedGroups.length" class="empty-state">尚未关联会话。请先在“会话关联”中添加，保存配置后仍需关联并启用会话才会生效。</p>
            <div v-else class="scope-grid">
              <fieldset>
                <legend>适配器</legend>
                <label v-for="id in adapterOptions" :key="id" class="check-line"><input v-model="adapterIds" type="checkbox" :value="id">{{ id }}</label>
              </fieldset>
              <fieldset>
                <legend>会话类型</legend>
                <label v-for="kind in typeOptions" :key="kind" class="check-line"><input v-model="peerTypes" type="checkbox" :value="kind">{{ typeLabels[kind] ?? kind }}</label>
              </fieldset>
              <fieldset>
                <legend>会话</legend>
                <label v-for="group in peerOptions" :key="group.peerId" class="check-line">
                  <input v-model="peerIds" type="checkbox" :value="group.peerId">
                  <span class="check-card-body">
                    <span>{{ group.name || group.peerId }}</span>
                    <small>{{ typeLabels[group.peerType] ?? group.peerType }} · {{ group.peerId }}</small>
                  </span>
                </label>
              </fieldset>
            </div>
            <p v-if="!groups.isPending.value && !groups.isError.value" class="scope-summary">当前范围覆盖 {{ effectiveGroups.length }} 个已关联会话；其中 {{ effectiveGroups.filter(group => group.enabled && group.commandsEnabled).length }} 个已启用会话与命令开关，最终还受会话命令白名单限制。</p>
            <div v-if="staleScope.length && !groups.isPending.value && !groups.isError.value" class="inline-error">
              <span>原配置含已不在关联目录中的范围：{{ staleScope.join('、') }}。保存时会保留。</span>
              <ActionButton size="sm" @click="clearStaleScope">清理这些范围限制</ActionButton>
            </div>
          </fieldset>
        </details>

        <details open class="editor-section command-disclosure"><summary>权限与身份 · {{ permissionSummary }}</summary>
          <fieldset :disabled="!parsed" class="editor-fields">
            <div class="field-grid">
              <label>允许执行的人
                <select v-model="permission">
                  <option value="all">所有人</option>
                  <option value="admin">平台管理员或群主</option>
                  <option value="owner">仅平台群主</option>
                  <option value="custom">自定义命令身份</option>
                </select>
              </label>
              <label v-if="permission === 'custom'">当前服务器命令身份
                <input v-model="identitySearch" type="search" aria-label="搜索命令身份" placeholder="搜索身份名称">
                <select v-model="identityId" required>
                  <option value="">请选择身份</option>
                  <option v-if="identityMissing" :value="identityId">已失效身份 · {{ identityId }}</option>
                  <option v-for="identity in filteredIdentities" :key="identity.id" :value="identity.id">{{ identity.name }}{{ identity.enabled ? '' : '（已停用，执行将拒绝）' }}</option>
                </select>
                <small v-if="identities.isPending.value" class="field-hint">正在读取身份…</small>
                <small v-else-if="!identities.data.value?.length" class="field-hint">请在权限身份分区创建规则。</small>
                <small v-if="identityMissing" class="inline-error">引用的身份已失效，命令将拒绝执行。</small>
                <ActionButton size="sm" @click="emit('manage-identities')">管理身份（保留命令草稿）</ActionButton>
              </label>
              <label class="check-line"><input v-model="requireBinding" type="checkbox">同时要求已绑定当前服务器</label>
              <label :class="{ 'field-full': permission === 'custom' }">限定发送者 ID（每行一个，可选）
                <textarea v-model="usersText" rows="2" placeholder="留空表示不限发送者 ID"></textarea>
                <small class="field-hint">此限制会与上方权限同时检查。</small>
              </label>
            </div>
            <div v-if="identities.isError.value" class="inline-error" role="alert">
              <span>身份读取失败：{{ identities.error.value?.message }}</span>
              <ActionButton size="sm" :busy="refresh.pending.value" @click="reloadDependencies">重试</ActionButton>
            </div>
          </fieldset>
        </details>

        <details class="editor-section command-disclosure"><summary>参数与限流 · 每分钟 {{ perMinute }} 次</summary>
          <fieldset :disabled="!parsed" class="editor-fields">
            <div class="field-grid limits-grid">
              <label>最少参数<input v-model.number="minArgs" type="number" min="0" max="32" step="1" required></label>
              <label>最多参数<input v-model.number="maxArgs" type="number" :min="Number(minArgs) || 0" max="32" step="1" required></label>
              <label>用户冷却（秒）<input v-model.number="userCooldown" type="number" min="0" max="86400" step="1" required></label>
              <label>会话冷却（秒）<input v-model.number="peerCooldown" type="number" min="0" max="86400" step="1" required></label>
              <label>每分钟限额<input v-model.number="perMinute" type="number" min="1" max="600" step="1" required></label>
            </div>
            <p class="muted">冷却填 0 表示关闭；最多参数填 0 表示不接受参数。每分钟限额允许 1–600 次。</p>
          </fieldset>
        </details>

        <section class="editor-section">
          <h3>命令动作</h3>
          <fieldset :disabled="!parsed" class="editor-fields">
            <label>动作类型
              <select v-model="actionType">
                <option value="text">文本回复</option>
                <option value="image-template">渲染图片模板</option>
              </select>
            </label>
            <template v-if="actionType === 'image-template'">
              <div class="field-grid">
                <label>图片模板
                  <select :value="selectedTemplate" @change="patch('action',{...actionConfig,type:'image-template',templateId:($event.target as HTMLSelectElement).value,itemKey:''})">
                    <option value="">请选择已导入的模板</option>
                    <option v-for="item in templates.data.value" :key="item.id" :value="item.id">{{ item.name }} · {{ item.id }}</option>
                  </select>
                </label>
                <label>子模板 key
                  <input :value="selectedItem" required placeholder="例如 status" @input="selectedItem = ($event.target as HTMLInputElement).value">
                </label>
              </div>
              <label class="check-line"><input v-model="fallbackEnabled" type="checkbox">图片渲染或投递失败时回退为文本</label>
              <CommandReplyEditor v-if="fallbackEnabled" v-model="fallbackText" label="回退文本" />
              <RouterLink :to="`/servers/${serverId}/resources`" class="text-link">检查当前服务器的模板启用状态</RouterLink>
              <small v-if="templates.isError.value" class="inline-error">模板列表读取失败：{{ templates.error.value?.message }}</small>
            </template>
            <template v-else>
              <CommandReplyEditor v-model="reply" label="回复模板" required />
            </template>
          </fieldset>
        </section>

        <details :open="advanced" class="editor-section advanced-json" @toggle="advanced = ($event.target as HTMLDetailsElement).open">
          <summary>高级 JSON（可选）</summary>
          <p class="muted">与上方字段同步。未展示的原有字段会保留；无效 JSON 需先修正才能使用结构化表单。</p>
          <label>完整命令配置<textarea v-model="raw" rows="14" spellcheck="false" class="code-input" :aria-invalid="!parsed"></textarea></label>
          <p v-if="!parsed" class="inline-error" role="alert">{{ jsonError || '请输入有效的 JSON 对象，不能是数组或 null。' }}</p>
        </details>

        <p v-if="validationError || save.error.value" class="inline-error" role="alert">{{ validationError || save.error.value }}</p>
        <footer class="editor-footer">
          <span class="muted" role="status">{{ dirty ? '有未保存修改，可模拟当前草稿' : '配置仅应用于当前服务器' }}</span>
          <div class="row-actions">
            <ActionButton :disabled="save.pending.value || !dirty" @click="resetDraft">撤销修改</ActionButton>
            <ActionButton :disabled="save.pending.value" @click="close">取消</ActionButton>
            <ActionButton type="submit" variant="primary" :busy="save.pending.value" busy-label="保存中…">保存命令</ActionButton>
          </div>
        </footer>
      </fieldset>
    </form>
  </section>
</template>


<style scoped>
.editor-shell { min-width: 0; position: sticky; top: 78px; max-height: calc(100dvh - 100px); overflow: auto; }
.editor-shell > .card-heading { position: sticky; top: 0; background: var(--surface-card); z-index: 2; }
.command-disclosure > summary { cursor: pointer; font-weight: 600; padding: 6px 0; }
.command-disclosure[open] > summary { margin-bottom: 12px; }
.editor-footer { position: sticky; bottom: -1px; background: var(--surface-card); padding-block: 12px; border-top: 1px solid var(--line-soft); }
@media (max-width: 1180px) { .editor-shell { position: static; max-height: none; } }
</style>
