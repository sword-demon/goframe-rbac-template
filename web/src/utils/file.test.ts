import { describe, expect, it } from 'vitest'
import { fileTimestamp } from './file'

describe('file helpers', () => {
  it('stamps a file name with the local time', () => {
    const stamp = fileTimestamp(new Date(2026, 0, 2, 3, 4, 5))
    expect(stamp).toBe('20260102030405')
  })

  it('pads every part of the stamp', () => {
    const stamp = fileTimestamp(new Date(2026, 8, 9, 10, 11, 12))
    expect(stamp).toBe('20260909101112')
  })
})
