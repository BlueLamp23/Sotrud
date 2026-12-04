// Конкретные вызовы API: только пути и тела запросов
// Всё остальное (токен, разбор ошибок), в client.js

import { request, requestBlob } from './client'

// Сессия
export function login(loginValue, password) {
  return request('POST', '/api/login', {
    auth: false,
    body: { login: loginValue, password }
  })
}

export function logout() {
  return request('POST', '/api/logout')
}

export function me() {
  return request('GET', '/api/me')
}

// Сотрудники
export function listEmployees(params = {}) {
  const query = new URLSearchParams()
  if (params.search) query.set('search', params.search)
  if (params.status) query.set('status', params.status)
  if (params.positionId) query.set('position_id', String(params.positionId))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return request('GET', `/api/employees${suffix}`)
}

export function getEmployee(id) {
  return request('GET', `/api/employees/${id}`)
}

export function createEmployee(payload) {
  return request('POST', '/api/employees', { body: payload })
}

export function updateEmployee(id, payload) {
  return request('PUT', `/api/employees/${id}`, { body: payload })
}

export function deleteEmployee(id) {
  return request('DELETE', `/api/employees/${id}`)
}

// Должности
export function listPositions() {
  return request('GET', '/api/positions')
}

export function createPosition(payload) {
  return request('POST', '/api/positions', { body: payload })
}

export function updatePosition(id, payload) {
  return request('PUT', `/api/positions/${id}`, { body: payload })
}

export function deletePosition(id) {
  return request('DELETE', `/api/positions/${id}`)
}

// Назначения
export function getHistory(employeeId) {
  return request('GET', `/api/employees/${employeeId}/history`)
}

export function assignPosition(employeeId, positionId, startDate) {
  return request('POST', '/api/appointments', {
    body: { employee_id: employeeId, position_id: positionId, start_date: startDate }
  })
}

export function unassignPosition(employeeId, endDate) {
  return request('POST', `/api/appointments/${employeeId}/unassign`, {
    body: { end_date: endDate }
  })
}

// Пользователи (только администратор)
export function createUser(payload) {
  return request('POST', '/api/register', { body: payload })
}

// Экспорт
export function exportStatus() {
  return request('GET', '/api/export')
}

export function exportFormat(format) {
  return requestBlob(`/api/export?format=${encodeURIComponent(format)}`)
}
