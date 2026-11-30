import type { DictItem, DictLookup } from '../../../api/types'

export type DictionaryFetcher = (code: string) => Promise<DictLookup>

export interface DictionaryClient {
  load(code: string, options?: { refresh?: boolean }): Promise<DictLookup>
  items(code: string): Promise<DictItem[]>
  label(code: string, value: string, fallback?: string): Promise<string>
  clear(code?: string): void
}

export function createDictionaryClient(
  fetcher: DictionaryFetcher
): DictionaryClient {
  const cache = new Map<string, Promise<DictLookup>>()

  function load(
    code: string,
    options: { refresh?: boolean } = {}
  ): Promise<DictLookup> {
    if (options.refresh) {
      cache.delete(code)
    }
    const cached = cache.get(code)
    if (cached) {
      return cached
    }
    const pending = fetcher(code).catch((error: unknown) => {
      cache.delete(code)
      throw error
    })
    cache.set(code, pending)
    return pending
  }

  const client: DictionaryClient = {
    load,
    async items(code) {
      const lookup = await load(code)
      return lookup.items
    },
    async label(code, value, fallback) {
      const items = await client.items(code)
      return (
        items.find((item) => item.value === value)?.label ?? fallback ?? value
      )
    },
    clear(code) {
      if (code === undefined) {
        cache.clear()
        return
      }
      cache.delete(code)
    },
  }
  return client
}
