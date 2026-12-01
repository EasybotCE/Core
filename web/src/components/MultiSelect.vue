<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { Check, ChevronDown, X } from '@lucide/vue'

// 多选下拉：原生 <select multiple> 在隐藏选项多的场景下不可用，
// 这里用「已选标签 + 可勾选浮层」替代，并统一受控值与撤消入口。
type Option = { value: string; label: string; hint?: string }

const props = withDefaults(defineProps<{
  modelValue: string[]
  options: Option[]
  label?: string
  hint?: string
  placeholder?: string
  disabled?: boolean
  emptyText?: string
}>(), {
  label: '',
  hint: '',
  placeholder: '未选择',
  disabled: false,
  emptyText: '没有可选项',
})

const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

const open = ref(false)
const root = ref<HTMLElement | null>(null)
const selected = computed(() => props.options.filter(option => props.modelValue.includes(option.value)))
const summary = computed(() => {
  if (!selected.value.length) return props.placeholder
  return selected.value.map(option => option.label).join('、')
})

function isOn(value: string) { return props.modelValue.includes(value) }

function toggle(value: string) {
  if (props.disabled) return
  const next = isOn(value) ? props.modelValue.filter(item => item !== value) : [...props.modelValue, value]
  emit('update:modelValue', next)
}

function removeValue(value: string) {
  if (props.disabled) return
  emit('update:modelValue', props.modelValue.filter(item => item !== value))
}

function clearAll() {
  if (props.disabled) return
  emit('update:modelValue', [])
}

// 点击浮层外部或按 Esc 收起，避免浮层长期遮挡后续字段。
function onDocumentPointerDown(event: PointerEvent) {
  if (!open.value) return
  if (root.value && !root.value.contains(event.target as Node)) open.value = false
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') open.value = false
}

watch(open, (value) => {
  if (value) {
    document.addEventListener('pointerdown', onDocumentPointerDown)
    document.addEventListener('keydown', onDocumentKeydown)
  } else {
    document.removeEventListener('pointerdown', onDocumentPointerDown)
    document.removeEventListener('keydown', onDocumentKeydown)
  }
})

watch(() => props.disabled, (value) => { if (value) open.value = false })

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocumentPointerDown)
  document.removeEventListener('keydown', onDocumentKeydown)
})
</script>

<template>
  <div ref="root" class="multi-select" :class="{ 'is-open': open, 'is-disabled': disabled }">
    <div class="multi-select-control">
      <button
        type="button"
        class="multi-select-trigger"
        :disabled="disabled"
        :aria-expanded="open"
        aria-haspopup="listbox"
        @click="open = !open"
      >
        <span class="multi-select-summary" :class="{ 'is-empty': !selected.length }" :title="summary">{{ summary }}</span>
        <ChevronDown :size="14" class="multi-select-chevron" />
      </button>
    </div>

    <div v-if="modelValue.length" class="multi-select-chips">
      <span v-for="option in selected" :key="option.value" class="multi-select-chip">
        <slot name="chip" :option="option">{{ option.label }}</slot>
        <button v-if="!disabled" type="button" :aria-label="`移除 ${option.label}`" @click="removeValue(option.value)"><X :size="11" /></button>
      </span>
      <button v-if="!disabled" type="button" class="multi-select-clear" @click="clearAll">清空</button>
    </div>

    <div v-if="open && !disabled" class="multi-select-panel" role="listbox">
      <p v-if="!options.length" class="multi-select-empty">{{ emptyText }}</p>
      <label v-for="option in options" :key="option.value" class="multi-select-option" :class="{ 'is-on': isOn(option.value) }">
        <input type="checkbox" :checked="isOn(option.value)" @change="toggle(option.value)" />
        <span class="multi-select-option-label">
          <b>{{ option.label }}</b>
          <small v-if="option.hint">{{ option.hint }}</small>
        </span>
        <Check v-if="isOn(option.value)" :size="13" class="multi-select-check" />
      </label>
    </div>

    <p v-if="hint" class="multi-select-hint">{{ hint }}</p>
  </div>
</template>

<style scoped>
.multi-select {
  position: relative;
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 6px;
}

/* 打开时抬升所在层，避免浮层被同一栅格里的后续字段覆盖。 */
.multi-select.is-open { z-index: 20; }

.multi-select-control {
  display: flex;
  min-height: 36px;
  align-items: center;
  border: 1px solid #d5dde0;
  border-radius: 6px;
  background: #fff;
  transition: border-color 0.14s ease, box-shadow 0.14s ease;
}
.multi-select.is-open .multi-select-control {
  border-color: #31705a;
  box-shadow: 0 0 0 3px rgb(49 112 90 / 10%);
}
.multi-select.is-disabled .multi-select-control { background: #f6f8f8; }

.multi-select-trigger {
  display: flex;
  width: 100%;
  min-height: 34px;
  align-items: center;
  gap: 8px;
  padding: 0 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  text-align: left;
  cursor: pointer;
}
.multi-select-trigger:disabled { cursor: not-allowed; }

.multi-select-summary {
  flex: 1;
  overflow: hidden;
  color: #2b3942;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.multi-select-summary.is-empty { color: #9aa7ae; }

.multi-select-chevron {
  flex: none;
  color: #8a969d;
  transition: transform 0.16s ease;
}
.multi-select.is-open .multi-select-chevron { transform: rotate(180deg); }

.multi-select-chips {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.multi-select-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 3px 5px 3px 8px;
  border: 1px solid #cfe2d8;
  border-radius: 999px;
  background: #eef5f1;
  color: #255744;
  font-size: 11px;
  line-height: 1.5;
}
.multi-select-chip > button {
  display: grid;
  width: 15px;
  height: 15px;
  flex: none;
  place-items: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: #5d8171;
  cursor: pointer;
}
.multi-select-chip > button:hover { background: #d5e8dd; color: #255744; }

.multi-select-clear {
  border: 0;
  background: none;
  color: #8a969d;
  font-size: 11px;
  cursor: pointer;
  padding: 2px 4px;
}
.multi-select-clear:hover { color: #a25248; }

.multi-select-panel {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 12;
  display: flex;
  width: 100%;
  min-width: 220px;
  max-height: 260px;
  flex-direction: column;
  gap: 1px;
  overflow-y: auto;
  padding: 5px;
  border: 1px solid #d5dde0;
  border-radius: 6px;
  background: #fff;
  box-shadow: 0 10px 28px rgb(28 38 46 / 14%);
}

.multi-select-option {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 7px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: background 0.12s ease;
}
.multi-select-option:hover { background: #f6f9f7; }
.multi-select-option.is-on { background: #f2f8f5; }

.multi-select-option input {
  width: 14px;
  height: 14px;
  margin: 2px 0 0;
  flex: none;
  accent-color: #31705a;
  cursor: pointer;
}

.multi-select-option-label {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 1px;
}
.multi-select-option-label b {
  overflow: hidden;
  color: #2b3942;
  font-size: 12px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.multi-select-option-label small {
  overflow: hidden;
  color: #9aa7ae;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.multi-select-check { flex: none; margin-top: 2px; color: #31705a; }

.multi-select-empty {
  margin: 0;
  padding: 14px 8px;
  color: #9aa7ae;
  font-size: 12px;
  text-align: center;
}

.multi-select-hint {
  margin: 0;
  color: #7a8591;
  font-size: 11px;
  line-height: 1.5;
}
</style>
