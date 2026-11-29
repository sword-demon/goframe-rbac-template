import http from './http'
import type { LoginData, MeData, MenuNode, UserInfo } from './types'

export const authApi = {
  login(username: string, password: string, deviceName: string) {
    return http.post<never, LoginData>('/auth/login', {
      username,
      password,
      deviceName,
    })
  },
  refresh() {
    return http.post<never, { accessToken: string; expiresIn: number }>(
      '/auth/refresh'
    )
  },
  logout() {
    return http.post<never, Record<string, never>>('/auth/logout')
  },
  me() {
    return http.get<never, MeData>('/auth/me')
  },
  menus() {
    return http.get<never, { list: MenuNode[] }>('/menus/routes')
  },
  profile() {
    return http.get<never, { user: UserInfo }>('/profile')
  },
  updateProfile(data: { nickname: string; email: string; phone: string }) {
    return http.put<never, Record<string, never>>('/profile', data)
  },
  changePassword(oldPassword: string, newPassword: string) {
    return http.put<never, Record<string, never>>('/profile/password', {
      oldPassword,
      newPassword,
    })
  },
}
