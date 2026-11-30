import http from '../../api/http'
import type { DictLookup } from '../../api/types'
import { createDictionaryClient } from './lib/client'

export { createDictionaryClient } from './lib/client'
export type { DictionaryClient, DictionaryFetcher } from './lib/client'

export const dictionary = createDictionaryClient((code) =>
  http.get<never, DictLookup>(`/dicts/${encodeURIComponent(code)}`)
)
