import test, { describe } from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { stripTypeScriptTypes } from 'node:module'
import { setImmediate } from 'node:timers/promises'
import { computed, createRenderer, defineComponent, h, KeepAlive, nextTick, onActivated, onDeactivated, ref } from 'vue'
import { createMemoryHistory, createRouter, isNavigationFailure, NavigationFailureType, RouterView, useRoute } from 'vue-router'
import { activeConfirmation, answerConfirmation } from '../src/shared/ui/feedback.ts'

// Node strip-types 不解析源码中省略扩展名的 ./feedback。仅解析真实导入路径，
// 不复制守卫实现，也不替换 Vue、router 或确认接口。
const sourceUrl = new URL('../src/shared/ui/useUnsavedChanges.ts', import.meta.url)
const dependencies = {
  vue: import.meta.resolve('vue'),
  'vue-router': import.meta.resolve('vue-router'),
  './feedback': new URL('../src/shared/ui/feedback.ts', import.meta.url).href,
}
const source = stripTypeScriptTypes(await readFile(sourceUrl, 'utf8')).replace(
  /from\s+(['"])([^'"]+)\1/g,
  (_match, _quote, specifier) => {
    assert.ok(dependencies[specifier], `未解析的真实依赖：${specifier}`)
    return `from ${JSON.stringify(dependencies[specifier])}`
  },
)
const { useUnsavedChanges } = await import(`data:text/javascript;base64,${Buffer.from(source).toString('base64')}`)

function node(type, text = '') {
  return { type, text, children: [], parent: null, props: {} }
}

// 使用 Vue 的真实 KeepAlive 和生命周期，只将 DOM 换成内存节点。
const renderer = createRenderer({
  createElement: type => node(type),
  createText: text => node('#text', text),
  createComment: text => node('#comment', text),
  insert(element, parent, anchor = null) {
    if (element.parent) {
      const siblings = element.parent.children
      siblings.splice(siblings.indexOf(element), 1)
    }
    element.parent = parent
    const index = anchor ? parent.children.indexOf(anchor) : -1
    if (index < 0) parent.children.push(element)
    else parent.children.splice(index, 0, element)
  },
  remove(element) {
    if (!element.parent) return
    const siblings = element.parent.children
    siblings.splice(siblings.indexOf(element), 1)
    element.parent = null
  },
  setText(element, text) { element.text = text },
  setElementText(element, text) {
    for (const child of element.children) child.parent = null
    element.children = []
    element.text = text
  },
  parentNode: element => element.parent,
  nextSibling: element => element.parent?.children[element.parent.children.indexOf(element) + 1] ?? null,
  patchProp(element, key, _previous, value) { element.props[key] = value },
})

async function createWorkspace(t) {
  // Vue Router 已在没有 window 的 Node 环境初始化；此对象仅承载 beforeunload。
  const originalWindow = Object.getOwnPropertyDescriptor(globalThis, 'window')
  const browserWindow = new EventTarget()
  Object.defineProperty(globalThis, 'window', { configurable: true, writable: true, value: browserWindow })
  const instances = []
  let app
  t.after(async () => {
    answerConfirmation(false)
    await nextTick()
    try {
      app?.unmount()
      await nextTick()
    } finally {
      if (originalWindow) Object.defineProperty(globalThis, 'window', originalWindow)
      else delete globalThis.window
    }
  })

  const Settings = defineComponent({
    name: 'TestServerSettings',
    setup() {
      const serverId = String(useRoute().params.serverId)
      const saved = `服务器 ${serverId}`
      const draft = ref(saved)
      const dirty = computed(() => draft.value !== saved)
      const state = { serverId, draft, dirty, active: false, cleanups: 0 }
      instances.push(state)
      onActivated(() => { state.active = true })
      onDeactivated(() => { state.active = false })
      useUnsavedChanges(dirty, {
        serverId: () => serverId,
        onLeave() {
          state.cleanups++
          draft.value = saved
        },
      })
      return () => h('p', draft.value)
    },
  })
  const Overview = defineComponent({ render: () => h('p', '服务器概览') })
  const Workspace = defineComponent({
    setup() {
      const route = useRoute()
      return () => h(KeepAlive, null, {
        default: () => h(route.params.section === 'settings' ? Settings : Overview, {
          key: `${route.params.serverId}:${route.params.section}`,
        }),
      })
    },
  })
  const router = createRouter({
    history: createMemoryHistory(),
    // 与实际页面一致：同一条未命名路由中的 section 更新触发分区切换。
    routes: [
      { path: '/servers/:serverId/:section?', component: Workspace },
      { path: '/outside', component: { render: () => h('p', '工作区外') } },
    ],
  })
  await router.push('/servers/a/settings')
  await router.isReady()
  app = renderer.createApp({ render: () => h(RouterView) })
  app.use(router)
  app.mount(node('root'))
  await nextTick()
  assert.equal(instances.length, 1)
  assert.equal(instances[0].active, true)
  assert.equal(activeConfirmation.value, null)
  return { router, instances, settings: instances[0], browserWindow }
}

async function navigateWithAnswer(router, target, accepted) {
  assert.equal(activeConfirmation.value, null, '上次导航的确认必须已结束')
  const pending = router.push(target)
  // 无固定延时：让真实路由守卫执行；有界等待使缺少确认时明确失败。
  for (let turn = 0; turn < 30 && !activeConfirmation.value; turn++) await setImmediate()
  assert.ok(activeConfirmation.value, `导航到 ${target} 应确认未保存修改`)
  answerConfirmation(accepted)
  const result = await pending
  await nextTick()
  assert.equal(activeConfirmation.value, null)
  return result
}

function assertAborted(result) {
  assert.ok(isNavigationFailure(result, NavigationFailureType.aborted), '导航应被取消')
}

async function cacheDraft(workspace) {
  const { router, settings } = workspace
  settings.draft.value = '未保存的名称'
  assert.equal(await navigateWithAnswer(router, '/servers/a/overview', true), undefined)
  assert.equal(settings.active, false, '设置组件应由真实 KeepAlive 停用')
  assert.equal(settings.cleanups, 0)
  assert.equal(settings.dirty.value, true)
}

// 确认接口和 window 是进程内共享状态，各用例顺序运行并逐一卸载。
describe('useUnsavedChanges 路由与 KeepAlive 草稿保护', { concurrency: false, timeout: 5000 }, () => {
  test('切换同服务器分区并返回时保留草稿及原组件实例', async t => {
    const workspace = await createWorkspace(t)
    const { router, settings, instances } = workspace
    await cacheDraft(workspace)
    assert.equal(settings.draft.value, '未保存的名称')
    assert.equal(await router.push('/servers/a/settings'), undefined)
    await nextTick()
    assert.equal(router.currentRoute.value.fullPath, '/servers/a/settings')
    assert.equal(instances.length, 1, '返回设置应复用缓存实例')
    assert.equal(instances[0], settings)
    assert.equal(settings.active, true)
    assert.equal(settings.draft.value, '未保存的名称')
    assert.equal(settings.cleanups, 0)
    assert.equal(activeConfirmation.value, null)
  })

  test('取消分区切换或离开工作区均保留当前路由与草稿', async t => {
    const { router, settings } = await createWorkspace(t)
    settings.draft.value = '保留我的编辑'
    for (const target of ['/servers/a/overview', '/outside']) {
      assertAborted(await navigateWithAnswer(router, target, false))
      assert.equal(router.currentRoute.value.fullPath, '/servers/a/settings')
      assert.equal(settings.active, true)
      assert.equal(settings.draft.value, '保留我的编辑')
      assert.equal(settings.dirty.value, true)
      assert.equal(settings.cleanups, 0)
    }
  })

  test('确认成功离开工作区后清理草稿，返回时创建新实例', async t => {
    const { router, settings, instances } = await createWorkspace(t)
    settings.draft.value = '即将丢弃的编辑'
    assert.equal(await navigateWithAnswer(router, '/outside', true), undefined)
    assert.equal(router.currentRoute.value.fullPath, '/outside')
    assert.equal(settings.cleanups, 1)
    assert.equal(settings.draft.value, '服务器 a')
    assert.equal(settings.dirty.value, false)
    assert.equal(await router.push('/servers/a/settings'), undefined)
    await nextTick()
    assert.equal(instances.length, 2)
    assert.notEqual(instances[1], settings)
    assert.equal(instances[1].draft.value, '服务器 a')
    assert.equal(activeConfirmation.value, null)
  })

  test('未激活的 KeepAlive 草稿仍阻止离开，确认后才清理', async t => {
    const workspace = await createWorkspace(t)
    const { router, settings } = workspace
    await cacheDraft(workspace)
    assertAborted(await navigateWithAnswer(router, '/outside', false))
    assert.equal(router.currentRoute.value.fullPath, '/servers/a/overview')
    assert.equal(settings.active, false)
    assert.equal(settings.draft.value, '未保存的名称')
    assert.equal(settings.cleanups, 0)
    assert.equal(await navigateWithAnswer(router, '/outside', true), undefined)
    assert.equal(router.currentRoute.value.fullPath, '/outside')
    assert.equal(settings.cleanups, 1)
    assert.equal(settings.dirty.value, false)
  })

  for (const cached of [false, true]) {
    test(`确认离开后被后续路由守卫拒绝，不清理${cached ? '缓存' : '激活'}草稿`, async t => {
      const workspace = await createWorkspace(t)
      const { router, settings } = workspace
      if (cached) await cacheDraft(workspace)
      else settings.draft.value = '未保存的名称'
      const originalPath = router.currentRoute.value.fullPath
      let resolveCalls = 0
      const removeGuard = router.beforeResolve(to => {
        if (to.path === '/outside') {
          resolveCalls++
          return false
        }
      })
      t.after(removeGuard)
      assertAborted(await navigateWithAnswer(router, '/outside', true))
      assert.equal(resolveCalls, 1, '用户确认后应执行后续守卫')
      assert.equal(router.currentRoute.value.fullPath, originalPath)
      assert.equal(settings.draft.value, '未保存的名称')
      assert.equal(settings.dirty.value, true)
      assert.equal(settings.cleanups, 0)
      // 失败不能解除草稿保护；下次离开仍需确认，成功后仅清理一次。
      removeGuard()
      assert.equal(await navigateWithAnswer(router, '/outside', true), undefined)
      assert.equal(settings.cleanups, 1)
      assert.equal(settings.dirty.value, false)
    })
  }

  test('beforeunload 保护激活和缓存草稿，卸载后移除监听', async t => {
    const workspace = await createWorkspace(t)
    const { router, settings, browserWindow } = workspace
    const unload = () => {
      const event = new Event('beforeunload', { cancelable: true })
      browserWindow.dispatchEvent(event)
      return event.defaultPrevented
    }
    assert.equal(unload(), false, '干净表单无需阻止关闭')
    settings.draft.value = '未保存的名称'
    assert.equal(unload(), true)
    await cacheDraft(workspace)
    assert.equal(unload(), true, '切分区后缓存草稿仍需保护')
    assert.equal(await navigateWithAnswer(router, '/outside', true), undefined)
    settings.draft.value = '已卸载组件的残留引用'
    assert.equal(unload(), false, '卸载应移除旧组件的 beforeunload 监听')
  })
})
