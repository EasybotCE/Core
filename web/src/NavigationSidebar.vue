<script setup lang="ts">
import { navigation, navigationGroups } from './navigation'
import type { Entry } from './models'
withDefaults(defineProps<{ selected: string; counts: Record<string, number>; apiOnline: boolean; servers?: Entry[] }>(), { servers: () => [] })
const emit = defineEmits<{ select: [id: string] }>()
</script>

<template>
  <aside class="sidebar fixed inset-y-0 left-0 z-10 flex w-62 flex-col px-3 py-5 text-[#d8e0e2]">
    <div class="brand mb-2 flex items-center gap-2.5 px-2"><img src="/brand.svg" alt="EasyBotCE" class="h-8 w-8 shrink-0 rounded-md" /><span class="flex flex-col"><b class="text-[15px] text-white">EasyBotCE</b><small class="text-[11px] text-[#96a7ad]">社区管理控制台</small></span><span class="ml-auto rounded-sm bg-[#31424b] px-1.5 py-0.5 text-[11px] text-[#aebbc0]">DEV</span></div>
    <nav class="flex-1 overflow-auto">
      <template v-for="group in navigationGroups" :key="group">
        <p class="px-2">{{ group }}</p>
        <template v-for="item in navigation.filter(entry => entry.group === group)" :key="item.id">
          <button class="nav-link flex w-full items-center gap-2.5 px-2 text-left" :class="{ chosen: selected === item.id || (item.id === 'servers' && selected.startsWith('server:')) }" :aria-current="selected === item.id ? 'page' : undefined" @click="emit('select', item.id)"><component :is="item.icon" :size="16" /><span>{{ item.label }}</span><small v-if="item.id === 'servers'" class="ml-auto">{{ servers.length }}</small><small v-if="item.id === 'adapters' && counts.adapters" class="ml-auto">{{ counts.adapters }}</small></button>
          <button v-if="item.id === 'adapters'" class="adapter-subnav" :class="{ chosen: selected === 'groups' }" @click="emit('select', 'groups')">已发现群组与频道</button>
          <div v-if="item.id === 'servers'" class="server-nav-list"><button v-for="server in servers" :key="server.id" class="server-nav-item" :class="{ chosen: selected === `server:${server.id}` }" :title="server.name" @click="emit('select', `server:${server.id}`)"><i></i><span>{{ server.name }}</span></button><small v-if="!servers.length" class="server-nav-empty">尚无服务器</small></div>
        </template>
      </template>
    </nav>
    <div class="sidebar-footer flex items-center gap-2 px-2 pt-3 text-[12px]"><i class="size-1.5 rounded-full" :class="apiOnline ? 'bg-[#45bd85]' : 'bg-[#d28564]'" />{{ apiOnline ? '服务在线' : '服务离线' }}<span class="ml-auto text-[11px] text-[#829198]">0.1.0-dev</span></div>
  </aside>
</template>

<style scoped>
.adapter-subnav{display:block;margin:1px 0 7px 27px;padding:5px 4px;border:0;background:transparent;color:#98a8ac;text-align:left;font-size:11px}.adapter-subnav:hover,.adapter-subnav.chosen{color:#f1f5f3}
.server-nav-list{display:grid;gap:2px;margin:2px 0 7px 16px;padding-left:9px;border-left:1px solid #34454d}.server-nav-item{display:flex;align-items:center;gap:8px;min-width:0;padding:7px 8px;border:0;border-radius:4px;background:transparent;color:#aab8bc;text-align:left;font-size:12px}.server-nav-item:hover,.server-nav-item.chosen{background:#293c43;color:#f1f5f3}.server-nav-item i{width:5px;height:5px;flex:none;border-radius:50%;background:#6c8f78}.server-nav-item span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.server-nav-empty{padding:5px 8px;color:#829198;font-size:11px}
</style>
