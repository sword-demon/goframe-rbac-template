import axios, { type AxiosError, type AxiosRequestConfig } from 'axios'
import { clearAccessToken, getAccessToken, setAccessToken } from './token'
import type { ApiResponse } from './types'

export class ApiError extends Error {
  code: string
  status?: number

  constructor(code: string, message: string, status?: number) {
    super(message)
    this.code = code
    this.status = status
  }
}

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

let refreshPromise: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  if (!refreshPromise) {
    refreshPromise = refreshClient
      .post<ApiResponse<{ accessToken: string }>>('/auth/refresh')
      .then((response) => {
        const token = response.data.data.accessToken
        setAccessToken(token)
        return token
      })
      .finally(() => {
        refreshPromise = null
      })
  }
  return refreshPromise
}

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
  async (error: AxiosError<ApiResponse<unknown>>) => {
    const original = error.config as
      (AxiosRequestConfig & { _retry?: boolean }) | undefined
    const status = error.response?.status
    const body = error.response?.data
    if (
      status === 401 &&
      original &&
      !original._retry &&
      !String(original.url).includes('/auth/login') &&
      !String(original.url).includes('/auth/refresh')
    ) {
      original._retry = true
      try {
        const token = await refreshAccessToken()
        original.headers = {
          ...(original.headers ?? {}),
          Authorization: `Bearer ${token}`,
        }
        return http(original)
      } catch {
        clearAccessToken()
        if (window.location.pathname !== '/login') {
          window.location.href = '/login'
        }
      }
    }
    if (body?.code) {
      return Promise.reject(new ApiError(body.code, body.message, status))
    }
    return Promise.reject(error)
  }
)

export default http
