<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { Plus, RadioTower, RefreshCw, Settings2, Trash2, Wifi } from '@lucide/vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import PageHeader from '../../shared/ui/PageHeader.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import StatusPill from '../../shared/ui/StatusPill.vue'
import ContextLogPanel from '../../shared/ui/ContextLogPanel.vue'
import UiModal from '../../shared/ui/UiModal.vue'
import { confirmAction, reportAction, useAction } from '../../shared/ui/feedback'
import { resolveStatus } from '../../shared/ui/status'
import { api } from '../../shared/api'
import type { Entry } from '../../models'

type FieldKind = 'text' | 'password' | 'number' | 'switch' | 'select'
type FieldDef = {
  key: string
  label: string
  kind: FieldKind
  placeholder?: string
  hint?: string
  configuredKey?: string
  options?: { value: string; label: string }[]
}

// 每种适配器只展示用户能理解的字段，不再直接编辑 JSON。
const schemas: Record<string, FieldDef[]> = {
  Onebot11: [
    { key: 'WsUrl', label: '连接地址', kind: 'text', placeholder: 'ws://localhost:3001/', hint: 'OneBot 11 实现的 WebSocket 地址，必须以 ws:// 或 wss:// 开头。' },
    { key: 'AccessToken', label: '访问令牌', kind: 'password', configuredKey: 'accessTokenConfigured', placeholder: '留空表示不鉴权', hint: '平台要求鉴权时填写；已保存的令牌不会回显。' },
    { key: 'HeartBeatInterval', label: '心跳间隔（毫秒）', kind: 'number', hint: '1000–300000，默认 15000。' },
    { key: 'UseHeartBeat', label: '启用心跳', kind: 'switch', hint: '关闭后断线检测需要平台自身提供。' },
  ],
  QQBot: [
    { key: 'AppID', label: 'AppID', kind: 'text', placeholder: 'QQ 开放平台应用的 AppID', hint: '在 QQ 开放平台创建机器人后获得。' },
    { key: 'AppSecret', label: 'AppSecret', kind: 'password', configuredKey: 'appSecretConfigured', placeholder: 'QQ 开放平台应用的 AppSecret', hint: '平台应用的密钥；已保存的密钥不会回显。' },
    { key: 'BotOpenID', label: 'Bot OpenID（可选）', kind: 'text', placeholder: '1–128 位字母或数字', hint: '机器人在平台的 OpenID，用于识别 @ 提及。' },
    { key: 'HeartbeatInterval', label: '心跳间隔（毫秒）', kind: 'number', hint: '1000–300000，默认 30000。' },
  ],
}

function defaultsFor(type: string): Record<string, string | number | boolean> {
  if (type === 'QQBot') return { AppID: '', AppSecret: '', BotOpenID: '', HeartbeatInterval: 30000 }
  return { WsUrl: 'ws://localhost:3001/', AccessToken: '', HeartBeatInterval: 15000, UseHeartBeat: true }
}

const removeAction = useAction()
const refresh = useAction()
const client = useQueryClient()
const selected = ref('')
const creating = ref(false)
const editingId = ref('')
const adapterType = ref('Onebot11')
const adapterName = ref('')
const testResult = ref('')
const formError = ref('')
// 结构化字段值；extra 保留未展示的原有配置，保存时原样带回，避免编辑器丢字段。
const fields = ref<Record<string, any>>(defaultsFor('Onebot11'))
const extra = ref<Record<string, unknown>>({})
const configured = ref<Record<string, boolean>>({})

