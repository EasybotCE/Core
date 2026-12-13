<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { Image, Play, Plus, RefreshCw, Search, Upload } from '@lucide/vue'
import { api } from '../../shared/api'
import { confirmAction, useAction } from '../../shared/ui/feedback'
import { absoluteTime } from '../../shared/ui/relativeTime'
import { resolveStatus, type StatusTone } from '../../shared/ui/status'
import ActionButton from '../../shared/ui/ActionButton.vue'
import FilePicker from '../../shared/ui/FilePicker.vue'
import StateBlock from '../../shared/ui/StateBlock.vue'
import StatusPill from '../../shared/ui/StatusPill.vue'
import TemplateEditor from './TemplateEditor.vue'
import { formatDurationNs, resourceStatusMeta } from './resourceMeta'

type TemplateDetailTab = 'preview' | 'versions'

const client = useQueryClient()
const runtime = useQuery({ queryKey: ['template-runtime'], queryFn: api.templateRuntime })
const resources = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })

const selectedId = shallowRef('')
const searchQuery = ref('')
const activeTab = ref<TemplateDetailTab>('preview')

const detail = useQuery({
  queryKey: computed(() => ['template-detail', selectedId.value]),
  queryFn: () => api.templateDetail(selectedId.value),
  enabled: computed(() => selectedId.value !== ''),
})
const versions = useQuery({
  queryKey: computed(() => ['template-versions', selectedId.value]),
  queryFn: () => api.templateVersions(selectedId.value),
  enabled: computed(() => selectedId.value !== ''),
})

const importAction = useAction()
const workAction = useAction()
const previewAction = useAction()

const importFile = shallowRef<File | null>(null)
const draftFile = shallowRef<File | null>(null)
const selectedItem = shallowRef('')
const selectedServer = shallowRef('')
const previewUrl = shallowRef('')
const renderId = shallowRef('')
const previewNote = shallowRef('')
const editing = ref(false)

const allResources = computed(() => resources.data.value ?? [])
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
      selectedId.value = list[0]!.id
    }
  },
  { immediate: true },
)

const items = computed(() => detail.data.value?.items ?? [])
const currentItem = computed(() => items.value.find(item => item.key === selectedItem.value))
const versionList = computed(() => versions.data.value ?? [])

const job = useQuery({
  queryKey: computed(() => ['render-job', renderId.value]),
  queryFn: () => api.renderJob(renderId.value),
  enabled: computed(() => renderId.value !== ''),
})

function clearPreview() {
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = ''
  }
  renderId.value = ''
  previewNote.value = ''
}

watch(selectedId, () => {
  selectedItem.value = ''
  selectedServer.value = ''
  draftFile.value = null
  clearPreview()
})

watch(
  items,
  (list) => {
    if (!list.length) {
      selectedItem.value = ''
      return
    }
    if (!selectedItem.value || !list.some(item => item.key === selectedItem.value)) {
      selectedItem.value = list[0]!.key
    }
  },
  { immediate: true },
)

watch(selectedItem, clearPreview)
onBeforeUnmount(clearPreview)

function renderJobStatusMeta(status: string): { label: string; tone: StatusTone } {
  if (status === 'completed' || status === 'ready') return { label: '渲染完成', tone: 'online' }
  if (status === 'running') return { label: '渲染中', tone: 'warning' }
  if (status === 'failed' || status === 'error') return { label: '渲染失败', tone: 'danger' }
  return resolveStatus(status)
}

async function refreshDetail() {
  await Promise.all([
    detail.refetch(),
    versions.refetch(),
    client.invalidateQueries({ queryKey: ['templates'] }),
  ])
}

async function onEditorSaved(templateId?: string) {
  editing.value = false
  if (templateId) selectedId.value = templateId
  await client.invalidateQueries({ queryKey: ['templates'] })
  if (templateId) {
    await Promise.all([
      client.invalidateQueries({ queryKey: ['template-detail', templateId] }),
      client.invalidateQueries({ queryKey: ['template-versions', templateId] }),
    ])
  }
}

async function importTemplate() {
  if (!importFile.value) return
  const result = await importAction.run('导入模板', () => api.importTemplate(importFile.value!))
  if (result.ok) {
    importFile.value = null
    if (result.value?.id) selectedId.value = result.value.id
    await client.invalidateQueries({ queryKey: ['templates'] })
    if (selectedId.value) await refreshDetail()
  }
}

async function saveDraft() {
  if (!draftFile.value || !selectedId.value) return
  const result = await workAction.run('保存草稿', () => api.saveTemplateDraft(selectedId.value, draftFile.value!))
  if (result.ok) {
    draftFile.value = null
    await refreshDetail()
  }
}

