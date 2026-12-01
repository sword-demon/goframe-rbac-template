import http from './http'
import type {
  AuditItem,
  ConfigItem,
  DeptNode,
  DictItem,
  DictTypeItem,
  JobItem,
  JobRunItem,
  JobTriggerResult,
  PermissionNode,
  PostItem,
  PublicConfigItem,
  RankItem,
  ReferenceOption,
  RegionItem,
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

/**
 * The scheduler's management surface. Reading needs `job:list`, editing needs
 * `job:update`, and a manual trigger is its own permission (`job:run`).
 */
export const jobApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<JobItem>>('/jobs', { params })
  },
  runs(params: Record<string, unknown>) {
    return http.get<never, PageResult<JobRunItem>>('/jobs/runs', { params })
  },
  run(id: number) {
    return http.get<never, { run: JobRunItem }>(`/jobs/runs/${id}`)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, { job: JobItem }>(`/jobs/${id}`, data)
  },
  /** Next three triggers of an expression the editor has not saved yet. */
  preview(cron: string) {
    return http.get<never, { nextRuns: string[] }>('/jobs/preview', {
      params: { cron },
    })
  },
  /** Queues one execution right away; the scheduler claims it (ADR-0023). */
  trigger(id: number) {
    return http.post<never, JobTriggerResult>(`/jobs/${id}/run`, {})
  },
}

export const dictApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<DictTypeItem>>('/dicts', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/dicts', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/dicts/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/dicts/${id}`)
  },
  items(typeId: number) {
    return http.get<never, { list: DictItem[] }>(`/dicts/${typeId}/items`)
  },
  createItem(typeId: number, data: Record<string, unknown>) {
    return http.post<never, { id: number }>(`/dicts/${typeId}/items`, data)
  },
  updateItem(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/dict-items/${id}`, data)
  },
  removeItem(id: number) {
    return http.delete<never, Record<string, never>>(`/dict-items/${id}`)
  },
}

export const configApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<ConfigItem>>('/configs', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/configs', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/configs/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/configs/${id}`)
  },
  publicValues() {
    return http.get<never, { list: PublicConfigItem[] }>('/configs/public')
  },
}

export const rankApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<RankItem>>('/ranks', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/ranks', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/ranks/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/ranks/${id}`)
  },
  options() {
    return http.get<never, { list: ReferenceOption[] }>('/ranks/options')
  },
}

export const postApi = {
  list(params: Record<string, unknown>) {
    return http.get<never, PageResult<PostItem>>('/posts', { params })
  },
  create(data: Record<string, unknown>) {
    return http.post<never, { id: number }>('/posts', data)
  },
  update(id: number, data: Record<string, unknown>) {
    return http.put<never, Record<string, never>>(`/posts/${id}`, data)
  },
  remove(id: number) {
    return http.delete<never, Record<string, never>>(`/posts/${id}`)
  },
  options() {
    return http.get<never, { list: ReferenceOption[] }>('/posts/options')
  },
}

export const regionApi = {
  children(parentCode?: string) {
    return http.get<never, { list: RegionItem[] }>('/regions', {
      params: parentCode ? { parentCode } : {},
    })
  },
  get(code: string) {
    return http.get<never, { region: RegionItem }>(
      `/regions/${encodeURIComponent(code)}`
    )
  },
}
