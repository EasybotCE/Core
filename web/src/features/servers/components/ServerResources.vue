<script setup lang="ts">
import { computed } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { api } from '../../../shared/api'
import { useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const resources = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const bindings = useQuery({ queryKey: computed(() => ['server-templates', props.serverId]), queryFn: () => api.serverTemplates(props.serverId) })
const plugins = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
const pluginBindings = useQuery({ queryKey: computed(() => ['server-plugins', props.serverId]), queryFn: () => api.serverPlugins(props.serverId) })
const templateAction = useAction()
const pluginAction = useAction()
const savePlugin = useMutation({ mutationFn: (p: { id: string; enabled: boolean }) => api.saveServerPlugin(props.serverId, p.id, { enabled: p.enabled }), onSuccess: async () => { await client.invalidateQueries({ queryKey: ['server-plugins', props.serverId] }) } })
const byTemplate = computed(() => new Map((bindings.data.value ?? []).map(v => [v.templateId,v])))
const byPlugin = computed(() => new Map((pluginBindings.data.value ?? []).map(v => [v.pluginId,v])))
async function setTemplate(id:string,enabled:boolean) { await templateAction.run(enabled?'启用模板':'停用模板',async()=>{await api.saveServerTemplate(props.serverId,id,{enabled});await bindings.refetch()}) }
async function operatePlugin(id:string,action:'enable'|'disable'|'reload') { await pluginAction.run('更新服务器插件',async()=>{await api.serverPluginAction(props.serverId,id,action);await pluginBindings.refetch()}) }
async function removePlugin(id:string) { await pluginAction.run('解除服务器插件',async()=>{await api.deleteServerPlugin(props.serverId,id);await pluginBindings.refetch()}) }
</script>

<template>
  <div class="server-resources">
    <section class="work-card"><header class="card-heading"><div><h2>图片模板</h2><p>模板先在全局页面导入，再按服务器单独启用。</p></div></header>
      <p v-if="resources.isError.value" class="inline-error">{{ resources.error.value?.message }}</p>
      <p v-else-if="resources.isPending.value" class="loading-line">读取模板…</p>
      <p v-else-if="!resources.data.value?.length" class="empty-state">尚无已安装模板。</p>
      <div v-else class="data-list"><article v-for="item in resources.data.value" :key="item.id" class="data-row"><div><b>{{ item.name }}</b><small>{{ item.id }} · v{{ item.version }}</small></div><label class="check-line"><input type="checkbox" :checked="byTemplate.get(item.id)?.enabled ?? false" @change="setTemplate(item.id,($event.target as HTMLInputElement).checked)">此服务器启用</label></article></div>
    </section>
    <section class="work-card"><header class="card-heading"><div><h2>插件</h2><p>插件资源全局安装，逐服务器授权和启用；配置按服务器绑定隔离。</p></div></header>
      <p v-if="plugins.isError.value" class="inline-error">{{ plugins.error.value?.message }}</p>
      <p v-else-if="plugins.isPending.value" class="loading-line">读取插件…</p>
      <p v-else-if="!plugins.data.value?.length" class="empty-state">尚无已安装插件。</p>
      <div v-else class="data-list"><article v-for="item in plugins.data.value" :key="item.id" class="data-row"><div><b>{{ item.name }}</b><small>{{ item.id }} · v{{ item.version }} · {{ item.status }}</small></div><div class="row-actions"><label class="check-line"><input type="checkbox" :checked="byPlugin.get(item.id)?.enabled ?? false" @change="savePlugin.mutate({id:item.id,enabled:($event.target as HTMLInputElement).checked})">授权并启用</label><ActionButton v-if="byPlugin.has(item.id)" @click="operatePlugin(item.id,'reload')">重载</ActionButton><ActionButton v-if="byPlugin.has(item.id)" @click="removePlugin(item.id)">解除绑定</ActionButton></div></article></div>
    </section>
    <p v-if="templateAction.error.value || pluginAction.error.value || savePlugin.error.value" class="inline-error">{{ templateAction.error.value || pluginAction.error.value || savePlugin.error.value }}</p>
  </div>
</template>
