import type { NavigationGuardReturn, RouteLocationNormalized } from 'vue-router'
import type { MenuNode, UserInfo } from '../api/types'
import { catalogEntryForPath, generatedComponentForPath } from './catalog'

export interface GuardAuth {
  user: UserInfo | null
  menus: MenuNode[]
  loggedIn: boolean
  bootstrap(): Promise<boolean>
}

export type MenuRouteInstaller = (menus: MenuNode[]) => boolean
export type AuthGuard = (
  to: RouteLocationNormalized
) => Promise<NavigationGuardReturn>

export function createAuthGuard(
  getAuth: () => GuardAuth,
  installRoutes: MenuRouteInstaller
): AuthGuard {
  return async (to) => {
    const auth = getAuth()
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

    const changed = installRoutes(auth.menus)
    if (changed && to.name === 'not-found') {
      return {
        path: to.path,
        query: to.query,
        hash: to.hash,
        replace: true,
      }
    }
    if (
      to.name === 'not-found' &&
      (catalogEntryForPath(to.path) || generatedComponentForPath(to.path))
    ) {
      return { path: '/403' }
    }
    return true
  }
}
