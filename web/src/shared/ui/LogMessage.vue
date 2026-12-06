<script setup lang="ts">
import { computed } from 'vue'
import { tokenizeLog } from './logHighlight'
const props = defineProps<{ text: string }>()
const segments = computed(() => tokenizeLog(props.text))
</script>
<template><span class="log-message"><template v-for="(segment, index) in segments" :key="index"><a v-if="segment.kind === 'url'" :href="segment.text" target="_blank" rel="noopener noreferrer" class="log-url">{{ segment.text }}</a><span v-else :class="`log-${segment.kind}`">{{ segment.text }}</span></template></span></template>
