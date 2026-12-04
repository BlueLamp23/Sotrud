<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import * as api from '../api/sotrud'
import { useAuth } from '../stores/auth'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import BaseModal from '../components/BaseModal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import EmployeeForm from '../components/EmployeeForm.vue'

const props = defineProps({ id: { type: String, required: true } })

const auth = useAuth()
const router = useRouter()

const employee = ref(null)
const history = ref([])
const positions = ref([])
const loading = ref(true)
const error = ref('')

const editOpen = ref(false)
const assignOpen = ref(false)
const unassignOpen = ref(false)
const deleteOpen = ref(false)

const assignForm = ref({ position_id: '', start_date: today() })
const unassignForm = ref({ end_date: today() })
const actionError = ref('')
const actionBusy = ref(false)

function today() {
  const now = new Date()
  now.setMinutes(now.getMinutes() - now.getTimezoneOffset())
  return now.toISOString().slice(0, 10)
}

const activeAppointment = computed(() =>
  history.value.find((item) => !item.end_date)
)

const activePositions = computed(() => positions.value.filter((p) => p.is_active))

const canAssign = computed(() => !activeAppointment.value && activePositions.value.length > 0)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [person, appointments] = await Promise.all([
      api.getEmployee(props.id),
      api.getHistory(props.id)
    ])
    employee.value = person
    history.value = appointments || []
  } catch (e) {
    error.value = e.message
    employee.value = null
  } finally {
    loading.value = false
  }
}

async function loadPositions() {
  try {
    positions.value = await api.listPositions()
  } catch {
    positions.value = []
  }
}

function openAssign() {
  actionError.value = ''
  assignForm.value = { position_id: '', start_date: today() }
  assignOpen.value = true
}

async function submitAssign() {
  actionError.value = ''
  if (!assignForm.value.position_id) {
    actionError.value = 'Выберите должность.'
    return
  }
  if (!assignForm.value.start_date) {
    actionError.value = 'Укажите дату начала.'
    return
  }

  actionBusy.value = true
  try {
    await api.assignPosition(
      employee.value.id,
      Number(assignForm.value.position_id),
      assignForm.value.start_date
    )
    assignOpen.value = false
    await load()
  } catch (e) {
    actionError.value = e.message
  } finally {
    actionBusy.value = false
  }
}

function openUnassign() {
  actionError.value = ''
  unassignForm.value = { end_date: today() }
  unassignOpen.value = true
}

async function submitUnassign() {
  actionError.value = ''
  if (!unassignForm.value.end_date) {
    actionError.value = 'Укажите дату окончания.'
    return
  }
  if (
    activeAppointment.value &&
    unassignForm.value.end_date < activeAppointment.value.start_date
  ) {
    actionError.value = 'Дата окончания не может быть раньше даты начала назначения.'
    return
  }

  actionBusy.value = true
  try {
    await api.unassignPosition(employee.value.id, unassignForm.value.end_date)
    unassignOpen.value = false
    await load()
  } catch (e) {
    actionError.value = e.message
  } finally {
    actionBusy.value = false
  }
}

async function submitDelete() {
  actionBusy.value = true
  try {
    await api.deleteEmployee(employee.value.id)
    deleteOpen.value = false
    router.push({ name: 'employees' })
  } catch (e) {
    actionError.value = e.message
    deleteOpen.value = false
  } finally {
    actionBusy.value = false
  }
}

onMounted(() => {
  load()
  loadPositions()
})

watch(() => props.id, load)
</script>

