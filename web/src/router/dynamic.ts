import type { RouteRecordRaw, Router } from 'vue-router'
import type { MenuNode } from '../api/types'
import {
  catalogEntryForPath,
  componentForMenu,
  normalizeRoutePath,
} from './catalog'

interface InstalledRoutes {
  signature: string
  names: string[]
}

const installedByRouter = new WeakMap<Router, InstalledRoutes>()

const reservedPaths = new Set([
  '/',
  '/login',
  '/profile',
  '/welcome',
  '/403',
  '/404',
])

export function buildDynamicRoutes(menus: MenuNode[]): RouteRecordRaw[] {
  const routes: RouteRecordRaw[] = []
  const seen = new Set<string>()

  const visit = (nodes: MenuNode[]) => {
    for (const node of nodes) {
      const path = normalizeRoutePath(node.path)
      if (reservedPaths.has(path)) {
        continue
      }
      const entry = catalogEntryForPath(path)
      const component =
        componentForMenu(node.component) ??
        (entry ? componentForMenu(entry.component) : undefined)
      if (!component && node.component !== 'Layout') {
        console.warn(
          `[router] menu ${node.path} uses unknown component ${node.component}`
        )
      }
      if (component && !seen.has(path)) {
        seen.add(path)
        routes.push({
          path: path.replace(/^\//, ''),
          name: entry?.name ?? `menu-${node.id}`,
          component,
          meta: {
            title: node.name,
          },
        })
      }
      if (node.children?.length) {
        visit(node.children)
      }
    }
  }

  visit(menus)
  return routes
}

function signatureOf(routes: RouteRecordRaw[]): string {
  return routes
    .map(
      (route) =>
        `${String(route.name)}|${route.path}|${route.meta?.title ?? ''}|${componentKey(route.component)}`
    )
    .join('\n')
}

function componentKey(component: RouteRecordRaw['component']): string {
  if (typeof component === 'object' && component !== null) {
    return String((component as { name?: string }).name ?? '')
  }
  return String(component ?? '')
}

export function installMenuRoutes(router: Router, menus: MenuNode[]): boolean {
  const next = buildDynamicRoutes(menus)
  const nextSignature = signatureOf(next)
  const current = installedByRouter.get(router)
  if (current?.signature === nextSignature) {
    return false
  }

  for (const name of current?.names ?? []) {
    if (router.hasRoute(name)) {
      router.removeRoute(name)
    }
  }

  const names: string[] = []
  for (const route of next) {
    if (typeof route.name !== 'string') {
      continue
    }
    router.addRoute('layout', route)
    names.push(route.name)
  }
  installedByRouter.set(router, { signature: nextSignature, names })
  return true
}

export function resetMenuRoutes(router: Router): void {
  const current = installedByRouter.get(router)
  for (const name of current?.names ?? []) {
    if (router.hasRoute(name)) {
      router.removeRoute(name)
    }
  }
  installedByRouter.delete(router)
}
