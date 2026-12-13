<script setup lang="ts">
import type { StatusTone } from './status'

withDefaults(
  defineProps<{
    label: string
    tone?: StatusTone
    dot?: boolean
  }>(),
  {
    tone: 'neutral',
    dot: true,
  },
)
</script>

<template>
  <span class="status-pill" :class="`tone-${tone}`">
    <i v-if="dot" aria-hidden="true" />
    <span>{{ label }}</span>
  </span>
</template>
