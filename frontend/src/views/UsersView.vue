<script setup>
import { reactive, ref } from 'vue'
import * as api from '../api/sotrud'
import ErrorBanner from '../components/ErrorBanner.vue'

const form = reactive({ login: '', password: '', role: 'manager' })
const fieldErrors = reactive({})
const serverError = ref('')
const success = ref('')
const busy = ref(false)

function validate() {
  Object.keys(fieldErrors).forEach((key) => delete fieldErrors[key])

  const login = form.login.trim()
  if (!login) {
    fieldErrors.login = 'Укажите логин.'
  } else if (login.length > 50) {
    fieldErrors.login = 'Логин длиннее 50 символов.'
  }

  if (form.password.length < 6) {
    fieldErrors.password = 'Пароль короче 6 символов сервер не примет.'
  } else if (form.password.length > 100) {
    fieldErrors.password = 'Пароль длиннее 100 символов.'
  }

  return Object.keys(fieldErrors).length === 0
}

async function submit() {
  if (busy.value) return
  serverError.value = ''
  success.value = ''
  if (!validate()) return

  busy.value = true
  try {
    await api.createUser({
      login: form.login.trim(),
      password: form.password,
      role: form.role
    })
    success.value = `Учётная запись «${form.login.trim()}» создана. Пароль показан один раз, передайте его сотруднику.`
    form.login = ''
    form.password = ''
    form.role = 'manager'
  } catch (e) {
    serverError.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="container">
    <div class="page-head">
      <div class="page-head__text">
        <h1 class="page-title">Пользователи</h1>
        <p class="page-subtitle">
          Учётные записи для входа. Самостоятельной регистрации нет: гость может только
          открыть страницу входа, учётные записи создаёт администратор.
        </p>
      </div>
    </div>

    <div class="row" style="align-items: flex-start; gap: var(--s-5)">
      <div class="card" style="flex: 1 1 380px; min-width: 0">
        <div class="card__head">
          <h2 class="card__title">Новая учётная запись</h2>
        </div>
        <div class="card__body">
          <ErrorBanner v-if="serverError" :message="serverError" title="Создать не удалось" />

          <div v-if="success" class="alert alert--info" role="status" style="margin-bottom: var(--s-4)">
            <div class="alert__text">{{ success }}</div>
          </div>

          <form class="stack" novalidate @submit.prevent="submit">
            <div class="field">
              <label class="field__label" for="user-login">Логин</label>
              <input
                id="user-login"
                v-model="form.login"
                class="field__control"
                type="text"
                autocomplete="off"
                :aria-invalid="Boolean(fieldErrors.login)"
              />
              <p v-if="fieldErrors.login" class="field__error">{{ fieldErrors.login }}</p>
            </div>

            <div class="field">
              <label class="field__label" for="user-password">Пароль</label>
              <input
                id="user-password"
                v-model="form.password"
                class="field__control"
                type="password"
                autocomplete="new-password"
                :aria-invalid="Boolean(fieldErrors.password)"
              />
              <p v-if="fieldErrors.password" class="field__error">{{ fieldErrors.password }}</p>
              <p v-else class="field__hint">От 6 до 100 символов.</p>
            </div>

            <div class="field">
              <label class="field__label" for="user-role">Роль</label>
              <select id="user-role" v-model="form.role" class="field__control">
                <option value="manager">Менеджер (просмотр и экспорт)</option>
                <option value="admin">Администратор (полный доступ)</option>
              </select>
            </div>

            <button class="btn btn--primary" type="submit" :disabled="busy">
              {{ busy ? 'Создание...' : 'Создать учётную запись' }}
            </button>
          </form>
        </div>
      </div>

      <div class="card" style="flex: 1 1 320px; min-width: 0">
        <div class="card__head">
          <h2 class="card__title">Роли и права</h2>
        </div>
        <div class="card__body">
          <dl class="definition">
            <dt>Администратор</dt>
            <dd>
              сотрудники и должности: добавление, изменение, удаление; назначение и снятие;
              создание учётных записей
            </dd>
            <dt>Менеджер</dt>
            <dd>просмотр сотрудников и должностей, поиск, история, экспорт</dd>
            <dt>Гость</dt>
            <dd>только страница входа и ввод логина с паролем</dd>
          </dl>
          <p class="field__hint" style="margin-top: var(--s-4)">
            Список существующих учётных записей сервер пока не отдаёт. Добавление есть,
            просмотра нет.
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
