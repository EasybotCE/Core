<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, shallowRef, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { LayoutGrid } from '@lucide/vue'
import { api } from '../../../shared/api'
import { useAction } from '../../../shared/ui/feedback'
import ActionButton from '../../../shared/ui/ActionButton.vue'
import StateBlock from '../../../shared/ui/StateBlock.vue'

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
  enabled: computed(() => selectedPage.value !== '' && selectedPluginId.value !== ''),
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

watch(
  () => pages.data.value,
  rows => {
    if (!rows?.length) {
      selectedPage.value = ''
      return
    }
    if (!selectedPage.value || !rows.some(page => page.id === selectedPage.value)) {
      selectedPage.value = rows[0]!.id
    }
  },
  { immediate: true },
)

watch(pageData.data, () => {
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
  <section class="work-card">
    <header class="card-heading">
      <div>
        <h2>插件页面</h2>
        <p>已启用且授予界面权限的服务器插件可在此注册页面与交互表单。</p>
      </div>
    </header>
    <div class="card-body">
      <StateBlock
        :loading="pages.isPending.value"
        :error="pages.isError.value ? (pages.error.value?.message || '读取插件页面失败') : ''"
        :empty="!pages.data.value?.length"
        loading-text="读取插件页面…"
        empty-title="当前服务器没有可用的插件页面"
        empty-description="插件需先绑定授权并注册页面。"
        :retrying="pages.isFetching.value"
        @retry="pages.refetch()"
      >
        <template #empty-icon>
          <LayoutGrid :size="24" aria-hidden="true" />
        </template>
        <div class="plugin-pages">
          <nav class="page-tabs" aria-label="插件页面列表">
            <button
              v-for="page in pages.data.value"
              :key="page.pluginId + '/' + page.id"
              type="button"
              :aria-current="page.id === selectedPage ? 'true' : undefined"
              @click="selectedPage = page.id"
            >{{ page.title || page.id }}</button>
          </nav>
          <div v-if="pageData.isPending.value" class="loading-line" role="status">加载页面数据…</div>
          <div v-else-if="pageData.isError.value" class="inline-error" role="alert">
            <span>{{ pageData.error.value?.message }}</span>
            <ActionButton size="sm" :busy="pageData.isFetching.value" @click="pageData.refetch()">重试</ActionButton>
          </div>
          <div v-else-if="pageData.data.value" class="plugin-page-view card-stack">
            <header class="section-heading">
              <div>
                <h3>{{ pageData.data.value.page.title }}</h3>
                <p>{{ pageData.data.value.page.pluginId }} · 页面 {{ pageData.data.value.page.id }}</p>
              </div>
            </header>
            <iframe v-if="htmlContent" :srcdoc="htmlContent" sandbox="allow-scripts allow-forms" class="plugin-frame" title="插件 HTML 页面"></iframe>
            <template v-else>
              <pre v-if="pageData.data.value.data && typeof pageData.data.value.data !== 'object'" class="code-block">{{ pageData.data.value.data }}</pre>
              <div v-else-if="pageData.data.value.data && Object.keys(pageData.data.value.data as object).length" class="kv-grid">
                <div v-for="(value, key) in (pageData.data.value.data as Record<string, unknown>)" :key="key" class="kv-item">
                  <b>{{ key }}</b>
                  <span>{{ value === null ? '—' : typeof value === 'object' ? JSON.stringify(value) : String(value) }}</span>
                </div>
              </div>
              <p v-else class="muted">页面未返回数据。</p>
            </template>

            <form v-if="fields.length" class="card-form editor-section" @submit.prevent="invoke">
              <h3>动态表单</h3>
              <div class="form-grid">
                <template v-for="field in fields" :key="field.name">
                  <label v-if="field.type === 'boolean'" class="switch-field">
                    <span>
                      <b>{{ field.label }}</b>
                      <small v-if="field.description">{{ field.description }}</small>
                    </span>
                    <input
                      type="checkbox"
                      role="switch"
                      :checked="Boolean(currentValue(field.name, field.type))"
                      @change="setValue(field.name, ($event.target as HTMLInputElement).checked)"
                    >
                  </label>
                  <label v-else>
                    {{ field.label }}
                    <select
                      v-if="field.options?.length && (field.type === 'select' || field.type === 'string')"
                      :value="String(currentValue(field.name, field.type) ?? '')"
                      @change="setValue(field.name, ($event.target as HTMLSelectElement).value)"
                    >
                      <option v-for="option in field.options" :key="option" :value="option">{{ option }}</option>
                    </select>
                    <input
                      v-else-if="field.type === 'number' || field.type === 'integer'"
                      type="number"
                      :value="currentValue(field.name, field.type) === null ? '' : String(currentValue(field.name, field.type) ?? '')"
                      @input="setValue(field.name, ($event.target as HTMLInputElement).value)"
                    >
                    <input
                      v-else
                      :value="String(currentValue(field.name, field.type) ?? '')"
                      @input="setValue(field.name, ($event.target as HTMLInputElement).value)"
                    >
                    <small v-if="field.description" class="field-hint">{{ field.description }}</small>
                  </label>
                </template>
              </div>
              <label>动作<input v-model="actionName" placeholder="例如 save"></label>
              <div class="row-actions">
                <ActionButton type="submit" variant="primary" :busy="action.pending.value" busy-label="执行中…" :disabled="action.pending.value || !actionName">执行动作</ActionButton>
              </div>
            </form>
            <pre v-if="result" class="code-block">{{ result }}</pre>
            <p v-if="action.error.value" class="inline-error" role="alert">{{ action.error.value }}</p>
          </div>
        </div>
      </StateBlock>
    </div>
  </section>
</template>
