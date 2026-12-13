<script setup lang="ts">
import { shallowRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { KeyRound, MoveRight } from '@lucide/vue'
import { notify } from '../../shared/ui/feedback'
import { useAuthStore } from '../../app/auth'

const password = shallowRef('')
const busy = shallowRef(false)
const error = shallowRef('')
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

async function submit() {
  busy.value = true
  error.value = ''
  try {
    await auth.login(password.value)
    await router.replace(typeof route.query.next === 'string' ? route.query.next : '/overview')
  } catch (e) {
    error.value = e instanceof Error ? e.message : '登录失败'
    notify('登录失败', 'error', error.value)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="login-scene">
    <section class="login-panel">
      <div class="login-brand">
        <span class="brand-mark">
          <img src="/brand.svg" alt="" class="brand-logo" />
        </span>
        <b>EasybotCE</b>
      </div>
      <div class="login-copy">
        <span class="eyebrow">服务器管理控制台</span>
        <h1>欢迎回来</h1>
        <p>登录以管理服务器、适配器和运行状态。</p>
      </div>
      <form @submit.prevent="submit">
        <label for="password">管理密码</label>
        <div class="password-field">
          <KeyRound :size="17" aria-hidden="true" />
          <input
            id="password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            autofocus
            required
            :aria-invalid="Boolean(error)"
            :aria-describedby="error ? 'login-error' : undefined"
            placeholder="输入 config.json 中的管理密码"
          />
        </div>
        <p v-if="error" id="login-error" role="alert" class="form-error">{{ error }}</p>
        <button type="submit" class="button button-primary login-submit" :disabled="busy" :aria-busy="busy">
          <span>{{ busy ? '正在验证…' : '登录控制台' }}</span>
          <MoveRight :size="16" aria-hidden="true" />
        </button>
      </form>
      <small class="login-foot">凭据通过本机管理服务验证</small>
    </section>
    <aside class="login-aside">
      <div class="signal-lines" aria-hidden="true"><span></span><span></span><span></span><i></i><i></i><i></i></div>
      <div>
        <span class="eyebrow">EasybotCE · Control</span>
        <h2>游戏与社区，<br>在同一处连接。</h2>
        <p>观察服务器状态，配置平台接入，及时处理运行事件。</p>
      </div>
      <span class="aside-version">LOCAL OPERATIONS CONSOLE</span>
    </aside>
  </main>
</template>

