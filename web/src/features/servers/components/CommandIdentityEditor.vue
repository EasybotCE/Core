<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import type { Entry } from '../../../models'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import UiModal from '../../../shared/ui/UiModal.vue'
import CommandRuleEditor from './CommandRuleEditor.vue'
import { legacyIdentityRule, legacyIdentityAtLimit, newIdentityRule, countIdentityRules, readIdentityRule, type IdentityRule } from '../identityRules'
import { jsonErrorPosition } from '../commandPresentation'
import ActionButton from '../../../shared/ui/ActionButton.vue'
const props = defineProps<{ serverId: string; open: boolean; entry: Entry | null }>()
const emit = defineEmits<{ close: []; dirty: [value: boolean] }>()
const client = useQueryClient()
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const groups = useQuery({ queryKey: computed(() => ['server-groups', props.serverId]), queryFn: () => api.groups(props.serverId) })
const conversations = computed(() => groups.data.value?.filter(item => item.linked) ?? [])
const loadedLegacy = shallowRef(false)
const rule = computed(() => readIdentityRule(parsed.value?.rule))
const jsonError = computed(() => jsonErrorPosition(raw.value))
function updateRule(value: IdentityRule) { if (parsed.value) raw.value = JSON.stringify({ ...parsed.value, rule: value }, null, 2) }
async function refreshOptions() { await refresh.run('刷新身份选项', () => Promise.all([adapters.refetch({ throwOnError: true }), groups.refetch({ throwOnError: true })])) }
const save = useAction(), refresh = useAction()
const name = shallowRef(''), enabled = shallowRef(true), raw = shallowRef('{}'), baseline = shallowRef(''), advanced = shallowRef(false), validationError = shallowRef('')
const parsed = computed<Record<string, unknown> | null>(() => {
  try { const value = JSON.parse(raw.value); return value && typeof value === 'object' && !Array.isArray(value) ? value : null } catch { return null }
})
const snapshot = () => JSON.stringify([name.value, enabled.value, raw.value])
const dirty = computed(() => props.open && snapshot() !== baseline.value)
watch(() => [props.open, props.entry] as const, ([open]) => {
  if (!open) return
  name.value = props.entry?.name ?? ''
  enabled.value = props.entry?.enabled ?? true
  raw.value = props.entry?.detail ?? JSON.stringify({ rule: newIdentityRule('all') }, null, 2)
  loadedLegacy.value = Array.isArray(parsed.value?.members) && !parsed.value?.rule
  if (loadedLegacy.value && parsed.value && (parsed.value.members as unknown[]).every(member => member && typeof member === 'object' && !Array.isArray(member))) {
    const { members, ...rest } = parsed.value
    raw.value = JSON.stringify({ ...rest, rule: legacyIdentityRule(members as Record<string, unknown>[]) }, null, 2)
  }
  validationError.value = ''
  advanced.value = !parsed.value || !rule.value
  baseline.value = snapshot()
}, { immediate: true })
watch(dirty, value => emit('dirty', value), { immediate: true })
async function close() {
  if (save.pending.value) return
  if (dirty.value && !await confirmAction('放弃身份修改？', '关闭编辑会丢弃本次未保存的成员规则。', '放弃修改')) return
  emit('close')
}
async function submit() {
  validationError.value = ''
  if (!name.value.trim()) { validationError.value = '请填写身份名称。'; return }
  if (!parsed.value || !rule.value) { validationError.value = '请提供有效的规则树。'; return }
  const legacy = loadedLegacy.value ? legacyIdentityAtLimit(rule.value) : undefined
  if (!legacy && countIdentityRules(rule.value) > 1000) { validationError.value = '规则树最多包含 1000 个节点。'; return }
  const { rule: _rule, ...otherFields } = parsed.value
  const config = legacy ? { ...otherFields, ...legacy } : parsed.value
  const serverId = props.serverId, entry = props.entry
  const payload = { kind: 'command-identities', name: name.value.trim(), enabled: enabled.value, detail: JSON.stringify(config) }
  const result = await save.run('保存命令身份', () => entry ? api.updateRecord(serverId, 'command-identities', entry.id, payload) : api.createRecord(serverId, 'command-identities', payload), '命令身份已保存')
  if (result.ok) { baseline.value = snapshot(); emit('close'); await client.invalidateQueries({ queryKey: ['command-identities', serverId] }) }
}
</script>

<template>
  <UiModal :open="open" :title="entry ? '编辑命令身份' : '新建命令身份'" description="身份只在当前服务器有效。使用逻辑组组合成员、会话和绑定条件。" :wide="true" :busy="save.pending.value" @close="close">
    <form class="card-form identity-form" @submit.prevent="submit">
      <fieldset :disabled="save.pending.value">
        <div class="identity-basics">
          <label>身份名称<input v-model="name" required maxlength="100" placeholder="例如：服务器维护组"></label>
          <label class="check-line"><input v-model="enabled" type="checkbox">启用身份</label>
        </div>
        <h3>权限规则树</h3>
        <p v-if="loadedLegacy" class="notice-warning">旧成员配置已按“满足任意成员”载入。保存后仅此身份使用规则树，其他身份保持原格式。</p>
        <p v-if="adapters.isError.value || groups.isError.value" class="inline-error" role="alert">{{ adapters.error.value?.message || groups.error.value?.message }}</p>
        <ActionButton v-if="adapters.isError.value || groups.isError.value" size="sm" :busy="refresh.pending.value" @click="refreshOptions">重试</ActionButton>
        <p v-if="!rule" class="inline-error">规则结构无效，请展开高级配置修正。</p>
        <CommandRuleEditor v-if="rule" :rule="rule" :adapters="adapters.data.value ?? []" :conversations="conversations" @update:rule="updateRule" />
        <details :open="advanced" class="editor-section advanced-json" @toggle="advanced = ($event.target as HTMLDetailsElement).open">
          <summary>高级身份 JSON（可选）</summary>
          <label>完整身份配置<textarea v-model="raw" rows="10" spellcheck="false" class="code-input" :aria-invalid="!parsed"></textarea></label>
          <p v-if="jsonError" class="inline-error" role="alert">{{ jsonError }}</p><p class="muted">最多 5 层、1000 个节点。空组、未知条件或绑定查询失败均拒绝授权。最终由后端验证规则。</p>
        </details>
        <p v-if="validationError || save.error.value" class="inline-error" role="alert">{{ validationError || save.error.value }}</p>
        <footer class="identity-footer">
          <small class="muted" role="status">{{ dirty ? '有未保存修改' : '身份仅应用于当前服务器' }}</small>
          <div class="row-actions">
            <ActionButton :disabled="save.pending.value" @click="close">取消</ActionButton>
            <ActionButton type="submit" variant="primary" :busy="save.pending.value" busy-label="保存中…">保存身份</ActionButton>
          </div>
        </footer>
      </fieldset>
    </form>
  </UiModal>
</template>
