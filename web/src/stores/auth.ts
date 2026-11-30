import { defineStore } from 'pinia'
import { authApi } from '../api/auth'
import { clearAccessToken, getAccessToken, setAccessToken } from '../api/token'
import type { MenuNode, UserInfo } from '../api/types'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as UserInfo | null,
    roles: [] as string[],
    permissions: [] as string[],
    menus: [] as MenuNode[],
    bootstrapped: false,
    authenticated: false,
  }),
  getters: {
    loggedIn: (state) => state.authenticated,
  },
  actions: {
    async login(username: string, password: string) {
      const data = await authApi.login(username, password, 'web')
      setAccessToken(data.accessToken)
      this.user = data.user
      try {
        await this.loadContext()
      } catch (error) {
        this.resetSession()
        throw error
      }
      this.authenticated = true
      return data
    },
    async loadContext() {
      const me = await authApi.me()
      this.user = me.user
      this.roles = me.roles
      this.permissions = me.permissions
      if (!me.user.mustChangePassword) {
        const menus = await authApi.menus()
        this.menus = menus.list
      } else {
        this.menus = []
      }
    },
    async bootstrap() {
      if (this.bootstrapped) {
        return Boolean(this.user)
      }
      this.bootstrapped = true
      try {
        if (!getAccessToken()) {
          const data = await authApi.refresh()
          setAccessToken(data.accessToken)
        }
        await this.loadContext()
        this.authenticated = true
        return true
      } catch {
        this.resetSession()
        return false
      }
    },
    hasPermission(code: string) {
      return (
        this.roles.includes('super_admin') || this.permissions.includes(code)
      )
    },
    async logout() {
      try {
        await authApi.logout()
      } catch (error) {
        console.warn(
          '[auth] logout request failed; clearing local session',
          error
        )
      }
      this.resetSession()
      this.bootstrapped = false
    },
    resetSession() {
      clearAccessToken()
      this.authenticated = false
      this.user = null
      this.roles = []
      this.permissions = []
      this.menus = []
    },
  },
})
