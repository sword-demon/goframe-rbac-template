import { describe, expect, it, vi } from 'vitest'
import { createTokenRefresher } from './refresh'

describe('createTokenRefresher', () => {
  it('shares one in-flight refresh across concurrent callers', async () => {
    const refresh = vi
      .fn()
      .mockResolvedValueOnce('first')
      .mockResolvedValueOnce('second')
    const refresher = createTokenRefresher(refresh)

    const first = refresher()
    const second = refresher()

    await expect(Promise.all([first, second])).resolves.toEqual([
      'first',
      'first',
    ])
    expect(refresh).toHaveBeenCalledTimes(1)

    await expect(refresher()).resolves.toBe('second')
    expect(refresh).toHaveBeenCalledTimes(2)
  })

  it('clears the in-flight promise after failure so the next call retries', async () => {
    const refresh = vi
      .fn()
      .mockRejectedValueOnce(new Error('expired'))
      .mockResolvedValueOnce('ok')
    const refresher = createTokenRefresher(refresh)

    const first = refresher()
    const second = refresher()

    await expect(first).rejects.toThrow('expired')
    await expect(second).rejects.toThrow('expired')
    expect(refresh).toHaveBeenCalledTimes(1)

    await expect(refresher()).resolves.toBe('ok')
    expect(refresh).toHaveBeenCalledTimes(2)
  })
})
