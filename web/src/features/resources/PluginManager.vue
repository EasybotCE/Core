<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { api } from '../../shared/api'
import { confirmAction, useAction } from '../../shared/ui/feedback'
import ActionButton from '../../shared/ui/ActionButton.vue'

const client = useQueryClient()
const resources = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
const selectedId = shallowRef('')
const detail = useQuery({
  queryKey: computed(() => ['plugin-detail', selectedId.value]),
  queryFn: () => api.pluginDetail(selectedId.value),
  enabled: computed(() => selectedId.value !== ''),
})
const logs = useQuery({
  queryKey: computed(() => ['plugin-logs', selectedId.value]),
  queryFn: () => api.pluginLogs(selectedId.value),
  enabled: computed(() => selectedId.value !== ''),
})
const events = useQuery({
  queryKey: computed(() => ['plugin-events', selectedId.value]),
  queryFn: () => api.pluginEvents(selectedId.value),
  enabled: computed(() => selectedId.value !== ''),
})

const action = useAction()
const importAction = useAction()
const importFile = shallowRef<File | null>(null)
const upgrade = shallowRef(false)

const declaredPermissions = computed(() => detail.data.value?.permissions ?? [])
const permissionLabels: Record<string, string> = {
  config: '读取/写入自身配置',
  events: '订阅服务器事件',
  http: '发起受限网络请求',
  log: '写入插件日志',
  storage: '读写插件私有存储',
  ui: '注册控制台页面',
  command: '注册聊天命令',
  player: '读取在线玩家与绑定玩家',
  binding: '查询玩家绑定状态',
  query: '只读查询服务器数据',
}
function permissionLabel(permission: string) { return permissionLabels[permission] ?? permission }
const configSchema = computed(() => {
  const schema = detail.data.value?.configSchema
  if (schema === undefined || schema === null) return ''
  return JSON.stringify(schema, null, 2)
})

function onImportFile(event: Event) { importFile.value = (event.target as HTMLInputElement).files?.[0] ?? null }

async function refreshDetail() {
  await Promise.all([detail.refetch(), logs.refetch(), events.refetch(), client.invalidateQueries({ queryKey: ['plugins'] })])
}
async function importPlugin() {
  if (!importFile.value) return
  const result = await importAction.run('导入插件', () => api.importPlugin(importFile.value!, upgrade.value))
  if (result.ok) { importFile.value = null; await client.invalidateQueries({ queryKey: ['plugins'] }) }
}
async function operate(operation: 'enable' | 'disable' | 'reload') {
  const result = await action.run(operation === 'enable' ? '启用插件' : operation === 'disable' ? '停用插件' : '重载插件', () => api.pluginAction(selectedId.value, operation))
  if (result.ok) await refreshDetail()
}
async function removePlugin() {
  if (!await confirmAction('删除插件', '插件必须先解除所有服务器绑定才能删除。', '删除')) return
  const result = await action.run('删除插件', () => api.deletePlugin(selectedId.value))
  if (result.ok) { selectedId.value = ''; await client.invalidateQueries({ queryKey: ['plugins'] }) }
}
</script>

