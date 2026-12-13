<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { ArrowRight, Plus, Search, Server } from '@lucide/vue'
import PageHeader from '../../shared/ui/PageHeader.vue'
import StatusPill from '../../shared/ui/StatusPill.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import UiModal from '../../shared/ui/UiModal.vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import type { StatusTone } from '../../shared/ui/status'
import { reportAction, useAction } from '../../shared/ui/feedback'
import { relativeTime, absoluteTime } from '../../shared/ui/relativeTime'
import { api } from '../../shared/api'

const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const client = useQueryClient()
const creating = ref(false)
const name = ref('')
const search = ref('')
const refresh = useAction()
const copy = useAction()
const tokenAction = useAction()

const onlineCount = computed(() => (servers.data.value ?? []).filter(item => item.bridge.state === 'online').length)
const query = computed(() => search.value.trim().toLowerCase())
const filteredServers = computed(() => {
  const rows = servers.data.value ?? []
  if (!query.value) return rows
  return rows.filter(item =>
    item.name.toLowerCase().includes(query.value) ||
    address(item.detail).toLowerCase().includes(query.value),
  )
})

// 创建成功后只展示这一次令牌，便于用户立即复制到插件；之后仍可在接入与凭据页查看。
const createdToken = ref('')
const createdName = ref('')

function address(detail: string) {
  try {
    const config = JSON.parse(detail)
    return config.address || [config.host, config.port].filter(Boolean).join(':') || '未设置地址'
  } catch {
    return '未设置地址'
  }
}

function heartbeat(value?: string) {
  return value ? relativeTime(value) || '尚无心跳' : '尚无心跳'
}

function heartbeatTitle(value?: string) {
  return absoluteTime(value, '尚无心跳')
}

function bridgeStatus(state: string): { label: string; tone: StatusTone } {
  if (state === 'online') return { label: '插件已接入', tone: 'online' }
  if (state === 'offline') return { label: '等待插件接入', tone: 'offline' }
  return { label: 'Bridge 状态不可用', tone: 'warning' }
}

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

function closeCreatedToken() {
  createdToken.value = ''
  createdName.value = ''
}

function copyCreatedToken() {
  return copy.run('复制服务器令牌', async () => {
    if (!navigator.clipboard) throw new Error('当前浏览器不支持剪贴板，请手动复制')
    await navigator.clipboard.writeText(createdToken.value)
  }, '服务器令牌已复制')
}
</script>

<template>
  <section class="page">
    <PageHeader
      eyebrow="Minecraft nodes"
      title="服务器列表"
      description="游戏服务器上的 Bridge 插件会主动连接到本机监听服务。"
    >
      <template #actions>
        <ActionButton variant="primary" @click="creating = !creating">
          <Plus v-if="!creating" :size="15" aria-hidden="true" />
          {{ creating ? '取消' : '添加服务器' }}
        </ActionButton>
      </template>
    </PageHeader>

    <UiModal :open="creating" title="添加服务器" :busy="createServer.isPending.value" @close="creating = false">
      <form class="card-form" @submit.prevent="createServer.mutate()">
        <fieldset :disabled="createServer.isPending.value">
          <label>名称<input v-model="name" required maxlength="100" placeholder="例如：生存服 · 主世界"></label>
          <p v-if="createServer.error.value" class="inline-error" role="alert">{{ createServer.error.value.message }}</p>
          <footer class="form-footer">
            <ActionButton @click="creating = false">取消</ActionButton>
            <ActionButton type="submit" variant="primary" :busy="createServer.isPending.value" busy-label="创建中…">创建服务器</ActionButton>
          </footer>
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
      <div class="modal-actions">
        <ActionButton variant="primary" @click="closeCreatedToken">我已保存</ActionButton>
      </div>
    </UiModal>

    <StateBlock
      :loading="servers.isPending.value"
      skeleton
      loading-text="正在读取服务器"
      :error="servers.isError.value ? (servers.error.value?.message || '读取服务器列表失败') : ''"
      :retrying="refresh.pending.value"
      :empty="!servers.data.value?.length"
      empty-title="尚未添加服务器"
      empty-description="新建后为服务器生成 Bridge 凭据，并将连接地址配置到游戏服务器插件。"
      @retry="refresh.run('刷新服务器列表', () => servers.refetch({ throwOnError: true }))"
    >
      <template #empty-icon><Server :size="22" aria-hidden="true" /></template>
      <template #empty-action>
        <ActionButton variant="primary" @click="creating = true">
          <Plus :size="15" aria-hidden="true" />添加第一台服务器
        </ActionButton>
      </template>

      <div class="section-heading">
        <p class="list-summary" role="status">
          {{ servers.data.value?.length ?? 0 }} 台服务器 · {{ onlineCount }} 台已接入
          <template v-if="query"> · 匹配 {{ filteredServers.length }} 台</template>
        </p>
        <div class="search-box">
          <Search :size="15" aria-hidden="true" />
          <input v-model="search" type="search" placeholder="筛选名称或地址…" aria-label="筛选服务器">
        </div>
      </div>

      <StateBlock
        v-if="!filteredServers.length"
        empty
        empty-title="没有匹配的服务器"
        empty-description="尝试调整名称或地址关键词，或清空筛选查看全部服务器。"
      >
        <template #empty-icon><Search :size="22" aria-hidden="true" /></template>
        <template #empty-action>
          <ActionButton size="sm" @click="search = ''">清空筛选</ActionButton>
        </template>
      </StateBlock>

      <TransitionGroup v-else name="list" tag="div" class="server-list">
        <RouterLink v-for="s in filteredServers" :key="s.id" :to="`/servers/${s.id}/overview`" class="server-row">
          <span class="server-glyph" aria-hidden="true"><Server :size="16" /></span>
          <span class="server-name">
            <b>{{ s.name }}</b>
            <small><code>{{ address(s.detail) }}</code></small>
            <small>
              {{ s.groupCount ?? 0 }} 个关联会话 ·
              {{ s.bridge.state === 'online' && s.bridge.playersKnown ? `${s.bridge.onlinePlayers} 位玩家` : '玩家人数未知' }} ·
              <time v-if="s.bridge.lastSeenAt" :datetime="s.bridge.lastSeenAt" :title="heartbeatTitle(s.bridge.lastSeenAt)">{{ heartbeat(s.bridge.lastSeenAt) }}</time>
              <span v-else>尚无心跳</span>
            </small>
          </span>
          <StatusPill :label="bridgeStatus(s.bridge.state).label" :tone="bridgeStatus(s.bridge.state).tone" />
          <ArrowRight :size="15" class="row-arrow" aria-hidden="true" />
        </RouterLink>
      </TransitionGroup>
    </StateBlock>
  </section>
</template>