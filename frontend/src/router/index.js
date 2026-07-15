import { createRouter, createWebHashHistory } from 'vue-router'
import { GetCurrentUser, CheckFirstRun } from '../../bindings/aoi/services/authservice'
import { authState, appState } from '../state/index.js'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      name: 'Home',
      component: () => import('../views/Home.vue'),
      children: [
        {
          path: '',
          name: 'Dashboard',
          component: () => import('../views/Dashboard.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'watcher',
          name: 'Watcher',
          component: () => import('../views/Watcher.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'generator',
          name: 'Generator',
          component: () => import('../views/Generator.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'setting',
          name: 'Setting',
          component: () => import('../views/Setting.vue'),
          meta: { requiresAuth: true }
        }
      ],
      meta: { requiresAuth: true }
    },
    {
      path: '/register',
      name: 'Register',
      component: () => import('../views/Register.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/login',
      name: 'Login',
      component: () => import('../views/Login.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/passcode',
      name: 'Passcode',
      component: () => import('../views/Passcode.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/initialize',
      name: 'Initialize',
      component: () => import('../views/Initialize.vue'),
      meta: { requiresAuth: false }
    }
  ]
})

const firstRun = await CheckFirstRun()
appState.isFirstRun = firstRun

router.beforeEach(async (to) => {
  if (appState.isFirstRun && to.path !== '/passcode') {
    console.log('First run, redirecting to passcode')
    return '/passcode'
  }
  const isAuthenticated = authState.user !== null
  if (to.meta.requiresAuth && !isAuthenticated) {
    return '/login'
  }
  return true
})

export default router
