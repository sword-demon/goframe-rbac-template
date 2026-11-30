import {
  createMemoryHistory,
  createRouter,
  type RouteRecordRaw,
} from 'vue-router'
import { describe, expect, it } from 'vitest'
import type { MenuNode } from '../api/types'
import {
  buildDynamicRoutes,
  filterVisibleMenus,
  installMenuRoutes,
  resetMenuRoutes,
} from './dynamic'
import { catalogEntryForPath } from './catalog'

const Empty = { render: () => null }

const menus: MenuNode[] = [
  {
    id: 1,
    parentId: 0,
    name: '系统管理',
    path: '/system',
    component: 'Layout',
    icon: 'Setting',
    sort: 1,
    children: [
      {
        id: 2,
        parentId: 1,
        name: '用户管理',
        path: '/system/user',
        component: 'system/user/index',
        icon: 'User',
        sort: 1,
      },
    ],
  },
]

function testRouter() {
  const routes: RouteRecordRaw[] = [
    {
      path: '/',
      name: 'layout',
      component: Empty,
      redirect: '/welcome',
      children: [{ path: 'welcome', name: 'welcome', component: Empty }],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: Empty },
  ]
  return createRouter({ history: createMemoryHistory(), routes })
}

describe('dynamic menu routes', () => {
  it('builds routes only for catalogued leaf menus', () => {
    const routes = buildDynamicRoutes(menus)

    expect(routes).toHaveLength(1)
    expect(routes[0].path).toBe('system/user')
    expect(routes[0].name).toBe('users')
    expect(routes[0].meta?.title).toBe('用户管理')
  })

  it('uses the menu component for paths added by administrators', () => {
    const routes = buildDynamicRoutes([
      {
        id: 3,
        parentId: 0,
        name: '报表',
        path: '/reports',
        component: 'system/user/index',
        icon: 'Document',
        sort: 2,
      },
    ])

    expect(routes).toHaveLength(1)
    expect(routes[0].path).toBe('reports')
    expect(routes[0].name).toBe('menu-3')
  })

  it('hides menus that cannot be installed as routes', () => {
    const visible = filterVisibleMenus([
      ...menus,
      {
        id: 9,
        parentId: 0,
        name: '未知页面',
        path: '/unknown',
        component: 'system/unknown/index',
        icon: 'Setting',
        sort: 9,
      },
    ])

    expect(visible).toHaveLength(1)
    expect(visible[0].children?.map((node) => node.path)).toEqual([
      '/system/user',
    ])
  })

  it('installs routes idempotently and removes them on reset', () => {
    const router = testRouter()

    expect(router.hasRoute('users')).toBe(false)
    expect(installMenuRoutes(router, menus)).toBe(true)
    expect(router.hasRoute('users')).toBe(true)
    expect(installMenuRoutes(router, menus)).toBe(false)

    resetMenuRoutes(router)
    expect(router.hasRoute('users')).toBe(false)
  })

  it('resolves catalog entries for guard decisions', () => {
    expect(catalogEntryForPath('/system/user')?.component).toBe(
      'system/user/index'
    )
    expect(catalogEntryForPath('/system/user/')?.name).toBe('users')
    expect(catalogEntryForPath('/unknown')).toBeUndefined()
  })
})
