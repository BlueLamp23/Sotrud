<script setup>
import { reactive, ref, watch } from 'vue'
import BaseModal from './BaseModal.vue'
import ErrorBanner from './ErrorBanner.vue'
import * as api from '../api/sotrud'

const props = defineProps({
  open: { type: Boolean, default: false },
  position: { type: Object, default: null }
})

const emit = defineEmits(['close', 'saved'])

const form = reactive({ title: '', is_active: true })
const fieldError = ref('')
const serverError = ref('')
const busy = ref(false)
const isEdit = ref(false)

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    serverError.value = ''
    fieldError.value = ''
    isEdit.value = Boolean(props.position)
    form.title = props.position ? props.position.title : ''
    form.is_active = props.position ? props.position.is_active : true
  }
)

async function submit() {
  if (busy.value) return
  serverError.value = ''
  fieldError.value = ''

  const title = form.title.trim()
  if (!title) {
    fieldError.value = 'Название должности обязательно.'
    return
  }
  if (title.length > 100) {
    fieldError.value = 'Название длиннее 100 символов.'
    return
  }

  busy.value = true
  try {
    const payload = { title, is_active: form.is_active }
    if (isEdit.value) {
      await api.updatePosition(props.position.id, payload)
    } else {
      await api.createPosition(payload)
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
    :title="isEdit ? 'Изменить должность' : 'Новая должность'"
    @close="emit('close')"
  >
    <ErrorBanner v-if="serverError" :message="serverError" />

    <form class="stack" novalidate @submit.prevent="submit">
      <div class="field">
        <label class="field__label" for="pos-title">Название</label>
        <input
          id="pos-title"
          v-model="form.title"
          class="field__control"
          type="text"
          autocomplete="off"
          :aria-invalid="Boolean(fieldError)"
          :aria-describedby="fieldError ? 'pos-title-error' : 'pos-title-hint'"
        />
        <p v-if="fieldError" id="pos-title-error" class="field__error">{{ fieldError }}</p>
        <p v-else id="pos-title-hint" class="field__hint">
          Название уникально: дубликат сервер отклонит.
        </p>
      </div>

      <label class="checkbox">
        <input v-model="form.is_active" type="checkbox" />
        <span>
          Должность активна
          <span class="field__hint">
            Неактивную должность нельзя назначить сотруднику, но история сохраняется.
          </span>
        </span>
      </label>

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
