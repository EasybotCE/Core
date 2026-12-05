<script setup lang="ts">
import { ref, watch } from 'vue'
import { Inbox, Plus } from '@lucide/vue'
import type { Entry } from './models'
type Group = { activationBlocked?: boolean; adapterId: string; peerType: string; peerId: string; name: string; serverIds?: string[]; updatedAt: string }
type Directory = { items: Group[]; discoveryError?: string; notice?: string }
const props = defineProps<{ adapters: Entry[]; servers: Entry[]; api: <T>(path: string, init?: RequestInit) => Promise<T> }>()
const emit = defineEmits<{ 'go-adapters': []; 'go-server': [id: string] }>()
const adapterId = ref(''), groups = ref<Group[]>([]), loading = ref(false), error = ref(''), warning = ref(''), notice = ref('')
let generation = 0
async function refresh() {
  const request = ++generation, selected = adapterId.value
  if (!selected) { groups.value = []; return }
  loading.value = true; error.value = ''; warning.value = ''
  try {
    const result = await props.api<Directory>(`/api/v1/social/groups?adapterId=${encodeURIComponent(selected)}`)
    if (request !== generation) return
    groups.value = result.items; warning.value = result.discoveryError || ''; notice.value = result.notice || ''
  } catch (e) { if (request === generation) error.value = e instanceof Error ? e.message : String(e) }
  finally { if (request === generation) loading.value = false }
}
function linkedServers(group: Group) { return (group.serverIds ?? []).map(id => props.servers.find(server => server.id === id)).filter((server): server is Entry => Boolean(server)) }
watch(() => props.adapters, items => { if (!items.some(a => a.id === adapterId.value)) adapterId.value = items[0]?.id || '' }, { immediate: true })
watch(adapterId, () => { groups.value = []; void refresh() }, { immediate: true })
</script>
<template>
  <section class="social-settings">
    <header><h1>适配器 / 群组</h1><p>管理平台连接并查看已发现会话；会话关联与功能开关在各服务器详情中分别配置。</p></header>

    <div v-if="!adapters.length" class="groups-empty" role="status">
      <span class="empty-mark"><Inbox :size="19" /></span>
      <b>还没有可用的适配器</b>
      <p>群组需要由社交平台适配器发现。请先添加并连接一个 OneBot 11 或 QQ 官方 Bot 适配器，这里才会列出群组与频道。</p>
      <button class="btn-primary" type="button" @click="emit('go-adapters')"><Plus :size="15" />去添加适配器</button>
    </div>

    <template v-else>
      <div class="social-actions"><label class="field">适配器<select v-model="adapterId" ><option v-for="a in adapters" :key="a.id" :value="a.id">{{ a.name }}</option></select></label><button :disabled="loading || !adapterId" class="btn-secondary" @click="refresh">重新发现</button></div>
      <p v-if="notice" class="scope-note">{{ notice }}</p>
      <p v-if="warning" role="status" class="scope-note">{{ warning }}</p>
      <p v-if="error" role="alert" class="social-error">{{ error }}；请重试。</p>
      <p v-if="loading">正在发现会话…</p>
      <p v-else-if="!groups.length" class="scope-note">尚未发现会话。OneBot 需要群列表权限；QQ 普通群在首次收到群消息后出现，频道发现需要频道权限。</p>
      <article v-for="g in groups" :key="`${g.peerType}:${g.peerId}`" class="social-group">
        <div class="group-config"><b>{{ g.name }}</b><p>{{ g.peerType === 'channel' ? '频道子频道' : '普通群' }} · {{ g.peerId }}</p><small>会话只属于适配器发现目录，不在此处保存服务器功能配置。</small><div class="linked-servers"><span>关联服务器</span><template v-if="linkedServers(g).length"><button v-for="server in linkedServers(g)" :key="server.id" type="button" @click="$emit('go-server', server.id)">{{ server.name }}</button></template><em v-else>未关联</em></div>
        </div>
      </article>
    </template>
  </section>
</template>

<style scoped>
.linked-servers{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-top:10px;font-size:11px;color:#869397}.linked-servers button{border:1px solid #dfe8e2;border-radius:4px;background:#f8fbf9;padding:4px 7px;color:#4e765d;cursor:pointer}.linked-servers button:hover{background:#edf5f0}.linked-servers em{font-style:normal;color:#a0aaad}
</style>
