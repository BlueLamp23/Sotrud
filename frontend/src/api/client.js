// Единственное место, где живёт fetch
// Задачи: подставить токен, разобрать JSON, перевести ошибку сервера
// на русский и сообщить приложению, что сессия истекла

const TOKEN_KEY = 'sotrud.token'

let token = localStorage.getItem(TOKEN_KEY) || ''
let unauthorizedHandler = null

export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export function getToken() {
  return token
}

export function setToken(value) {
  token = value || ''
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

/** Приложение подписывается здесь, чтобы уметь разлогинить при 401. */
export function setUnauthorizedHandler(handler) {
  unauthorizedHandler = handler
}

// Сообщения, которые сервер отдаёт в поле error
const SERVER_MESSAGES = {
  'validation error': 'Проверьте заполнение полей: есть недопустимые значения.',
  'invalid status': 'Недопустимый статус сотрудника.',
  'invalid credentials': 'Неверный логин или пароль.',
  'not found': 'Запись не найдена. Возможно, её уже удалили.',
  'position has active appointments': 'На эту должность назначены сотрудники, удалить нельзя.',
  'email already taken': 'Такой email уже указан у другого сотрудника.',
  'employee already has an active appointment': 'У сотрудника уже есть активное назначение.',
  'login already taken': 'Такой логин уже занят.',
  forbidden: 'Недостаточно прав для этого действия.',
  unauthorized: 'Нужно войти в систему.',
  'missing token': 'Нужно войти в систему.',
  'invalid token': 'Сессия истекла, войдите заново.',
  'invalid token format': 'Сессия истекла, войдите заново.',
  'invalid json': 'Сервер не смог прочитать данные формы.'
}

const STATUS_MESSAGES = {
  0: 'Нет связи с сервером. Проверьте, что он запущен на порту 8080.',
  400: 'Сервер отклонил данные: проверьте поля формы.',
  401: 'Нужно войти в систему.',
  403: 'Недостаточно прав для этого действия.',
  404: 'Запись не найдена.',
  409: 'Действие конфликтует с текущими данными.',
  500: 'Ошибка на сервере. Попробуйте ещё раз.'
}

function humanize(serverMessage, status) {
  if (serverMessage && SERVER_MESSAGES[serverMessage]) {
    return SERVER_MESSAGES[serverMessage]
  }
  if (serverMessage) {
    return serverMessage
  }
  return STATUS_MESSAGES[status] || 'Не удалось выполнить запрос.'
}

async function readJson(response) {
  const text = await response.text()
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

/**
 * @param {string} method
 * @param {string} path
 * @param {{body?: object, auth?: boolean}} options
 */
export async function request(method, path, options = {}) {
  const { body, auth = true } = options
  const headers = {}

  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }
  if (auth && token) {
    headers.Authorization = `Bearer ${token}`
  }

  let response
  try {
    response = await fetch(path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body)
    })
  } catch {
    throw new ApiError(0, STATUS_MESSAGES[0])
  }

  if (response.status === 401 && !path.startsWith('/api/login')) {
    if (typeof unauthorizedHandler === 'function') unauthorizedHandler()
  }

  if (response.status === 204) {
    return null
  }

  const data = await readJson(response)

  if (!response.ok) {
    throw new ApiError(response.status, humanize(data && data.error, response.status))
  }

  return data
}

/** Скачивание готового файла (для экспорта). */
export async function requestBlob(path) {
  let response
  try {
    response = await fetch(path, {
      headers: token ? { Authorization: `Bearer ${token}` } : {}
    })
  } catch {
    throw new ApiError(0, STATUS_MESSAGES[0])
  }

  if (!response.ok) {
    const data = await readJson(response)
    throw new ApiError(response.status, humanize(data && data.error, response.status))
  }

  return response.blob()
}
