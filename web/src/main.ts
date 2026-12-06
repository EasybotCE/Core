import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin, QueryClient } from '@tanstack/vue-query'
import App from './App.vue'
import { router } from './app/router'
import './style.css'
import { initializeColorMode } from './shared/ui/colorMode'
initializeColorMode()
const queryClient = new QueryClient({ defaultOptions: { queries: { staleTime: 15_000, retry: 1, refetchOnWindowFocus: false } } })
createApp(App).use(createPinia()).use(router).use(VueQueryPlugin, { queryClient }).mount('#app')
