import http from '../http'
import type { PageResult } from '../types'

export interface ContractItem {
  id: number
  name: string
  counterparty: string
  amount: number
  status: number
  contractItem: ContractItemItem[]
  contractAttachment: ContractAttachmentItem[]
  createdAt?: string
}

// ContractItemItem is one ContractItem row of its master.
export interface ContractItemItem {
  id: number
  name: string
  qty: number
  price: number
  sort: number
}

// ContractAttachmentItem is one ContractAttachment row of its master.
export interface ContractAttachmentItem {
  id: number
  fileName: string
  phone: string
}

export const contractApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<ContractItem>>('/contracts', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/contracts', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/contracts/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/contracts/${id}`)
  },
}
