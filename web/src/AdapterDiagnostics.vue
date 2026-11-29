<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import type { Entry } from './models'
const props = defineProps<{ adapters: Entry[]; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const emit = defineEmits<{ refresh: [] }>()
const id = ref(''), busy = ref(false), error = ref(''), notice = ref(''), capabilities = ref<string[]>([])
const peerType = ref('group'), peerId = ref(''), message = ref(''), messageId = ref('')
const adapter = computed(() => props.adapters.find(a => a.id === id.value))
watch(() => props.adapters, a => { if (!a.some(x => x.id === id.value)) id.value = a[0]?.id ?? '' }, { immediate: true })
let generation = 0
watch(id, async value => {
  const request = ++generation
  capabilities.value = []; error.value = ''; notice.value = ''; peerId.value = ''; messageId.value = ''
  if (!value) return
  try { const result = await props.api<string[]>(`/api/v1/adapter/${value}/capabilities`); if (request === generation) capabilities.value = result }
  catch (e) { if (request === generation) error.value = String(e) }
}, { immediate: true })
async function action(operation: string) {
  if (!id.value || busy.value) return
  busy.value = true; error.value = ''; notice.value = ''
  const selected = id.value
  try {
    if (operation === 'enabled') await props.api(`/api/v1/adapter/${selected}/enabled`, { method: 'PUT', body: JSON.stringify({ enabled: !adapter.value?.enabled }) })
    else await props.api(`/api/v1/adapter/${selected}/${operation}`, { method: 'POST' })
    notice.value = operation === 'enabled' ? '启动配置已保存；关闭会停止连接，开启后请手动启动或等待下次程序启动。' : '请求已处理，请以列表中的运行状态为准。'
    emit('refresh')
  } catch (e) { error.value = e instanceof Error ? e.message : String(e) }
  finally { busy.value = false }
}
async function send() {
  if (busy.value || !id.value) return
  busy.value = true; error.value = ''; notice.value = ''
  try {
    const result = await props.api<{ messageId: string }>(`/api/v1/adapter/${id.value}/send`, { method: 'POST', body: JSON.stringify({ messageType: peerType.value, peerId: peerId.value, message: message.value, messageId: messageId.value }) })
    notice.value = `平台已接受发送请求，消息 ID：${result.messageId || '平台未返回'}。请到目标会话核对实际送达。`
  } catch (e) { error.value = e instanceof Error ? e.message : String(e) }
  finally { busy.value = false }
}
</script>
<template>
  <section class="social-settings">
    <h2>适配器操作与诊断</h2>
    <label class="field">选择适配器<select v-model="id" :disabled="busy"><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label>
    <template v-if="adapter">
      <p>启动时自动连接：<b>{{ adapter.enabled ? '开启' : '关闭' }}</b>。此设置不代表当前在线。</p>
      <div class="social-actions"><button :disabled="busy" class="btn-secondary" @click="action('enabled')">{{ adapter.enabled ? '停用并关闭自启动' : '启用启动配置' }}</button><button :disabled="busy || !adapter.enabled" class="btn-secondary" @click="action('restart')">重启连接</button></div>
      <p>声明支持的能力：{{ capabilities.join('、') || '尚未获取' }}。平台权限仍以实际请求为准。</p>
      <details><summary>发送测试文本（会真实发送到指定会话）</summary>
        <form class="social-settings" @submit.prevent="send">
          <label class="field">会话类型<select v-model="peerType"><option value="group">普通群</option><option value="private">私聊 / C2C</option><option v-if="capabilities.includes('channel_message_send')" value="channel">频道子频道</option></select></label>
          <label class="field">目标 ID<input v-model.trim="peerId" required maxlength="128" /></label>
          <label class="field">回复的消息 ID（QQ 被动回复需要，OneBot 忽略）<input v-model.trim="messageId" maxlength="256" /></label>
          <label class="field">测试文本<textarea v-model="message" required maxlength="1000" /></label>
          <small>QQ 群/C2C 主动消息受平台授权和额度限制；频道 ID 不能作为普通群 ID 使用。</small>
          <button :disabled="busy" class="btn-primary" type="submit">发送测试消息</button>
        </form>
      </details>
    </template>
    <p v-if="error" role="alert" class="social-error">{{ error }}</p><p v-if="notice" role="status">{{ notice }}</p>
  </section>
</template>
