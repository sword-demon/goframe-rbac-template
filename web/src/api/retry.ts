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
  const path = String(url ?? '').split(/[?#]/, 1)[0] ?? ''
  return path === '/auth/login' || path === '/auth/refresh'
}

/**
 * Reads the body of a failed request. A file download asks for a blob, so its
 * error body arrives as one and has to be read as text before it can be
 * parsed.
 */
async function readErrorBody(
  data: unknown
): Promise<ApiResponse<unknown> | undefined> {
  if (!data) {
    return undefined
  }
  if (typeof Blob !== 'undefined' && data instanceof Blob) {
    const text = await data.text()
    try {
      return JSON.parse(text) as ApiResponse<unknown>
    } catch {
      return undefined
    }
  }
  return data as ApiResponse<unknown>
}

export function createUnauthorizedRetryHandler(
  options: UnauthorizedRetryOptions
) {
  return async (error: AxiosError<ApiResponse<unknown>>) => {
    const original = error.config as RetryableConfig | undefined
    const status = error.response?.status

    if (
      status === 401 &&
      original &&
      !original._retry &&
      !isAuthEndpoint(original.url)
    ) {
      original._retry = true
      let token: string
      try {
        token = await options.refresh()
      } catch {
        options.clearToken()
        options.redirectToLogin()
        const body = await readErrorBody(error.response?.data)
        if (body?.code) {
          throw new ApiError(body.code, body.message, status, body.data)
        }
        throw error
      }
      original.headers = {
        ...(original.headers ?? {}),
        Authorization: `Bearer ${token}`,
      }
      return await options.retry(original)
    }

    const body = await readErrorBody(error.response?.data)
    if (body?.code) {
      throw new ApiError(body.code, body.message, status, body.data)
    }
    throw error
  }
}
