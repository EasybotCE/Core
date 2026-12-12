<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { api } from '../../../shared/api'
import { useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'

const props = defineProps<{ serverId: string }>()
const client = useQueryClient()
const pages = useQuery({
  queryKey: computed(() => ['plugin-pages', props.serverId]),
  queryFn: () => api.pluginPages(props.serverId),
})

const selectedPage = shallowRef('')
const selectedPluginId = computed(() => pages.data.value?.find(page => page.id === selectedPage.value)?.pluginId ?? '')
const pageData = useQuery({
  queryKey: computed(() => ['plugin-page-data', props.serverId, selectedPage.value]),
  queryFn: () => api.pluginPage(selectedPluginId.value, selectedPage.value, props.serverId),
  enabled: computed(() => selectedPage.value !== ''),
})
const action = useAction()
const actionName = shallowRef('')
const formValues = shallowRef<Record<string, unknown>>({})
const result = shallowRef('')
const htmlContent = shallowRef('')

const selectedSchema = computed(() => pageData.data.value?.page?.schema)

const fields = computed(() => schemaFields(selectedSchema.value))

function schemaFields(schema: unknown): { name: string; type: string; label: string; description: string; default?: unknown; options?: string[]; required: boolean }[] {
  if (!schema || typeof schema !== 'object') return []
  const record = schema as Record<string, unknown>
  if (Array.isArray(record.fields)) {
    return record.fields.map(field => {
      const item = field as Record<string, unknown>
      const name = String(item.name ?? item.key ?? '')
      const options = Array.isArray(item.enum) ? item.enum.map(String) : Array.isArray(item.options) ? item.options.map(String) : undefined
      return { name, type: String(item.type ?? 'string'), label: String(item.label ?? item.title ?? name), description: String(item.description ?? ''), default: item.default, options, required: item.required === true }
    })
  }
  const properties = record.properties as Record<string, Record<string, unknown>> | undefined
  if (properties) {
    return Object.entries(properties).map(([name, definition]) => ({
      name,
      type: String(definition.type ?? 'string'),
      label: String(definition.title ?? name),
      description: String(definition.description ?? ''),
      default: definition.default,
      options: Array.isArray(definition.enum) ? definition.enum.map(String) : undefined,
      required: definition.required === true,
    }))
  }
  return []
}

watch(pageData, () => {
  const data = pageData.data.value?.data as Record<string, unknown> | null | undefined
  const schema = selectedSchema.value
  if (schema && typeof schema === 'object' && (schema as Record<string, unknown>).type === 'html') {
    htmlContent.value = typeof data === 'string' ? data : ''
    return
  }
  htmlContent.value = ''
  const next: Record<string, unknown> = {}
  for (const field of fields.value) {
    const value = data?.[field.name] ?? field.default
    if (value !== undefined) next[field.name] = value
  }
  formValues.value = next
})

watch(selectedPage, () => {
  actionName.value = ''
  result.value = ''
  htmlContent.value = ''
  formValues.value = {}
})

function currentValue(name: string, type: string): unknown {
  const value = formValues.value[name]
  if (value === undefined) return type === 'boolean' ? false : ''
  if (type === 'number' || type === 'integer') return value === '' ? null : Number(value)
  return value
}
function setValue(name: string, value: unknown) { formValues.value = { ...formValues.value, [name]: value } }

async function invoke() {
  if (!selectedPage.value || !actionName.value) return
  const page = pageData.data.value?.page
  if (!page) return
  result.value = ''
  const response = await action.run('执行插件动作', async () => api.pluginPageAction(page.pluginId, page.id, actionName.value, props.serverId, formValues.value))
  if (response.ok) {
    result.value = JSON.stringify(response.value?.result ?? response.value ?? '', null, 2)
    await pageData.refetch()
    await client.invalidateQueries({ queryKey: ['plugin-pages', props.serverId] })
  }
}

// Restricted postMessage bridge for HTML plugin pages. The iframe is sandboxed
// without allow-same-origin, so embedded content cannot touch the host document.
function onFrameMessage(event: MessageEvent) {
  if (event.origin !== window.location.origin) return
  const data = event.data as { type?: string; payload?: unknown } | undefined
  if (data && data.type === 'easybot-plugin') {
    result.value = JSON.stringify(data.payload ?? '', null, 2)
  }
}
onMounted(() => window.addEventListener('message', onFrameMessage))
onBeforeUnmount(() => window.removeEventListener('message', onFrameMessage))
</script>

<template>
  <section v-if="pages.isFetching.value" class="loading-line">读取插件页面…</section>
  <section v-else-if="!pages.data.value?.length" class="empty-state">当前服务器没有可用的插件页面。插件需先绑定授权并注册页面。</section>
  <div v-else class="plugin-pages">
    <div class="page-tabs">
      <button v-for="page in pages.data.value" :key="page.pluginId + '/' + page.id" type="button" :aria-current="page.id === selectedPage ? 'true' : undefined" @click="selectedPage = page.id">{{ page.title || page.id }}</button>
    </div>
    <section v-if="pageData.data.value" class="work-card plugin-page-view">
      <header class="card-heading"><div><h2>{{ pageData.data.value.page.title }}</h2><p class="muted">{{ pageData.data.value.page.pluginId }} · 页面 {{ pageData.data.value.page.id }}</p></div></header>
      <iframe v-if="htmlContent" :srcdoc="htmlContent" sandbox="allow-scripts allow-forms" class="plugin-frame" title="插件 HTML 页面"></iframe>
      <template v-else>
        <div v-if="pageData.isFetching.value" class="loading-line">加载页面数据…</div>
        <p v-else-if="pageData.isError.value" class="inline-error">{{ pageData.error.value?.message }}</p>
        <pre v-else-if="pageData.data.value.data && typeof pageData.data.value.data !== 'object'" class="code-block">{{ pageData.data.value.data }}</pre>
        <div v-else-if="pageData.data.value.data && Object.keys(pageData.data.value.data as object).length" class="data-list">
          <article v-for="(value, key) in (pageData.data.value.data as Record<string, unknown>)" :key="key" class="data-row"><div><b>{{ key }}</b><small>{{ typeof value === 'object' ? JSON.stringify(value) : String(value) }}</small></div></article>
        </div>
        <p v-else class="muted">页面未返回数据。</p>
      </template>

      <fieldset v-if="fields.length" class="editor-section">
        <legend>动态表单</legend>
        <div class="form-grid">
          <label v-for="field in fields" :key="field.name">
            {{ field.label }}
            <input v-if="field.type === 'string'" :value="String(currentValue(field.name, field.type) ?? '')" @input="setValue(field.name, ($event.target as HTMLInputElement).value)">
            <select v-else-if="field.type === 'select' && field.options" :value="String(currentValue(field.name, field.type) ?? '')" @change="setValue(field.name, ($event.target as HTMLSelectElement).value)">
              <option v-for="option in field.options" :key="option" :value="option">{{ option }}</option>
            </select>
            <input v-else-if="field.type === 'boolean'" type="checkbox" :checked="Boolean(currentValue(field.name, field.type))" @change="setValue(field.name, ($event.target as HTMLInputElement).checked)">
            <input v-else-if="field.type === 'number' || field.type === 'integer'" type="number" :value="String(currentValue(field.name, field.type) ?? '')" @input="setValue(field.name, ($event.target as HTMLInputElement).value)">
            <input v-else :value="String(currentValue(field.name, field.type) ?? '')" @input="setValue(field.name, ($event.target as HTMLInputElement).value)">
            <small v-if="field.description">{{ field.description }}</small>
          </label>
        </div>
        <label>动作<input v-model="actionName" placeholder="例如 save"></label>
        <div class="row-actions">
          <ActionButton variant="primary" :busy="action.pending.value" :disabled="!actionName" @click="invoke">执行动作</ActionButton>
        </div>
        <pre v-if="result" class="code-block">{{ result }}</pre>
      </fieldset>
      <p v-if="action.error.value" class="inline-error">{{ action.error.value }}</p>
    </section>
  </div>
</template>

<style scoped>
.plugin-pages { margin-top: 18px; }
.page-tabs { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }
.page-tabs button { padding: 6px 12px; border: 1px solid var(--line-strong, #ccc); border-radius: 5px; background: var(--surface-card, #fff); color: inherit; cursor: pointer; }
.page-tabs button[aria-current="true"] { background: var(--accent, #2458a6); color: #fff; border-color: var(--accent, #2458a6); }
.plugin-frame { width: 100%; height: 320px; border: 1px solid var(--line-soft, #ddd); border-radius: 6px; background: #fff; }
.plugin-page-view { margin-top: 14px; }
</style>
