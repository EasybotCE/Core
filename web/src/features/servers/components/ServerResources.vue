<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { Image, Puzzle, ShieldCheck } from '@lucide/vue'
import { api, type ManagedResource } from '../../../shared/api'
import { confirmAction, useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'
import StatusPill from '../../../shared/ui/StatusPill.vue'
import { getPermissionMeta, resourceStatusMeta } from '../../resources/resourceMeta'
import { RouterLink } from 'vue-router'
import PluginConfigFields from '../../resources/PluginConfigFields.vue'
import { configObject, configFieldErrors } from '../../resources/pluginConfig'
import PluginPages from './PluginPages.vue'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const resources = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const bindings = useQuery({ queryKey: computed(() => ['server-templates', props.serverId]), queryFn: () => api.serverTemplates(props.serverId) })
const plugins = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
const pluginBindings = useQuery({ queryKey: computed(() => ['server-plugins', props.serverId]), queryFn: () => api.serverPlugins(props.serverId) })

const templateAction = useAction()
const pluginAction = useAction()

const pluginDependencies = computed(() => (pluginDetail.data.value?.dependencies ?? []).map(dependency => ({ ...dependency, installed: plugins.data.value?.find(item => item.id === dependency.id) })))
const missingGrants = computed(() => (pluginDetail.data.value?.permissions ?? []).filter(permission => !granted.value.includes(permission)))

const byTemplate = computed(() => new Map((bindings.data.value ?? []).map(binding => [binding.templateId, binding])))
const byPlugin = computed(() => new Map((pluginBindings.data.value ?? []).map(binding => [binding.pluginId, binding])))

function templateStatus(id: string): { label: string; tone: 'online' | 'neutral' } {
  const binding = byTemplate.value.get(id)
  if (!binding) return { label: '未绑定', tone: 'neutral' }
  return binding.enabled ? { label: '已启用', tone: 'online' } : { label: '已停用', tone: 'neutral' }
}

function pluginStatus(item: ManagedResource) {
  const binding = byPlugin.value.get(item.id)
  if (binding) return resourceStatusMeta(binding.status, binding.enabled)
  return resourceStatusMeta(item.status === 'enabled' ? 'installed' : (item.status ?? 'installed'))
}

async function setTemplate(id: string, enabled: boolean) {
  await templateAction.run(enabled ? '启用模板' : '停用模板', async () => {
    await api.saveServerTemplate(props.serverId, id, { enabled })
    await bindings.refetch()
  })
}
async function toggleTemplate(id: string, event: Event) {
  const input = event.target as HTMLInputElement
  const next = input.checked
  input.checked = byTemplate.value.get(id)?.enabled ?? false
  await setTemplate(id, next)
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
watch(() => pluginDetail.data.value, () => { if (editingPlugin.value) initGrants() })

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
  configError.value = ''
  let config: Record<string, unknown> | undefined
  if (configText.value.trim()) {
    const parsed = configObject(configText.value)
    if (!parsed) { configError.value = '配置必须是合法 JSON 对象'; return }
    config = parsed
  }
  const errors = configFieldErrors(configText.value, pluginDetail.data.value?.configSchema)
  if (errors.length) { configError.value = errors.join('、'); return }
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
  const result = await pluginAction.run('解除服务器插件', async () => { await api.deleteServerPlugin(props.serverId, id); await pluginBindings.refetch() })
  if (result.ok && editingPlugin.value === id) editingPlugin.value = ''
}
</script>

<template>
  <div class="server-resources">
    <section class="work-card">
      <header class="card-heading">
        <div>
          <h2>图片模板</h2>
          <p>模板先在全局页面导入，再按服务器单独启用。</p>
        </div>
      </header>
      <div class="card-body card-stack">
        <StateBlock
          :loading="resources.isPending.value"
          :skeleton="true"
          :error="resources.isError.value ? (resources.error.value?.message || '读取模板失败') : ''"
          :empty="!resources.data.value?.length"
          loading-text="读取模板…"
          empty-title="尚无已安装模板"
          empty-description="先导入或创建模板，再为当前服务器启用。"
          :retrying="resources.isFetching.value"
          @retry="resources.refetch()"
        >
          <template #empty-icon>
            <Image :size="24" aria-hidden="true" />
          </template>
          <div class="row-actions"><RouterLink to="/templates" class="text-link">导入模板与检查渲染环境</RouterLink></div>
          <div class="server-template-grid">
            <article v-for="item in resources.data.value" :key="item.id" class="server-template-card">
              <div class="server-plugin-head">
                <div class="resource-item-main">
                  <b>{{ item.name }}</b>
                  <small>{{ item.id }}<template v-if="item.version"> · v{{ item.version }}</template></small>
                </div>
                <StatusPill
                  :label="templateStatus(item.id).label"
                  :tone="templateStatus(item.id).tone"
                  :dot="byTemplate.has(item.id)"
                />
              </div>
              <label class="switch-field">
                <span>
                  <b>此服务器启用</b>
                  <small>{{ byTemplate.get(item.id)?.enabled ? '命令与渲染可引用此模板' : '关闭时不会在此服务器生效' }}</small>
                </span>
                <input
                  type="checkbox"
                  role="switch"
                  :checked="byTemplate.get(item.id)?.enabled ?? false"
                  :disabled="templateAction.pending.value"
                  @change="toggleTemplate(item.id, $event)"
                >
              </label>
              <div v-if="byTemplate.has(item.id)" class="row-actions">
                <ActionButton size="sm" variant="danger" :busy="templateAction.pending.value" @click="removeTemplateBinding(item.id)">解除绑定</ActionButton>
              </div>
            </article>
          </div>
        </StateBlock>
        <p v-if="templateAction.error.value" class="inline-error" role="alert">{{ templateAction.error.value }}</p>
      </div>
    </section>

    <section class="work-card">
      <header class="card-heading">
        <div>
          <h2>插件</h2>
          <p>插件全局安装，运行与授权按服务器独立配置。未授予的权限不会暴露给脚本。</p>
        </div>
      </header>
      <div class="card-body card-stack">
        <StateBlock
          :loading="plugins.isPending.value"
          :skeleton="true"
          :error="plugins.isError.value ? (plugins.error.value?.message || '读取插件失败') : ''"
          :empty="!plugins.data.value?.length"
          loading-text="读取插件…"
          empty-title="尚无已安装插件"
          empty-description="请先在全局“插件”页面导入插件，再在此处为当前服务器授权与配置。"
          :retrying="plugins.isFetching.value"
          @retry="plugins.refetch()"
        >
          <template #empty-icon>
            <Puzzle :size="24" aria-hidden="true" />
          </template>
          <div class="row-actions"><RouterLink to="/plugins" class="text-link">导入插件与检查依赖</RouterLink></div>
          <div class="server-plugin-split">
            <div class="card-stack">
              <article
                v-for="item in plugins.data.value"
                :key="item.id"
                class="server-plugin-card"
                :class="{ 'is-active': item.id === editingPlugin }"
                :aria-current="item.id === editingPlugin ? 'true' : undefined"
              >
                <div class="server-plugin-head">
                  <div class="resource-item-main">
                    <b>{{ item.name }}</b>
                    <small>{{ item.id }}<template v-if="item.version"> · v{{ item.version }}</template></small>
                  </div>
                  <StatusPill :label="pluginStatus(item).label" :tone="pluginStatus(item).tone" />
                </div>
                <div class="resource-meta-row">
                  <span class="badge-chip">已授权 {{ byPlugin.get(item.id)?.grantedPermissions?.length ?? 0 }} 项权限</span>
                  <span v-if="byPlugin.get(item.id)?.allowedHosts?.length" class="badge-chip">网络 {{ byPlugin.get(item.id)!.allowedHosts!.length }} 个</span>
                  <span v-if="!byPlugin.has(item.id)" class="muted">尚未绑定此服务器</span>
                </div>
                <div v-if="byPlugin.get(item.id)?.status === 'failed'" class="inline-error" role="alert">
                  <span>该插件在此服务器已因连续失败被隔离，授权已撤销：{{ byPlugin.get(item.id)?.error || '原因未知' }}</span>
                  <ActionButton size="sm" :busy="pluginAction.pending.value" @click="operatePlugin(item.id, 'enable')">重新授权启动</ActionButton>
                </div>
                <p v-else-if="byPlugin.get(item.id)?.failures" class="notice-warning">
                  最近失败 {{ byPlugin.get(item.id)!.failures }} 次
                </p>
                <div class="row-actions">
                  <ActionButton
                    size="sm"
                    :variant="editingPlugin === item.id ? 'primary' : 'secondary'"
                    :aria-pressed="editingPlugin === item.id"
                    @click="editingPlugin = editingPlugin === item.id ? '' : item.id"
                  >{{ editingPlugin === item.id ? '正在配置' : '配置授权' }}</ActionButton>
                  <template v-if="byPlugin.has(item.id)">
                    <ActionButton size="sm" :busy="pluginAction.pending.value" @click="operatePlugin(item.id, byPlugin.get(item.id)!.enabled ? 'disable' : 'enable')">
                      {{ byPlugin.get(item.id)!.enabled ? '停用' : '启用' }}
                    </ActionButton>
                    <ActionButton size="sm" :busy="pluginAction.pending.value" @click="operatePlugin(item.id, 'reload')">重载</ActionButton>
                    <ActionButton size="sm" variant="danger" :busy="pluginAction.pending.value" @click="removePlugin(item.id)">解除绑定</ActionButton>
                  </template>
                </div>
              </article>
            </div>

            <section v-if="editingPlugin" class="plugin-grant-editor" aria-label="服务器插件授权配置">
              <header class="resource-detail-header">
                <div class="resource-detail-title">
                  <h3>服务器授权：{{ pluginDetail.data.value?.name ?? editingPlugin }}</h3>
                  <span class="muted mono">{{ editingPlugin }}</span>
                </div>
                <ActionButton size="sm" variant="ghost" @click="editingPlugin = ''">收起</ActionButton>
              </header>
              <StateBlock
                :loading="pluginDetail.isPending.value"
                :error="pluginDetail.isError.value ? (pluginDetail.error.value?.message || '读取插件详情失败') : ''"
                loading-text="读取插件权限声明…"
                :retrying="pluginDetail.isFetching.value"
                @retry="pluginDetail.refetch()"
              >
                <template v-if="pluginDetail.data.value">
                  <div class="card-stack">
                    <div v-if="pluginDependencies.length" class="editor-section"><h4>依赖检查</h4><p v-if="plugins.isError.value" class="inline-error">依赖安装状态读取失败</p><ul v-else><li v-for="dependency in pluginDependencies" :key="dependency.id"><b>{{ dependency.id }}</b> · {{ dependency.required ? '必需' : '可选' }} · {{ plugins.isPending.value ? '检查中' : dependency.installed ? `已安装 v${dependency.installed.version || '未知'}` : '尚未安装' }}<span v-if="dependency.version"> · 要求 {{ dependency.version }}（版本约束由运行时校验）</span> <RouterLink :to="{ path: '/plugins', query: { pluginId: dependency.id } }" class="text-link">{{ dependency.installed ? '查看依赖' : '前往导入' }}</RouterLink></li></ul></div>
                    <b>授予权限</b>
                    <p v-if="!pluginDetail.data.value.permissions.length" class="muted">该插件未声明任何宿主权限。</p>
                    <div v-else class="grant-grid">
                      <label
                        v-for="permission in pluginDetail.data.value.permissions"
                        :key="permission"
                        class="check-card"
                        :class="{ 'is-checked': granted.includes(permission) }"
                      >
                        <input type="checkbox" :checked="granted.includes(permission)" @change="toggleGrant(permission)">
                        <span class="check-card-body">
                          <code>{{ permission }}</code>
                          <span>{{ getPermissionMeta(permission).label }}</span>
                          <small>{{ getPermissionMeta(permission).description }}</small>
                        </span>
                      </label>
                    </div>
                    <p v-if="missingGrants.length" class="notice-warning">尚未授予 {{ missingGrants.length }} 项声明权限，相关功能调用会受限。请按实际需要授权。</p>
                    <p class="muted">未勾选的权限不会暴露给插件；网络访问即使勾选也必须填写白名单。</p>
                  </div>

                  <div class="editor-section">
                    <label>网络白名单（每行一个主机，可选）
                      <textarea v-model="allowedHosts" rows="3" placeholder="example.com"></textarea>
                      <small class="field-hint">插件 HTTP 默认全部拒绝；只放行此处列出的主机。</small>
                    </label>
                    <PluginConfigFields v-model="configText" :schema="pluginDetail.data.value.configSchema" />
                    <label>绑定配置（JSON，可选）
                      <textarea v-model="configText" rows="5" spellcheck="false" class="code-input" placeholder="{}" :aria-invalid="Boolean(configError)"></textarea>
                    </label>
                    <p v-if="configError" class="inline-error" role="alert">{{ configError }}</p>
                    <details v-if="pluginDetail.data.value.configSchema" class="advanced-json">
                      <summary>配置 Schema 参考</summary>
                      <pre class="code-block">{{ JSON.stringify(pluginDetail.data.value.configSchema, null, 2) }}</pre>
                    </details>
                  </div>

                  <div class="row-actions">
                    <ActionButton variant="primary" :busy="pluginAction.pending.value" busy-label="保存中…" @click="savePlugin">保存授权并启用</ActionButton>
                  </div>
                </template>
              </StateBlock>
            </section>
            <div v-else class="sheet empty-state">
              <ShieldCheck :size="24" aria-hidden="true" />
              <b>插件权限与参数</b>
              <p>选择左侧插件以配置此服务器的授权与参数</p>
            </div>
          </div>
        </StateBlock>
        <p v-if="pluginAction.error.value" class="inline-error" role="alert">{{ pluginAction.error.value }}</p>
      </div>
    </section>

    <PluginPages :server-id="serverId" />
  </div>
</template>
