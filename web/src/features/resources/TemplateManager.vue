<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { api } from '../../shared/api'
import { confirmAction, useAction } from '../../shared/ui/feedback'
import ActionButton from '../../shared/ui/ActionButton.vue'
import TemplateEditor from './TemplateEditor.vue'

const client = useQueryClient()
const runtime = useQuery({ queryKey: ['template-runtime'], queryFn: api.templateRuntime })
const resources = useQuery({ queryKey: ['templates'], queryFn: api.templates })
const servers = useQuery({ queryKey: ['servers'], queryFn: api.servers })

const selectedId = shallowRef('')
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

const items = computed(() => detail.data.value?.items ?? [])
const currentItem = computed(() => items.value.find(item => item.key === selectedItem.value))
const job = useQuery({
  queryKey: computed(() => ['render-job', renderId.value]),
  queryFn: () => api.renderJob(renderId.value),
  enabled: computed(() => renderId.value !== ''),
})

function clearPreview() {
  if (previewUrl.value) { URL.revokeObjectURL(previewUrl.value); previewUrl.value = '' }
  renderId.value = ''
  previewNote.value = ''
}
watch(selectedId, () => { selectedItem.value = ''; selectedServer.value = ''; clearPreview() })
watch(detail, () => { if (!selectedItem.value && items.value.length > 0) selectedItem.value = items.value[0]!.key })
watch(selectedItem, clearPreview)
onBeforeUnmount(clearPreview)

function onImportFile(event: Event) { importFile.value = (event.target as HTMLInputElement).files?.[0] ?? null }
function onDraftFile(event: Event) { draftFile.value = (event.target as HTMLInputElement).files?.[0] ?? null }

