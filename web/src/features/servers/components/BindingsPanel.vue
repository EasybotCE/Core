<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { History, Users } from '@lucide/vue'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../../shared/ui/relativeTime'
import { useUnsavedChanges } from '../../../shared/ui/useUnsavedChanges'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'
import { RouterLink } from 'vue-router'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const save = useAction()
const remove = useAction()
const refresh = useAction()

const bindings = useQuery({ queryKey: computed(() => ['bindings', props.serverId]), queryFn: () => api.bindings(props.serverId) })
const audit = useQuery({ queryKey: computed(() => ['binding-audit', props.serverId]), queryFn: () => api.bindingAudit(props.serverId) })
const settings = useQuery({ queryKey: computed(() => ['binding-settings', props.serverId]), queryFn: () => api.bindingSettings(props.serverId) })

const maxPlayers = ref(2)
const tab = shallowRef<'records' | 'settings' | 'audit'>('records')
const search = shallowRef('')
const platform = shallowRef('')
const selected = ref<string[]>([])
const bulkErrors = ref<string[]>([])
const platforms = computed(() => [...new Set(bindings.data.value?.map(row => row.platformType) ?? [])])
const filtered = computed(() => (bindings.data.value ?? []).filter(row => (!platform.value || row.platformType === platform.value) && (!search.value.trim() || [row.playerName, row.playerUuid, row.accountId, row.displayName].some(value => value?.toLowerCase().includes(search.value.trim().toLowerCase())))))
const allSelected = computed(() => filtered.value.length > 0 && filtered.value.every(row => selected.value.includes(row.id)))
watch(bindings.data, rows => { selected.value = selected.value.filter(id => rows?.some(row => row.id === id)) })
function selectVisible() {
  const visible = new Set(filtered.value.map(row => row.id))
  selected.value = allSelected.value ? selected.value.filter(id => !visible.has(id)) : [...new Set([...selected.value, ...visible])]
}
async function unbindSelected() {
  const rows = (bindings.data.value ?? []).filter(row => selected.value.includes(row.id))
  if (!rows.length || !await confirmAction('批量解除绑定？', `将解除当前服务器的 ${rows.length} 条绑定，其他服务器不受影响。`, '解除绑定')) return
  bulkErrors.value = []
  await remove.run('批量解除绑定', async () => {
    for (const row of rows) {
      try { await api.deleteBinding(props.serverId, row.id); selected.value = selected.value.filter(id => id !== row.id) }
      catch (error) { bulkErrors.value.push(`${row.playerName || row.playerUuid} · ${error instanceof Error ? error.message : '解除失败'}`) }
    }
    await Promise.all([bindings.refetch({ throwOnError: true }), audit.refetch({ throwOnError: true })])
    if (bulkErrors.value.length) throw new Error(`${rows.length - bulkErrors.value.length} 条解绑成功，${bulkErrors.value.length} 条失败，失败项已保留，可重试。`)
  })
}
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
  },
})

