// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'
import { clearAccessToken, getAccessToken, setAccessToken } from './token'

describe('access token storage', () => {
  beforeEach(() => {
    clearAccessToken()
    localStorage.clear()
    sessionStorage.clear()
  })

  it('keeps the access token in memory only', () => {
    setAccessToken('access-token')

    expect(getAccessToken()).toBe('access-token')
    expect(localStorage.length).toBe(0)
    expect(sessionStorage.length).toBe(0)

    clearAccessToken()
    expect(getAccessToken()).toBe('')
  })
})
