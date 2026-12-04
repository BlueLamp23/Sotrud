// Состояние сессии: токен, логин, роль
// Отдельная библиотека управления состоянием здесь избыточна, хватает
// одного reactive-объекта на всё приложение

import { computed, reactive } from 'vue'
import * as api from '../api/sotrud'
import { getToken, setToken } from '../api/client'

const state = reactive({
  token: getToken(),
  login: '',
  role: '',
  ready: false
})

// Токен хранится и в client.js (для заголовков), и здесь, чтобы шапка,
// страницы и гарды реагировали на вход и выход
function rememberToken(value) {
  setToken(value)
  state.token = value || ''
}

const isAuthenticated = computed(() => Boolean(state.token))
const isAdmin = computed(() => state.role === 'admin')

let restorePromise = null

async function doRestore() {
  if (!state.token) {
    state.ready = true
    return
  }
  try {
    const user = await api.me()
    state.login = user.login
    state.role = user.role
  } catch {
 // Токен протух (например, сервер перезапускался), начинаем с чистого листа
    rememberToken('')
    state.login = ''
    state.role = ''
  } finally {
    state.ready = true
  }
}

export function useAuth() {
  async function restore() {
    if (state.ready) return
    if (!restorePromise) {
      restorePromise = doRestore()
    }
    await restorePromise
  }

  async function login(loginValue, password) {
    const data = await api.login(loginValue, password)
    rememberToken(data.token)
    const user = await api.me()
    state.login = user.login
    state.role = user.role
    state.ready = true
  }

  async function logout() {
    try {
      await api.logout()
    } catch {
      // Даже если сервер не ответил, локальную сессию закрываем
    }
    reset()
  }

  function reset() {
    rememberToken('')
    state.login = ''
    state.role = ''
    state.ready = true
  }

  return { state, restore, login, logout, reset, isAuthenticated, isAdmin }
}
