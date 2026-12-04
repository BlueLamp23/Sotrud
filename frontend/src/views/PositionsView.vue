<script setup>
import { onMounted, ref } from 'vue'
import * as api from '../api/sotrud'
import { useAuth } from '../stores/auth'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import PositionForm from '../components/PositionForm.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'

const auth = useAuth()

const rows = ref([])
const loading = ref(true)
const error = ref('')

const formOpen = ref(false)
const editing = ref(null)
const deleteTarget = ref(null)
const deleting = ref(false)
const deleteError = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    rows.value = (await api.listPositions()) || []
  } catch (e) {
    error.value = e.message
    rows.value = []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  formOpen.value = true
}

function openEdit(position) {
  editing.value = position
  formOpen.value = true
}

async function confirmDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await api.deletePosition(deleteTarget.value.id)
    deleteTarget.value = null
    load()
  } catch (e) {
    deleteError.value = e.message
    deleteTarget.value = null
  } finally {
    deleting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="container">
    <div class="page-head">
      <div class="page-head__text">
        <h1 class="page-title">Должности</h1>
        <p class="page-subtitle">
          Справочник должностей. Неактивную должность нельзя назначить, но история
          назначений на неё сохраняется.
        </p>
      </div>
      <button
        v-if="auth.isAdmin.value"
        class="btn btn--primary"
        type="button"
        @click="openCreate"
      >
        Добавить должность
      </button>
    </div>

    <ErrorBanner v-if="error" :message="error" title="Справочник не загрузился" retry @retry="load" />

    <div v-if="deleteError" class="alert alert--error" role="alert" style="margin-bottom: var(--s-4)">
      <div class="alert__text">
        <strong>Удалить не удалось</strong>
        <div>{{ deleteError }}</div>
      </div>
    </div>

    <div class="card">
      <div v-if="loading" class="card__body stack" aria-live="polite">
        <span class="visually-hidden">Загрузка справочника</span>
        <span v-for="n in 5" :key="n" class="skeleton" :style="{ width: `${95 - n * 7}%` }" />
      </div>

      <div v-else-if="rows.length === 0" class="state">
        <p class="state__title">Справочник пуст</p>
        <p class="state__text">Добавьте первую должность, чтобы назначать на неё сотрудников.</p>
        <div v-if="auth.isAdmin.value" class="state__actions">
          <button class="btn btn--primary" type="button" @click="openCreate">
            Добавить должность
          </button>
        </div>
      </div>

      <div v-else class="table-wrap">
        <table class="table">
          <caption>Всего должностей: {{ rows.length }}.</caption>
          <thead>
            <tr>
              <th scope="col">Название</th>
              <th scope="col">Состояние</th>
              <th scope="col"><span class="visually-hidden">Действия</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td data-label="Название" class="table__name">{{ row.title }}</td>
              <td data-label="Состояние">
                <StatusBadge
                  :text="row.is_active ? 'активна' : 'неактивна'"
                  :tone="row.is_active ? 'ok' : 'off'"
                />
              </td>
              <td class="table__actions" data-label="Действия">
                <template v-if="auth.isAdmin.value">
                  <button class="btn btn--sm" type="button" @click="openEdit(row)">Изменить</button>
                  <button
                    class="btn btn--sm btn--danger"
                    type="button"
                    style="margin-left: var(--s-2)"
                    @click="deleteTarget = row"
                  >
                    Удалить
                  </button>
                </template>
                <span v-else class="muted">только просмотр</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <p class="field__hint" style="margin-top: var(--s-4)">
      Должность с назначениями удалить нельзя. Сервер вернёт конфликт. Сначала снимите
      сотрудников с должности.
    </p>

    <PositionForm
      :open="formOpen"
      :position="editing"
      @close="formOpen = false"
      @saved="
        () => {
          formOpen = false
          load()
        }
      "
    />

    <ConfirmDialog
      :open="Boolean(deleteTarget)"
      title="Удалить должность?"
      :message="
        deleteTarget
          ? `Должность «${deleteTarget.title}» будет удалена. Если на неё есть назначения, сервер откажет.`
          : ''
      "
      confirm-label="Удалить"
      dangerous
      :busy="deleting"
      @cancel="deleteTarget = null"
      @confirm="confirmDelete"
    />
  </div>
</template>