const adapters = useQuery({ queryKey: ['adapters'], queryFn: api.adapters })
watch(adapters.data, rows => {
  if (!selected.value && rows?.length) selected.value = rows[0].id
}, { immediate: true })
const selectedAdapter = computed(() => adapters.data.value?.find(item => item.id === selected.value))
const groups = useQuery({
  queryKey: computed(() => ['adapter-groups', selected.value]),
  queryFn: () => api.socialGroups(selected.value),
  enabled: computed(() => !!selected.value),
})
const testAction = useMutation({
  mutationFn: (id: string) => reportAction('测试适配器连接', () => api.testAdapter(id), '连接测试完成，请查看结果'),
  onSuccess: async (data) => {
    testResult.value = JSON.stringify(data, null, 2)
    await client.invalidateQueries({ queryKey: ['adapter-groups', selected.value] })
  },
})
const statuses = useQuery({
  queryKey: ['adapter-statuses'],
  queryFn: async () => {
    const rows = await api.adapters()
    return Object.fromEntries(
      await Promise.all(rows.map(async a => [a.id, await api.adapterStatus(a.id).catch(() => ({ state: 'unavailable' }))])),
    )
  },
  refetchInterval: 10000,
})
const selectedStatus = computed(() => (selected.value ? statuses.data.value?.[selected.value] : undefined))
const saveAdapter = useMutation({
  mutationFn: () =>
    reportAction(
      '保存适配器',
      () =>
        editingId.value
          ? api.updateAdapter(editingId.value, { displayName: adapterName.value, configJson: JSON.stringify(buildConfig()) })
          : api.createAdapter({ adapterType: adapterType.value, displayName: adapterName.value, configJson: JSON.stringify(buildConfig()) }),
      '适配器已保存',
    ),
  onSuccess: async (item) => {
    selected.value = item.id
    creating.value = false
    editingId.value = ''
    formError.value = ''
    await client.invalidateQueries({ queryKey: ['adapters'] })
  },
})
const logsOpen = ref(false)
const action = useMutation({
  mutationFn: ({ id, stop }: { id: string; stop: boolean }) => {
    logsOpen.value = true
    return reportAction(stop ? '停止适配器' : '启动适配器', () => (stop ? api.stopAdapter(id) : api.startAdapter(id)), stop ? '已请求停止适配器' : '已请求启动，请查看连接状态')
  },
  onSuccess: async () => {
    await client.invalidateQueries({ queryKey: ['adapter-statuses'] })
  },
})
const toggleAdapter = useMutation({
  mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
    reportAction(enabled ? '启用适配器配置' : '停用适配器配置', () => api.enableAdapter(id, enabled)),
  onSuccess: async () => client.invalidateQueries({ queryKey: ['adapters'] }),
})

const fieldsForType = computed(() => schemas[adapterType.value] ?? schemas.Onebot11)

function adapterKind(detail: string) {
  try {
    return JSON.parse(detail).adapterType || '平台适配器'
  } catch {
    return '平台适配器'
  }
}

function parseDetail(detail: string): { adapterType: string; config: Record<string, unknown> } {
  const parsed = JSON.parse(detail)
  return {
    adapterType: String(parsed.adapterType ?? 'Onebot11'),
    config: parsed.config && typeof parsed.config === 'object' ? parsed.config : {},
  }
}

function applyConfig(type: string, config: Record<string, unknown>) {
  const known = new Set((schemas[type] ?? []).map(field => field.key))
  const next: Record<string, any> = {}
  for (const field of schemas[type] ?? schemas.Onebot11) {
    const value = config[field.key]
    next[field.key] =
      field.kind === 'switch'
        ? value !== false
        : field.kind === 'number'
          ? Number(value ?? (defaultsFor(type)[field.key] ?? 0))
          : String(value ?? '')
  }
  fields.value = next
  extra.value = Object.fromEntries(
    Object.entries(config).filter(([key]) => !known.has(key) && !key.endsWith('Configured') && !(type === 'QQBot' && key === 'Mode')),
  )
  configured.value = {
    accessTokenConfigured: config.accessTokenConfigured === true,
    appSecretConfigured: config.appSecretConfigured === true,
  }
}

function resetForm(type: string) {
  adapterType.value = type
  adapterName.value = ''
  editingId.value = ''
  formError.value = ''
  fields.value = defaultsFor(type)
  extra.value = {}
  configured.value = {}
}

function buildConfig() {
  const config: Record<string, unknown> = { ...extra.value }
  if (adapterType.value === 'QQBot') {
    config.Mode = 'gateway'
  }
  const fallback = defaultsFor(adapterType.value)
  for (const field of fieldsForType.value) {
    const value = fields.value[field.key]
    if (field.kind === 'number') {
      const number = Number(value)
      config[field.key] = Number.isFinite(number) && number > 0 ? number : fallback[field.key]
    } else {
      config[field.key] = field.kind === 'switch' ? value === true : String(value ?? '')
    }
  }
  return config
}

