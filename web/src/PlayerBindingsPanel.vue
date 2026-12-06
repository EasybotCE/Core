<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { Activity, RefreshCw, Save, Trash2 } from '@lucide/vue'

type Binding = { id: string; playerUuid: string; serverId?: string; platformType: string; accountId: string; displayName?: string; boundAt: string }
type Audit = { action: string; playerUuid: string; platformType: string; accountId: string; occurredAt: string }
type Settings = { maxPlayersPerAccount: number; minPlayersPerAccount: number; maxPlayersLimit: number }
const props = defineProps<{ serverId?: string; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const scoped = (path: string) => props.serverId ? path.replace('/api/v1/bindings', `/api/v1/servers/${encodeURIComponent(props.serverId)}/bindings`) : path
function request<T>(path: string, init?: RequestInit) { return props.api<T>(scoped(path), init) }
const bindings = ref<Binding[]>([])
const audit = ref<Audit[]>([])
const busy = ref(false)
const error = ref('')
const notice = ref('')
const settings = ref<Settings>({ maxPlayersPerAccount: 2, minPlayersPerAccount: 1, maxPlayersLimit: 32 })
const draftLimit = ref(2)
const savingLimit = ref(false)

async function load() {
  busy.value = true
  error.value = ''
  try {
    const [items, history, policy] = await Promise.all([
      request<Binding[]>('/api/v1/bindings'),
      request<Audit[]>('/api/v1/bindings/audit?limit=50'),
      request<Settings>('/api/v1/bindings/settings'),
    ])
    bindings.value = items
    audit.value = history
    settings.value = policy
    draftLimit.value = policy.maxPlayersPerAccount
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '读取绑定数据失败'
  } finally {
    busy.value = false
  }
}

async function saveLimit() {
  if (savingLimit.value) return
  savingLimit.value = true
  error.value = ''
  notice.value = ''
  try {
    const saved = await request<Settings>('/api/v1/bindings/settings', {
      method: 'PUT',
      body: JSON.stringify({ maxPlayersPerAccount: Number(draftLimit.value) }),
    })
    settings.value = saved
    draftLimit.value = saved.maxPlayersPerAccount
    notice.value = `已保存：每个平台账号最多可绑定 ${saved.maxPlayersPerAccount} 名游戏玩家。`
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存绑定上限失败'
  } finally {
    savingLimit.value = false
  }
}

async function remove(binding: Binding) {
  if (!window.confirm(`解除玩家 ${binding.playerUuid} 与平台账号 ${binding.accountId} 的绑定？`)) return
  error.value = ''
  try {
    await request(`/api/v1/bindings/${encodeURIComponent(binding.id)}`, { method: 'DELETE' })
    notice.value = '绑定关系已解除'
    await load()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '解绑失败'
  }
}

onMounted(load)
watch(() => props.serverId, load)
</script>

<template>
  <section class="binding-workspace">
    <header class="binding-header">
      <div><span class="binding-kicker">PLAYER IDENTITY</span><h1>玩家与绑定</h1><p>管理游戏玩家与社交平台账号的绑定关系、解除操作与审计记录。</p></div>
      <button class="binding-refresh" type="button" :disabled="busy" @click="load"><RefreshCw :size="15" />刷新</button>
    </header>
    <p v-if="error" class="binding-alert error" role="alert">{{ error }}</p>
    <p v-if="notice" class="binding-alert success" role="status">{{ notice }}</p>

    <section class="binding-card">
      <div class="binding-card-title"><span class="binding-icon mint"><Activity :size="17" /></span><div><h2>绑定策略</h2><p>限制单个平台账号可以关联的游戏玩家数量。调整后立即对新的绑定生效，已有绑定不会自动解除。</p></div></div>
      <form class="binding-policy" @submit.prevent="saveLimit">
        <label class="field">
          <span>每个平台账号可绑定的玩家数</span>
          <input v-model.number="draftLimit" type="number" :min="settings.minPlayersPerAccount" :max="settings.maxPlayersLimit" step="1" required />
          <small>允许范围 {{ settings.minPlayersPerAccount }}–{{ settings.maxPlayersLimit }}；当前生效值 {{ settings.maxPlayersPerAccount }}。</small>
        </label>
        <button class="btn-primary" type="submit" :disabled="savingLimit || draftLimit === settings.maxPlayersPerAccount"><Save :size="15" />{{ savingLimit ? '保存中…' : '保存上限' }}</button>
      </form>
    </section>

    <section class="binding-card">
      <div class="binding-card-title"><span class="binding-icon mint"><Activity :size="17" /></span><div><h2>当前绑定关系</h2><p>每名玩家在单个平台只能关联一个账号；跨平台绑定需要原账号确认。共 {{ bindings.length }} 条</p></div></div>
      <div v-if="busy && !bindings.length" class="binding-empty">正在加载…</div>
      <div v-else-if="bindings.length" class="binding-list">
        <article v-for="item in bindings" :key="item.id">
          <div><b>{{ item.displayName || item.accountId }}</b><span>{{ item.platformType }} · {{ item.accountId }}</span><code>{{ item.playerUuid }}</code></div>
          <button type="button" :aria-label="`解除玩家 ${item.playerUuid} 的绑定`" class="binding-delete" @click="remove(item)"><Trash2 :size="15" /></button>
        </article>
      </div>
      <div v-else class="binding-empty">暂时没有绑定记录</div>
    </section>

    <section class="binding-card audit-card">
      <div class="binding-card-title"><span class="binding-icon amber"><Activity :size="17" /></span><div><h2>最近审计</h2><p>绑定与管理员解绑操作记录</p></div></div>
      <div v-if="audit.length" class="audit-list"><div v-for="(item, index) in audit" :key="`${item.occurredAt}-${index}`"><b>{{ item.action === 'bind' ? '完成绑定' : '解除绑定' }}</b><code>{{ item.playerUuid }}</code><span>{{ item.platformType }} · {{ item.accountId }}</span><time>{{ new Date(item.occurredAt).toLocaleString('zh-CN') }}</time></div></div>
      <div v-else class="binding-empty">暂无审计事件</div>
    </section>
  </section>
</template>

<style scoped>
.binding-workspace{display:grid;gap:18px;color:#334149}
.binding-header{display:flex;justify-content:space-between;align-items:center;gap:16px}
.binding-kicker{font-size:10px;font-weight:700;letter-spacing:.18em;color:#6d8a79}
.binding-header h1{margin:5px 0;font-size:24px;font-weight:650}
.binding-header p,.binding-card-title p{margin:0;color:#849095;font-size:12px;line-height:1.6}
.binding-refresh{display:flex;align-items:center;gap:7px;border:1px solid #dce5e1;border-radius:6px;background:#fff;padding:8px 12px;color:#41634f;font-size:12px;white-space:nowrap}
.binding-refresh:disabled{opacity:.55}
.binding-card{min-width:0;border:1px solid #e4e9e7;border-radius:6px;background:#fff;padding:17px}
.binding-card-title{display:flex;gap:10px;align-items:center;margin-bottom:16px}
.binding-card-title h2{margin:0 0 4px;font-size:14px;font-weight:650}
.binding-icon{display:grid;width:34px;height:34px;flex:none;place-items:center;border-radius:6px;background:#edf3f0;color:#537760}
.binding-icon.mint{background:#e9f4ef}
.binding-icon.amber{background:#f7f1e6;color:#9a7540}
.binding-policy{display:flex;align-items:flex-end;gap:14px;flex-wrap:wrap;padding-top:14px;border-top:1px solid #edf0ef}
.binding-policy .field{flex:0 1 260px;gap:6px}
.binding-policy .field>span{font-size:12px;font-weight:550;color:#3f4f5f}
.binding-policy .field input{min-height:34px;border:1px solid #dce5e1;border-radius:6px;padding:7px 10px;font-size:13px}
.binding-policy .field small{color:#849095;font-size:11px;line-height:1.5}
.binding-policy .btn-primary{min-height:34px}
.binding-policy .btn-primary:disabled{cursor:not-allowed;opacity:.5}
.binding-list article{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:11px 0;border-top:1px solid #edf0ef}
.binding-list article div{display:grid;gap:3px;min-width:0}
.binding-list b{font-size:13px}
.binding-list span,.binding-list code{font-size:11px;color:#849095}
.binding-list code{overflow-wrap:anywhere}
.binding-delete{border:0;background:none;color:#aa685b;cursor:pointer;padding:4px}
.binding-empty{padding:30px 8px;text-align:center;font-size:12px;color:#9aa3a4}
.audit-card{padding-bottom:8px}
.audit-list>div{display:grid;grid-template-columns:90px minmax(110px,1fr) minmax(120px,1fr) 160px;gap:12px;align-items:center;padding:10px 0;border-top:1px solid #edf0ef;font-size:11px}
.audit-list code,.audit-list span,.audit-list time{color:#839095;overflow-wrap:anywhere}
.binding-alert{margin:0;padding:10px 12px;border-radius:6px;font-size:12px}
.binding-alert.error{background:#fcf0ee;color:#a94f45}
.binding-alert.success{background:#eff7f1;color:#4f785a}
@media(max-width:800px){
  .audit-list>div{grid-template-columns:1fr 1fr;gap:6px 12px}
  .binding-header{align-items:flex-start;flex-direction:column}
  .binding-policy{flex-direction:column;align-items:stretch}
  .binding-policy .field{flex:1}
}
</style>