async function refreshDetail() {
  await Promise.all([detail.refetch(), versions.refetch(), client.invalidateQueries({ queryKey: ['templates'] })])
}
async function importTemplate() {
  if (!importFile.value) return
  const result = await importAction.run('导入模板', () => api.importTemplate(importFile.value!))
  if (result.ok) { importFile.value = null; await client.invalidateQueries({ queryKey: ['templates'] }) }
}
async function saveDraft() {
  if (!draftFile.value || !selectedId.value) return
  const result = await workAction.run('保存草稿', () => api.saveTemplateDraft(selectedId.value, draftFile.value!))
  if (result.ok) { draftFile.value = null; await refreshDetail() }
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
  if (result.ok) { selectedId.value = ''; await client.invalidateQueries({ queryKey: ['templates'] }) }
}
async function preview() {
  const template = detail.data.value
  const item = currentItem.value
  if (!template || !item) return
  clearPreview()
  const result = await previewAction.run('渲染预览', async () => {
    const context: Record<string, unknown> = {}
    if (selectedServer.value) context.serverId = selectedServer.value
    if (!context.serverId && !item.no_server) throw new Error('该子模板需要服务器上下文，请选择已启用该模板的服务器')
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
    <TemplateEditor v-if="editing" @saved="editing = false" />

    <p v-if="runtime.data.value && !runtime.data.value.available" class="inline-error" role="status">
      Chromium 当前不可用：{{ runtime.data.value.error || '请配置 EASYBOT_CHROMIUM 或安装系统浏览器。' }}。程序仍可启动，但不能伪成功生成图片。
    </p>

    <form v-else class="work-card resource-import" @submit.prevent="importTemplate">
      <label>导入模板 ZIP<input type="file" accept=".zip,application/zip" @change="onImportFile"></label>
      <ActionButton type="submit" variant="primary" :busy="importAction.pending.value" :disabled="!importFile">导入模板</ActionButton>
      <ActionButton @click="editing = true">可视化新建</ActionButton>
      <small class="muted">导入会校验清单、路径、字体/图片格式与大小；加密归档暂不支持。</small>
    </form>
    <p v-if="importAction.error.value" class="inline-error" role="alert">{{ importAction.error.value }}</p>

    <p v-if="resources.isPending.value" class="loading-line">正在读取模板…</p>
    <div v-else-if="resources.isError.value" class="inline-error" role="alert">
      {{ resources.error.value?.message }}
      <ActionButton :busy="resources.isFetching.value" @click="resources.refetch()">重试</ActionButton>
    </div>
    <p v-else-if="!resources.data.value?.length" class="empty-state">尚无已安装模板。</p>
    <div v-else class="data-list">
      <article v-for="resource in resources.data.value" :key="resource.id" class="data-row" :aria-current="resource.id === selectedId ? 'true' : undefined">
        <button type="button" class="row-select" @click="selectedId = resource.id">
          <b>{{ resource.name }}</b>
          <small>{{ resource.id }} · v{{ resource.version }}</small>
        </button>
        <span class="status-pill">{{ resource.status || 'installed' }}</span>
      </article>
    </div>

    <section v-if="detail.data.value" class="work-card template-detail">
      <header class="card-heading">
        <div>
          <h2>{{ detail.data.value.name }}</h2>
          <p>{{ detail.data.value.id }} · v{{ detail.data.value.version }}<template v-if="detail.data.value.author"> · {{ detail.data.value.author }}</template></p>
        </div>
        <div class="row-actions">
          <ActionButton :busy="workAction.pending.value" @click="reloadTemplate">重载</ActionButton>
          <ActionButton :busy="workAction.pending.value" @click="removeTemplate">删除模板</ActionButton>
        </div>
      </header>
      <p v-if="detail.data.value.description" class="muted">{{ detail.data.value.description }}</p>
      <p v-if="detail.data.value.draft" class="notice-line">存在草稿：v{{ detail.data.value.draft.manifest.version }}（{{ detail.data.value.draft.updatedAt }}）</p>

      <fieldset class="editor-section">
        <legend>预览</legend>
        <div class="form-grid">
          <label>子模板
            <select v-model="selectedItem">
              <option v-for="item in items" :key="item.key" :value="item.key">{{ item.name }} · {{ item.key }}<template v-if="item.no_server"> · 无需服务器</template></option>
            </select>
          </label>
          <label>服务器（可选）
            <select v-model="selectedServer">
              <option value="">不指定</option>
              <option v-for="server in servers.data.value ?? []" :key="server.id" :value="server.id">{{ server.name }}</option>
            </select>
          </label>
        </div>
        <div class="row-actions">
          <ActionButton variant="primary" :busy="previewAction.pending.value" :disabled="!selectedItem" @click="preview">渲染预览</ActionButton>
          <small v-if="currentItem" class="muted">{{ currentItem.width || 0 }}×{{ currentItem.height || 0 }} 像素</small>
        </div>
        <p v-if="previewAction.error.value" class="inline-error" role="alert">{{ previewAction.error.value }}</p>
        <p v-if="previewNote" class="muted">{{ previewNote }}</p>
        <figure v-if="previewUrl" class="preview-figure">
          <img :src="previewUrl" alt="模板渲染预览" class="preview-image">
        </figure>
        <div v-if="job.data.value" class="diagnostic-box">
          <p><b>渲染任务</b> {{ job.data.value.id }}</p>
          <p class="muted">状态 {{ job.data.value.status }} · 耗时 {{ job.data.value.duration }} ns · {{ job.data.value.width }}×{{ job.data.value.height }}</p>
          <p v-if="job.data.value.error" class="inline-error">{{ job.data.value.error }}</p>
          <details v-if="job.data.value.failedRequests?.length" open>
            <summary>被阻止的请求（{{ job.data.value.failedRequests.length }}）</summary>
            <ul><li v-for="request in job.data.value.failedRequests" :key="request">{{ request }}</li></ul>
          </details>
          <details v-if="job.data.value.logs?.length">
            <summary>浏览器日志（{{ job.data.value.logs.length }}）</summary>
            <ul><li v-for="(line, index) in job.data.value.logs" :key="index">{{ line }}</li></ul>
          </details>
        </div>
      </fieldset>

      <fieldset class="editor-section">
        <legend>草稿与版本</legend>
        <div class="row-actions">
          <input type="file" accept=".zip,application/zip" @change="onDraftFile">
          <ActionButton :busy="workAction.pending.value" :disabled="!draftFile" @click="saveDraft">保存草稿</ActionButton>
          <ActionButton :busy="workAction.pending.value" :disabled="!detail.data.value.draft" @click="publishDraft">发布草稿</ActionButton>
          <ActionButton :busy="workAction.pending.value" :disabled="!detail.data.value.draft" @click="discardDraft">丢弃草稿</ActionButton>
        </div>
        <p v-if="versions.isPending.value" class="loading-line">正在读取版本…</p>
        <p v-else-if="versions.isError.value" class="inline-error">{{ versions.error.value?.message }}</p>
        <p v-else-if="!versions.data.value?.length" class="muted">暂无历史版本。更新模板后，被替换的版本会保留以便回滚。</p>
        <ul v-else class="version-list">
          <li v-for="version in versions.data.value" :key="version.version">
            <span>v{{ version.version }} · {{ version.archivedAt }}</span>
            <ActionButton :busy="workAction.pending.value" @click="rollback(version.version)">回滚到此版本</ActionButton>
          </li>
        </ul>
      </fieldset>
      <p v-if="workAction.error.value" class="inline-error" role="alert">{{ workAction.error.value }}</p>
    </section>
  </div>
</template>
