import http from '../http'
import type { PageResult } from '../types'

export interface CategoryItem {
  id: number
  name: string
  parentId: number
  sort: number
  status: number
  children?: CategoryItem[]
  createdAt?: string
}

export const categoryApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<CategoryItem>>('/categorys', { params })
  },
  tree() {
    return http.get<never, { list: CategoryItem[] }>('/categorys/tree')
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/categorys', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/categorys/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/categorys/${id}`)
  },
}
