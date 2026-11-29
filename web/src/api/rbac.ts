import http from './http'
import type {
  AuditItem,
  DeptNode,
  PermissionNode,
  RoleItem,
  UserItem,
} from './types'

export interface PageResult<T> {
  total: number
  list: T[]
}

export const userApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<UserItem>>('/users', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/users', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/users/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/users/${id}`)
  },
  setStatus(id: number, status: number) {
    return http.put<never, Record<string, never>>(`/users/${id}/status`, {
      status,
    })
  },
  resetPassword(id: number, password: string) {
    return http.put<never, Record<string, never>>(`/users/${id}/password`, {
      password,
    })
  },
  setRoles(id: number, roles: string[]) {
    return http.put<never, Record<string, never>>(`/users/${id}/roles`, {
      roles,
    })
  },
  setDepts(id: number, deptIds: number[]) {
    return http.put<never, Record<string, never>>(`/users/${id}/depts`, {
      deptIds,
    })
  },
}

export const roleApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<RoleItem>>('/roles', { params })
  },
  get(id: number) {
    return http.get<never, { role: RoleItem }>(`/roles/${id}`)
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/roles', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/roles/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/roles/${id}`)
  },
  setPermissions(id: number, permissionCodes: string[]) {
    return http.put<never, Record<string, never>>(`/roles/${id}/permissions`, {
      permissionCodes,
    })
  },
  setDataScope(id: number, dataScopeType: string, deptIds: number[]) {
    return http.put<never, Record<string, never>>(`/roles/${id}/data-scope`, {
      dataScopeType,
      deptIds,
    })
  },
}

export const permissionApi = {
  tree() {
    return http.get<never, { list: PermissionNode[] }>('/permissions/tree')
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/permissions', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/permissions/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/permissions/${id}`)
  },
}

export const deptApi = {
  tree() {
    return http.get<never, { list: DeptNode[] }>('/departments/tree')
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/departments', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/departments/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/departments/${id}`)
  },
  move(id: number, parentId: number) {
    return http.put<never, Record<string, never>>(`/departments/${id}/move`, {
      parentId,
    })
  },
}

export const auditApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<AuditItem>>('/audit-logs', { params })
  },
}
