<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import PageHeader from '../../shared/ui/PageHeader.vue'
import TemplateManager from './TemplateManager.vue'
import PluginManager from './PluginManager.vue'

const route = useRoute()
const kind = computed(() => route.path.startsWith('/plugins') ? 'plugins' : 'templates')
const eyebrow = computed(() => kind.value === 'plugins' ? 'Plugin manager' : 'Template manager')
const title = computed(() => kind.value === 'plugins' ? '插件' : '图片模板')
const description = computed(() => kind.value === 'plugins'
  ? '插件全局安装；运行、权限与配置按服务器单独授权。'
  : '模板全局安装；按服务器启用后用于命令与消息图片，支持预览、草稿与版本回滚。')
</script>

<template>
  <section class="page">
    <PageHeader :eyebrow="eyebrow" :title="title" :description="description" />
    <PluginManager v-if="kind === 'plugins'" />
    <TemplateManager v-else />
  </section>
</template>
