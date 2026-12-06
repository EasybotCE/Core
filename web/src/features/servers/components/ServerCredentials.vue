<script setup lang="ts">
import { computed, onActivated, onDeactivated, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api, type BridgeSnapshot, type ServerView } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'

const props = defineProps<{ server: ServerView; snapshot?: BridgeSnapshot }>()
const emit = defineEmits<{ refreshed: [snapshot: BridgeSnapshot] }>()
const router = useRouter()
const rotate = useAction()
const copy = useAction()
const refresh = useAction()
const view = useAction()
const refreshedSnapshot = shallowRef<BridgeSnapshot>()
const snapshot = computed(() => {
  const supplied = props.snapshot?.serverId === props.server.id ? props.snapshot : undefined
  const refreshed = refreshedSnapshot.value
  if (!refreshed || refreshed.serverId !== props.server.id) return supplied
  if (supplied && Date.parse(supplied.generatedAt) >= Date.parse(refreshed.generatedAt)) return supplied
  return refreshed
})
const listener = computed(() => snapshot.value?.listener)
// 连接字段只取实际快照；没有快照时仍可展示服务器接口提供的基础连接状态。
const connection = computed<BridgeSnapshot['connection']>(() => snapshot.value?.connection ?? props.server.bridge)
const connectionLabels: Record<string, string> = {
  online: '插件已接入', offline: '等待插件接入', unavailable: '连接状态不可用', error: '连接异常',
}
const listenerLabels: Record<string, string> = { ready: '正在监听', unavailable: '监听不可用', unknown: '监听状态未知' }
const template = computed(() => listener.value?.publicTemplate ?? '')
const configTemplate = computed(() => template.value
  ? `service:\n  url: ${JSON.stringify(template.value)}\n  token: "<在插件中填写服务器令牌>"`
  : '')

const token = shallowRef('')
const tokenVisible = shallowRef(false)
const tokenNotice = shallowRef('')
// 令牌来源：轮换得到的新令牌，或显式查看当前服务器的既有令牌。
const tokenSource = shallowRef<'rotate' | 'view' | ''>('')
let tokenTimer: ReturnType<typeof setTimeout> | undefined
let secretEpoch = 0
let active = true

function clearToken(message = '') {
  secretEpoch++
  clearTimeout(tokenTimer)
  tokenTimer = undefined
  token.value = ''
  tokenVisible.value = false
  tokenSource.value = ''
  tokenNotice.value = message
}
async function loadToken() {
  if (view.pending.value || rotate.pending.value) return
  if (token.value) {
    tokenVisible.value = true
    return
  }
  clearToken()
  const epoch = secretEpoch
  const serverId = props.server.id
  const result = await view.run('读取服务器令牌', () => api.serverToken(serverId), '已读取当前服务器令牌')
  // 导航、停用、隐藏页面或切换服务器后，迟到的响应不得重新显示凭据。
  if (!result.ok || !active || epoch !== secretEpoch || serverId !== props.server.id) return
  if (!result.value.token) {
    tokenNotice.value = '令牌响应为空，请稍后重试。'
    return
  }
  token.value = result.value.token
  tokenSource.value = 'view'
  tokenNotice.value = '这是当前服务器的接入令牌，默认隐藏。仅在本页内存保留 60 秒，复制成功或隐藏后立即清除。'
  tokenTimer = setTimeout(() => clearToken('令牌已到期并清除；需要时请重新查看。'), 60_000)
}
async function rotateToken() {
  if (rotate.pending.value) return
  clearToken()
  const epoch = secretEpoch
  const serverId = props.server.id
  const accepted = await confirmAction(
    '轮换 Bridge 令牌？',
    '旧令牌会立即失效。请将新令牌写入当前游戏服务器的插件配置，再由插件重新发起连接。',
    '轮换令牌',
  )
  if (!accepted || !active || epoch !== secretEpoch || serverId !== props.server.id) return
  const result = await rotate.run('轮换 Bridge 令牌', () => api.rotateServerToken(serverId), '令牌已轮换，请更新游戏服务器的插件配置')
  // 导航、停用、隐藏页面或切换服务器后，迟到的响应不得重新显示凭据。
  if (!result.ok || !active || epoch !== secretEpoch || serverId !== props.server.id) return
  if (!result.value.token) {
    tokenNotice.value = '令牌响应为空，请重新轮换。'
    return
  }
  token.value = result.value.token
  tokenSource.value = 'rotate'
  tokenNotice.value = '新令牌已生成，默认隐藏。仅在本页内存保留 60 秒，复制成功或隐藏后立即清除。'
  tokenTimer = setTimeout(() => clearToken('新令牌已到期并清除，请使用已写入插件的令牌；如未保存，可重新轮换。'), 60_000)
}
async function copyToken() {
  if (!token.value || copy.pending.value) return
  const epoch = secretEpoch
  const result = await copy.run('复制令牌', async () => {
    if (!navigator.clipboard) throw new Error('当前浏览器不支持剪贴板，请显示令牌后手动复制。')
    await navigator.clipboard.writeText(token.value)
  }, '令牌已复制，请粘贴到游戏服务器的插件配置')
  if (result.ok && epoch === secretEpoch) clearToken('令牌已复制，本页中的令牌已清除。')
}
async function refreshStatus() {
  const serverId = props.server.id
  const result = await refresh.run('刷新 Bridge 状态', () => api.bridgeSnapshot(serverId, true), 'Bridge 状态已刷新')
  if (result.ok && active && props.server.id === serverId && result.value.serverId === serverId) {
    refreshedSnapshot.value = result.value
    emit('refreshed', result.value)
  }
}
function formatTime(value?: string | null) {
  if (!value) return '暂无记录'
  const time = new Date(value)
  return Number.isNaN(time.getTime()) ? '时间不可用' : time.toLocaleString('zh-CN')
}
function clearOnHidden() {
  if (document.visibilityState === 'hidden') clearToken('页面已隐藏，临时令牌已清除。')
}
const removeAfter = router.afterEach((to, from, failure) => {
  if (!failure && to.fullPath !== from.fullPath) clearToken()
})
watch(() => props.server.id, () => {
  clearToken()
  refreshedSnapshot.value = undefined
}, { flush: 'sync' })
onActivated(() => { active = true })
onDeactivated(() => { active = false; clearToken() })
onMounted(() => {
  document.addEventListener('visibilitychange', clearOnHidden)
  window.addEventListener('pagehide', clearOnPageHide)
})
function clearOnPageHide() { clearToken() }
onScopeDispose(() => {
  active = false
  clearToken()
  removeAfter()
  document.removeEventListener('visibilitychange', clearOnHidden)
  window.removeEventListener('pagehide', clearOnPageHide)
})
</script>

