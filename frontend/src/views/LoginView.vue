<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../stores/auth'
import ErrorBanner from '../components/ErrorBanner.vue'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const form = reactive({ login: '', password: '' })
const error = ref('')
const busy = ref(false)
const showPassword = ref(false)

function validate() {
  if (!form.login.trim()) return 'Введите логин.'
  if (!form.password) return 'Введите пароль.'
  return ''
}

async function submit() {
  if (busy.value) return
  error.value = ''

  const clientError = validate()
  if (clientError) {
    error.value = clientError
    return
  }

  busy.value = true
  try {
    await auth.login(form.login.trim(), form.password)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    router.push(redirect || { name: 'employees' })
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="login">
    <section class="login__aside" aria-labelledby="login-aside-title">
      <div class="login__brand">
        <span class="login__brand-mark" aria-hidden="true"></span>
        Учёт сотрудников и должностей
      </div>

      <div>
        <h1 id="login-aside-title" class="login__lede">
          Штат, должности и история назначений в одном месте
        </h1>
        <p class="login__text">
          Система заменяет тетрадь и разрозненные таблицы: сотрудники, справочник
          должностей и все перемещения хранятся в базе и доступны в любой момент.
        </p>
      </div>

      <ul class="login__facts">
        <li>Справочник должностей с признаком активности</li>
        <li>Назначение и снятие с должности с датами</li>
        <li>История перемещений каждого сотрудника</li>
        <li>Выгрузка данных в JSON, CSV, XML и YAML</li>
      </ul>
    </section>

    <section class="login__main" aria-labelledby="login-title">
      <div class="login__form">
        <h2 id="login-title" class="login__title">Вход в систему</h2>
        <p class="login__subtitle">
          Доступ есть только у сотрудников с учётной записью. Самостоятельная
          регистрация не предусмотрена.
        </p>

        <ErrorBanner v-if="error" :message="error" title="Войти не удалось" />

        <form class="stack" novalidate @submit.prevent="submit">
          <div class="field">
            <label class="field__label" for="login-name">Логин</label>
            <input
              id="login-name"
              v-model="form.login"
              class="field__control"
              type="text"
              autocomplete="username"
              autofocus
            />
          </div>

          <div class="field">
            <label class="field__label" for="login-password">Пароль</label>
            <input
              id="login-password"
              v-model="form.password"
              class="field__control"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
            />
          </div>

          <label class="checkbox">
            <input v-model="showPassword" type="checkbox" />
            <span>Показать пароль</span>
          </label>

          <button class="btn btn--primary btn--block" type="submit" :disabled="busy">
            {{ busy ? 'Проверка...' : 'Войти' }}
          </button>
        </form>

        <p class="login__hint">
          Тестовая учётная запись: <code>admin</code> / <code>admin</code>.
          После входа администратор может создать отдельные учётные записи с ролью
          «Менеджер» в разделе «Пользователи».
        </p>
      </div>
    </section>
  </div>
</template>
