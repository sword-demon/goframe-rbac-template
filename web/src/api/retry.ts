import type { AxiosError, AxiosRequestConfig } from 'axios'
import { ApiError } from './errors'
import type { ApiResponse } from './types'

type RetryableConfig = AxiosRequestConfig & { _retry?: boolean }

export interface UnauthorizedRetryOptions {
  refresh: () => Promise<string>
  retry: (config: AxiosRequestConfig) => Promise<unknown>
  clearToken: () => void
  redirectToLogin: () => void
}

function isAuthEndpoint(url?: string): boolean {
  const value = String(url)
  return value.includes('/auth/login') || value.includes('/auth/refresh')
}

export function createUnauthorizedRetryHandler(
  options: UnauthorizedRetryOptions
) {
  return async (error: AxiosError<ApiResponse<unknown>>) => {
    const original = error.config as RetryableConfig | undefined
    const status = error.response?.status
    const body = error.response?.data

    if (
      status === 401 &&
      original &&
      !original._retry &&
      !isAuthEndpoint(original.url)
    ) {
      original._retry = true
      try {
        const token = await options.refresh()
        original.headers = {
          ...(original.headers ?? {}),
          Authorization: `Bearer ${token}`,
        }
        return await options.retry(original)
      } catch {
        options.clearToken()
        options.redirectToLogin()
      }
    }

    if (body?.code) {
      throw new ApiError(body.code, body.message, status)
    }
    throw error
  }
}
