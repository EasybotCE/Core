<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import type { Entry } from '../../../models'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import UiModal from '../../../shared/ui/UiModal.vue'
import ActionButton from '../../../shared/ui/ActionButton.vue'
const props = defineProps<{ serverId: string; open: boolean; entry: Entry | null }>()
const emit = defineEmits<{ close: []; dirty: [value: boolean] }>()
const client = useQueryClient()
const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
const save = useAction(), refresh = useAction()
const name = shallowRef(''), enabled = shallowRef(true), raw = shallowRef('{}'), baseline = shallowRef(''), advanced = shallowRef(false), validationError = shallowRef('')
const parsed = computed<Record<string, unknown> | null>(() => {
  try { const value = JSON.parse(raw.value); return value && typeof value === 'object' && !Array.isArray(value) ? value : null } catch { return null }
})
const members = computed<Record<string, unknown>[]>(() => Array.isArray(parsed.value?.members) && parsed.value.members.every(member => member && typeof member === 'object' && !Array.isArray(member)) ? parsed.value.members as Record<string, unknown>[] : [])
function setMembers(value: Record<string, unknown>[]) { if (parsed.value) raw.value = JSON.stringify({ ...parsed.value, members: value }, null, 2) }
function updateMember(index: number, key: string, event: Event) {
  setMembers(members.value.map((member, position) => position === index ? { ...member, [key]: (event.target as HTMLInputElement).value } : member))
}
function addMember() { setMembers([...members.value, { adapterId: adapters.data.value?.[0]?.id ?? '', platform: 'qq', userId: '', role: '' }]) }
function removeMember(index: number) { setMembers(members.value.filter((_, position) => position !== index)) }
const snapshot = () => JSON.stringify([name.value, enabled.value, raw.value])
const dirty = computed(() => props.open && snapshot() !== baseline.value)
watch(() => [props.open, props.entry] as const, ([open]) => {
  if (!open) return
  name.value = props.entry?.name ?? ''
  enabled.value = props.entry?.enabled ?? true
  raw.value = props.entry?.detail ?? JSON.stringify({ members: [{ adapterId: adapters.data.value?.[0]?.id ?? '', platform: 'qq', userId: '', role: '' }] }, null, 2)
  validationError.value = ''
  advanced.value = !parsed.value || !members.value.length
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
  if (!parsed.value || !members.value.length || members.value.length > 1000) { validationError.value = '身份配置必须是有效 JSON 对象，并包含 1–1000 条成员规则。'; return }
  if (members.value.some(member => !member.adapterId || !['qq', 'qqbot'].includes(String(member.platform)) || (!member.userId && !member.role) || (member.role && !['admin', 'owner'].includes(String(member.role))))) { validationError.value = '每条规则必须填写适配器、平台，以及用户 ID 或管理角色。'; return }
  const serverId = props.serverId, entry = props.entry
  const payload = { kind: 'command-identities', name: name.value.trim(), enabled: enabled.value, detail: JSON.stringify(parsed.value) }
  const result = await save.run('保存命令身份', () => entry ? api.updateRecord(serverId, 'command-identities', entry.id, payload) : api.createRecord(serverId, 'command-identities', payload), '命令身份已保存')
  if (result.ok) { baseline.value = snapshot(); emit('close'); await client.invalidateQueries({ queryKey: ['command-identities', serverId] }) }
}
</script>

<template>
  <UiModal :open="open" :title="entry ? '编辑命令身份' : '新建命令身份'" description="身份只在当前服务器有效。任意一条成员规则匹配即可获得此身份。" :wide="true" :busy="save.pending.value" @close="close">
    <form class="card-form identity-form" @submit.prevent="submit"><fieldset :disabled="save.pending.value">
      <div class="identity-basics"><label>身份名称<input v-model="name" required maxlength="100" placeholder="例如：服务器维护组"></label><label class="check-line"><input v-model="enabled" type="checkbox">启用身份</label></div>
      <div class="section-heading"><h3>成员规则</h3><ActionButton :disabled="!parsed || members.length >= 1000" @click="addMember">添加成员规则</ActionButton></div>
      <p class="muted">同一规则内的条件需要全部匹配。指定用户时可不限制角色；只选择角色时匹配该适配器和平台下的对应角色。</p>
      <p v-if="adapters.isPending.value" role="status">读取适配器…</p>
      <div v-if="adapters.isError.value" class="inline-error" role="alert">{{ adapters.error.value?.message }} <ActionButton :busy="refresh.pending.value" @click="refresh.run('刷新适配器', () => adapters.refetch({ throwOnError: true }))">重试</ActionButton></div>
      <p v-else-if="!adapters.isPending.value && !adapters.data.value?.length" class="inline-error">尚无适配器，请先添加适配器，再配置成员规则。</p>
      <article v-for="(member, index) in members" :key="index" class="member-rule">
        <header><b>成员规则 {{ index + 1 }}</b><ActionButton variant="danger" @click="removeMember(index)">移除规则</ActionButton></header>
        <div class="member-fields"><label>适配器<select :value="member.adapterId" required @change="updateMember(index, 'adapterId', $event)"><option value="">请选择适配器</option><option v-if="member.adapterId && !adapters.data.value?.some(item => item.id === member.adapterId)" :value="String(member.adapterId)">原适配器 · {{ member.adapterId }}</option><option v-for="adapter in adapters.data.value" :key="adapter.id" :value="adapter.id">{{ adapter.name }} · {{ adapter.id }}</option></select></label>
          <label>平台<select :value="member.platform" @change="updateMember(index, 'platform', $event)"><option value="qq">QQ（qq）</option><option value="qqbot">QQ 官方机器人（qqbot）</option></select></label>
          <label>用户 ID<input :value="member.userId" maxlength="128" :required="!member.role" placeholder="不限制角色时必填" @input="updateMember(index, 'userId', $event)"></label>
          <label>平台角色<select :value="member.role || ''" @change="updateMember(index, 'role', $event)"><option value="">不限制角色（需填写用户 ID）</option><option value="admin">管理员</option><option value="owner">群主</option></select></label></div>
      </article>
      <p v-if="!members.length" class="empty-state">请添加至少一条成员规则；原 JSON 无法识别时，可展开高级配置修正。</p>
      <details :open="advanced" @toggle="advanced = ($event.target as HTMLDetailsElement).open"><summary>高级身份 JSON（可选）</summary><label>完整身份配置<textarea v-model="raw" rows="10" spellcheck="false" :aria-invalid="!parsed"></textarea></label><p class="muted">未展示的身份字段和成员字段会保留。</p></details>
      <p v-if="validationError || save.error.value" class="inline-error" role="alert">{{ validationError || save.error.value }}</p>
      <footer class="identity-footer"><small class="muted" role="status">{{ dirty ? '有未保存修改' : '身份仅应用于当前服务器' }}</small><div class="row-actions"><ActionButton :disabled="save.pending.value" @click="close">取消</ActionButton><ActionButton type="submit" variant="primary" :busy="save.pending.value">保存身份</ActionButton></div></footer>
    </fieldset></form>
  </UiModal>
</template>

<style scoped>
.identity-form { padding: 0; }
.identity-basics, .member-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.identity-form .check-line { display: flex; align-items: center; gap: 8px; }
.member-rule { border: 1px solid var(--line-soft); border-radius: 6px; padding: 15px; background: var(--surface-inset); }
.member-rule header, .identity-footer { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.member-rule header { margin-bottom: 14px; font-size: 13px; }
summary { cursor: pointer; font-size: 13px; margin-bottom: 12px; }
@media (max-width: 640px) { .identity-basics, .member-fields { grid-template-columns: 1fr; } .identity-footer { align-items: stretch; flex-direction: column; } }
</style>
