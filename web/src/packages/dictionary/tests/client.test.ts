import { describe, expect, it, vi } from 'vitest'
import { createDictionaryClient } from '../index'
import type { DictLookup } from '../../../api/types'

function lookup(code: string, labels: string[]): DictLookup {
  return {
    type: {
      id: 1,
      code,
      name: code,
      status: 1,
      remark: '',
      createdAt: '',
    },
    items: labels.map((label, index) => ({
      id: index + 1,
      typeId: 1,
      label,
      value: String(index),
      sort: index,
      tagColor: '',
      isDefault: index === 0,
      status: 1,
      remark: '',
      createdAt: '',
    })),
  }
}

describe('dictionary client', () => {
  it('caches by code and deduplicates concurrent loads', async () => {
    const fetcher = vi.fn(async (code: string) => lookup(code, ['启用']))
    const client = createDictionaryClient(fetcher)

    const [first, second] = await Promise.all([
      client.load('status'),
      client.load('status'),
    ])
    expect(first.items[0].label).toBe('启用')
    expect(second).toBe(first)
    expect(fetcher).toHaveBeenCalledTimes(1)

    await client.load('status')
    expect(fetcher).toHaveBeenCalledTimes(1)
  })

  it('refreshes and clears cached entries', async () => {
    const fetcher = vi.fn(async (code: string) => lookup(code, ['旧值']))
    const client = createDictionaryClient(fetcher)

    await client.load('status')
    fetcher.mockImplementation(async (code: string) => lookup(code, ['新值']))
    const refreshed = await client.load('status', { refresh: true })
    expect(refreshed.items[0].label).toBe('新值')
    expect(fetcher).toHaveBeenCalledTimes(2)

    client.clear()
    await client.load('status')
    expect(fetcher).toHaveBeenCalledTimes(3)
  })

  it('does not cache failures', async () => {
    const fetcher = vi.fn(async (code: string): Promise<DictLookup> =>
      lookup(code, ['启用'])
    )
    fetcher.mockRejectedValueOnce(new Error('network'))
    const client = createDictionaryClient(fetcher)

    await expect(client.load('status')).rejects.toThrow('network')
    const result = await client.load('status')
    expect(result.items[0].label).toBe('启用')
    expect(fetcher).toHaveBeenCalledTimes(2)
  })

  it('resolves labels with a fallback', async () => {
    const client = createDictionaryClient(async (code) =>
      lookup(code, ['启用', '停用'])
    )
    expect(await client.label('status', '1')).toBe('停用')
    expect(await client.label('status', 'missing', '未知')).toBe('未知')
  })
})
