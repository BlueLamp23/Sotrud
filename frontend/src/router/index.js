import { createRouter, createWebHistory } from 'vue-router'
import { useAuth } from '../stores/auth'

import LoginView from '../views/LoginView.vue'
import EmployeesView from '../views/EmployeesView.vue'
import EmployeeCardView from '../views/EmployeeCardView.vue'
import PositionsView from '../views/PositionsView.vue'
import ExportView from '../views/ExportView.vue'
import UsersView from '../views/UsersView.vue'
import NotFoundView from '../views/NotFoundView.vue'

const routes = [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
  { path: '/', redirect: { name: 'employees' } },
  {
    path: '/employees',
    name: 'employees',
    component: EmployeesView,
    meta: { title: 'Сотрудники' }
  },
  {
    path: '/employees/:id',
    name: 'employee',
    component: EmployeeCardView,
    props: true,
    meta: { title: 'Карточка сотрудника' }
  },
  {
    path: '/positions',
    name: 'positions',
    component: PositionsView,
    meta: { title: 'Должности' }
  },
  { path: '/export', name: 'export', component: ExportView, meta: { title: 'Экспорт' } },
  {
    path: '/users',
    name: 'users',
    component: UsersView,
    meta: { title: 'Пользователи', admin: true }
  },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView, meta: { public: true } }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  }
})

router.beforeEach(async (to) => {
  const auth = useAuth()
  await auth.restore()

  if (to.meta.public) {
    if (to.name === 'login' && auth.isAuthenticated.value) {
      return { name: 'employees' }
    }
    return true
  }

  if (!auth.isAuthenticated.value) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.admin && !auth.isAdmin.value) {
    return { name: 'employees' }
  }

  return true
})

router.afterEach((to) => {
  document.title = to.meta.title
    ? `${to.meta.title} · Учёт сотрудников`
    : 'Учёт сотрудников и должностей'
})

export default router
