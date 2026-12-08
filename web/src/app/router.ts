import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './auth'
import LoginPage from '../features/auth/LoginPage.vue'
import ConsoleLayout from '../features/ConsoleLayout.vue'
import OverviewPage from '../features/overview/OverviewPage.vue'
import AdapterPage from '../features/adapters/AdapterPage.vue'
import ServersPage from '../features/servers/ServersPage.vue'
import ServerPage from '../features/servers/ServerPage.vue'
import LogsPage from '../features/logs/LogsPage.vue'
import ResourcesPage from '../features/resources/ResourcesPage.vue'
export const router = createRouter({ history: createWebHistory(), routes: [
  { path: '/login', name: 'login', component: LoginPage, meta: { public: true } },
  { path: '/', component: ConsoleLayout, children: [
    { path: '', redirect: '/overview' }, { path: 'overview', component: OverviewPage },
    { path: 'adapters', component: AdapterPage }, { path: 'servers', component: ServersPage },
    { path: 'templates', component: ResourcesPage, meta: { title: '图片模板' } }, { path: 'plugins', component: ResourcesPage, meta: { title: '插件' } },
    { path: 'servers/:serverId/:section?', component: ServerPage, props: true }, { path: 'logs', component: LogsPage },
  ] }, { path: '/:pathMatch(.*)*', redirect: '/overview' },
] })
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (to.meta.public) {
    if (!auth.checked) { try { await auth.refresh() } catch { auth.checked = true } }
    return auth.authenticated ? '/overview' : true
  }
  try { if (await auth.refresh()) return true } catch { /* service failure stays recoverable at login */ }
  return { path: '/login', query: { next: to.fullPath } }
})
