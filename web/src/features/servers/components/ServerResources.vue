<script setup lang="ts">
import { computed, watch, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { api } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import PluginPages from './PluginPages.vue'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const resources = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const bindings = useQuery({ queryKey: computed(() => ['server-templates', props.serverId]), queryFn: () => api.serverTemplates(props.serverId) })
const plugins = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
const pluginBindings = useQuery({ queryKey: computed(() => ['server-plugins', props.serverId]), queryFn: () => api.serverPlugins(props.serverId) })

const templateAction = useAction()
const pluginAction = useAction()

const byTemplate = computed(() => new Map((bindings.data.value ?? []).map(binding => [binding.templateId, binding])))
const byPlugin = computed(() => new Map((pluginBindings.data.value ?? []).map(binding => [binding.pluginId, binding])))

async function setTemplate(id: string, enabled: boolean) {
  await templateAction.run(enabled ? '启用模板' : '停用模板', async () => {
    await api.saveServerTemplate(props.serverId, id, { enabled })
    await bindings.refetch()
  })
}
async function removeTemplateBinding(id: string) {
  if (!await confirmAction('解除模板绑定', '将移除该服务器对模板的启用配置，模板本身保留。', '解除')) return
  await templateAction.run('解除模板绑定', async () => { await api.deleteServerTemplate(props.serverId, id); await bindings.refetch() })
}

// Per-server plugin authorization editor.
const editingPlugin = shallowRef('')
const pluginDetail = useQuery({
  queryKey: computed(() => ['plugin-detail', editingPlugin.value]),
  queryFn: () => api.pluginDetail(editingPlugin.value),
  enabled: computed(() => editingPlugin.value !== ''),
})
const granted = shallowRef<string[]>([])
const allowedHosts = shallowRef('')
const configText = shallowRef('')
const configError = shallowRef('')

watch(editingPlugin, () => initGrants())
watch(pluginDetail, () => { if (editingPlugin.value) initGrants() })

function initGrants() {
  const binding = byPlugin.value.get(editingPlugin.value)
  granted.value = binding?.grantedPermissions?.slice() ?? pluginDetail.data.value?.permissions?.slice() ?? []
  allowedHosts.value = (binding?.allowedHosts ?? []).join('\n')
  configText.value = binding?.config ? JSON.stringify(binding.config, null, 2) : ''
  configError.value = ''
}
function toggleGrant(permission: string) {
  granted.value = granted.value.includes(permission) ? granted.value.filter(item => item !== permission) : [...granted.value, permission]
}
async function savePlugin() {
  if (!editingPlugin.value) return
  let config: Record<string, unknown> | undefined
  if (configText.value.trim()) {
    try { config = JSON.parse(configText.value) as Record<string, unknown> } catch { configError.value = '配置必须是合法 JSON'; return }
  }
  const result = await pluginAction.run('保存服务器插件授权', async () => {
    await api.saveServerPlugin(props.serverId, editingPlugin.value, {
      enabled: true,
      config,
      grantedPermissions: granted.value,
      allowedHosts: allowedHosts.value.split(/[\s,]+/).map(item => item.trim()).filter(Boolean),
    })
    await pluginBindings.refetch()
  })
  if (result.ok) await client.invalidateQueries({ queryKey: ['plugins'] })
}
async function operatePlugin(id: string, action: 'enable' | 'disable' | 'reload') {
  await pluginAction.run(action === 'enable' ? '启用服务器插件' : action === 'disable' ? '停用服务器插件' : '重载服务器插件', async () => {
    await api.serverPluginAction(props.serverId, id, action)
    await pluginBindings.refetch()
  })
}
async function removePlugin(id: string) {
  if (!await confirmAction('解除服务器插件', '将停止该插件在此服务器的运行并移除授权，插件本身保留。', '解除')) return
  await pluginAction.run('解除服务器插件', async () => { await api.deleteServerPlugin(props.serverId, id); await pluginBindings.refetch() })
}
</script>

<template>
  <div class="server-resources">
    <section class="work-card">
      <header class="card-heading"><div><h2>图片模板</h2><p>模板先在全局页面导入，再按服务器单独启用。</p></div></header>
      <p v-if="resources.isError.value" class="inline-error">{{ resources.error.value?.message }}</p>
      <p v-else-if="resources.isPending.value" class="loading-line">读取模板…</p>
      <p v-else-if="!resources.data.value?.length" class="empty-state">尚无已安装模板。</p>
      <div v-else class="data-list">
        <article v-for="item in resources.data.value" :key="item.id" class="data-row">
          <div><b>{{ item.name }}</b><small>{{ item.id }} · v{{ item.version }}</small></div>
          <div class="row-actions">
            <label class="check-line"><input type="checkbox" :checked="byTemplate.get(item.id)?.enabled ?? false" @change="setTemplate(item.id, ($event.target as HTMLInputElement).checked)">此服务器启用</label>
            <ActionButton v-if="byTemplate.has(item.id)" @click="removeTemplateBinding(item.id)">解除绑定</ActionButton>
          </div>
        </article>
      </div>
      <p v-if="templateAction.error.value" class="inline-error">{{ templateAction.error.value }}</p>
    </section>

    <section class="work-card">
      <header class="card-heading"><div><h2>插件</h2><p>插件全局安装，运行与授权按服务器独立配置。未授予的权限不会暴露给脚本。</p></div></header>
      <p v-if="plugins.isError.value" class="inline-error">{{ plugins.error.value?.message }}</p>
      <p v-else-if="plugins.isPending.value" class="loading-line">读取插件…</p>
      <p v-else-if="!plugins.data.value?.length" class="empty-state">尚无已安装插件。</p>
      <div v-else class="data-list">
        <article v-for="item in plugins.data.value" :key="item.id" class="data-row" :aria-current="item.id === editingPlugin ? 'true' : undefined">
          <div>
            <button type="button" class="row-select" @click="editingPlugin = editingPlugin === item.id ? '' : item.id">
              <b>{{ item.name }}</b>
              <small>{{ item.id }} · v{{ item.version }} · {{ item.status }}</small>
            </button>
            <small class="muted">
              已授权 {{ byPlugin.get(item.id)?.grantedPermissions?.length ?? 0 }} 项权限
              <template v-if="byPlugin.get(item.id)?.allowedHosts?.length"> · 网络 {{ byPlugin.get(item.id)!.allowedHosts!.length }} 个</template>
            </small>
            <p v-if="byPlugin.get(item.id)?.status === 'failed'" class="inline-error" role="alert">
              该插件在此服务器已因连续失败被隔离，授权已撤销：{{ byPlugin.get(item.id)?.error || '原因未知' }}
            </p>
            <p v-else-if="byPlugin.get(item.id)?.failures" class="muted">最近失败 {{ byPlugin.get(item.id)!.failures }} 次</p>
          </div>
          <div class="row-actions">
            <ActionButton v-if="byPlugin.has(item.id)" @click="operatePlugin(item.id, byPlugin.get(item.id)!.enabled ? 'disable' : 'enable')">{{ byPlugin.get(item.id)!.enabled ? '停用' : '启用' }}</ActionButton>
            <ActionButton v-if="byPlugin.has(item.id) && byPlugin.get(item.id)?.status === 'failed'" @click="operatePlugin(item.id, 'enable')">重新授权启动</ActionButton>
            <ActionButton v-if="byPlugin.has(item.id)" @click="operatePlugin(item.id, 'reload')">重载</ActionButton>
            <ActionButton v-if="byPlugin.has(item.id)" @click="removePlugin(item.id)">解除绑定</ActionButton>
          </div>
        </article>
      </div>

      <fieldset v-if="editingPlugin" class="editor-section plugin-grant-editor">
        <legend>服务器授权：{{ pluginDetail.data.value?.name ?? editingPlugin }}</legend>
        <p v-if="pluginDetail.isError.value" class="inline-error">{{ pluginDetail.error.value?.message }}</p>
        <template v-else-if="pluginDetail.data.value">
          <div>
            <b>授予权限</b>
            <p v-if="!pluginDetail.data.value.permissions.length" class="muted">该插件未声明任何宿主权限。</p>
            <div v-else class="grant-grid">
              <label v-for="permission in pluginDetail.data.value.permissions" :key="permission" class="check-line">
                <input type="checkbox" :checked="granted.includes(permission)" @change="toggleGrant(permission)">
                <code>{{ permission }}</code>
              </label>
            </div>
            <p class="muted">未勾选的权限不会暴露给插件；网络访问即使勾选也必须填写白名单。</p>
          </div>
          <label>网络白名单（每行一个主机，可选）
            <textarea v-model="allowedHosts" rows="3" placeholder="example.com"></textarea>
            <small class="muted">插件 HTTP 默认全部拒绝；只放行此处列出的主机。</small>
          </label>
          <label>绑定配置（JSON，可选）
            <textarea v-model="configText" rows="4" class="code-input"></textarea>
          </label>
          <p v-if="configError" class="inline-error">{{ configError }}</p>
          <p v-if="pluginDetail.data.value.configSchema" class="muted">配置 schema：<code>{{ JSON.stringify(pluginDetail.data.value.configSchema) }}</code></p>
          <div class="row-actions">
            <ActionButton variant="primary" :busy="pluginAction.pending.value" @click="savePlugin">保存授权并启用</ActionButton>
          </div>
        </template>
      </fieldset>
      <p v-if="pluginAction.error.value" class="inline-error">{{ pluginAction.error.value }}</p>
    </section>
    <PluginPages :server-id="serverId" />
  </div>
</template>
