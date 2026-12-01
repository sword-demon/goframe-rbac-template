// Presentation of the scheduler's vocabulary (sys_job_run.status and
// trigger_type). The values are mirrored from the migration rather than guessed,
// so an unknown one is shown as-is instead of being silently mapped to "success".

export type TagType = 'success' | 'danger' | 'warning' | 'info' | 'primary'

const statusLabels: Record<string, string> = {
  queued: '排队中',
  running: '执行中',
  success: '成功',
  failure: '失败',
  skipped: '跳过',
  timeout: '超时',
}

const statusTypes: Record<string, TagType> = {
  queued: 'warning',
  running: 'primary',
  success: 'success',
  failure: 'danger',
  skipped: 'info',
  timeout: 'danger',
}

const triggerLabels: Record<string, string> = {
  schedule: '定时',
  manual: '手动',
}

const overlapPolicyLabels: Record<string, string> = {
  skip: '跳过（上次未结束则跳过本次）',
  allow: '允许并发',
}

/** Human label for a run status; unknown values pass through. */
export function jobStatusLabel(status: string): string {
  return statusLabels[status] ?? status
}

/** Tag colour for a run status: failures and timeouts stand out, skips do not. */
export function jobStatusTagType(status: string): TagType {
  return statusTypes[status] ?? 'warning'
}

/** Human label for how a run was triggered; unknown values pass through. */
export function triggerTypeLabel(triggerType: string): string {
  return triggerLabels[triggerType] ?? triggerType
}

/** Human label for an overlap policy; an unknown value passes through. */
export function overlapPolicyLabel(policy: string): string {
  return overlapPolicyLabels[policy] ?? policy
}

/** Renders a duration in the unit an operator reads fastest. */
export function formatDuration(durationMs: number): string {
  if (!durationMs) {
    return '0 ms'
  }
  if (durationMs < 1000) {
    return `${durationMs} ms`
  }
  return `${(durationMs / 1000).toFixed(1)} s`
}
