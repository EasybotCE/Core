<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { History, Users } from '@lucide/vue'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../../shared/ui/relativeTime'
import { useUnsavedChanges } from '../../../shared/ui/useUnsavedChanges'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'
import UiModal from '../../../shared/ui/UiModal.vue'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const save = useAction()
const create = useAction()
const remove = useAction()
const copy = useAction()
const refresh = useAction()

const bindings = useQuery({ queryKey: computed(() => ['bindings', props.serverId]), queryFn: () => api.bindings(props.serverId) })
const audit = useQuery({ queryKey: computed(() => ['binding-audit', props.serverId]), queryFn: () => api.bindingAudit(props.serverId) })
const settings = useQuery({ queryKey: computed(() => ['binding-settings', props.serverId]), queryFn: () => api.bindingSettings(props.serverId) })

const maxPlayers = ref(2)
const playerUuid = ref('')
const challengeOpen = ref(false)
const challenge = ref<{ code: string; playerUuid: string; expiresAt: string } | null>(null)
const baseline = ref(2)
const dirty = computed(() => maxPlayers.value !== baseline.value)

watch(settings.data, value => {
  if (!value) return
  if (!dirty.value) maxPlayers.value = value.maxPlayersPerAccount
  baseline.value = value.maxPlayersPerAccount
}, { immediate: true })

useUnsavedChanges(dirty, {
  serverId: () => props.serverId,
  onLeave: () => {
    maxPlayers.value = baseline.value
    challenge.value = null
    playerUuid.value = ''
    challengeOpen.value = false
  },
})

async function saveLimit() {
  const result = await save.run('保存绑定上限', () => api.saveBindingSettings(props.serverId, maxPlayers.value), '绑定上限已保存')
  if (result.ok) {
    baseline.value = maxPlayers.value
    await client.invalidateQueries({ queryKey: ['binding-settings', props.serverId] })
  }
}

async function makeChallenge() {
  const result = await create.run(
    '生成绑定码',
    () => api.createBindingChallenge(props.serverId, { playerUuid: playerUuid.value.trim(), lifetimeSeconds: 300, maxAttempts: 5 }),
    '绑定码已生成，有效期 5 分钟',
  )
  if (result.ok) {
    challenge.value = result.value
    playerUuid.value = ''
  }
}

async function unbind(id: string, name: string) {
  if (!await confirmAction('解除玩家绑定？', `解除“${name}”在当前服务器的绑定，其他服务器不受影响。`, '解除绑定')) return
  const result = await remove.run('解除绑定', () => api.deleteBinding(props.serverId, id), '玩家绑定已解除')
  if (result.ok) {
    await Promise.all([
      client.invalidateQueries({ queryKey: ['bindings', props.serverId] }),
      client.invalidateQueries({ queryKey: ['binding-audit', props.serverId] }),
    ])
  }
}

function refreshAll() {
  return refresh.run('刷新绑定数据', () => Promise.all([
    bindings.refetch({ throwOnError: true }),
    audit.refetch({ throwOnError: true }),
    settings.refetch({ throwOnError: true }),
  ]))
}

function copyCode() {
  return copy.run('复制绑定码', async () => {
    if (!navigator.clipboard) throw new Error('浏览器不支持剪贴板，请手动复制')
    await navigator.clipboard.writeText(challenge.value?.code ?? '')
  }, '绑定码已复制')
}
</script>

