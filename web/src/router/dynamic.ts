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

export function buildDynamicRoutes(menus: MenuNode[]): RouteRecordRaw[] {
  return filterInstallableMenus(menus).routes
}

function filterInstallableMenus(menus: MenuNode[]): {
  routes: RouteRecordRaw[]
  visible: MenuNode[]
} {
  const routes: RouteRecordRaw[] = []
  const seen = new Set<string>()

  const visit = (nodes: MenuNode[]): MenuNode[] => {
    const kept: MenuNode[] = []
    for (const node of nodes) {
      const path = normalizeRoutePath(node.path)
      const entry = catalogEntryForPath(path)
      const component =
        componentForMenu(node.component) ??
        (entry ? componentForMenu(entry.component) : undefined)
      const children = node.children?.length ? visit(node.children) : []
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
      if (component || children.length) {
        kept.push({ ...node, children: children.length ? children : undefined })
      }
    }
    return kept
  }

  return { routes, visible: visit(menus) }
}

export function filterVisibleMenus(menus: MenuNode[]): MenuNode[] {
  return filterInstallableMenus(menus).visible
}

function signatureOf(routes: RouteRecordRaw[]): string {
  return JSON.stringify(
    routes.map((route) => [route.name, route.path, route.meta?.title ?? ''])
  )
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
