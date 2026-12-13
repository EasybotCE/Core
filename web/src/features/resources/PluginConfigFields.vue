<script setup lang="ts">
import { computed } from 'vue'
import { configFields, configObject, configFieldErrors } from './pluginConfig'
const props = defineProps<{ modelValue: string; schema: unknown }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const fields = computed(() => configFields(props.schema))
const config = computed(() => configObject(props.modelValue))
const errors = computed(() => configFieldErrors(props.modelValue, props.schema))
function setField(key: string, value: unknown) {
  if (!config.value) return
  const next = { ...config.value }
  if (value === undefined) delete next[key]
  else Object.defineProperty(next, key, { value, enumerable: true, writable: true, configurable: true })
  emit('update:modelValue', JSON.stringify(next, null, 2))
}
function setNumber(key: string, value: string) { setField(key, value === '' ? undefined : Number(value)) }
</script>

<template>
  <div v-if="fields.length" class="card-stack">
    <h4>插件参数</h4>
    <p class="muted">按 Schema 编辑基础字段。嵌套数据与其他规则请通过下方 JSON 和插件说明检查，未展示字段会保留。</p>
    <fieldset :disabled="!config" class="field-grid">
      <label v-for="field in fields" :key="field.key">{{ field.title }}{{ field.required ? '（必填）' : '' }}
        <select v-if="field.enum" :value="config?.[field.key] === undefined ? '' : JSON.stringify(config[field.key])" @change="setField(field.key, ($event.target as HTMLSelectElement).value === '' ? undefined : JSON.parse(($event.target as HTMLSelectElement).value))"><option value="">未设置</option><option v-for="(option, index) in field.enum" :key="index" :value="JSON.stringify(option)">{{ String(option) }}</option></select>
        <select v-else-if="field.type === 'boolean'" :value="config?.[field.key] === undefined ? '' : String(config[field.key])" @change="setField(field.key, ($event.target as HTMLSelectElement).value === '' ? undefined : ($event.target as HTMLSelectElement).value === 'true')"><option value="">未设置</option><option value="true">开启</option><option value="false">关闭</option></select>
        <input v-else-if="field.type === 'number' || field.type === 'integer'" :value="config?.[field.key]" type="number" :step="field.type === 'integer' ? 1 : 'any'" :min="field.minimum" :max="field.maximum" @input="setNumber(field.key, ($event.target as HTMLInputElement).value)">
        <input v-else :value="config?.[field.key]" :minlength="field.minLength" :maxlength="field.maxLength" @input="setField(field.key, ($event.target as HTMLInputElement).value)">
        <small v-if="field.description" class="field-hint">{{ field.description }}</small>
      </label>
    </fieldset>
    <ul v-if="errors.length" class="inline-error" role="alert"><li v-for="error in errors" :key="error">{{ error }}</li></ul>
  </div>
</template>
