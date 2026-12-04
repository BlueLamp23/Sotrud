<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import * as api from '../api/sotrud'
import { useAuth } from '../stores/auth'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import EmployeeForm from '../components/EmployeeForm.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'

const auth = useAuth()

const filters = reactive({ search: '', status: '', positionId: '' })
const applied = reactive({ search: '', status: '', positionId: '' })

const rows = ref([])
const positions = ref([])
const loading = ref(true)
const error = ref('')

const formOpen = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)
const deleteError = ref('')

const filtersActive = computed(
  () => Boolean(applied.search || applied.status || applied.positionId)
)

async function loadPositions() {
  try {
    positions.value = await api.listPositions()
  } catch {
 // Список должностей нужен только для фильтра, без него интерфейс живой
    positions.value = []
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    rows.value =
      (await api.listEmployees({
        search: applied.search,
        status: applied.status,
        positionId: applied.positionId
      })) || []
  } catch (e) {
    error.value = e.message
    rows.value = []
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  applied.search = filters.search.trim()
  applied.status = filters.status
  applied.positionId = filters.positionId
  load()
}

function resetFilters() {
  filters.search = ''
  filters.status = ''
  filters.positionId = ''
  applyFilters()
}

function onSaved() {
  formOpen.value = false
  load()
}

async function confirmDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await api.deleteEmployee(deleteTarget.value.employee_id)
    deleteTarget.value = null
    load()
  } catch (e) {
    deleteError.value = e.message
  } finally {
    deleting.value = false
  }
}

function positionLabel(row) {
  return row.position_title || 'нет'
}

function startLabel(row) {
  return row.start_date || 'нет'
}

onMounted(() => {
  loadPositions()
  load()
})
</script>

<template>
  <div class="container">
    <div class="page-head">
      <div class="page-head__text">
        <h1 class="page-title">Сотрудники</h1>
        <p class="page-subtitle">
          Текущие должности и статус. Поиск по ФИО, фильтр по статусу и должности.
        </p>
      </div>
      <button
        v-if="auth.isAdmin.value"
        class="btn btn--primary"
        type="button"
        @click="formOpen = true"
      >
        Добавить сотрудника
      </button>
    </div>

    <ErrorBanner
      v-if="error"
      :message="error"
      title="Список не загрузился"
      retry
      @retry="load"
    />

    <div v-if="deleteError" class="alert alert--error" role="alert">
      <div class="alert__text">
        <strong>Удалить не удалось</strong>
        <div>{{ deleteError }}</div>
      </div>
    </div>

    <div class="card" :style="{ marginTop: error ? 'var(--s-4)' : '0' }">
      <form class="toolbar" role="search" @submit.prevent="applyFilters">
        <div class="field">
          <label class="field__label" for="f-search">Поиск по ФИО</label>
          <input
            id="f-search"
            v-model="filters.search"
            class="field__control"
            type="search"
            placeholder="Например, Иванов"
          />
        </div>

        <div class="field">
          <label class="field__label" for="f-status">Статус</label>
          <select id="f-status" v-model="filters.status" class="field__control">
            <option value="">Все</option>
            <option value="Работает">Работает</option>
            <option value="Уволен">Уволен</option>
          </select>
        </div>

        <div class="field">
          <label class="field__label" for="f-position">Должность</label>
          <select id="f-position" v-model="filters.positionId" class="field__control">
            <option value="">Все</option>
            <option v-for="position in positions" :key="position.id" :value="position.id">
              {{ position.title }}{{ position.is_active ? '' : ' (неактивна)' }}
            </option>
          </select>
        </div>

        <button class="btn" type="submit">Найти</button>
        <button class="btn btn--quiet" type="button" @click="resetFilters">Сбросить</button>
      </form>

      <div v-if="loading" class="card__body" aria-live="polite">
        <span class="visually-hidden">Загрузка списка сотрудников</span>
        <div class="stack">
          <span v-for="n in 6" :key="n" class="skeleton" :style="{ width: `${100 - n * 6}%` }" />
        </div>
      </div>

      <div v-else-if="rows.length === 0" class="state">
        <p class="state__title">Сотрудников нет</p>
        <p class="state__text">
          {{
            filtersActive
              ? 'Под выбранные фильтры никто не подходит. Измените условия поиска.'
              : 'Список пуст: добавьте первого сотрудника.'
          }}
        </p>
        <div class="state__actions">
          <button v-if="filtersActive" class="btn" type="button" @click="resetFilters">
            Сбросить фильтры
          </button>
          <button
            v-else-if="auth.isAdmin.value"
            class="btn btn--primary"
            type="button"
            @click="formOpen = true"
          >
            Добавить сотрудника
          </button>
        </div>
      </div>

      <div v-else class="table-wrap">
        <table class="table">
          <caption>
            Всего записей: {{ rows.length }}. Нажмите на ФИО, чтобы открыть карточку
            и историю назначений.
          </caption>
          <thead>
            <tr>
              <th scope="col">Сотрудник</th>
              <th scope="col">Должность</th>
              <th scope="col">Начало</th>
              <th scope="col">Статус</th>
              <th scope="col"><span class="visually-hidden">Действия</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.employee_id">
              <td data-label="Сотрудник">
                <RouterLink class="table__name" :to="`/employees/${row.employee_id}`">
                  {{ row.full_name }}
                </RouterLink>
              </td>
              <td data-label="Должность">{{ positionLabel(row) }}</td>
              <td data-label="Начало">{{ startLabel(row) }}</td>
              <td data-label="Статус">
                <StatusBadge
                  :text="row.employee_status"
                  :tone="row.employee_status === 'Работает' ? 'ok' : 'off'"
                />
              </td>
              <td class="table__actions" data-label="Действия">
                <RouterLink class="btn btn--sm" :to="`/employees/${row.employee_id}`">
                  Открыть
                </RouterLink>
                <button
                  v-if="auth.isAdmin.value"
                  class="btn btn--sm btn--danger"
                  type="button"
                  style="margin-left: var(--s-2)"
                  @click="deleteTarget = row"
                >
                  Удалить
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <EmployeeForm :open="formOpen" @close="formOpen = false" @saved="onSaved" />

    <ConfirmDialog
      :open="Boolean(deleteTarget)"
      title="Удалить сотрудника?"
      :message="
        deleteTarget
          ? `Карточка «${deleteTarget.full_name}» и все её назначения будут удалены безвозвратно.`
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
