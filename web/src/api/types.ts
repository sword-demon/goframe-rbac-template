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

/** Option row shared by rank and post options and by user assignment lists. */
export interface ReferenceOption {
  id: number
  code: string
  name: string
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
  rankId: number
  rankName: string
  postIds: number[]
  posts: ReferenceOption[]
  createdAt: string
}

export interface DictTypeItem {
  id: number
  code: string
  name: string
  status: number
  remark: string
  createdAt: string
}

export interface DictItem {
  id: number
  typeId: number
  label: string
  value: string
  sort: number
  tagColor: string
  isDefault: boolean
  status: number
  remark: string
  createdAt: string
}

export interface DictLookup {
  type: DictTypeItem
  items: DictItem[]
}

export interface ConfigItem {
  id: number
  key: string
  value: string
  valueType: 'string' | 'int' | 'bool' | 'json'
  group: string
  name: string
  remark: string
  builtin: boolean
  public: boolean
  createdAt: string
}

export interface PublicConfigItem {
  key: string
  valueType: string
  value: unknown
}

export interface RankItem {
  id: number
  code: string
  name: string
  sort: number
  status: number
  remark: string
  createdAt: string
}

export interface PostItem {
  id: number
  code: string
  name: string
  sort: number
  status: number
  remark: string
  createdAt: string
}

export interface RegionItem {
  code: string
  parentCode: string
  name: string
  level: number
  sort: number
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

/** One configured task: registry metadata, schedule and the last run summary. */
export interface JobItem {
  id: number
  code: string
  name: string
  /** 5-field cron, evaluated in UTC. */
  cronExpr: string
  enabled: boolean
  timeoutSeconds: number
  /** `skip` or `allow`. */
  overlapPolicy: string
  /** The code is no longer in the scheduler's registry, so it never runs. */
  orphaned: boolean
  /** Empty until the task has finished a run. */
  lastRunAt: string
  lastStatus: string
  lastDurationMs: number
  /** Upcoming trigger times in UTC; empty when the task is off or the cron is invalid. */
  nextRuns: string[]
  remark: string
}

/** One execution record, as the list and the detail both return it. */
export interface JobRunItem {
  id: number
  jobId: number
  jobCode: string
  /** `schedule` or `manual`. */
  triggerType: string
  /** `queued`/`running`/`success`/`failure`/`skipped`/`timeout`. */
  status: string
  operatorId: number
  queuedAt: string
  startedAt: string
  finishedAt: string
  durationMs: number
  claimedBy: string
  attempt: number
  errorMessage: string
  resultSummary: string
}

/** What a manual trigger answers: the queued record and an optional explanation. */
export interface JobTriggerResult {
  /** The execution the trigger queued; poll `/jobs/runs/{id}` for its outcome. */
  run: JobRunItem
  /** Set when the job is disabled, i.e. this run was asked for explicitly. */
  note: string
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

export interface PageResult<T> {
  total: number
  list: T[]
}

/** One rejected row of a failed import. */
export interface ImportRowError {
  /** The row number in the uploaded sheet; the header is row 1. */
  row: number
  /** The column label the problem belongs to. */
  column: string
  message: string
}

/** The body of a failed import: the reported rows and the total count. */
export interface ImportErrorData {
  errors: ImportRowError[]
  totalErrors: number
}
