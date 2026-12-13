<script setup lang="ts">
import { computed, nextTick, shallowRef, useId, useTemplateRef } from 'vue'
import { previewReply, replyVariables } from '../commandPresentation'
const props = defineProps<{ modelValue: string; label: string; required?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const input = useTemplateRef<HTMLTextAreaElement>('input')
const id = useId(), search = shallowRef(''), showPreview = shallowRef(false)
const variables = computed(() => replyVariables.filter(item => `${item.label}${item.value}`.toLowerCase().includes(search.value.toLowerCase())))
const bytes = computed(() => new TextEncoder().encode(props.modelValue).length)
const preview = computed(() => previewReply(props.modelValue))
async function insert(event: Event) {
  const select = event.target as HTMLSelectElement
  if (!select.value) return
  const start = input.value?.selectionStart ?? props.modelValue.length
  const end = input.value?.selectionEnd ?? start
  const token = select.value
  emit('update:modelValue', props.modelValue.slice(0, start) + token + props.modelValue.slice(end))
  select.value = ''
  await nextTick()
  input.value?.focus()
  input.value?.setSelectionRange(start + token.length, start + token.length)
}
</script>

<template>
  <div class="reply-editor">
    <label :for="id">{{ label }}</label>
    <textarea :id="id" ref="input" :value="modelValue" :required="required" rows="5" :aria-invalid="bytes > 4000" @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"></textarea>
    <div class="reply-variable-bar">
      <input v-model="search" type="search" aria-label="搜索回复变量" placeholder="搜索变量">
      <select aria-label="插入回复变量" @change="insert"><option value="">在光标处插入变量</option><option v-for="item in variables" :key="item.value" :value="item.value">{{ item.label }} {{ item.value }}</option></select>
      <button type="button" class="text-link" :aria-expanded="showPreview" @click="showPreview = !showPreview">{{ showPreview ? '收起示例' : '示例预览' }}</button>
    </div>
    <small :class="bytes > 4000 ? 'inline-error' : 'muted'">{{ bytes }} / 4000 字节</small>
    <div v-if="showPreview" class="reply-sample"><small class="muted">使用示例名称与一个示例参数，实际结果请通过命令模拟验证。</small><pre>{{ preview || '尚未填写回复内容' }}</pre></div>
  </div>
</template>

<style scoped>
.reply-editor { display: grid; gap: 8px; }
.reply-variable-bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.reply-variable-bar input, .reply-variable-bar select { flex: 1; min-width: 140px; }
.reply-sample { padding: 12px; background: var(--surface-raised); border-radius: var(--radius-control); }
.reply-sample pre { white-space: pre-wrap; overflow-wrap: anywhere; margin: 8px 0 0; }
</style>
