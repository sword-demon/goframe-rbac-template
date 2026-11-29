import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('../views/Login.vue'),
    meta: { public: true },
  },
  {
    path: '/',
    component: () => import('../layout/AppLayout.vue'),
    redirect: '/welcome',
    children: [
      {
        path: 'welcome',
        name: 'welcome',
        component: () => import('../views/Welcome.vue'),
      },
      {
        path: 'profile',
        name: 'profile',
        component: () => import('../views/Profile.vue'),
      },
      {
        path: 'system/user',
        name: 'users',
        component: () => import('../views/system/UserList.vue'),
        meta: { permission: 'user:list' },
      },
      {
        path: 'system/role',
        name: 'roles',
        component: () => import('../views/system/RoleList.vue'),
        meta: { permission: 'role:list' },
      },
      {
        path: 'system/menu',
        name: 'menus',
        component: () => import('../views/system/MenuList.vue'),
        meta: { permission: 'permission:list' },
      },
      {
        path: 'system/dept',
        name: 'departments',
        component: () => import('../views/system/DeptList.vue'),
        meta: { permission: 'dept:list' },
      },
      {
        path: 'system/audit',
        name: 'audit',
        component: () => import('../views/system/AuditList.vue'),
        meta: { permission: 'audit:list' },
      },
    ],
  },
  {
    path: '/403',
    name: 'forbidden',
    component: () => import('../views/errors/Forbidden.vue'),
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('../views/errors/NotFound.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (to.meta.public) {
    if (to.path === '/login' && auth.loggedIn) {
      return { path: '/' }
    }
    return true
  }
  if (!auth.user) {
    const ok = await auth.bootstrap()
    if (!ok) {
      return { path: '/login', query: { redirect: to.fullPath } }
    }
  }
  if (auth.user?.mustChangePassword && to.path !== '/profile') {
    return { path: '/profile', query: { change: '1' } }
  }
  const permission = to.meta.permission as string | undefined
  if (permission && !auth.hasPermission(permission)) {
    return { path: '/403' }
  }
  return true
})

export default router
