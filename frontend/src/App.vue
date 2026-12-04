<script setup>
import { computed, onMounted } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import AppHeader from './components/AppHeader.vue'
import { useAuth } from './stores/auth'
import { setUnauthorizedHandler } from './api/client'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

// Шапка не показывается на странице входа: там своя композиция
const showHeader = computed(() => route.name !== 'login' && auth.isAuthenticated.value)

onMounted(() => {
  // 401 в любом запросе = сессия кончилась: чистим и уводим на вход
  setUnauthorizedHandler(() => {
    auth.reset()
    if (route.name !== 'login') {
      router.push({ name: 'login', query: { redirect: route.fullPath } })
    }
  })
})
</script>

<template>
  <a class="skip-link" href="#main">Перейти к содержимому</a>

  <AppHeader v-if="showHeader" />

  <main id="main" tabindex="-1" :class="['app-main', { 'app-main--auth': !showHeader }]">
    <RouterView />
  </main>
</template>