<template>
  <div class="credentials-workspace">
    <section class="work-card" aria-labelledby="bridge-listener-title">
      <header class="card-heading">
        <div><h2 id="bridge-listener-title">Core 全局 Bridge 监听</h2><p>游戏服务器上的插件主动连接 EasybotCE，EasybotCE 作为服务端监听。</p></div>
        <span class="status-pill">{{ listenerLabels[listener?.state ?? 'unknown'] ?? '监听状态未知' }}</span>
      </header>
      <div class="card-body credentials-body">
        <dl class="connection-facts">
          <div class="fact"><dt>实际监听地址</dt><dd><code>{{ listener?.listenAddress || '等待 Core 提供监听信息' }}</code></dd></div>
          <div class="fact"><dt>连接协议</dt><dd>{{ listener?.scheme || '未知' }}</dd></div>
          <div class="fact"><dt>监听路径</dt><dd><code>{{ listener?.path || '未知' }}</code></dd></div>
          <div class="fact"><dt>连接方向</dt><dd>Minecraft 插件 → EasybotCE</dd></div>
        </dl>
        <p v-if="listener?.error" class="inline-error" role="alert">{{ listener.error }}</p>
        <p v-if="!snapshot" class="muted" role="status">尚未取得 Bridge 快照，等待 Core 提供实际监听信息。</p>
        <p class="muted">监听地址、端口、TLS 与路径由 Core 全局配置决定。</p>
      </div>
    </section>

    <section class="work-card" aria-labelledby="bridge-config-title">
      <header class="card-heading"><div><h2 id="bridge-config-title">插件接入配置</h2><p>将以下配置写入当前游戏服务器上的 EasyBot 插件。</p></div></header>
      <div class="card-body credentials-body">
        <template v-if="template">
          <label class="template-label">Core 提供的地址模板<code class="endpoint-template">{{ template }}</code></label>
          <pre class="config-template" aria-label="插件 service 配置模板"><code>{{ configTemplate }}</code></pre>
          <p class="muted">请将 &lt;core-host&gt; 替换为游戏服务器能够访问的 Core 主机地址，并填写服务器令牌。</p>
          <p v-if="listener?.isWildcard" class="muted">当前监听使用通配地址，插件需要填写可访问的主机地址。</p>
        </template>
        <p v-else class="muted">Core 尚未提供可用的接入模板，取得实际监听信息后再配置插件。</p>
        <p class="muted">每台 Minecraft 服务器使用各自独立的令牌，只用于本服务器的插件认证；更换服务器时请使用该服务器自己的令牌。</p>
        <div class="credential-actions"><ActionButton :busy="view.pending.value" busy-label="读取中…" @click="loadToken">查看当前令牌</ActionButton><ActionButton variant="danger" :busy="rotate.pending.value" busy-label="轮换中…" @click="rotateToken">生成 / 轮换令牌</ActionButton></div>
        <p v-if="view.error.value" class="inline-error" role="alert">{{ view.error.value }}</p>
        <p v-if="rotate.error.value" class="inline-error" role="alert">{{ rotate.error.value }}</p>
        <div v-if="token" class="secret-result" aria-label="服务器令牌操作结果">
          <label v-if="tokenVisible" class="secret-label">{{ tokenSource === 'view' ? '当前服务器令牌' : '新 Bridge 令牌' }}<input :value="token" readonly autocomplete="off" spellcheck="false" :aria-label="tokenSource === 'view' ? '当前服务器令牌' : '新 Bridge 令牌'"></label>
          <p v-else class="muted">{{ tokenSource === 'view' ? '当前令牌已隐藏' : '新令牌已隐藏' }}</p>
          <div class="credential-actions">
            <ActionButton v-if="!tokenVisible" @click="tokenVisible = true">显示令牌</ActionButton>
            <ActionButton :busy="copy.pending.value" busy-label="复制中…" @click="copyToken">复制令牌</ActionButton>
            <ActionButton @click="clearToken('临时令牌已隐藏并从本页清除。')">隐藏并清除</ActionButton>
          </div>
        </div>
        <p v-if="tokenNotice" class="muted" role="status">{{ tokenNotice }}</p>
        <p v-if="copy.error.value" class="inline-error" role="alert">{{ copy.error.value }}</p>
      </div>
    </section>

    <section class="work-card" aria-labelledby="bridge-connection-title">
      <header class="card-heading"><div><h2 id="bridge-connection-title">当前插件连接</h2><p>认证会话与最近心跳。</p></div><span class="status-pill" :class="`tone-${connection.state}`">{{ connectionLabels[connection.state] ?? '连接状态未知' }}</span></header>
      <div class="card-body credentials-body">
        <dl class="connection-facts">
          <div class="fact"><dt>最近心跳</dt><dd>{{ formatTime(connection.lastSeenAt) }}</dd></div>
          <div class="fact"><dt>远端地址</dt><dd><code>{{ connection.remoteAddr || '暂无连接记录' }}</code></dd></div>
          <div class="fact"><dt>插件版本</dt><dd>{{ connection.pluginVersion || '等待插件上报' }}</dd></div>
          <div class="fact"><dt>接入时间</dt><dd>{{ formatTime(connection.connectedAt) }}</dd></div>
          <div class="fact"><dt>协议版本</dt><dd>{{ connection.protocolVersion ?? '等待插件上报' }}</dd></div>
        </dl>
        <p v-if="refresh.error.value" class="inline-error" role="alert">{{ refresh.error.value }}</p>
        <div class="refresh-footer"><small class="muted">快照时间：{{ formatTime(snapshot?.generatedAt) }}</small><ActionButton :busy="refresh.pending.value" busy-label="刷新中…" @click="refreshStatus">刷新状态</ActionButton></div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.credentials-workspace { display: grid; gap: 18px; }
.credentials-body { display: grid; gap: 16px; }
.credentials-body p { margin: 0; line-height: 1.7; max-width: 76ch; }
.connection-facts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px 28px; margin: 0; }
.fact { display: grid; gap: 6px; min-width: 0; }
.fact dt, .template-label, .secret-label { color: var(--text-subtle); font-size: 12px; }
.fact dd { margin: 0; overflow-wrap: anywhere; }
.template-label, .secret-label { display: grid; gap: 9px; }
.endpoint-template { color: inherit; overflow-wrap: anywhere; }
.config-template { margin: 0; padding: 16px; border: 1px solid var(--line-soft); border-radius: 6px; background: var(--surface-inset); color: inherit; overflow-x: auto; line-height: 1.8; }
.credential-actions, .refresh-footer { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
.refresh-footer { justify-content: space-between; }
.credentials-body .secret-result { display: grid; gap: 14px; padding: 16px; border: 1px solid var(--accent-live); border-radius: 6px; background: var(--surface-inset); }
.secret-label input { min-width: 0; width: 100%; font-family: monospace; }
@media (max-width: 640px) { .connection-facts { grid-template-columns: minmax(0, 1fr); } .credential-actions > .button { flex: 1; } }
</style>

