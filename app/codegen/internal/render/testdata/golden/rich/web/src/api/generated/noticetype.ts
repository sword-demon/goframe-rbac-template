import http from '../http'
import type { PageResult } from '../types'

export interface NoticeTypeItem {
  id: number
  name: string
  code: string
  phone: string
  level: string
  status: number
  publishedAt: string
  createdAt?: string
}

export const noticeTypeApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<NoticeTypeItem>>('/notice-types', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/notice-types', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/notice-types/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/notice-types/${id}`)
  },
}