async function publishDraft() {
  const result = await workAction.run('发布草稿', () => api.publishTemplateDraft(selectedId.value))
  if (result.ok) await refreshDetail()
}

async function discardDraft() {
  if (!await confirmAction('丢弃草稿', '草稿内容将被删除，当前已发布版本不受影响。', '丢弃')) return
  const result = await workAction.run('丢弃草稿', () => api.discardTemplateDraft(selectedId.value))
  if (result.ok) await refreshDetail()
}

async function rollback(version: string) {
  if (!await confirmAction('回滚版本', `将当前版本归档并恢复 v${version}。`, '回滚')) return
  const result = await workAction.run('回滚模板', () => api.rollbackTemplate(selectedId.value, version))
  if (result.ok) await refreshDetail()
}

async function reloadTemplate() {
  const result = await workAction.run('重载模板', () => api.reloadTemplate(selectedId.value))
  if (result.ok) await refreshDetail()
}

async function removeTemplate() {
  if (!await confirmAction('删除模板', '模板文件、草稿与历史版本将被删除，服务器绑定同时移除。', '删除')) return
  const result = await workAction.run('删除模板', () => api.deleteTemplate(selectedId.value))
  if (result.ok) {
    selectedId.value = ''
    await client.invalidateQueries({ queryKey: ['templates'] })
  }
}

async function preview() {
  const template = detail.data.value
  const item = currentItem.value
  if (!template || !item) return
  clearPreview()
  const result = await previewAction.run('渲染预览', async () => {
    const context: Record<string, unknown> = {}
    if (selectedServer.value) context.serverId = selectedServer.value
    if (!context.serverId && !item.no_server) {
      throw new Error('该子模板需要服务器上下文，请选择已启用该模板的服务器')
    }
    return api.previewTemplateBlob(template.id, item.key, context)
  })
  if (result.ok) {
    previewUrl.value = URL.createObjectURL(result.value.blob)
    renderId.value = result.value.renderId
    previewNote.value = result.value.renderId ? `渲染任务 ${result.value.renderId}` : ''
  }
}
</script>

