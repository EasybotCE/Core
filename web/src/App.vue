<script setup lang="ts">
import FeedbackHost from './shared/ui/FeedbackHost.vue'
</script>

<template>
  <RouterView v-slot="{ Component, route }">
    <Transition name="page" mode="out-in"><component :is="Component" :key="route.matched[0]?.path" /></Transition>
  </RouterView>
  <FeedbackHost />
</template>
