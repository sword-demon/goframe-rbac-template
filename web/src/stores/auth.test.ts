import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { authApi } from '../api/auth'
import { clearAccessToken, getAccessToken } from '../api/token'
import type { LoginData } from '../api/types'
import { useAuthStore } from './auth'

const loginData: LoginData = {
  accessToken: 'access-token',
  expiresIn: 1800,
  mustChangePassword: false,
  user: {
    id: 1,
    username: 'alice',
    nickname: 'Alice',
    mustChangePassword: false,
  },
}

describe('auth store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    clearAccessToken()
    vi.restoreAllMocks()
  })

  it('clears the session when loading context fails after login', async () => {
    vi.spyOn(authApi, 'login').mockResolvedValue(loginData)
    vi.spyOn(authApi, 'me').mockRejectedValue(new Error('forbidden'))

    const auth = useAuthStore()

    await expect(auth.login('alice', 'secret')).rejects.toThrow('forbidden')
    expect(auth.loggedIn).toBe(false)
    expect(auth.user).toBeNull()
    expect(getAccessToken()).toBe('')
  })

  it('does not let a stale context failure strand an authenticated session', async () => {
    vi.spyOn(authApi, 'refresh').mockResolvedValue({
      accessToken: 'refreshed',
      expiresIn: 1800,
    })
    vi.spyOn(authApi, 'me').mockRejectedValue(new Error('menus forbidden'))

    const auth = useAuthStore()

    await expect(auth.bootstrap()).resolves.toBe(false)
    expect(auth.loggedIn).toBe(false)
    expect(getAccessToken()).toBe('')
  })

  it('keeps the session when logout API fails', async () => {
    vi.spyOn(authApi, 'login').mockResolvedValue(loginData)
    vi.spyOn(authApi, 'me').mockResolvedValue({
      user: loginData.user,
      roles: ['super_admin'],
      permissions: [],
    })
    vi.spyOn(authApi, 'menus').mockResolvedValue({ list: [] })
    vi.spyOn(authApi, 'logout').mockRejectedValue(new Error('network'))

    const auth = useAuthStore()
    await auth.login('alice', 'secret')
    await auth.logout()

    expect(auth.loggedIn).toBe(false)
    expect(auth.user).toBeNull()
  })

  it('restores a temporary-password session without requesting menus', async () => {
    vi.spyOn(authApi, 'refresh').mockResolvedValue({
      accessToken: 'refreshed',
      expiresIn: 1800,
    })
    vi.spyOn(authApi, 'me').mockResolvedValue({
      user: { ...loginData.user, mustChangePassword: true },
      roles: [],
      permissions: [],
    })
    const menus = vi.spyOn(authApi, 'menus')

    const auth = useAuthStore()

    await expect(auth.bootstrap()).resolves.toBe(true)
    expect(auth.loggedIn).toBe(true)
    expect(auth.user?.mustChangePassword).toBe(true)
    expect(menus).not.toHaveBeenCalled()
  })
})
