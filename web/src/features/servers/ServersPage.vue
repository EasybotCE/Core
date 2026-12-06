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
const refresh = useAction()
const onlineCount = computed(() => (servers.data.value ?? []).filter(item => item.bridge.state === 'online').length)
function address(detail: string) { try { return JSON.parse(detail).address || '未设置地址' } catch { return '未设置地址' } }
function heartbeat(value?: string) { return value ? relativeTime(value) || '尚无心跳' : '尚无心跳' }
function heartbeatTitle(value?: string) { return absoluteTime(value, '尚无心跳') }
function bridgeLabel(state: string) { return state === 'online' ? '插件已接入' : state === 'offline' ? '等待插件接入' : 'Bridge 状态不可用' }
const createServer = useMutation({
  mutationFn: () => reportAction('创建服务器', () => api.create({ kind: 'servers', name: name.value, detail: '{}', enabled: true }), '服务器已创建，请进入接入与凭据配置游戏插件'),
  onSuccess: async () => { creating.value = false; name.value = ''; await client.invalidateQueries({ queryKey: ['servers'] }) },
})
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