<template>
  <div class="binding-workspace card-stack">
    <div class="settings-grid">
      <section class="work-card">
        <header class="card-heading">
          <div>
            <h2>绑定策略</h2>
            <p>仅应用于当前服务器</p>
          </div>
        </header>
        <form class="card-form" @submit.prevent="saveLimit">
          <fieldset :disabled="save.pending.value || !settings.data.value">
            <label>每个平台账号可绑定玩家数
              <input v-model.number="maxPlayers" required type="number" min="1" :max="settings.data.value?.maxPlayersLimit ?? 32">
            </label>
            <small class="muted">范围 {{ settings.data.value?.minPlayersPerAccount ?? 1 }}–{{ settings.data.value?.maxPlayersLimit ?? 32 }}</small>
          </fieldset>
          <p v-if="settings.isError.value || save.error.value" class="inline-error" role="alert">
            {{ settings.error.value?.message || save.error.value }}
          </p>
          <footer class="form-footer">
            <ActionButton v-if="settings.isError.value" :busy="refresh.pending.value" @click="refreshAll">重试</ActionButton>
            <ActionButton type="submit" variant="primary" :disabled="!settings.data.value" :busy="save.pending.value">保存上限</ActionButton>
          </footer>
        </form>
      </section>

      <section class="work-card">
        <header class="card-heading"><h2>玩家绑定码</h2></header>
        <div class="card-body card-stack">
          <p class="muted">为已进入服务器的玩家生成短时绑定码，按插件流程完成验证。</p>
          <div class="row-actions">
            <ActionButton variant="primary" @click="challengeOpen = true">生成绑定码</ActionButton>
          </div>
        </div>
      </section>
    </div>

    <section class="work-card">
      <header class="card-heading">
        <h2>已绑定玩家 <span class="badge-chip is-mono">{{ bindings.data.value?.length ?? 0 }}</span></h2>
        <ActionButton :busy="refresh.pending.value" @click="refreshAll">刷新</ActionButton>
      </header>
      <div class="card-body">
        <StateBlock
          :loading="bindings.isPending.value"
          loading-text="正在读取绑定…"
          :error="bindings.isError.value ? (bindings.error.value?.message || '读取绑定记录失败') : ''"
          :retrying="refresh.pending.value"
          :empty="!bindings.data.value?.length"
          empty-title="暂无绑定玩家"
          empty-description="当前服务器没有绑定记录。"
          @retry="refreshAll"
        >
          <template #empty-icon><Users :size="22" aria-hidden="true" /></template>
          <TransitionGroup name="list" tag="div" class="data-list">
            <div v-for="b in bindings.data.value ?? []" :key="b.id" class="data-row">
              <div>
                <b>{{ b.playerName || b.playerUuid }}</b>
                <small>
                  {{ b.platformType }} · {{ b.displayName || b.accountId }} ·
                  <time :datetime="b.boundAt" :title="absoluteTime(b.boundAt)">{{ relativeTime(b.boundAt) || absoluteTime(b.boundAt) }}</time>
                </small>
              </div>
              <ActionButton variant="danger" :busy="remove.pending.value" @click="unbind(b.id, b.playerName || b.playerUuid)">解除绑定</ActionButton>
            </div>
          </TransitionGroup>
        </StateBlock>
      </div>
    </section>

    <section class="work-card">
      <header class="card-heading"><h2>绑定审计</h2></header>
      <div class="card-body">
        <StateBlock
          :loading="audit.isPending.value"
          loading-text="正在读取审计…"
          :error="audit.isError.value ? (audit.error.value?.message || '读取绑定审计失败') : ''"
          :retrying="refresh.pending.value"
          :empty="!audit.data.value?.length"
          empty-title="暂无绑定审计"
          empty-description="暂无绑定操作记录。"
          @retry="refreshAll"
        >
          <template #empty-icon><History :size="22" aria-hidden="true" /></template>
          <div class="data-list">
            <div v-for="(row, i) in audit.data.value ?? []" :key="String(row.id ?? i)" class="data-row">
              <div>
                <b>{{ row.action || row.type || '绑定事件' }}</b>
                <small>{{ row.playerName || row.playerUuid || row.accountId || '—' }} · {{ row.platformType || '' }}</small>
              </div>
              <small>
                <time
                  v-if="row.createdAt || row.occurredAt"
                  :datetime="String(row.createdAt || row.occurredAt)"
                  :title="absoluteTime(String(row.createdAt || row.occurredAt))"
                >{{ relativeTime(String(row.createdAt || row.occurredAt)) || absoluteTime(String(row.createdAt || row.occurredAt)) }}</time>
              </small>
            </div>
          </div>
        </StateBlock>
      </div>
    </section>

    <UiModal :open="challengeOpen" title="创建玩家绑定码" :busy="create.pending.value" @close="challengeOpen = false">
      <form class="card-form" @submit.prevent="makeChallenge">
        <fieldset :disabled="create.pending.value">
          <label>玩家 UUID<input v-model="playerUuid" required maxlength="128" placeholder="在线玩家 UUID"></label>
        </fieldset>
        <p v-if="create.error.value" class="inline-error" role="alert">{{ create.error.value }}</p>
        <footer class="form-footer">
          <ActionButton type="submit" variant="primary" :busy="create.pending.value">生成绑定码</ActionButton>
        </footer>
      </form>
      <Transition name="section">
        <div v-if="challenge" class="challenge-code">
          <small>有效期至 {{ new Date(challenge.expiresAt).toLocaleTimeString('zh-CN', { hour12: false }) }}</small>
          <code>{{ challenge.code }}</code>
          <span>{{ challenge.playerUuid }}</span>
          <ActionButton :busy="copy.pending.value" busy-label="复制中…" @click="copyCode">复制绑定码</ActionButton>
        </div>
      </Transition>
      <p v-if="copy.error.value" class="inline-error" role="alert">{{ copy.error.value }}</p>
    </UiModal>
  </div>
</template>