function editAdapter(item: Entry) {
  try {
    const { adapterType: type, config } = parseDetail(item.detail)
    if (!schemas[type]) throw new Error(`不支持的平台类型 ${type}`)
    adapterType.value = type
    adapterName.value = item.name
    applyConfig(type, config)
    editingId.value = item.id
    creating.value = true
    formError.value = ''
  } catch (e) {
    formError.value = e instanceof Error ? `适配器配置无法读取：${e.message}` : '适配器配置无法读取'
  }
}

function newAdapter() {
  creating.value = true
  resetForm('Onebot11')
  testResult.value = ''
}

function validateDraft() {
  if (!adapterName.value.trim()) return '请填写适配器名称。'
  if (adapterType.value === 'Onebot11') {
    const url = String(fields.value.WsUrl ?? '').trim()
    if (!/^wss?:\/\//.test(url)) return '连接地址必须以 ws:// 或 wss:// 开头，例如 ws://localhost:3001/。'
    const interval = Number(fields.value.HeartBeatInterval)
    if (!Number.isFinite(interval) || interval < 1000 || interval > 300000) return '心跳间隔必须在 1000–300000 毫秒之间。'
  }
  if (adapterType.value === 'QQBot') {
    if (!String(fields.value.AppID ?? '').trim()) return '请填写 QQ 开放平台的 AppID。'
    if (!configured.value.appSecretConfigured && !String(fields.value.AppSecret ?? '').trim()) return '请填写 QQ 开放平台的 AppSecret。'
    const interval = Number(fields.value.HeartbeatInterval)
    if (!Number.isFinite(interval) || interval < 1000 || interval > 300000) return '心跳间隔必须在 1000–300000 毫秒之间。'
  }
  return ''
}

function submitAdapter() {
  formError.value = validateDraft()
  if (formError.value) return
  saveAdapter.mutate()
}

async function deleteAdapter(item: Entry) {
  if (!await confirmAction('删除适配器？', `“${item.name}”的关联会话及运行连接将被移除。`, '删除适配器')) return
  const result = await removeAction.run('删除适配器', () => api.deleteAdapter(item.id))
  if (result.ok) {
    if (selected.value === item.id) selected.value = ''
    await Promise.all([
      client.invalidateQueries({ queryKey: ['adapters'] }),
      client.invalidateQueries({ queryKey: ['adapter-statuses'] }),
    ])
  }
}

function refreshGroups() {
  return refresh.run('刷新平台会话', () => groups.refetch({ throwOnError: true }))
}

function refreshAdapters() {
  return refresh.run('刷新适配器', () => adapters.refetch({ throwOnError: true }))
}
</script>

<template>
  <section class="page">
    <PageHeader
      eyebrow="Platform connections"
      title="适配器 / 群组"
      description="适配器负责平台连接；发现的群组可关联到多台服务器。"
    >
      <template #actions>
        <ActionButton variant="primary" @click="creating ? (creating = false) : newAdapter()">
          <Plus v-if="!creating" :size="16" aria-hidden="true" />
          {{ creating ? '取消' : '添加适配器' }}
        </ActionButton>
      </template>
    </PageHeader>

    <UiModal
      :open="creating"
      :title="editingId ? '编辑适配器' : '添加适配器'"
      :busy="saveAdapter.isPending.value"
      :wide="true"
      @close="creating = false"
    >
      <form class="card-form" @submit.prevent="submitAdapter">
        <fieldset :disabled="saveAdapter.isPending.value">
          <label v-if="!editingId">平台类型
            <select v-model="adapterType" @change="resetForm(adapterType)">
              <option value="Onebot11">OneBot 11</option>
              <option value="QQBot">QQ 官方 Bot</option>
            </select>
          </label>
          <label>名称
            <input v-model="adapterName" required maxlength="100" placeholder="例如：主群机器人" />
          </label>
          <p v-if="adapterType === 'QQBot'" class="notice">
            接入模式：Gateway（WebSocket 长连接）
          </p>

          <template v-for="field in fieldsForType" :key="field.key">
            <label v-if="field.kind === 'text' || field.kind === 'number'">{{ field.label }}
              <input v-model="fields[field.key]" :type="field.kind === 'number' ? 'number' : 'text'" :placeholder="field.placeholder" />
              <small v-if="field.hint">{{ field.hint }}</small>
            </label>
            <label v-else-if="field.kind === 'password'">{{ field.label }}
              <input
                v-model="fields[field.key]"
                type="password"
                autocomplete="new-password"
                :placeholder="configured[field.configuredKey ?? ''] ? '已配置，留空保持不变' : field.placeholder"
              />
              <small v-if="configured[field.configuredKey ?? '']">已保存密钥；留空保持不变。</small>
              <small v-else-if="field.hint">{{ field.hint }}</small>
            </label>
            <label v-else-if="field.kind === 'select'">{{ field.label }}
              <select v-model="fields[field.key]">
                <option v-for="option in field.options" :key="option.value" :value="option.value">{{ option.label }}</option>
              </select>
              <small v-if="field.hint">{{ field.hint }}</small>
            </label>
            <label v-else-if="field.kind === 'switch'" class="switch-field">
              <span><b>{{ field.label }}</b><small>{{ field.hint }}</small></span>
              <input v-model="fields[field.key]" type="checkbox" role="switch" />
            </label>
          </template>

          <p class="muted">凭据保存后只显示“已配置”，不会回显明文；未展示的原有配置字段会原样保留。</p>
          <p v-if="formError || saveAdapter.error.value" class="inline-error" role="alert">{{ formError || saveAdapter.error.value?.message }}</p>
          <footer class="form-footer">
            <ActionButton :disabled="saveAdapter.isPending.value" @click="creating = false">取消</ActionButton>
            <ActionButton type="submit" variant="primary" :busy="saveAdapter.isPending.value" busy-label="保存中…">保存适配器</ActionButton>
          </footer>
        </fieldset>
      </form>
    </UiModal>

    <StateBlock
      :loading="adapters.isPending.value"
      :skeleton="true"
      loading-text="正在读取适配器…"
      :error="adapters.isError.value ? (adapters.error.value?.message || '读取适配器列表失败') : ''"
      :empty="!adapters.data.value?.length"
      empty-title="尚未配置适配器"
      empty-description="添加适配器后即可测试连接并读取平台会话。"
      :retrying="refresh.pending.value"
      @retry="refreshAdapters"
    >
      <template #empty-icon><RadioTower :size="22" aria-hidden="true" /></template>
      <template #empty-action>
        <ActionButton variant="primary" @click="newAdapter">
          <Plus :size="16" aria-hidden="true" />
          添加适配器
        </ActionButton>
      </template>

      <div class="adapter-layout">
        <aside class="adapter-index" aria-label="适配器列表">
          <button
            v-for="a in adapters.data.value"
            :key="a.id"
            type="button"
            class="adapter-item"
            :class="{ selected: selected === a.id }"
            :aria-current="selected === a.id ? 'true' : undefined"
            @click="selected = a.id; testResult = ''"
          >
            <span>
              <b>{{ a.name }}</b>
              <small>{{ adapterKind(a.detail) }} · {{ a.id }}</small>
            </span>
            <StatusPill v-bind="resolveStatus(statuses.data.value?.[a.id]?.state, '状态未知')" />
          </button>
        </aside>

        <section class="work-card adapter-content">
          <Transition name="section" mode="out-in">
            <div v-if="selectedAdapter" :key="selectedAdapter.id" class="card-body">
              <header class="section-heading">
                <div>
                  <h2>{{ selectedAdapter.name }}</h2>
                  <p>平台发现的会话与关联服务器。服务器专属开关请在服务器详情中调整。</p>
                </div>
                <div class="row-actions">
                  <StatusPill v-bind="resolveStatus(selectedStatus?.state, '状态未知')" />
                  <span class="badge-chip">{{ selectedAdapter.enabled ? '配置已启用' : '配置已停用' }}</span>
                </div>
              </header>

              <div class="adapter-actions">
                <ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refreshGroups">
                  <RefreshCw :size="14" aria-hidden="true" />
                  刷新会话
                </ActionButton>
                <ActionButton @click="editAdapter(selectedAdapter)">
                  <Settings2 :size="14" aria-hidden="true" />
                  编辑配置
                </ActionButton>
                <ActionButton :busy="testAction.isPending.value" busy-label="测试中…" @click="testResult = ''; testAction.mutate(selectedAdapter.id)">
                  <Wifi :size="14" aria-hidden="true" />
                  测试连接
                </ActionButton>
                <ActionButton :busy="action.isPending.value" @click="action.mutate({ id: selectedAdapter.id, stop: selectedStatus?.state === 'connected' })">
                  {{ selectedStatus?.state === 'connected' ? '停止适配器' : '启动适配器' }}
                </ActionButton>
                <ActionButton :busy="toggleAdapter.isPending.value" @click="toggleAdapter.mutate({ id: selectedAdapter.id, enabled: !selectedAdapter.enabled })">
                  {{ selectedAdapter.enabled ? '停用配置' : '启用配置' }}
                </ActionButton>
                <ActionButton variant="danger" :busy="removeAction.pending.value" @click="deleteAdapter(selectedAdapter)">
                  <Trash2 :size="14" aria-hidden="true" />
                  删除
                </ActionButton>
                <span v-if="toggleAdapter.error.value || action.error.value" class="inline-error" role="alert">
                  {{ toggleAdapter.error.value?.message || action.error.value?.message }}
                </span>
              </div>

              <div class="row-actions"><ActionButton size="sm" :aria-expanded="logsOpen" @click="logsOpen = !logsOpen">{{ logsOpen ? '收起运行日志' : '查看连接与运行日志' }}</ActionButton><RouterLink :to="{ path: '/logs', query: { adapterId: selectedAdapter.id } }" class="text-link">查看完整日志</RouterLink></div>
              <ContextLogPanel v-if="logsOpen" :key="selectedAdapter.id" :adapter-id="selectedAdapter.id" />
              <pre v-if="testResult" class="test-result" aria-live="polite">{{ testResult }}</pre>
              <p v-if="testAction.error.value" class="inline-error" role="alert">{{ testAction.error.value.message }}</p>
              <p v-if="groups.data.value?.notice" class="notice">{{ groups.data.value.notice }}</p>
              <p v-if="groups.data.value?.discoveryError" class="inline-error" role="alert">{{ groups.data.value.discoveryError }}</p>

              <StateBlock
                :loading="groups.isPending.value"
                loading-text="正在查询平台会话…"
                :error="groups.isError.value ? (groups.error.value?.message || '查询平台会话失败') : ''"
                :empty="!groups.data.value?.items.length"
                empty-title="尚未发现群组或频道"
                empty-description="连接适配器或刷新会话后，已发现的群组与频道会列在此处。"
                :retrying="refresh.pending.value"
                @retry="refreshGroups"
              >
                <template #empty-icon><RadioTower :size="22" aria-hidden="true" /></template>
                <div class="data-list">
                  <div v-for="g in groups.data.value?.items" :key="`${g.peerType}:${g.peerId}`" class="data-row">
                    <div>
                      <b>{{ g.name || g.peerId }}</b>
                      <small>{{ g.peerType }} · {{ g.peerId }}</small>
                    </div>
                    <div class="row-actions">
                      <template v-if="g.serverIds?.length">
                        <span class="muted">关联服务器：</span>
                        <RouterLink
                          v-for="sid in g.serverIds"
                          :key="sid"
                          :to="`/servers/${sid}/groups`"
                          class="text-link"
                        >
                          {{ sid }}
                        </RouterLink>
                      </template>
                      <span v-else class="muted">尚未关联服务器</span>
                    </div>
                  </div>
                </div>
              </StateBlock>
            </div>
            <div v-else class="empty-state">
              <RadioTower :size="22" aria-hidden="true" />
              <b>选择适配器</b>
              <p>选择左侧适配器以查看连接状态和平台会话。</p>
            </div>
          </Transition>
        </section>
      </div>
    </StateBlock>
  </section>
</template>