<template>
  <div class="container">
    <div class="page-head">
      <div class="page-head__text">
        <p class="muted" style="font-size: 13px">
          <RouterLink to="/employees">Сотрудники</RouterLink> / карточка
        </p>
        <h1 class="page-title">{{ employee ? employee.full_name : 'Карточка сотрудника' }}</h1>
        <p v-if="employee" class="page-subtitle">
          {{ activeAppointment ? `Сейчас занимает должность «${activeAppointment.position_title}»` : 'Активного назначения нет' }}
        </p>
      </div>
      <div v-if="employee && auth.isAdmin.value" class="row">
        <button class="btn" type="button" @click="editOpen = true">Изменить данные</button>
        <button class="btn btn--danger" type="button" @click="deleteOpen = true">Удалить</button>
      </div>
    </div>

    <ErrorBanner
      v-if="error"
      :message="error"
      title="Карточка не загрузилась"
      retry
      @retry="load"
    />

    <div v-if="loading" class="card">
      <div class="card__body stack">
        <span v-for="n in 5" :key="n" class="skeleton" :style="{ width: `${90 - n * 8}%` }" />
      </div>
    </div>

    <template v-else-if="employee">
      <div class="row" style="align-items: stretch; gap: var(--s-5)">
        <div class="card" style="flex: 1 1 320px; min-width: 0">
          <div class="card__head">
            <h2 class="card__title">Данные сотрудника</h2>
            <StatusBadge
              :text="employee.status"
              :tone="employee.status === 'Работает' ? 'ok' : 'off'"
            />
          </div>
          <div class="card__body">
            <dl class="definition">
              <dt>Телефон</dt>
              <dd>{{ employee.phone || 'не указан' }}</dd>
              <dt>Email</dt>
              <dd>{{ employee.email || 'не указан' }}</dd>
              <dt>Идентификатор</dt>
              <dd class="mono">#{{ employee.id }}</dd>
            </dl>
          </div>
        </div>

        <div class="card" style="flex: 1 1 320px; min-width: 0">
          <div class="card__head">
            <h2 class="card__title">Назначение</h2>
            <span v-if="activeAppointment" class="timeline-note">действует</span>
          </div>
          <div class="card__body">
            <template v-if="activeAppointment">
              <dl class="definition">
                <dt>Должность</dt>
                <dd>{{ activeAppointment.position_title }}</dd>
                <dt>Дата начала</dt>
                <dd>{{ activeAppointment.start_date }}</dd>
              </dl>
              <div v-if="auth.isAdmin.value" class="row" style="margin-top: var(--s-4)">
                <button class="btn" type="button" @click="openUnassign">Снять с должности</button>
              </div>
            </template>
            <template v-else>
              <p class="muted">
                Сотрудник не занимает должность. Назначение фиксируется с датой начала,
                предыдущее при этом закрывается автоматически.
              </p>
              <div v-if="auth.isAdmin.value" class="row" style="margin-top: var(--s-4)">
                <button
                  class="btn btn--primary"
                  type="button"
                  :disabled="!canAssign"
                  @click="openAssign"
                >
                  Назначить на должность
                </button>
              </div>
              <p v-if="auth.isAdmin.value && activePositions.length === 0" class="field__hint">
                Нет активных должностей. Сначала добавьте должность в справочнике.
              </p>
            </template>
          </div>
        </div>
      </div>

      <div class="card" style="margin-top: var(--s-5)">
        <div class="card__head">
          <h2 class="card__title">История назначений</h2>
          <span class="timeline-note">свежие сверху</span>
        </div>

        <div v-if="history.length === 0" class="state">
          <p class="state__title">Назначений ещё не было</p>
          <p class="state__text">Как только сотрудника назначат на должность, запись появится здесь.</p>
        </div>

        <div v-else class="table-wrap">
          <table class="table">
            <caption>Все назначения сотрудника с датами начала и окончания.</caption>
            <thead>
              <tr>
                <th scope="col">Должность</th>
                <th scope="col">Начало</th>
                <th scope="col">Окончание</th>
                <th scope="col">Состояние</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in history" :key="item.id">
                <td data-label="Должность">{{ item.position_title }}</td>
                <td data-label="Начало">{{ item.start_date }}</td>
                <td data-label="Окончание">{{ item.end_date || 'по сей день' }}</td>
                <td data-label="Состояние">
                  <StatusBadge
                    :text="item.end_date ? 'закрыто' : 'активно'"
                    :tone="item.end_date ? 'off' : 'ok'"
                  />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <EmployeeForm
      :open="editOpen"
      :employee="employee"
      @close="editOpen = false"
      @saved="
        () => {
          editOpen = false
          load()
        }
      "
    />

    <BaseModal :open="assignOpen" title="Назначить на должность" @close="assignOpen = false">
      <ErrorBanner v-if="actionError" :message="actionError" />
      <div class="field">
        <label class="field__label" for="assign-position">Должность</label>
        <select id="assign-position" v-model="assignForm.position_id" class="field__control">
          <option value="" disabled>Выберите должность</option>
          <option v-for="position in activePositions" :key="position.id" :value="position.id">
            {{ position.title }}
          </option>
        </select>
        <p class="field__hint">Показаны только активные должности.</p>
      </div>
      <div class="field">
        <label class="field__label" for="assign-date">Дата начала</label>
        <input id="assign-date" v-model="assignForm.start_date" class="field__control" type="date" />
      </div>
      <template #footer>
        <button class="btn" type="button" :disabled="actionBusy" @click="assignOpen = false">
          Отмена
        </button>
        <button class="btn btn--primary" type="button" :disabled="actionBusy" @click="submitAssign">
          {{ actionBusy ? 'Сохранение...' : 'Назначить' }}
        </button>
      </template>
    </BaseModal>

    <BaseModal :open="unassignOpen" title="Снять с должности" @close="unassignOpen = false">
      <ErrorBanner v-if="actionError" :message="actionError" />
      <p v-if="activeAppointment">
        Текущая должность: <strong>{{ activeAppointment.position_title }}</strong>,
        назначена с {{ activeAppointment.start_date }}.
      </p>
      <div class="field">
        <label class="field__label" for="unassign-date">Дата окончания</label>
        <input
          id="unassign-date"
          v-model="unassignForm.end_date"
          class="field__control"
          type="date"
        />
        <p class="field__hint">Дата не может быть раньше даты начала назначения.</p>
      </div>
      <template #footer>
        <button class="btn" type="button" :disabled="actionBusy" @click="unassignOpen = false">
          Отмена
        </button>
        <button
          class="btn btn--primary"
          type="button"
          :disabled="actionBusy"
          @click="submitUnassign"
        >
          {{ actionBusy ? 'Сохранение...' : 'Снять' }}
        </button>
      </template>
    </BaseModal>

    <ConfirmDialog
      :open="deleteOpen"
      title="Удалить сотрудника?"
      :message="
        employee
          ? `Карточка «${employee.full_name}» и все её назначения будут удалены безвозвратно.`
          : ''
      "
      confirm-label="Удалить"
      dangerous
      :busy="actionBusy"
      @cancel="deleteOpen = false"
      @confirm="submitDelete"
    />
  </div>
</template>
