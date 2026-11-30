import axios from 'axios'
import { ApiError } from './errors'
import { createTokenRefresher } from './refresh'
import { createUnauthorizedRetryHandler } from './retry'
import { clearAccessToken, getAccessToken, setAccessToken } from './token'
import type { ApiResponse } from './types'

const http = axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
  timeout: 15000,
})

const refreshClient = axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
  timeout: 15000,
})

const refreshAccessToken = createTokenRefresher(async () => {
  const response =
    await refreshClient.post<ApiResponse<{ accessToken: string }>>(
      '/auth/refresh'
    )
  const token = response.data.data.accessToken
  setAccessToken(token)
  return token
})

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResponse<unknown>
    if (body && typeof body.code === 'string') {
      if (body.code !== 'OK') {
        return Promise.reject(
          new ApiError(body.code, body.message, response.status)
        )
      }
      return body.data
    }
    return response.data
  },
  createUnauthorizedRetryHandler({
    refresh: refreshAccessToken,
    retry: (config) => http(config),
    clearToken: clearAccessToken,
    redirectToLogin: () => {
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    },
  })
)

export default http
