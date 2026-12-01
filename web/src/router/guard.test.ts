import type { RouteLocationNormalized } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import type { MenuNode, UserInfo } from '../api/types'
import { createAuthGuard, type GuardAuth } from './guard'

const user: UserInfo = {
  id: 1,
  username: 'alice',
  nickname: 'Alice',
  mustChangePassword: false,
}

const menus: MenuNode[] = [
  {
    id: 2,
    parentId: 1,
    name: '用户管理',
    path: '/system/user',
    component: 'system/user/index',
    icon: 'User',
    sort: 1,
  },
]

function makeAuth(overrides: Partial<GuardAuth> = {}): GuardAuth {
  return {
    user,
    menus: [],
    loggedIn: true,
    bootstrap: vi.fn().mockResolvedValue(true),
    ...overrides,
  }
}

function location(
  path: string,
  overrides: Partial<RouteLocationNormalized> = {}
): RouteLocationNormalized {
  return {
    path,
    fullPath: path,
    hash: '',
    query: {},
    params: {},
    name: undefined,
    matched: [],
    meta: {},
    redirectedFrom: undefined,
    ...overrides,
  } as RouteLocationNormalized
}

describe('auth route guard', () => {
  it('sends logged-in users away from the login page', async () => {
    const guard = createAuthGuard(
      () => makeAuth(),
      () => false
    )

    await expect(
      guard(location('/login', { meta: { public: true } }))
    ).resolves.toEqual({ path: '/' })
  })

  it('redirects to login when bootstrap cannot restore the session', async () => {
    const auth = makeAuth({
      user: null,
      loggedIn: false,
      bootstrap: vi.fn().mockResolvedValue(false),
    })
    const install = vi.fn(() => false)
    const guard = createAuthGuard(() => auth, install)

    await expect(guard(location('/system/user'))).resolves.toEqual({
      path: '/login',
      query: { redirect: '/system/user' },
    })
    expect(install).not.toHaveBeenCalled()
  })

  it('forces a password change before other pages', async () => {
    const guard = createAuthGuard(
      () => makeAuth({ user: { ...user, mustChangePassword: true } }),
      () => false
    )

    await expect(guard(location('/welcome'))).resolves.toEqual({
      path: '/profile',
      query: { change: '1' },
    })
  })

  it('returns 403 for a known route that is not installed', async () => {
    const guard = createAuthGuard(
      () => makeAuth(),
      () => false
    )

    await expect(
      guard(location('/system/user', { name: 'not-found' }))
    ).resolves.toEqual({ path: '/403' })
  })

  it('returns 403 for a generated route that is not installed', async () => {
    const guard = createAuthGuard(
      () => makeAuth(),
      () => false
    )

    await expect(
      guard(location('/system/codegen-fixture', { name: 'not-found' }))
    ).resolves.toEqual({ path: '/403' })
  })

  it('re-enters the URL after installing dynamic routes', async () => {
    const auth = makeAuth({ menus })
    const guard = createAuthGuard(
      () => auth,
      () => true
    )

    await expect(
      guard(location('/system/user', { name: 'not-found' }))
    ).resolves.toEqual({
      path: '/system/user',
      query: {},
      hash: '',
      replace: true,
    })
  })

  it('allows static routes with a restored session', async () => {
    const guard = createAuthGuard(
      () => makeAuth(),
      () => false
    )

    await expect(guard(location('/welcome'))).resolves.toBe(true)
  })
})