async function saveLimit() {
  const result = await save.run('保存绑定上限', () => api.saveBindingSettings(props.serverId, maxPlayers.value), '绑定上限已保存')
  if (result.ok) {
    baseline.value = result.value.maxPlayersPerAccount
    maxPlayers.value = baseline.value
    await client.invalidateQueries({ queryKey: ['binding-settings', props.serverId] })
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

</script>

<template>
  <div class="binding-workspace card-stack">
    <header class="section-heading">
      <div><h2>玩家绑定</h2><p class="muted">玩家从游戏端发起验证，在关联社交会话中完成绑定。</p></div>
      <ActionButton :busy="refresh.pending.value" @click="refreshAll">刷新</ActionButton>
    </header>
    <nav class="section-tabs" aria-label="绑定分区">
      <button type="button" :class="{ active: tab === 'records' }" :aria-pressed="tab === 'records'" @click="tab = 'records'">绑定记录</button>
      <button type="button" :class="{ active: tab === 'settings' }" :aria-pressed="tab === 'settings'" @click="tab = 'settings'">绑定设置{{ dirty ? ' · 未保存' : '' }}</button>
      <button type="button" :class="{ active: tab === 'audit' }" :aria-pressed="tab === 'audit'" @click="tab = 'audit'">操作审计</button>
    </nav>
    <section v-show="tab === 'records'" class="work-card">
      <header class="card-heading"><h3>已绑定玩家 <span class="badge-chip">{{ bindings.data.value?.length ?? 0 }}</span></h3></header>
      <div class="card-body card-stack">
        <div class="field-grid">
          <label>查找玩家或账号<input v-model="search" type="search" placeholder="玩家名称、UUID、社交账号"></label>
          <label>社交平台<select v-model="platform"><option value="">全部平台</option><option v-for="item in platforms" :key="item" :value="item">{{ item }}</option></select></label>
        </div>
        <div v-if="bindings.data.value?.length" class="row-actions">
          <label class="check-line"><input type="checkbox" :checked="allSelected" :disabled="remove.pending.value || !filtered.length" @change="selectVisible">选择筛选结果</label>
          <span class="muted" role="status">显示 {{ filtered.length }} 条，已选 {{ selected.length }} 条</span>
          <ActionButton v-if="selected.length" variant="danger" :busy="remove.pending.value" @click="unbindSelected">解除所选绑定</ActionButton>
          <ActionButton v-if="selected.length" :disabled="remove.pending.value" @click="selected = []">取消选择</ActionButton>
        </div>
        <StateBlock :loading="bindings.isPending.value" :error="bindings.isError.value ? (bindings.error.value?.message || '读取绑定失败') : ''" :empty="!filtered.length" empty-title="没有匹配的绑定记录" empty-description="可调整筛选条件。新玩家通过游戏端绑定指引完成验证。" :retrying="refresh.pending.value" @retry="refreshAll">
          <template #empty-icon><Users :size="22" aria-hidden="true" /></template>
          <div class="data-list">
            <div v-for="row in filtered" :key="row.id" class="data-row">
              <label class="check-line binding-record"><input v-model="selected" :value="row.id" type="checkbox" :disabled="remove.pending.value"><span><b>{{ row.playerName || row.playerUuid }}</b><small>{{ row.platformType }} · {{ row.displayName || row.accountId }} · {{ row.accountId }}</small><small><time :datetime="row.boundAt" :title="absoluteTime(row.boundAt)">{{ relativeTime(row.boundAt) || absoluteTime(row.boundAt) }}</time></small></span></label>
              <ActionButton size="sm" variant="danger" :busy="remove.pending.value" @click="unbind(row.id, row.playerName || row.playerUuid)">解除绑定</ActionButton>
            </div>
          </div>
        </StateBlock>
        <div v-if="bulkErrors.length" class="inline-error" role="alert"><b>{{ bulkErrors.length }} 条解绑失败，失败项保留选择，可重试</b><ul><li v-for="error in bulkErrors" :key="error">{{ error }}</li></ul></div>
        <p v-if="remove.error.value" class="inline-error" role="alert">{{ remove.error.value }}</p>
      </div>
    </section>
    <section v-show="tab === 'settings'" class="work-card">
      <header class="card-heading"><h3>绑定策略</h3><span class="muted">当前服务器</span></header>
      <form class="card-form" @submit.prevent="saveLimit">
        <fieldset :disabled="save.pending.value || !settings.data.value">
          <label class="binding-setting-row"><span><b>每个平台账号可绑定玩家数</b><small>范围 {{ settings.data.value?.minPlayersPerAccount ?? 1 }}–{{ settings.data.value?.maxPlayersLimit ?? 32 }}</small></span><input v-model.number="maxPlayers" required type="number" min="1" :max="settings.data.value?.maxPlayersLimit ?? 32"></label>
        </fieldset>
        <p class="muted">需要绑定的玩家进入服务器或通过插件发起绑定后，系统自动生成验证码。玩家在已关联且启用的会话发送“绑定 验证码”。</p>
        <div class="row-actions"><RouterLink :to="`/servers/${serverId}/settings`" class="text-link">设置强制绑定与游戏端提示</RouterLink><RouterLink :to="`/servers/${serverId}/groups`" class="text-link">管理关联会话</RouterLink></div>
        <p v-if="settings.isError.value || save.error.value" class="inline-error" role="alert">{{ settings.error.value?.message || save.error.value }}</p>
        <footer class="form-footer"><ActionButton :disabled="!dirty || save.pending.value" @click="maxPlayers = baseline">撤销</ActionButton><ActionButton type="submit" variant="primary" :disabled="!settings.data.value || !dirty" :busy="save.pending.value">保存策略</ActionButton></footer>
      </form>
    </section>
    <section v-show="tab === 'audit'" class="work-card">
      <header class="card-heading"><h3>绑定审计</h3></header>
      <div class="card-body">
        <StateBlock :loading="audit.isPending.value" :error="audit.isError.value ? (audit.error.value?.message || '读取审计失败') : ''" :empty="!audit.data.value?.length" empty-title="暂无绑定审计" :retrying="refresh.pending.value" @retry="refreshAll">
          <template #empty-icon><History :size="22" aria-hidden="true" /></template>
          <div class="data-list"><div v-for="(row, index) in audit.data.value ?? []" :key="String(row.id ?? index)" class="data-row"><div><b>{{ row.action || row.type || '绑定事件' }}</b><small>{{ row.playerName || row.playerUuid || row.accountId || '—' }} · {{ row.platformType || '' }}</small></div><time v-if="row.createdAt || row.occurredAt" :datetime="String(row.createdAt || row.occurredAt)" :title="absoluteTime(String(row.createdAt || row.occurredAt))">{{ relativeTime(String(row.createdAt || row.occurredAt)) || absoluteTime(String(row.createdAt || row.occurredAt)) }}</time></div></div>
        </StateBlock>
      </div>
    </section>
    <p v-if="refresh.error.value" class="inline-error" role="alert">{{ refresh.error.value }}</p>
  </div>
</template>

<style scoped>
.binding-setting-row { display: flex; align-items: center; justify-content: space-between; gap: 20px; }
.binding-setting-row input { width: 100px; flex: none; }
.binding-setting-row small, .binding-record small { display: block; color: var(--text-subtle); font-size: var(--text-caption); overflow-wrap: anywhere; }
.binding-record { min-width: 0; }
</style>
