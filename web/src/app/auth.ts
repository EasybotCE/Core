import { defineStore } from 'pinia'
import { shallowRef } from 'vue'
import { api } from '../shared/api'
export const useAuthStore = defineStore('auth', () => {
  const authenticated = shallowRef(false)
  const checked = shallowRef(false)
  async function refresh() { const session = await api.session(); authenticated.value = session.authenticated; checked.value = true; return authenticated.value }
  async function login(password: string) { await api.login(password); authenticated.value = true; checked.value = true }
  async function logout() { await api.logout(); authenticated.value = false }
  return { authenticated, checked, refresh, login, logout }
})
