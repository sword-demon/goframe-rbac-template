export interface ApiResponse<T> {
  code: string
  message: string
  data: T
}

export interface UserInfo {
  id: number
  username: string
  nickname: string
  email?: string
  phone?: string
  mustChangePassword: boolean
}

export interface LoginData {
  accessToken: string
  expiresIn: number
  mustChangePassword: boolean
  user: UserInfo
}

export interface MeData {
  user: UserInfo
  roles: string[]
  permissions: string[]
}

export interface MenuNode {
  id: number
  parentId: number
  name: string
  path: string
  component: string
  icon: string
  sort: number
  children?: MenuNode[]
}

export interface UserItem {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  status: number
  mustChangePassword: boolean
  roles: string[]
  deptIds: number[]
  createdAt: string
}

export interface RoleItem {
  id: number
  code: string
  name: string
  description: string
  status: number
  dataScopeType: string
  permissionCodes?: string[]
  deptIds?: number[]
}

export interface PermissionNode {
  id: number
  parentId: number
  type: 'menu' | 'button' | 'api'
  code: string
  name: string
  path: string
  component: string
  icon: string
  sort: number
  visible: number
  status: number
  children?: PermissionNode[]
}

export interface DeptNode {
  id: number
  parentId: number
  name: string
  code: string
  sort: number
  status: number
  children?: DeptNode[]
}

export interface AuditItem {
  id: number
  actorId: number
  actorUsername: string
  action: string
  resource: string
  resourceId: string
  result: string
  ip: string
  userAgent: string
  requestId: string
  detail: string
  createdAt: string
}
