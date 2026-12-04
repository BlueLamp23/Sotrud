<script setup>
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useAuth } from '../stores/auth'

const auth = useAuth()
const router = useRouter()

const roleLabel = computed(() => {
  if (auth.state.role === 'admin') return 'Администратор'
  if (auth.state.role === 'manager') return 'Менеджер'
  return ''
})

async function handleLogout() {
  await auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <header class="app-header">
    <div class="app-header__inner">
      <RouterLink class="brand" to="/employees">
        <span class="brand__mark" aria-hidden="true"></span>
        <span class="brand__text">
          Учёт сотрудников
          <span class="brand__caption">и должностей</span>
        </span>
      </RouterLink>

      <nav class="nav" aria-label="Основная навигация">
        <RouterLink class="nav__link" active-class="is-active" to="/employees">Сотрудники</RouterLink>
        <RouterLink class="nav__link" active-class="is-active" to="/positions">Должности</RouterLink>
        <RouterLink class="nav__link" active-class="is-active" to="/export">Экспорт</RouterLink>
        <RouterLink v-if="auth.isAdmin.value" class="nav__link" active-class="is-active" to="/users">
          Пользователи
        </RouterLink>
      </nav>

      <div class="user-box">
        <div>
          <div class="user-box__name">{{ auth.state.login }}</div>
          <div class="user-box__role">{{ roleLabel }}</div>
        </div>
        <button class="btn btn--sm" type="button" @click="handleLogout">Выйти</button>
      </div>
    </div>
  </header>
</template>
