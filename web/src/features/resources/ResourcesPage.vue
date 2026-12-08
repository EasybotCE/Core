<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useRoute } from 'vue-router'
import ActionButton from '../../shared/ui/ActionButton.vue'
import { api, type ManagedResource } from '../../shared/api'

const route = useRoute()
const kind = computed(() => route.path.startsWith('/plugins') ? 'plugins' : 'templates')
const title = computed(() => kind.value === 'plugins' ? '插件' : '图片模板')
const description = computed(() => kind.value === 'plugins' ? '查看已接入的插件资源；生命周期操作需要插件管理器。' : '查看已接入的图片模板资源；导入、渲染和预览需要模板管理器。')
const queryClient = useQueryClient()
const selectedFile = shallowRef<File | null>(null)
const importError = shallowRef('')
const runtime = useQuery({ queryKey: ['template-runtime'], queryFn: api.templateRuntime, enabled: computed(() => kind.value === 'templates') })
const resources = useQuery({ queryKey: computed(() => [kind.value]), queryFn: () => kind.value === 'plugins' ? api.plugins() : api.templates() })
const action = useMutation({ mutationFn: ({ id, operation }: { id: string; operation: 'enable' | 'disable' | 'reload' }) => api.pluginAction(id, operation), onSuccess: () => queryClient.invalidateQueries({ queryKey: ['plugins'] }) })
function stateLabel(item: ManagedResource) { return item.status || (item.enabled ? 'enabled' : 'installed') }
async function importResource() {
  if (!selectedFile.value) return
  importError.value = ''
  try {
    if (kind.value === 'templates') await api.importTemplate(selectedFile.value)
    else await api.importPlugin(selectedFile.value)
    selectedFile.value = null
    await queryClient.invalidateQueries({ queryKey: [kind.value] })
  } catch (error) { importError.value = error instanceof Error ? error.message : '导入失败' }
}
</script>

<template>
  <section class="page">
    <header class="page-heading">
      <div>
        <span class="eyebrow">{{ kind === 'plugins' ? 'Plugin manager' : 'Template manager' }}</span>
        <h1>{{ title }}</h1>
        <p>{{ description }}</p>
      </div>
    </header>
    <form class="work-card resource-import" @submit.prevent="importResource">
      <label>导入{{ title }}<input type="file" :accept="kind === 'templates' ? '.zip,application/zip' : '.zip,.js,application/javascript'" @change="selectedFile = ($event.target as HTMLInputElement).files?.[0] ?? null"></label>
      <ActionButton type="submit" variant="primary" :disabled="!selectedFile || resources.isFetching.value">导入资源</ActionButton>
      <small class="muted">导入会校验清单、路径、文件大小和资源格式；加密归档暂不支持。</small>
    </form>
    <p v-if="importError" class="inline-error" role="alert">{{ importError }}</p>
    <p v-if="kind === 'templates' && runtime.data.value && !runtime.data.value.available" class="inline-error">Chromium 当前不可用：{{ runtime.data.value.error || '请配置 EASYBOT_CHROMIUM 或安装系统浏览器。' }}。程序仍可启动，但不能伪成功生成图片。</p>
    <div v-if="resources.isPending.value" class="loading-line">正在读取{{ title }}…</div>
    <div v-else-if="resources.isError.value" class="inline-error" role="alert">
      {{ resources.error.value?.message }}
      <ActionButton :busy="resources.isFetching.value" @click="resources.refetch()">重试</ActionButton>
    </div>
    <div v-else-if="!resources.data.value?.length" class="empty-state">
      <b>暂无{{ title }}资源</b>
      <p>管理器未接入时，API 会明确返回不可用，不会把 records 当作真实资源。</p>
    </div>
    <div v-else class="data-list">
      <article v-for="item in resources.data.value" :key="item.id" class="data-row">
        <div>
          <b>{{ item.name }}</b><small>{{ item.id }}<template v-if="item.version"> · v{{ item.version }}</template><template v-if="item.author"> · {{ item.author }}</template></small>
          <p v-if="item.description" class="muted">{{ item.description }}</p>
        </div>
        <div class="row-actions">
          <span class="status-pill">{{ stateLabel(item) }}</span>
          <template v-if="kind === 'plugins'">
            <ActionButton :busy="action.isPending.value" @click="action.mutate({ id: item.id, operation: item.enabled ? 'disable' : 'enable' })">{{ item.enabled ? '停用' : '启用' }}</ActionButton>
            <ActionButton :busy="action.isPending.value" @click="action.mutate({ id: item.id, operation: 'reload' })">重载</ActionButton>
          </template>
        </div>
      </article>
    </div>
    <p v-if="action.error.value" class="inline-error" role="alert">{{ action.error.value.message }}</p>
  </section>
</template>
