import http from '../http'
import type { PageResult } from '../types'

export interface ContactItem {
  id: number
  name: string
  code: string
  phone: string
  level: string
  status: number
  sort: number
  deptId: number
  publishedAt: string
  createdAt?: string
}

export const contactApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<ContactItem>>('/contacts', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/contacts', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/contacts/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/contacts/${id}`)
  },
  importTemplate() {
    return http.get<never, Blob>('/contacts/import-template', { responseType: 'blob' })
  },
  import(file: File) {
    const data = new FormData()
    data.append('file', file)
    return http.post<never, { imported: number }>('/contacts/import', data)
  },
  exportData(params: Record<string, unknown>) {
    return http.get<never, Blob>('/contacts/export', { params, responseType: 'blob' })
  },
  batchDelete(ids: number[]) {
    return http.post<never, { affected: number }>('/contacts/batch-delete', { ids })
  },
  batchUpdate(ids: number[], status: number) {
    return http.post<never, { affected: number }>('/contacts/batch-update', { ids, status })
  },
}
