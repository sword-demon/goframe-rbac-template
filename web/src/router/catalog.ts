import type { RouteComponent } from 'vue-router'

export interface CatalogEntry {
  path: string
  name: string
  component: string
}

const components: Record<string, RouteComponent> = {
  'system/user/index': () => import('../views/system/UserList.vue'),
  'system/role/index': () => import('../views/system/RoleList.vue'),
  'system/menu/index': () => import('../views/system/MenuList.vue'),
  'system/dept/index': () => import('../views/system/DeptList.vue'),
  'system/audit/index': () => import('../views/system/AuditList.vue'),
}

const catalog: CatalogEntry[] = [
  {
    path: '/system/user',
    name: 'users',
    component: 'system/user/index',
  },
  {
    path: '/system/role',
    name: 'roles',
    component: 'system/role/index',
  },
  {
    path: '/system/menu',
    name: 'menus',
    component: 'system/menu/index',
  },
  {
    path: '/system/dept',
    name: 'departments',
    component: 'system/dept/index',
  },
  {
    path: '/system/audit',
    name: 'audit',
    component: 'system/audit/index',
  },
]

const byPath = new Map(catalog.map((entry) => [entry.path, entry]))

export function normalizeRoutePath(path: string): string {
  const withoutQuery = path.split('?')[0] ?? ''
  const trimmed =
    withoutQuery.length > 1 ? withoutQuery.replace(/\/+$/, '') : withoutQuery
  if (!trimmed) {
    return '/'
  }
  return trimmed.startsWith('/') ? trimmed : `/${trimmed}`
}

export function catalogEntryForPath(path: string): CatalogEntry | undefined {
  return byPath.get(normalizeRoutePath(path))
}

export function componentForMenu(
  component: string
): RouteComponent | undefined {
  return components[component]
}
