<script setup lang="ts">
import { computed, reactive, shallowRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { api, type BridgeSnapshot, type ServerView } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { useUnsavedChanges } from '../../../shared/ui/useUnsavedChanges'
import ActionButton from '../../../shared/ui/ActionButton.vue'

const props = defineProps<{ server: ServerView; snapshot?: BridgeSnapshot }>()
const client = useQueryClient()
const save = useAction()

function readDetail(detail: string): Record<string, unknown> | null {
  try {
    const value: unknown = JSON.parse(detail || '{}')
    return value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : null
  } catch { return null }
}
function settings(server: ServerView) {
  const detail = readDetail(server.detail)
  return {
    name: server.name,
    address: typeof detail?.address === 'string' ? detail.address : '',
    enabled: server.enabled,
    requireBinding: detail?.requireBinding === true,
    kickMessage: typeof detail?.kickMessage === 'string' ? detail.kickMessage : '',
  }
}
const baseline = shallowRef(settings(props.server))
const form = reactive({ ...baseline.value })
const dirty = computed(() => JSON.stringify(form) !== JSON.stringify(baseline.value))
const invalidDetail = computed(() => readDetail(props.server.detail) === null)
const invalidName = computed(() => !form.name.trim())

function resetForm() {
  baseline.value = settings(props.server)
  Object.assign(form, baseline.value)
}
watch(() => props.server, (server, previous) => {
  if (server.id !== previous.id || !dirty.value) resetForm()
})
useUnsavedChanges(dirty, { serverId: () => props.server.id, onLeave: resetForm })

async function discardChanges() {
  if (save.pending.value || !dirty.value) return
  if (await confirmAction('放弃未保存的设置？', '表单会恢复为服务器最近保存的设置。', '放弃修改')) resetForm()
}

async function saveSettings() {
  if (!dirty.value || invalidName.value || invalidDetail.value || save.pending.value) return
  const serverId = props.server.id
  const submitted = { ...form, name: form.name.trim() }
  const result = await save.run('保存服务器设置', () => api.saveServer(serverId, {
    name: submitted.name,
    enabled: submitted.enabled,
    // 合并最新业务记录，保留 address 及不在本表单编辑范围内的属性。
    detail: JSON.stringify({
      ...readDetail(props.server.detail),
      address: submitted.address,
      requireBinding: submitted.requireBinding,
      kickMessage: submitted.kickMessage,
    }),
  }), '服务器设置已保存')
  if (!result.ok) return
  if (props.server.id === serverId) {
    baseline.value = submitted
    Object.assign(form, submitted)
  }
  client.setQueryData<ServerView>(['server', serverId], current => current ? { ...current, ...result.value } : undefined)
  await Promise.all([
    client.invalidateQueries({ queryKey: ['server', serverId] }),
    client.invalidateQueries({ queryKey: ['servers'] }),
  ])
}
</script>

<template>
  <section class="work-card settings-card" aria-labelledby="server-settings-title">
    <header class="card-heading">
      <div><h2 id="server-settings-title">服务器设置</h2><p>维护服务器信息与玩家绑定验证规则。</p></div>
      <span class="draft-status" role="status">{{ dirty ? '有未保存修改' : '已与服务器设置同步' }}</span>
    </header>
    <form class="card-form settings-form" @submit.prevent="saveSettings">
      <p v-if="invalidDetail" class="inline-error" role="alert">服务器设置格式无效，暂时无法保存。请先修复服务器记录后重试，以免丢失现有属性。</p>
      <fieldset :disabled="save.pending.value || invalidDetail">
        <label>服务器名称<input v-model="form.name" required maxlength="100" autocomplete="off" :aria-invalid="invalidName" aria-describedby="server-name-hint"></label>
        <small v-if="invalidName" id="server-name-hint" class="field-hint">请输入服务器名称，不能只包含空格。</small>
        <label>服务器地址<input v-model="form.address" placeholder="例如 play.example.com:25565" autocomplete="off" spellcheck="false"></label>
        <label class="switch-field"><span><b>启用服务器</b><small>控制该服务器记录的启用状态。</small></span><input v-model="form.enabled" type="checkbox" role="switch"></label>
        <label class="switch-field"><span><b>要求玩家绑定</b><small>验证加入服务器的玩家是否已绑定账号。</small></span><input v-model="form.requireBinding" type="checkbox" role="switch"></label>
        <label>未绑定玩家的拒绝提示<textarea v-model="form.kickMessage" rows="3" placeholder="请输入需要玩家先完成绑定的提示" aria-describedby="kick-message-hint" /></label>
        <small id="kick-message-hint" class="field-hint">启用绑定验证时使用；关闭验证后仍保留此提示。</small>
      </fieldset>
      <p v-if="save.error.value" class="inline-error" role="alert">{{ save.error.value }}</p>
      <footer class="form-footer">
        <ActionButton :disabled="!dirty || save.pending.value" @click="discardChanges">放弃修改</ActionButton>
        <ActionButton type="submit" variant="primary" :disabled="!dirty || invalidName || invalidDetail" :busy="save.pending.value" busy-label="保存中…">保存设置</ActionButton>
      </footer>
    </form>
  </section>
</template>

<style scoped>
.settings-card { max-width: 860px; }
.settings-form { display: grid; gap: 16px; }
.settings-form label { color: inherit; }
.draft-status, .field-hint { color: var(--text-subtle); font-size: 12px; line-height: 1.6; }
.settings-form .switch-field { display: flex; align-items: center; justify-content: space-between; gap: 20px; padding-block: 10px; border-bottom: 1px solid var(--line-soft); }
.switch-field span { display: grid; gap: 5px; }
.switch-field small { color: var(--text-subtle); font-weight: normal; }
.settings-form .form-footer { margin-top: 0; }
</style>
