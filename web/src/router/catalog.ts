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
  'system/dict/index': () => import('../views/system/DictList.vue'),
  'system/config/index': () => import('../views/system/ConfigList.vue'),
  'system/rank/index': () => import('../views/system/RankList.vue'),
  'system/post/index': () => import('../views/system/PostList.vue'),
  'system/region/index': () => import('../views/system/RegionList.vue'),
  'system/job/index': () => import('../views/system/JobList.vue'),
}

// Generated modules follow the `system/<module>/index.vue` convention and
// register themselves by dropping a view into the tree; no central map edit.
// The glob is deliberately narrow so hand-written views (login, profile,
// errors, dialogs) stay outside the installable allow-list. The static map
// above stays first so existing catalog entries keep winning.
const generatedViews = import.meta.glob(
  '../views/system/*/index.vue'
) as Record<string, RouteComponent>

function componentKeyForViewPath(path: string): string {
  return path.replace(/^\.\.\/views\//, '').replace(/\.vue$/, '')
}

const generatedComponents: Record<string, RouteComponent> = {}
for (const [path, component] of Object.entries(generatedViews)) {
  generatedComponents[componentKeyForViewPath(path)] = component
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
  {
    path: '/system/dict',
    name: 'dicts',
    component: 'system/dict/index',
  },
  {
    path: '/system/config',
    name: 'configs',
    component: 'system/config/index',
  },
  {
    path: '/system/rank',
    name: 'ranks',
    component: 'system/rank/index',
  },
  {
    path: '/system/post',
    name: 'posts',
    component: 'system/post/index',
  },
  {
    path: '/system/region',
    name: 'regions',
    component: 'system/region/index',
  },
  {
    path: '/system/job',
    name: 'jobs',
    component: 'system/job/index',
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

// generatedComponentForPath recognizes a generated module's menu path before
// its menu is installed. Generated modules use `system/<module>/index.vue`, so
// `/system/<module>` maps to that view. The static catalog stays first.
export function generatedComponentForPath(path: string): string | undefined {
  const normalized = normalizeRoutePath(path)
  if (!normalized.startsWith('/system/')) {
    return undefined
  }
  const component = `${normalized.slice(1)}/index`
  return generatedComponents[component] ? component : undefined
}

export function componentForMenu(
  component: string
): RouteComponent | undefined {
  return components[component] ?? generatedComponents[component]
}
