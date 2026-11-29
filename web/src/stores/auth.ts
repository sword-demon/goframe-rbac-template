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
  }),
  getters: {
    loggedIn: () => Boolean(getAccessToken()),
  },
  actions: {
    async login(username: string, password: string) {
      const data = await authApi.login(username, password, 'web')
      setAccessToken(data.accessToken)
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
        } catch {
          return false
        }
      }
      try {
        await this.loadContext()
        return true
      } catch {
        clearAccessToken()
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
      } finally {
        clearAccessToken()
        this.user = null
        this.roles = []
        this.permissions = []
        this.menus = []
        this.bootstrapped = false
      }
    },
  },
})
