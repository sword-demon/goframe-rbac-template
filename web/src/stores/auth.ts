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
      this.authenticated = true
      this.user = data.user
      await this.loadContext()
      return data
    },
    async loadContext() {
      const me = await authApi.me()
      this.user = me.user
      this.roles = me.roles
      this.permissions = me.permissions
      const menus = await authApi.menus()
      this.menus = menus.list
    },
    async bootstrap() {
      if (this.bootstrapped) {
        return Boolean(this.user)
      }
      this.bootstrapped = true
      if (!getAccessToken()) {
        try {
          const data = await authApi.refresh()
          setAccessToken(data.accessToken)
          this.authenticated = true
        } catch {
          return false
        }
      }
      try {
        await this.loadContext()
        return true
      } catch {
        clearAccessToken()
        this.authenticated = false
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
      } catch {
        // Local session state still has to be cleared when the API fails.
      } finally {
        clearAccessToken()
        this.authenticated = false
        this.user = null
        this.roles = []
        this.permissions = []
        this.menus = []
        this.bootstrapped = false
      }
    },
  },
})
