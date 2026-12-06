import { onActivated, onDeactivated, onMounted, onScopeDispose, toValue, type MaybeRefOrGetter } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRouter } from 'vue-router'
import { confirmAction } from './feedback'

/** 分区切换保留草稿；离开服务器工作区后再清理，取消导航不会丢失编辑。 */
export function useUnsavedChanges(
  dirty: MaybeRefOrGetter<boolean>,
  options: { serverId: () => string; onLeave: () => void },
) {
  const router = useRouter()
  let active = true
  let confirmation: Promise<boolean> | undefined

  function confirmLeave() {
    if (!toValue(dirty)) return true
    confirmation ??= confirmAction(
      '有未保存的服务器设置',
      '离开当前分区前请确认。切换本服务器分区会保留草稿；离开服务器工作区会丢弃未保存修改。',
      '继续离开',
    ).finally(() => { confirmation = undefined })
    return confirmation
  }

  onBeforeRouteLeave(confirmLeave)
  onBeforeRouteUpdate((to, from) => {
    if (to.params.serverId === from.params.serverId && to.params.section === from.params.section) return true
    return confirmLeave()
  })
  onActivated(() => { active = true })
  onDeactivated(() => { active = false })

  // KeepAlive 停用后组件路由守卫会被移除，缓存中的草稿仍需在离开工作区时保护。
  const removeGuard = router.beforeEach((to, from) => {
    if (active || String(from.params.serverId ?? '') !== options.serverId()) return true
    if (to.name === from.name && to.params.serverId === from.params.serverId) return true
    return confirmLeave()
  })
  const removeAfter = router.afterEach((to, from, failure) => {
    if (failure || String(from.params.serverId ?? '') !== options.serverId()) return
    if (to.name !== from.name || to.params.serverId !== from.params.serverId) options.onLeave()
  })

  function beforeUnload(event: BeforeUnloadEvent) {
    if (!toValue(dirty)) return
    event.preventDefault()
    event.returnValue = ''
  }
  onMounted(() => window.addEventListener('beforeunload', beforeUnload))
  onScopeDispose(() => {
    removeGuard()
    removeAfter()
    window.removeEventListener('beforeunload', beforeUnload)
  })
}
