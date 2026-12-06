<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { RouterLink } from 'vue-router'
import { ref } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import UiModal from '../../shared/ui/UiModal.vue'
import ActionButton from '../../shared/ui/ActionButton.vue'
import { reportAction, useAction } from '../../shared/ui/feedback'
import { api } from '../../shared/api'
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })
const client=useQueryClient(), creating=ref(false), name=ref('')
const refresh = useAction()
function address(detail: string) { try { return JSON.parse(detail).address || '未设置地址' } catch { return '未设置地址' } }
function heartbeat(value?: string) { return value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '尚无心跳' }
const createServer=useMutation({mutationFn:()=>reportAction('创建服务器',()=>api.create({kind:'servers',name:name.value,detail:'{}',enabled:true}), '服务器已创建，请进入接入与凭据配置游戏插件'),onSuccess:async()=>{creating.value=false;name.value='';await client.invalidateQueries({queryKey:['servers']})}})
</script>
<template><section class="page"><header class="page-heading"><div><span class="eyebrow">MINECRAFT NODES</span><h1>服务器列表</h1><p>游戏服务器上的 Bridge 插件会主动连接到本机监听服务。</p></div><button class="button button-primary" @click="creating=!creating">{{ creating ? '取消' : '添加服务器' }}</button></header><UiModal :open="creating" title="添加服务器" :busy="createServer.isPending.value" @close="creating=false"><form class="card-form" @submit.prevent="createServer.mutate()"><fieldset :disabled="createServer.isPending.value"><label>名称<input v-model="name" required maxlength="100"></label><ActionButton type="submit" variant="primary" :busy="createServer.isPending.value">创建服务器</ActionButton><span v-if="createServer.error.value" class="inline-error" role="alert">{{ createServer.error.value.message }}</span></fieldset></form></UiModal><div v-if="servers.isError.value" class="inline-error">{{ servers.error.value?.message }} <ActionButton :busy="refresh.pending.value" @click="refresh.run('刷新服务器列表',()=>servers.refetch({throwOnError:true}))">重试</ActionButton></div><div v-if="servers.isPending.value" class="loading-line">正在读取服务器…</div><div v-else-if="!servers.data.value?.length" class="empty-state"><b>尚未添加服务器</b><p>新建后为服务器生成 Bridge 凭据，并将连接地址配置到游戏服务器插件。</p></div><TransitionGroup v-else name="list" tag="div" class="server-list"><RouterLink v-for="s in servers.data.value" :key="s.id" :to="`/servers/${s.id}/overview`" class="server-row"><span class="server-glyph">⌘</span><span class="server-name"><b>{{ s.name }}</b><small>{{ address(s.detail) }}</small><small>{{ s.groupCount ?? 0 }} 个关联会话 · {{ s.bridge.state === 'online' && s.bridge.playersKnown ? `${s.bridge.onlinePlayers} 位玩家` : '玩家人数未知' }} · {{ heartbeat(s.bridge.lastSeenAt) }}</small></span><span class="status-pill" :class="`tone-${s.bridge.state}`"><i></i>{{ s.bridge.state === 'online' ? '插件已接入' : s.bridge.state === 'offline' ? '等待插件接入' : 'Bridge 状态不可用' }}</span><span>→</span></RouterLink></TransitionGroup></section></template>

