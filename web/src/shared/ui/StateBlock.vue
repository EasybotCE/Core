<script setup lang="ts">
import ActionButton from './ActionButton.vue'

withDefaults(
  defineProps<{
    loading?: boolean
    skeleton?: boolean
    error?: string
    empty?: boolean
    loadingText?: string
    emptyTitle?: string
    emptyDescription?: string
    retrying?: boolean
  }>(),
  {
    loading: false,
    skeleton: false,
    error: '',
    empty: false,
    loadingText: '正在读取…',
    emptyTitle: '',
    emptyDescription: '',
    retrying: false,
  },
)

const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="error" class="inline-error" role="alert">
    <span>{{ error }}</span>
    <ActionButton size="sm" :busy="retrying" @click="emit('retry')">重试</ActionButton>
  </div>
  <div v-else-if="loading && skeleton" class="loading-card" role="status" :aria-label="loadingText">
    <span class="skeleton skeleton-title" />
    <span class="skeleton skeleton-row" />
    <span class="skeleton skeleton-row" />
  </div>
  <p v-else-if="loading" class="loading-line" role="status">{{ loadingText }}</p>
  <div v-else-if="empty" class="empty-state">
    <slot name="empty-icon" />
    <b v-if="emptyTitle">{{ emptyTitle }}</b>
    <p v-if="emptyDescription">{{ emptyDescription }}</p>
    <slot name="empty-action" />
  </div>
  <slot v-else />
</template>
