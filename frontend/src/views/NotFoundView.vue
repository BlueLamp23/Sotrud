<script setup>
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="container">
    <div class="card" style="max-width: 560px; margin: var(--s-8) auto 0">
      <div class="card__body state">
        <p class="state__title">Страница не найдена</p>
        <p class="state__text">
          Такого адреса в системе нет. Возможно, ссылка устарела или в пути опечатка.
        </p>
        <div class="state__actions">
          <RouterLink class="btn btn--primary" to="/employees">К списку сотрудников</RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>
