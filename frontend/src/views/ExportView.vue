<script setup>
import { ref } from 'vue'
import * as api from '../api/sotrud'
import ErrorBanner from '../components/ErrorBanner.vue'

const formats = [
  {
    key: 'json',
    name: 'JSON',
    extension: 'data.json',
    note: 'Вложенная структура: назначение, сотрудник и должность в одном объекте.'
  },
  {
    key: 'csv',
    name: 'CSV',
    extension: 'data.csv',
    note: 'Плоская таблица для Excel и LibreOffice. Вложенные поля объединены в строку.'
  },
  {
    key: 'xml',
    name: 'XML',
    extension: 'data.xml',
    note: 'Древовидная структура с явными тегами, удобно для обмена между системами.'
  },
  {
    key: 'yaml',
    name: 'YAML',
    extension: 'data.yaml',
    note: 'Читаемый конфигурационный формат, вложенность через отступы.'
  }
]

const downloading = ref('')
const error = ref('')
const notice = ref('')

const statusBusy = ref(false)
const statusFiles = ref([])
const statusError = ref('')
const notConnected = ref(false)

async function download(format) {
  if (downloading.value) return
  downloading.value = format.key
  error.value = ''
  try {
    const blob = await api.exportFormat(format.key)
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = format.extension
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
    notice.value = `Файл ${format.extension} получен с сервера.`
  } catch (e) {
    if (e.status === 404) {
      notConnected.value = true
      error.value =
        'Сервер не отдал файл. Проверьте, что запущена актуальная версия бэкенда с маршрутом /api/export.'
    } else {
      error.value = e.message
    }
  } finally {
    downloading.value = ''
  }
}

async function buildAll() {
  statusBusy.value = true
  statusError.value = ''
  statusFiles.value = []
  notConnected.value = false
  try {
    const data = await api.exportStatus()
    statusFiles.value = (data && data.files) || []
  } catch (e) {
    if (e.status === 404) {
      notConnected.value = true
    } else {
      statusError.value = e.message
    }
  } finally {
    statusBusy.value = false
  }
}
</script>

<template>
  <div class="container">
    <div class="page-head">
      <div class="page-head__text">
        <h1 class="page-title">Экспорт данных</h1>
        <p class="page-subtitle">
          Выгрузка назначений вместе с сотрудниками и должностями. Сервер формирует
          файлы в папке <span class="mono">out/</span> и отдаёт их на скачивание.
        </p>
      </div>
    </div>

    <div v-if="notConnected" class="alert alert--warn" role="status" style="margin-bottom: var(--s-4)">
      <div class="alert__text">
        <strong>Экспорт пока не работает</strong>
        <div>
          Сервер ответил 404 на <span class="mono">GET /api/export</span>. Обычно это значит,
          что запущена старая версия бэкенда без маршрута экспорта. Перезапустите сервер
          из папки backend и повторите попытку.
        </div>
      </div>
    </div>

    <ErrorBanner v-if="error" :message="error" title="Скачать не удалось" />

    <div v-if="notice" class="alert alert--info" role="status" style="margin-bottom: var(--s-4)">
      <div class="alert__text">{{ notice }}</div>
    </div>

    <div class="row" style="align-items: stretch; gap: var(--s-4)">
      <div
        v-for="format in formats"
        :key="format.key"
        class="card"
        style="flex: 1 1 240px; min-width: 0; display: flex; flex-direction: column"
      >
        <div class="card__head">
          <h2 class="card__title">{{ format.name }}</h2>
          <span class="mono">{{ format.extension }}</span>
        </div>
        <div class="card__body" style="display: flex; flex-direction: column; gap: var(--s-4); flex: 1">
          <p class="muted" style="font-size: 13px; flex: 1">{{ format.note }}</p>
          <button
            class="btn btn--block"
            type="button"
            :disabled="Boolean(downloading)"
            @click="download(format)"
          >
            {{ downloading === format.key ? 'Формирование...' : `Скачать ${format.name}` }}
          </button>
        </div>
      </div>
    </div>

    <div class="card" style="margin-top: var(--s-5)">
      <div class="card__head">
        <h2 class="card__title">Файлы на сервере</h2>
        <button class="btn btn--sm" type="button" :disabled="statusBusy" @click="buildAll">
          {{ statusBusy ? 'Проверка...' : 'Сформировать четыре файла' }}
        </button>
      </div>
      <div class="card__body">
        <ErrorBanner v-if="statusError" :message="statusError" title="Сервер ответил ошибкой" />

        <p v-if="!statusFiles.length" class="muted" style="font-size: 14px">
          Нажмите «Сформировать четыре файла», сервер создаст
          <span class="mono">out/data.json</span>,
          <span class="mono">data.csv</span>,
          <span class="mono">data.xml</span>,
          <span class="mono">data.yaml</span> и вернёт их список.
        </p>

        <ul v-else>
          <li v-for="file in statusFiles" :key="file.name">
            <span class="mono">{{ file.name }}</span>
            <span v-if="file.size" class="muted">({{ file.size }} байт)</span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
