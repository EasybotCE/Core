<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'

withDefaults(
  defineProps<{
    busy?: boolean
    busyLabel?: string
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost'
    size?: 'sm' | 'md'
    type?: 'button' | 'submit'
  }>(),
  {
    busy: false,
    busyLabel: '处理中…',
    variant: 'secondary',
    size: 'md',
    type: 'button',
  },
)
</script>

<template>
  <button
    :type="type"
    class="button"
    :class="[`button-${variant}`, size === 'sm' ? 'button-sm' : undefined]"
    :disabled="busy"
    :aria-busy="busy"
  >
    <LoaderCircle v-if="busy" :size="15" class="spin" aria-hidden="true" />
    <template v-if="busy">{{ busyLabel }}</template>
    <slot v-else />
  </button>
</template>
