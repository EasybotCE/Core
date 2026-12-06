<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { ArrowRight, Server } from '@lucide/vue'
import UiModal from '../../shared/ui/UiModal.vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import { reportAction, useAction } from '../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../shared/ui/relativeTime'
import { api } from '../../shared/api'
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const client = useQueryClient()
const creating = ref(false), name = ref('')
const refresh = useAction(), copy = useAction(), tokenAction = useAction()
const onlineCount = computed(() => (servers.data.value ?? []).filter(item => item.bridge.state === 'online').length)
// 创建成功后只展示这一次令牌，便于用户立即复制到插件；之后仍可在接入与凭据页查看。
const createdToken = ref(''), createdName = ref('')
function address(detail: string) { try { return JSON.parse(detail).address || '未设置地址' } catch { return '未设置地址' } }
function heartbeat(value?: string) { return value ? relativeTime(value) || '尚无心跳' : '尚无心跳' }
function heartbeatTitle(value?: string) { return absoluteTime(value, '尚无心跳') }
function bridgeLabel(state: string) { return state === 'online' ? '插件已接入' : state === 'offline' ? '等待插件接入' : 'Bridge 状态不可用' }
const createServer = useMutation({
  mutationFn: () => reportAction('创建服务器', () => api.create({ kind: 'servers', name: name.value, detail: '{}', enabled: true }), '服务器已创建'),
  onSuccess: async (item) => {
    creating.value = false
    name.value = ''
    await client.invalidateQueries({ queryKey: ['servers'] })
    createdName.value = item.name
    // 读取失败时 useAction 会给出错误提示；仍可在接入与凭据页重新查看。
    const result = await tokenAction.run('读取服务器令牌', () => api.serverToken(item.id), '令牌已读取')
    createdToken.value = result.ok ? result.value.token : ''
  },
})
function closeCreatedToken() { createdToken.value = ''; createdName.value = '' }
function copyCreatedToken() {
  return copy.run('复制服务器令牌', () => navigator.clipboard.writeText(createdToken.value), '服务器令牌已复制')
}
</script>

<template>
  <section class="page">
    <header class="page-heading">
      <div>
        <span class="eyebrow">Minecraft nodes</span>
        <h1>服务器列表</h1>
        <p>游戏服务器上的 Bridge 插件会主动连接到本机监听服务。</p>
      </div>
      <button class="button button-primary" @click="creating = !creating">{{ creating ? '取消' : '添加服务器' }}</button>
    </header>

    <UiModal :open="creating" title="添加服务器" :busy="createServer.isPending.value" @close="creating = false">
      <form class="card-form" @submit.prevent="createServer.mutate()">
        <fieldset :disabled="createServer.isPending.value">
          <label>名称<input v-model="name" required maxlength="100" placeholder="例如：生存服 · 主世界"></label>
          <ActionButton type="submit" variant="primary" :busy="createServer.isPending.value">创建服务器</ActionButton>
          <span v-if="createServer.error.value" class="inline-error" role="alert">{{ createServer.error.value.message }}</span>
        </fieldset>
      </form>
    </UiModal>

    <UiModal :open="!!createdToken" title="服务器已创建" :wide="true" @close="closeCreatedToken">
      <div class="token-result">
        <p class="muted">“{{ createdName }}”的接入令牌已生成。请复制并保存到安全位置，然后写入这台服务器的插件配置。</p>
        <label class="token-field">服务器令牌
          <span class="token-row">
            <input :value="createdToken" readonly autocomplete="off" spellcheck="false" aria-label="服务器令牌">
            <ActionButton :busy="copy.pending.value" busy-label="复制中…" @click="copyCreatedToken">复制</ActionButton>
          </span>
        </label>
        <p v-if="copy.error.value" class="inline-error" role="alert">{{ copy.error.value }}</p>
        <p class="muted">每台服务器使用各自独立的令牌；不要分享给不信任的人。关闭后仍可在“接入与凭据”页查看。</p>
      </div>
      <div class="modal-actions"><ActionButton variant="primary" @click="closeCreatedToken">我已保存</ActionButton></div>
    </UiModal>

    <div v-if="servers.isError.value" class="inline-error" role="alert">{{ servers.error.value?.message }} <ActionButton :busy="refresh.pending.value" @click="refresh.run('刷新服务器列表', () => servers.refetch({ throwOnError: true }))">重试</ActionButton></div>
    <div v-if="servers.isPending.value" class="loading-card" role="status" aria-label="正在读取服务器"><span class="skeleton skeleton-title"></span><span class="skeleton skeleton-row"></span><span class="skeleton skeleton-row"></span></div>
    <div v-else-if="!servers.data.value?.length" class="empty-state"><Server :size="22" aria-hidden="true" /><b>尚未添加服务器</b><p>新建后为服务器生成 Bridge 凭据，并将连接地址配置到游戏服务器插件。</p></div>
    <template v-else>
      <p class="list-summary" role="status">{{ servers.data.value.length }} 台服务器 · {{ onlineCount }} 台已接入</p>
      <TransitionGroup name="list" tag="div" class="server-list">
        <RouterLink v-for="s in servers.data.value" :key="s.id" :to="`/servers/${s.id}/overview`" class="server-row">
          <span class="server-glyph" aria-hidden="true"><Server :size="16" /></span>
          <span class="server-name">
            <b>{{ s.name }}</b>
            <small><code>{{ address(s.detail) }}</code></small>
            <small>{{ s.groupCount ?? 0 }} 个关联会话 · {{ s.bridge.state === 'online' && s.bridge.playersKnown ? `${s.bridge.onlinePlayers} 位玩家` : '玩家人数未知' }} · <time v-if="s.bridge.lastSeenAt" :datetime="s.bridge.lastSeenAt" :title="heartbeatTitle(s.bridge.lastSeenAt)">{{ heartbeat(s.bridge.lastSeenAt) }}</time><span v-else>尚无心跳</span></small>
          </span>
          <span class="status-pill" :class="`tone-${s.bridge.state}`"><i />{{ bridgeLabel(s.bridge.state) }}</span>
          <ArrowRight :size="15" class="row-arrow" aria-hidden="true" />
        </RouterLink>
      </TransitionGroup>
    </template>
  </section>
</template>

<style scoped>
.token-result { display: grid; gap: var(--space-4); }
.token-result p { margin: 0; }
.token-field { display: grid; gap: var(--space-2); color: var(--text-subtle); font-size: var(--text-caption); }
.token-row { display: flex; align-items: center; gap: var(--space-2); }
.token-row input { flex: 1; min-width: 0; padding: 12px 14px; border: 1px solid var(--line-strong); border-radius: var(--radius-control); background: var(--surface-inset); color: var(--text-primary); font: 13px/1.5 var(--font-mono); }
.token-row .button { flex: none; }
@media (max-width: 640px) { .token-row { flex-direction: column; align-items: stretch; } }
</style>