<template>
  <div class="template-manager">
    <div v-if="runtime.data.value && !runtime.data.value.available" class="notice-warning inline-error" role="status">
      <span>
        <strong>Chromium 当前不可用：</strong>
        {{ runtime.data.value.error || '请配置 EASYBOT_CHROMIUM 或安装系统浏览器。' }}。程序仍可启动，但不能伪成功生成图片；模板导入、编辑与版本管理仍可正常操作。
      </span>
      <ActionButton size="sm" :busy="runtime.isFetching.value" busy-label="检测中…" @click="runtime.refetch()">
        <RefreshCw :size="13" aria-hidden="true" />
        重新检测
      </ActionButton>
    </div>

    <TemplateEditor v-if="editing" @saved="onEditorSaved" @cancel="editing = false" />

    <template v-else>
      <form class="work-card resource-import" @submit.prevent="importTemplate">
        <div class="resource-import-grid">
          <FilePicker
            v-model="importFile"
            accept=".zip,application/zip"
            label="导入模板 ZIP"
            placeholder="选择模板压缩包（.zip）"
            hint="支持拖拽或浏览本地文件；导入前会校验清单、路径与资源限制"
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
              导入模板
            </ActionButton>
            <ActionButton @click="editing = true">
              <Plus :size="15" aria-hidden="true" />
              可视化新建
            </ActionButton>
          </div>
        </div>
        <p class="field-hint">导入会校验清单、路径、字体/图片格式与大小；加密归档暂不支持。</p>
        <p v-if="importAction.error.value" class="inline-error" role="alert">{{ importAction.error.value }}</p>
      </form>

      <StateBlock
        :loading="resources.isPending.value"
        :skeleton="true"
        :error="resources.isError.value ? (resources.error.value?.message || '读取模板列表失败') : ''"
        :empty="!allResources.length"
        :retrying="resources.isFetching.value"
        loading-text="正在读取模板…"
        empty-title="尚无已安装模板"
        empty-description="上方导入模板 ZIP 或使用可视化编辑器新建模板后，即可在此预览与管理版本。"
        @retry="resources.refetch()"
      >
        <template #empty-icon>
          <Image :size="24" aria-hidden="true" />
        </template>

        <div class="split-layout">
          <aside class="split-sidebar" aria-label="模板列表">
            <div class="search-box">
              <Search :size="15" aria-hidden="true" />
              <input
                v-model="searchQuery"
                type="search"
                placeholder="搜索名称、ID 或作者…"
                aria-label="筛选模板"
              >
            </div>

            <p class="muted" role="status">
              <template v-if="searchQuery.trim()">显示 {{ filteredResources.length }} / {{ allResources.length }} 个模板</template>
              <template v-else>共 {{ allResources.length }} 个已安装模板</template>
            </p>

            <div v-if="!filteredResources.length" class="work-card empty-state">
              <b>没有匹配的模板</b>
              <p>未找到与“{{ searchQuery }}”匹配的模板。</p>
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
              :error="detail.isError.value ? (detail.error.value?.message || '读取模板详情失败') : ''"
              :retrying="detail.isFetching.value"
              loading-text="正在读取模板详情…"
              @retry="detail.refetch()"
            >
              <section v-if="detail.data.value" class="work-card template-detail">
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
                      <span v-if="detail.data.value.author" class="badge-chip">{{ detail.data.value.author }}</span>
                      <span class="badge-chip is-mono">{{ items.length }} 个子模板</span>
                    </div>
                  </div>
                  <div class="row-actions">
                    <ActionButton
                      size="sm"
                      variant="ghost"
                      :busy="detail.isFetching.value || versions.isFetching.value"
                      busy-label="刷新中…"
                      @click="refreshDetail"
                    >
                      <RefreshCw :size="14" aria-hidden="true" />
                      刷新
                    </ActionButton>
                    <ActionButton size="sm" :busy="workAction.pending.value" @click="reloadTemplate">重载</ActionButton>
                    <ActionButton size="sm" variant="danger" :busy="workAction.pending.value" @click="removeTemplate">
                      删除模板
                    </ActionButton>
                  </div>
                </header>

                <div class="card-body card-stack">
                  <p v-if="detail.data.value.description" class="muted">{{ detail.data.value.description }}</p>

                  <p v-if="detail.data.value.draft" class="notice" role="status">
                    存在未发布草稿：v{{ detail.data.value.draft.manifest.version }}（更新于
                    <time
                      :datetime="detail.data.value.draft.updatedAt"
                      :title="absoluteTime(detail.data.value.draft.updatedAt)"
                    >{{ absoluteTime(detail.data.value.draft.updatedAt) }}</time>）
                  </p>

                  <p v-if="workAction.error.value" class="inline-error" role="alert">{{ workAction.error.value }}</p>

                  <nav class="detail-tabs" role="tablist" aria-label="模板管理分区">
                    <button
                      type="button"
                      role="tab"
                      :class="{ active: activeTab === 'preview' }"
                      :aria-selected="activeTab === 'preview'"
                      @click="activeTab = 'preview'"
                    >
                      子模板与预览
                      <span class="badge-chip is-mono">{{ items.length }}</span>
                    </button>
                    <button
                      type="button"
                      role="tab"
                      :class="{ active: activeTab === 'versions' }"
                      :aria-selected="activeTab === 'versions'"
                      @click="activeTab = 'versions'"
                    >
                      草稿与版本
                      <span v-if="detail.data.value.draft" class="badge-chip">有草稿</span>
                      <span v-else class="badge-chip is-mono">{{ versionList.length }}</span>
                    </button>
                  </nav>

                  <div v-if="activeTab === 'preview'" class="card-stack" role="tabpanel">
                    <div v-if="!items.length" class="empty-state">
                      <b>模板未定义子模板项</b>
                      <p>请检查模板清单 items 字段或重新导入模板。</p>
                    </div>
                    <template v-else>
                      <div class="form-grid">
                        <label>子模板
                          <select v-model="selectedItem">
                            <option v-for="item in items" :key="item.key" :value="item.key">
                              {{ item.name }} · {{ item.key }}<template v-if="item.no_server"> · 无需服务器</template>
                            </option>
                          </select>
                        </label>
                        <label>服务器（可选）
                          <select v-model="selectedServer">
                            <option value="">不指定</option>
                            <option v-for="server in servers.data.value ?? []" :key="server.id" :value="server.id">
                              {{ server.name }}
                            </option>
                          </select>
                        </label>
                      </div>

                      <div class="row-actions">
                        <ActionButton
                          variant="primary"
                          :busy="previewAction.pending.value"
                          busy-label="正在渲染…"
                          :disabled="!selectedItem"
                          @click="preview"
                        >
                          <Play :size="14" aria-hidden="true" />
                          渲染预览
                        </ActionButton>
                        <span v-if="currentItem" class="badge-chip is-mono">
                          {{ currentItem.width || 0 }} × {{ currentItem.height || 0 }} px
                        </span>
                        <span v-if="currentItem?.no_server" class="badge-chip">支持无服务器预览</span>
                        <span v-else-if="currentItem" class="badge-chip">需要服务器上下文</span>
                      </div>

                      <p v-if="previewAction.error.value" class="inline-error" role="alert">
                        {{ previewAction.error.value }}
                      </p>

                      <div v-if="previewUrl" class="preview-stage">
                        <figure class="preview-figure">
                          <img :src="previewUrl" alt="模板渲染预览" class="preview-image">
                        </figure>
                      </div>

                      <div v-if="job.data.value || previewNote" class="diagnostic-box">
                        <div class="resource-detail-header">
                          <div class="resource-meta-row">
                            <b>渲染任务</b>
                            <span v-if="job.data.value?.id || renderId" class="badge-chip is-mono">
                              {{ job.data.value?.id || renderId }}
                            </span>
                            <StatusPill
                              v-if="job.data.value"
                              :label="renderJobStatusMeta(job.data.value.status).label"
                              :tone="renderJobStatusMeta(job.data.value.status).tone"
                            />
                          </div>
                          <div v-if="job.data.value" class="resource-meta-row">
                            <span class="badge-chip is-mono">耗时 {{ formatDurationNs(job.data.value.duration) }}</span>
                            <span class="badge-chip is-mono">
                              {{ job.data.value.width }} × {{ job.data.value.height }} px
                            </span>
                          </div>
                        </div>

                        <p v-if="job.isPending.value && renderId" class="muted">正在读取渲染诊断信息…</p>
                        <p v-if="job.data.value?.error" class="inline-error" role="alert">{{ job.data.value.error }}</p>

                        <details v-if="job.data.value?.failedRequests?.length" open>
                          <summary>被阻止的请求（{{ job.data.value.failedRequests.length }}）</summary>
                          <ul>
                            <li v-for="request in job.data.value.failedRequests" :key="request">{{ request }}</li>
                          </ul>
                        </details>

                        <details v-if="job.data.value?.logs?.length">
                          <summary>浏览器日志（{{ job.data.value.logs.length }}）</summary>
                          <ul>
                            <li v-for="(line, index) in job.data.value.logs" :key="index">{{ line }}</li>
                          </ul>
                        </details>
                      </div>
                    </template>
                  </div>

                  <div v-else class="card-stack" role="tabpanel">
                    <fieldset class="editor-section">
                      <legend>草稿管理</legend>
                      <FilePicker
                        v-model="draftFile"
                        accept=".zip,application/zip"
                        label="上传草稿模板包（.zip）"
                        placeholder="选择新的模板 ZIP 上传为草稿"
                        hint="草稿不会影响当前已发布版本；确认预览无误后再发布"
                        :disabled="workAction.pending.value"
                      />
                      <div class="row-actions">
                        <ActionButton
                          variant="primary"
                          :busy="workAction.pending.value"
                          :disabled="!draftFile"
                          @click="saveDraft"
                        >
                          保存草稿
                        </ActionButton>
                        <ActionButton
                          :busy="workAction.pending.value"
                          :disabled="!detail.data.value.draft"
                          @click="publishDraft"
                        >
                          发布草稿
                        </ActionButton>
                        <ActionButton
                          variant="danger"
                          :busy="workAction.pending.value"
                          :disabled="!detail.data.value.draft"
                          @click="discardDraft"
                        >
                          丢弃草稿
                        </ActionButton>
                      </div>
                    </fieldset>

                    <fieldset class="editor-section">
                      <legend>历史版本</legend>
                      <StateBlock
                        :loading="versions.isPending.value"
                        :error="versions.isError.value ? (versions.error.value?.message || '读取版本记录失败') : ''"
                        :empty="!versionList.length"
                        :retrying="versions.isFetching.value"
                        loading-text="正在读取历史版本…"
                        empty-title="暂无历史版本"
                        empty-description="更新模板或发布草稿后，被替换的版本会归档保留以便回滚。"
                        @retry="versions.refetch()"
                      >
                        <ul class="version-list">
                          <li v-for="version in versionList" :key="version.version">
                            <span class="resource-meta-row">
                              <span class="badge-chip is-mono">v{{ version.version }}</span>
                              <time :datetime="version.archivedAt" :title="absoluteTime(version.archivedAt)">
                                归档于 {{ absoluteTime(version.archivedAt) }}
                              </time>
                            </span>
                            <ActionButton
                              size="sm"
                              :busy="workAction.pending.value"
                              @click="rollback(version.version)"
                            >
                              回滚到此版本
                            </ActionButton>
                          </li>
                        </ul>
                      </StateBlock>
                    </fieldset>
                  </div>
                </div>
              </section>
            </StateBlock>
          </div>
        </div>
      </StateBlock>
    </template>
  </div>
</template>
