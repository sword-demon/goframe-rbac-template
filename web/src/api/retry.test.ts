import type { AxiosError, AxiosRequestConfig } from 'axios'
import { describe, expect, it, vi } from 'vitest'
import { createTokenRefresher } from './refresh'
import { createUnauthorizedRetryHandler } from './retry'
import type { ApiResponse } from './types'

function unauthorized(
  url: string,
  config: Record<string, unknown> = {}
): AxiosError<ApiResponse<unknown>> {
  return {
    config: { url, headers: {}, ...config },
    response: {
      status: 401,
      data: {
        code: 'AUTH_TOKEN_INVALID',
        message: 'expired',
        data: null,
      },
    },
  } as unknown as AxiosError<ApiResponse<unknown>>
}

function handlerOptions(
  overrides: Partial<Parameters<typeof createUnauthorizedRetryHandler>[0]> = {}
) {
  return {
    refresh: vi.fn().mockResolvedValue('fresh-token'),
    retry: vi.fn(async (config: AxiosRequestConfig) => config.headers),
    clearToken: vi.fn(),
    redirectToLogin: vi.fn(),
    ...overrides,
  }
}

describe('unauthorized retry handler', () => {
  it('queues concurrent 401 retries behind one refresh', async () => {
    let releaseRefresh!: (token: string) => void
    const refresh = vi.fn(
      () =>
        new Promise<string>((resolve) => {
          releaseRefresh = resolve
        })
    )
    const retry = vi.fn(async (config: AxiosRequestConfig) => config.headers)
    const handler = createUnauthorizedRetryHandler(
      handlerOptions({
        refresh: createTokenRefresher(refresh),
        retry,
      })
    )

    const first = handler(unauthorized('/users'))
    const second = handler(unauthorized('/roles'))

    expect(refresh).toHaveBeenCalledTimes(1)
    releaseRefresh('fresh-token')

    await expect(Promise.all([first, second])).resolves.toEqual([
      { Authorization: 'Bearer fresh-token' },
      { Authorization: 'Bearer fresh-token' },
    ])
    expect(retry).toHaveBeenCalledTimes(2)
  })

  it('does not refresh login or already-retried requests', async () => {
    const options = handlerOptions()
    const handler = createUnauthorizedRetryHandler(options)

    await expect(handler(unauthorized('/auth/login'))).rejects.toMatchObject({
      code: 'AUTH_TOKEN_INVALID',
    })
    await expect(
      handler(unauthorized('/users', { _retry: true }))
    ).rejects.toMatchObject({
      code: 'AUTH_TOKEN_INVALID',
    })
    expect(options.refresh).not.toHaveBeenCalled()
  })

  it('clears the session when refresh fails', async () => {
    const options = handlerOptions({
      refresh: vi.fn().mockRejectedValue(new Error('refresh failed')),
    })
    const handler = createUnauthorizedRetryHandler(options)

    await expect(handler(unauthorized('/users'))).rejects.toMatchObject({
      code: 'AUTH_TOKEN_INVALID',
    })
    expect(options.clearToken).toHaveBeenCalledTimes(1)
    expect(options.redirectToLogin).toHaveBeenCalledTimes(1)
    expect(options.retry).not.toHaveBeenCalled()
  })

  it('treats only exact auth paths as auth endpoints', async () => {
    const options = handlerOptions()
    const handler = createUnauthorizedRetryHandler(options)

    await expect(
      handler(unauthorized('/users?next=/auth/login'))
    ).resolves.toEqual({ Authorization: 'Bearer fresh-token' })
    expect(options.refresh).toHaveBeenCalledTimes(1)
  })

  it('reads the error body of a file download as text', async () => {
    const options = handlerOptions()
    const handler = createUnauthorizedRetryHandler(options)
    const body = JSON.stringify({
      code: 'VALIDATION_EXPORT_ROWS',
      message: '导出数据超出限制',
      data: null,
    })
    const error = {
      config: { url: '/contacts/export', headers: {} },
      response: { status: 422, data: new Blob([body]) },
    } as unknown as AxiosError<ApiResponse<unknown>>

    await expect(handler(error)).rejects.toMatchObject({
      code: 'VALIDATION_EXPORT_ROWS',
    })
  })

  it('keeps the session when the retried request fails for a non-auth reason', async () => {
    const options = handlerOptions({
      retry: vi.fn().mockRejectedValue(new Error('server error')),
    })
    const handler = createUnauthorizedRetryHandler(options)

    await expect(handler(unauthorized('/users'))).rejects.toThrow(
      'server error'
    )
    expect(options.clearToken).not.toHaveBeenCalled()
    expect(options.redirectToLogin).not.toHaveBeenCalled()
  })
})