<template>
  <div class="plugin-manager">
    <form class="work-card resource-import" @submit.prevent="importPlugin">
      <label>导入插件（ZIP 或 JS）<input type="file" accept=".zip,.js,application/zip,application/javascript" @change="onImportFile"></label>
      <label class="check-line"><input v-model="upgrade" type="checkbox">作为升级安装（需更高版本，不自动授予新权限）</label>
      <ActionButton type="submit" variant="primary" :busy="importAction.pending.value" :disabled="!importFile">导入插件</ActionButton>
      <small class="muted">导入会校验清单、依赖、路径与文件大小；插件声明权限不等于授权，需在服务器工作台逐项授予。</small>
    </form>
    <p v-if="importAction.error.value" class="inline-error" role="alert">{{ importAction.error.value }}</p>

    <p v-if="resources.isPending.value" class="loading-line">正在读取插件…</p>
    <div v-else-if="resources.isError.value" class="inline-error" role="alert">
      {{ resources.error.value?.message }}
      <ActionButton :busy="resources.isFetching.value" @click="resources.refetch()">重试</ActionButton>
    </div>
    <p v-else-if="!resources.data.value?.length" class="empty-state">尚无已安装插件。</p>
    <div v-else class="data-list">
      <article v-for="resource in resources.data.value" :key="resource.id" class="data-row" :aria-current="resource.id === selectedId ? 'true' : undefined">
        <button type="button" class="row-select" @click="selectedId = resource.id">
          <b>{{ resource.name }}</b>
          <small>{{ resource.id }} · v{{ resource.version }}<template v-if="resource.author"> · {{ resource.author }}</template></small>
        </button>
        <span class="status-pill">{{ resource.status || 'installed' }}</span>
      </article>
    </div>

    <section v-if="detail.data.value" class="work-card plugin-detail">
      <header class="card-heading">
        <div>
          <h2>{{ detail.data.value.name }}</h2>
          <p>{{ detail.data.value.id }} · v{{ detail.data.value.version }} · API {{ detail.data.value.apiVersion }}</p>
        </div>
        <div class="row-actions">
          <ActionButton :busy="action.pending.value" @click="operate(detail.data.value.enabled ? 'disable' : 'enable')">{{ detail.data.value.enabled ? '停用' : '启用' }}</ActionButton>
          <ActionButton :busy="action.pending.value" @click="operate('reload')">重载</ActionButton>
          <ActionButton :busy="action.pending.value" @click="removePlugin">删除插件</ActionButton>
        </div>
      </header>
      <p v-if="detail.data.value.description" class="muted">{{ detail.data.value.description }}</p>
      <p v-if="detail.data.value.error" class="inline-error">最近错误：{{ detail.data.value.error }}</p>

      <div class="form-grid">
        <div><b>入口</b><p class="muted">{{ detail.data.value.entry }}</p></div>
        <div><b>安装目录</b><p class="muted">{{ detail.data.value.installDir || '未提供' }}</p></div>
      </div>

      <fieldset class="editor-section">
        <legend>声明权限</legend>
        <p v-if="!declaredPermissions.length" class="muted">插件未声明任何宿主权限。</p>
        <ul v-else class="permission-list"><li v-for="permission in declaredPermissions" :key="permission"><code>{{ permission }}</code> · {{ permissionLabel(permission) }}</li></ul>
        <p class="muted">声明只表示插件需要的能力；每个服务器绑定必须单独授予，未授予的能力不会暴露给脚本。</p>
      </fieldset>

      <fieldset v-if="detail.data.value.dependencies?.length" class="editor-section">
        <legend>依赖</legend>
        <ul class="permission-list">
          <li v-for="dependency in detail.data.value.dependencies" :key="dependency.id">
            <code>{{ dependency.id }}</code>
            <span v-if="dependency.version"> {{ dependency.version }}</span>
            <span v-if="dependency.required"> · 必需</span><span v-else> · 可选</span>
          </li>
        </ul>
      </fieldset>

      <fieldset v-if="configSchema" class="editor-section">
        <legend>配置 schema</legend>
        <pre class="code-block">{{ configSchema }}</pre>
      </fieldset>

      <fieldset class="editor-section">
        <legend>事件订阅</legend>
        <p v-if="events.isPending.value" class="loading-line">正在读取订阅…</p>
        <p v-else-if="!events.data.value?.length" class="muted">当前没有活动订阅；插件停用或未订阅事件时为空。</p>
        <ul v-else class="permission-list">
          <li v-for="subscription in events.data.value" :key="String(subscription.id)">
            <code>{{ subscription.event }}</code>
            <span v-if="subscription.serverId"> · 服务器 {{ subscription.serverId }}</span>
            <span> · 优先级 {{ subscription.priority }}</span>
          </li>
        </ul>
      </fieldset>

      <fieldset class="editor-section">
        <legend>最近日志</legend>
        <p v-if="logs.isPending.value" class="loading-line">正在读取日志…</p>
        <p v-else-if="!logs.data.value?.length" class="muted">暂无该插件的日志记录。</p>
        <ul v-else class="log-list">
          <li v-for="entry in logs.data.value" :key="String(entry.id)">
            <code>{{ entry.level }}</code>
            <span class="muted"> {{ entry.time }}</span>
            <span> {{ entry.message }}</span>
          </li>
        </ul>
      </fieldset>
      <p v-if="action.error.value" class="inline-error" role="alert">{{ action.error.value }}</p>
    </section>
  </div>
</template>
