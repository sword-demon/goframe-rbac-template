import type { Router } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { resetMenuRoutes } from './dynamic'

export async function logoutAndReset(router: Router) {
  const auth = useAuthStore()
  await auth.logout()
  resetMenuRoutes(router)
  await router.push('/login')
}
