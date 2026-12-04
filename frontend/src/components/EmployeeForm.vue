<script setup>
import { reactive, ref, watch } from 'vue'
import BaseModal from './BaseModal.vue'
import ErrorBanner from './ErrorBanner.vue'
import * as api from '../api/sotrud'

const props = defineProps({
  open: { type: Boolean, default: false },
  employee: { type: Object, default: null }
})

const emit = defineEmits(['close', 'saved'])

const form = reactive({
  full_name: '',
  phone: '',
  email: '',
  status: 'Работает'
})

const fieldErrors = reactive({})
const serverError = ref('')
const busy = ref(false)

const isEdit = ref(false)

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    serverError.value = ''
    Object.keys(fieldErrors).forEach((key) => delete fieldErrors[key])
    isEdit.value = Boolean(props.employee)
    form.full_name = props.employee ? props.employee.full_name : ''
    form.phone = props.employee && props.employee.phone ? props.employee.phone : ''
    form.email = props.employee && props.employee.email ? props.employee.email : ''
    form.status = props.employee ? props.employee.status : 'Работает'
  }
)

function validate() {
  Object.keys(fieldErrors).forEach((key) => delete fieldErrors[key])

  const name = form.full_name.trim()
  if (!name) {
    fieldErrors.full_name = 'Укажите ФИО. Без него карточку не сохранить.'
  } else if (name.length > 200) {
    fieldErrors.full_name = 'ФИО длиннее 200 символов.'
  }

  const email = form.email.trim()
  if (email && !email.includes('@')) {
    fieldErrors.email = 'В email нет символа @.'
  }

  return Object.keys(fieldErrors).length === 0
}

async function submit() {
  if (busy.value) return
  serverError.value = ''
  if (!validate()) return

  const payload = {
    full_name: form.full_name.trim(),
    phone: form.phone.trim(),
    email: form.email.trim(),
    status: form.status
  }

  busy.value = true
  try {
    if (isEdit.value) {
      await api.updateEmployee(props.employee.id, payload)
    } else {
      await api.createEmployee(payload)
    }
    emit('saved')
  } catch (error) {
    serverError.value = error.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal
    :open="open"
    :title="isEdit ? 'Изменить сотрудника' : 'Новый сотрудник'"
    @close="emit('close')"
  >
    <ErrorBanner v-if="serverError" :message="serverError" />

    <form class="stack" novalidate @submit.prevent="submit">
      <div class="field">
        <label class="field__label" for="emp-name">ФИО</label>
        <input
          id="emp-name"
          v-model="form.full_name"
          class="field__control"
          type="text"
          autocomplete="off"
          :aria-invalid="Boolean(fieldErrors.full_name)"
          :aria-describedby="fieldErrors.full_name ? 'emp-name-error' : undefined"
        />
        <p v-if="fieldErrors.full_name" id="emp-name-error" class="field__error">
          {{ fieldErrors.full_name }}
        </p>
      </div>

      <div class="field">
        <label class="field__label" for="emp-phone">Телефон</label>
        <input
          id="emp-phone"
          v-model="form.phone"
          class="field__control"
          type="tel"
          placeholder="+7 900 000-00-00"
          autocomplete="off"
        />
        <p class="field__hint">Можно оставить пустым.</p>
      </div>

      <div class="field">
        <label class="field__label" for="emp-email">Email</label>
        <input
          id="emp-email"
          v-model="form.email"
          class="field__control"
          type="email"
          autocomplete="off"
          :aria-invalid="Boolean(fieldErrors.email)"
          :aria-describedby="fieldErrors.email ? 'emp-email-error' : undefined"
        />
        <p v-if="fieldErrors.email" id="emp-email-error" class="field__error">
          {{ fieldErrors.email }}
        </p>
        <p v-else class="field__hint">Email уникален: второй такой же сервер не примет.</p>
      </div>

      <div class="field">
        <label class="field__label" for="emp-status">Статус</label>
        <select id="emp-status" v-model="form.status" class="field__control">
          <option value="Работает">Работает</option>
          <option value="Уволен">Уволен</option>
        </select>
      </div>

      <button class="visually-hidden" type="submit">Сохранить</button>
    </form>

    <template #footer>
      <button class="btn" type="button" :disabled="busy" @click="emit('close')">Отмена</button>
      <button class="btn btn--primary" type="button" :disabled="busy" @click="submit">
        {{ busy ? 'Сохранение...' : 'Сохранить' }}
      </button>
    </template>
  </BaseModal>
</template>
