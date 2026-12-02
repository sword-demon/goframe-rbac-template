import http from '../http'
import type { PageResult } from '../types'

export interface DemoItem {
  id: number
  name: string
  status: number
  sort: number
  remark: string
  createdAt?: string
}

export const demoApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<DemoItem>>('/demos', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/demos', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/demos/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/demos/${id}`)
  },
}
