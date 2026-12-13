<script setup lang="ts">
import { ref, useId, watch } from 'vue'
import { FileUp, X } from '@lucide/vue'

const props = withDefaults(
  defineProps<{
    modelValue: File | null
    accept?: string
    label?: string
    placeholder?: string
    hint?: string
    disabled?: boolean
  }>(),
  {
    accept: '',
    label: '',
    placeholder: '选择文件或拖拽到此处',
    hint: '',
    disabled: false,
  },
)

const emit = defineEmits<{ 'update:modelValue': [file: File | null] }>()
const inputRef = ref<HTMLInputElement | null>(null)
const dragging = ref(false)
const inputId = useId()

watch(
  () => props.modelValue,
  value => {
    if (!value && inputRef.value) inputRef.value.value = ''
  },
)

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

function onChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0] ?? null
  emit('update:modelValue', file)
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (props.disabled) return
  const file = event.dataTransfer?.files?.[0] ?? null
  if (file) emit('update:modelValue', file)
}

function clear() {
  if (inputRef.value) inputRef.value.value = ''
  emit('update:modelValue', null)
}
</script>

<template>
  <div class="file-picker">
    <label v-if="label" :for="inputId" class="file-picker-label">{{ label }}</label>
    <div
      class="file-drop"
      :class="{ 'is-dragging': dragging, 'is-disabled': disabled }"
      @dragover.prevent="dragging = !disabled"
      @dragleave="dragging = false"
      @drop.prevent="onDrop"
    >
      <input
        :id="inputId"
        ref="inputRef"
        type="file"
        :accept="accept"
        :disabled="disabled"
        @change="onChange"
      >
      <div class="file-drop-info">
        <span class="file-drop-icon" aria-hidden="true"><FileUp :size="17" /></span>
        <div class="file-drop-text">
          <b>{{ modelValue ? modelValue.name : placeholder }}</b>
          <small>{{ modelValue ? formatSize(modelValue.size) : (hint || '点击浏览本地文件') }}</small>
        </div>
      </div>
      <div v-if="modelValue" class="file-drop-actions">
        <button type="button" class="icon-button" aria-label="清除已选文件" @click.stop.prevent="clear">
          <X :size="15" />
        </button>
      </div>
    </div>
  </div>
</template>
