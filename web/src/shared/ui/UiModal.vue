<script setup lang="ts">
import { nextTick, onBeforeUnmount, useId, useTemplateRef, watch } from 'vue'
import { X } from '@lucide/vue'
const props = withDefaults(defineProps<{ open: boolean; title: string; description?: string; busy?: boolean; wide?: boolean }>(), { busy: false, wide: false })
const emit = defineEmits<{ close: [] }>()
const titleId = useId(), descriptionId = useId()
const panel = useTemplateRef<HTMLElement>('panel')
let previousFocus: HTMLElement | null = null
let previousOverflow = ''
let locked = false
function close() { if (!props.busy) emit('close') }
function release() {
  if (!locked) return
  document.body.style.overflow = previousOverflow
  locked = false
  if (previousFocus?.isConnected) previousFocus.focus()
}
watch(() => props.open, async open => {
  if (!open) { release(); return }
  previousFocus = document.activeElement as HTMLElement | null
  previousOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  locked = true
  await nextTick()
  if (!props.open) return
  const first = panel.value?.querySelector<HTMLElement>('input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [data-initial-focus]')
  ;(first ?? panel.value)?.focus()
}, { flush: 'post', immediate: true })
function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); close(); return }
  if (event.key !== 'Tab') return
  const nodes = [...(panel.value?.querySelectorAll<HTMLElement>('button:not([disabled]), a[href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex="0"]') ?? [])].filter(el => el.getClientRects().length > 0)
  const first = nodes[0], last = nodes.at(-1)
  if (!first) { event.preventDefault(); panel.value?.focus(); return }
  if (event.shiftKey && (document.activeElement === first || document.activeElement === panel.value)) { event.preventDefault(); last?.focus() }
  else if (!event.shiftKey && (document.activeElement === last || document.activeElement === panel.value)) { event.preventDefault(); first.focus() }
}
onBeforeUnmount(release)
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" class="modal-backdrop" @click.self="close" @keydown="onKeydown">
        <section ref="panel" class="modal-card" :class="{ 'modal-wide': wide }" role="dialog" aria-modal="true" :aria-labelledby="titleId" :aria-describedby="description ? descriptionId : undefined" tabindex="-1">
          <header class="modal-heading"><div><h2 :id="titleId">{{ title }}</h2><p v-if="description" :id="descriptionId">{{ description }}</p></div><button class="icon-button" type="button" aria-label="关闭弹窗" :disabled="busy" @click="close"><X :size="18" /></button></header>
          <div class="modal-body"><slot /></div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
