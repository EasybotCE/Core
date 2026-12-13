<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { RouterLink, useRoute } from 'vue-router'
import { Check, Copy, Puzzle, RefreshCw, Search, Upload } from '@lucide/vue'
import { api } from '../../shared/api'
import { confirmAction, useAction } from '../../shared/ui/feedback'
import { absoluteTime } from '../../shared/ui/relativeTime'
import ActionButton from '../../shared/ui/ActionButton.vue'
import FilePicker from '../../shared/ui/FilePicker.vue'
import LogMessage from '../../shared/ui/LogMessage.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import StatusPill from '../../shared/ui/StatusPill.vue'
import { getPermissionMeta, resourceStatusMeta } from './resourceMeta'

type PluginDetailTab = 'permissions' | 'schema' | 'events' | 'logs'

interface PluginEventItem {
  id: string
  event: string
  serverId: string
  priority: number
}

interface PluginLogItem {
  id: string
  level: string
  time: string
  message: string
}

const route = useRoute()
const client = useQueryClient()
const resources = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
const selectedId = shallowRef('')
const searchQuery = ref('')
const activeTab = ref<PluginDetailTab>('permissions')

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
const copyAction = useAction()
const importFile = shallowRef<File | null>(null)
const upgrade = shallowRef(false)
const copiedSchema = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

onBeforeUnmount(() => clearTimeout(copiedTimer))

const allResources = computed(() => resources.data.value ?? [])
const missingRequestedPlugin = computed(() => typeof route.query.pluginId === 'string' && !resources.isPending.value && !resources.isError.value && !allResources.value.some(item => item.id === route.query.pluginId))
const filteredResources = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return allResources.value
  return allResources.value.filter(item =>
    item.name.toLowerCase().includes(query)
    || item.id.toLowerCase().includes(query)
    || (item.author ?? '').toLowerCase().includes(query),
  )
})

watch(
  allResources,
  (list) => {
    if (!list.length) {
      selectedId.value = ''
      return
    }
    if (!selectedId.value || !list.some(item => item.id === selectedId.value)) {
      selectedId.value = list.find(item => item.id === route.query.pluginId)?.id ?? list[0]!.id
    }
  },
  { immediate: true },
)

watch(() => route.query.pluginId, id => { if (typeof id === 'string' && allResources.value.some(item => item.id === id)) selectedId.value = id })

watch(selectedId, () => {
  copiedSchema.value = false
  clearTimeout(copiedTimer)
})

const declaredPermissions = computed(() => detail.data.value?.permissions ?? [])
const configSchema = computed(() => {
  const schema = detail.data.value?.configSchema
  if (schema === undefined || schema === null) return ''
  return JSON.stringify(schema, null, 2)
})

const eventList = computed<PluginEventItem[]>(() =>
  (events.data.value ?? []).map((subscription, index) => ({
    id: String(subscription.id ?? index),
    event: String(subscription.event ?? ''),
    serverId: String(subscription.serverId ?? ''),
    priority: Number(subscription.priority ?? 0),
  })),
)

const logList = computed<PluginLogItem[]>(() =>
  (logs.data.value ?? []).map((entry, index) => ({
    id: String(entry.id ?? index),
    level: String(entry.level ?? 'info'),
    time: String(entry.time ?? ''),
    message: String(entry.message ?? ''),
  })),
)

async function refreshDetail() {
  await Promise.all([
    detail.refetch(),
    logs.refetch(),
    events.refetch(),
    client.invalidateQueries({ queryKey: ['plugins'] }),
  ])
}

async function importPlugin() {
  if (!importFile.value) return
  const result = await importAction.run('导入插件', () => api.importPlugin(importFile.value!, upgrade.value))
  if (result.ok) {
    importFile.value = null
    if (result.value?.id) selectedId.value = result.value.id
    await client.invalidateQueries({ queryKey: ['plugins'] })
    if (selectedId.value) {
      await Promise.all([
        client.invalidateQueries({ queryKey: ['plugin-detail', selectedId.value] }),
        client.invalidateQueries({ queryKey: ['plugin-logs', selectedId.value] }),
        client.invalidateQueries({ queryKey: ['plugin-events', selectedId.value] }),
      ])
    }
  }
}

async function operate(operation: 'enable' | 'disable' | 'reload') {
  const label = operation === 'enable' ? '启用插件' : operation === 'disable' ? '停用插件' : '重载插件'
  const result = await action.run(label, () => api.pluginAction(selectedId.value, operation))
  if (result.ok) await refreshDetail()
}

async function removePlugin() {
  if (!await confirmAction('删除插件', '插件必须先解除所有服务器绑定才能删除。', '删除')) return
  const result = await action.run('删除插件', () => api.deletePlugin(selectedId.value))
  if (result.ok) {
    selectedId.value = ''
    await client.invalidateQueries({ queryKey: ['plugins'] })
  }
}

async function copySchema() {
  if (!configSchema.value) return
  const result = await copyAction.run(
    '复制配置 Schema',
    () => navigator.clipboard.writeText(configSchema.value),
    '配置 Schema 已复制到剪贴板',
  )
  if (result.ok) {
    copiedSchema.value = true
    clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => { copiedSchema.value = false }, 2000)
  }
}
</script>

<template>
  <div class="plugin-manager">
    <p v-if="missingRequestedPlugin" class="notice-warning" role="status">未安装依赖 {{ route.query.pluginId }}，请通过下方入口导入对应插件包。列表中的其他插件不代表此依赖已满足。</p>
    <form class="work-card resource-import" @submit.prevent="importPlugin">
      <div class="resource-import-grid">
        <FilePicker
          v-model="importFile"
          accept=".zip,.js,application/zip,application/javascript"
          label="导入插件（ZIP 或 JS）"
          placeholder="选择插件包（.zip）或单文件脚本（.js）"
          hint="支持拖拽或浏览本地文件；导入前会校验清单、依赖与大小"
          :disabled="importAction.pending.value"
        />
        <div class="row-actions">
          <ActionButton
            type="submit"
            variant="primary"
            :busy="importAction.pending.value"
            busy-label="正在导入…"
            :disabled="!importFile"
          >
            <Upload :size="15" aria-hidden="true" />
            导入插件
          </ActionButton>
        </div>
      </div>

      <label class="switch-field">
        <span>
          <b>作为升级安装（需更高版本，不自动授予新权限）</b>
          <small>升级仅替换插件包与清单内容，新增权限仍需在各服务器工作台逐项授予。</small>
        </span>
        <input v-model="upgrade" type="checkbox" role="switch">
      </label>

      <p class="field-hint">
        导入会校验清单、依赖、路径与文件大小；插件声明权限不等于授权，需在服务器工作台逐项授予。
      </p>
      <p v-if="importAction.error.value" class="inline-error" role="alert">{{ importAction.error.value }}</p>
    </form>

    <StateBlock
      :loading="resources.isPending.value"
      :skeleton="true"
      :error="resources.isError.value ? (resources.error.value?.message || '读取插件列表失败') : ''"
      :empty="!allResources.length"
      :retrying="resources.isFetching.value"
      loading-text="正在读取插件…"
      empty-title="尚无已安装插件"
      empty-description="上方导入插件包或脚本后，即可查看权限声明、配置 Schema、事件订阅与日志。"
      @retry="resources.refetch()"
    >
      <template #empty-icon>
        <Puzzle :size="24" aria-hidden="true" />
      </template>

      <div class="split-layout">
        <aside class="split-sidebar" aria-label="插件列表">
          <div class="search-box">
            <Search :size="15" aria-hidden="true" />
            <input
              v-model="searchQuery"
              type="search"
              placeholder="搜索名称、ID 或作者…"
              aria-label="筛选插件"
            >
          </div>

          <p class="muted" role="status">
            <template v-if="searchQuery.trim()">显示 {{ filteredResources.length }} / {{ allResources.length }} 个插件</template>
            <template v-else>共 {{ allResources.length }} 个已安装插件</template>
          </p>

          <div v-if="!filteredResources.length" class="work-card empty-state">
            <b>没有匹配的插件</b>
            <p>未找到与“{{ searchQuery }}”匹配的插件。</p>
            <ActionButton size="sm" @click="searchQuery = ''">清空搜索</ActionButton>
          </div>

          <div v-else class="resource-list">
            <button
              v-for="resource in filteredResources"
              :key="resource.id"
              type="button"
              class="resource-item"
              :class="{ 'is-active': resource.id === selectedId }"
              :aria-current="resource.id === selectedId ? 'true' : undefined"
              @click="selectedId = resource.id"
            >
              <span class="resource-item-main">
                <b>{{ resource.name }}</b>
                <span class="resource-meta-row">
                  <span v-if="resource.version" class="badge-chip is-mono">v{{ resource.version }}</span>
                  <span class="mono">{{ resource.id }}</span>
                  <span v-if="resource.author">· {{ resource.author }}</span>
                </span>
              </span>
              <StatusPill
                :label="resourceStatusMeta(resource.status, resource.enabled).label"
                :tone="resourceStatusMeta(resource.status, resource.enabled).tone"
              />
            </button>
          </div>
        </aside>

        <div class="split-main">
          <StateBlock
            v-if="selectedId"
            :loading="detail.isPending.value"
            :skeleton="true"
            :error="detail.isError.value ? (detail.error.value?.message || '读取插件详情失败') : ''"
            :retrying="detail.isFetching.value"
            loading-text="正在读取插件详情…"
            @retry="detail.refetch()"
          >
            <section v-if="detail.data.value" class="work-card plugin-detail">
              <header class="card-heading resource-detail-header">
                <div class="resource-detail-title">
                  <h2>
                    <span>{{ detail.data.value.name }}</span>
                    <StatusPill
                      :label="resourceStatusMeta(detail.data.value.status, detail.data.value.enabled).label"
                      :tone="resourceStatusMeta(detail.data.value.status, detail.data.value.enabled).tone"
                    />
                  </h2>
                  <div class="resource-meta-row">
                    <span class="badge-chip is-mono">{{ detail.data.value.id }}</span>
                    <span class="badge-chip is-mono">v{{ detail.data.value.version || '0.0.0' }}</span>
                    <span class="badge-chip is-mono">API v{{ detail.data.value.apiVersion }}</span>
                    <span v-if="detail.data.value.author" class="badge-chip">{{ detail.data.value.author }}</span>
                  </div>
                </div>
                <div class="row-actions">
                  <ActionButton
                    size="sm"
                    variant="ghost"
                    :busy="detail.isFetching.value || logs.isFetching.value || events.isFetching.value"
                    busy-label="刷新中…"
                    @click="refreshDetail"
                  >
                    <RefreshCw :size="14" aria-hidden="true" />
                    刷新
                  </ActionButton>
                  <ActionButton
                    size="sm"
                    :busy="action.pending.value"
                    @click="operate(detail.data.value.enabled ? 'disable' : 'enable')"
                  >
                    {{ detail.data.value.enabled ? '停用' : '启用' }}
                  </ActionButton>
                  <ActionButton size="sm" :busy="action.pending.value" @click="operate('reload')">重载</ActionButton>
                  <ActionButton size="sm" variant="danger" :busy="action.pending.value" @click="removePlugin">
                    删除插件
                  </ActionButton>
                </div>
              </header>

              <div class="card-body card-stack">
                <p v-if="detail.data.value.description" class="muted">{{ detail.data.value.description }}</p>
                <p v-if="detail.data.value.error" class="inline-error" role="alert">
                  最近错误：{{ detail.data.value.error }}
                </p>
                <p v-if="action.error.value" class="inline-error" role="alert">{{ action.error.value }}</p>

                <dl class="fact-grid">
                  <div class="fact-item">
                    <dt>入口文件</dt>
                    <dd><code class="mono">{{ detail.data.value.entry }}</code></dd>
                  </div>
                  <div class="fact-item">
                    <dt>安装目录</dt>
                    <dd><code class="mono">{{ detail.data.value.installDir || '未提供' }}</code></dd>
                  </div>
                  <div class="fact-item">
                    <dt>安装时间</dt>
                    <dd>
                      <time :datetime="detail.data.value.installedAt" :title="absoluteTime(detail.data.value.installedAt)">
                        {{ absoluteTime(detail.data.value.installedAt) }}
                      </time>
                    </dd>
                  </div>
                  <div class="fact-item">
                    <dt>更新时间</dt>
                    <dd>
                      <time :datetime="detail.data.value.updatedAt" :title="absoluteTime(detail.data.value.updatedAt)">
                        {{ absoluteTime(detail.data.value.updatedAt) }}
                      </time>
                    </dd>
                  </div>
                </dl>

                <nav class="detail-tabs" role="tablist" aria-label="插件详情分区">
                  <button
                    type="button"
                    role="tab"
                    :class="{ active: activeTab === 'permissions' }"
                    :aria-selected="activeTab === 'permissions'"
                    @click="activeTab = 'permissions'"
                  >
                    权限与依赖
                  </button>
                  <button
                    type="button"
                    role="tab"
                    :class="{ active: activeTab === 'schema' }"
                    :aria-selected="activeTab === 'schema'"
                    @click="activeTab = 'schema'"
                  >
                    配置 Schema
                  </button>
                  <button
                    type="button"
                    role="tab"
                    :class="{ active: activeTab === 'events' }"
                    :aria-selected="activeTab === 'events'"
                    @click="activeTab = 'events'"
                  >
                    事件订阅
                    <span class="badge-chip is-mono">{{ eventList.length }}</span>
                  </button>
                  <button
                    type="button"
                    role="tab"
                    :class="{ active: activeTab === 'logs' }"
                    :aria-selected="activeTab === 'logs'"
                    @click="activeTab = 'logs'"
                  >
                    最近日志
                    <span class="badge-chip is-mono">{{ logList.length }}</span>
                  </button>
                </nav>

                <div v-if="activeTab === 'permissions'" class="card-stack" role="tabpanel">
                  <template v-if="!declaredPermissions.length">
                    <p class="muted">插件未声明任何宿主权限。</p>
                  </template>
                  <div v-else class="permission-grid">
                    <div v-for="permission in declaredPermissions" :key="permission" class="permission-chip">
                      <code>{{ permission }}</code>
                      <span>{{ getPermissionMeta(permission).label }}</span>
                      <small class="muted">{{ getPermissionMeta(permission).description }}</small>
                    </div>
                  </div>
                  <p class="muted">
                    声明只表示插件需要的能力；每个服务器绑定必须单独授予，未授予的能力不会暴露给脚本。
                  </p>

                  <fieldset v-if="detail.data.value.dependencies?.length" class="editor-section">
                    <legend>前置依赖</legend>
                    <ul class="dependency-list">
                      <li v-for="dependency in detail.data.value.dependencies" :key="dependency.id">
                        <span class="resource-meta-row">
                          <code class="mono">{{ dependency.id }}</code>
                          <span v-if="dependency.version" class="badge-chip is-mono">{{ dependency.version }}</span>
                        </span>
                        <StatusPill
                          :label="resources.isPending.value ? '检查中' : allResources.some(item => item.id === dependency.id) ? '已安装' : dependency.required ? '缺少必需依赖' : '未安装可选依赖'"
                          :tone="allResources.some(item => item.id === dependency.id) ? 'info' : dependency.required ? 'warning' : 'neutral'"
                          :dot="false"
                        /><RouterLink :to="{ path: '/plugins', query: { pluginId: dependency.id } }" class="text-link">查看或导入依赖</RouterLink>
                      </li>
                    </ul>
                  </fieldset>
                </div>

                <div v-else-if="activeTab === 'schema'" class="card-stack" role="tabpanel">
                  <div v-if="!configSchema" class="empty-state">
                    <b>未提供配置 Schema</b>
                    <p>该插件未在清单中声明配置结构。</p>
                  </div>
                  <template v-else>
                    <div class="section-heading">
                      <div>
                        <h3>配置结构定义</h3>
                        <p>每个服务器绑定插件时可按此结构覆盖独立配置。</p>
                      </div>
                      <ActionButton size="sm" :busy="copyAction.pending.value" @click="copySchema">
                        <Check v-if="copiedSchema" :size="14" aria-hidden="true" />
                        <Copy v-else :size="14" aria-hidden="true" />
                        {{ copiedSchema ? '已复制' : '复制 Schema' }}
                      </ActionButton>
                    </div>
                    <pre class="code-block">{{ configSchema }}</pre>
                    <p v-if="copyAction.error.value" class="inline-error" role="alert">{{ copyAction.error.value }}</p>
                  </template>
                </div>

                <div v-else-if="activeTab === 'events'" class="card-stack" role="tabpanel">
                  <StateBlock
                    :loading="events.isPending.value"
                    :error="events.isError.value ? (events.error.value?.message || '读取事件订阅失败') : ''"
                    :empty="!eventList.length"
                    :retrying="events.isFetching.value"
                    loading-text="正在读取订阅…"
                    empty-title="当前没有活动订阅"
                    empty-description="插件停用或未注册事件监听器时为空。"
                    @retry="events.refetch()"
                  >
                    <ul class="dependency-list">
                      <li v-for="subscription in eventList" :key="subscription.id">
                        <span class="resource-meta-row">
                          <code class="mono">{{ subscription.event }}</code>
                          <span v-if="subscription.serverId" class="badge-chip is-mono">
                            服务器 {{ subscription.serverId }}
                          </span>
                          <span v-else class="badge-chip">全局作用域</span>
                        </span>
                        <span class="badge-chip is-mono">优先级 {{ subscription.priority }}</span>
                      </li>
                    </ul>
                  </StateBlock>
                </div>

                <div v-else class="card-stack" role="tabpanel">
                  <StateBlock
                    :loading="logs.isPending.value"
                    :error="logs.isError.value ? (logs.error.value?.message || '读取插件日志失败') : ''"
                    :empty="!logList.length"
                    :retrying="logs.isFetching.value"
                    loading-text="正在读取日志…"
                    empty-title="暂无插件日志"
                    empty-description="暂无该插件的运行日志记录。"
                    @retry="logs.refetch()"
                  >
                    <ul class="log-list">
                      <li v-for="entry in logList" :key="entry.id">
                        <code :class="`level-${entry.level.toLowerCase()}`">{{ entry.level.toUpperCase() }}</code>
                        <time
                          v-if="entry.time"
                          class="muted mono"
                          :datetime="entry.time"
                          :title="absoluteTime(entry.time)"
                        >
                          {{ absoluteTime(entry.time) }}
                        </time>
                        <LogMessage :text="entry.message" />
                      </li>
                    </ul>
                  </StateBlock>
                </div>
              </div>
            </section>
          </StateBlock>
        </div>
      </div>
    </StateBlock>
  </div>
</template>
