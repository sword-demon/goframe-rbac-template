// Following one execution the admin just triggered.
//
// A manual trigger only queues a row: the scheduler claims it within a couple of
// seconds and then reports the outcome on the same record (ADR-0023). The UI has to
// poll that id, and it has to stop: a task whose claim never happens (scheduler
// down) must not leave a spinner on the screen forever, so polling is bounded and
// reports "still pending" instead of pretending a result.

import type { JobRunItem } from '../api/types'
import { formatDuration, jobStatusLabel } from './jobrun'

/** Statuses a run never leaves. Mirrors sys_job_run's terminal values. */
export const TERMINAL_RUN_STATUSES = [
  'success',
  'failure',
  'skipped',
  'timeout',
] as const

/** Attempts one trigger polls before it gives up on seeing the outcome. */
export const DEFAULT_POLL_ATTEMPTS = 30

/** Delay between two polls: the claim loop wakes every 2 seconds. */
export const DEFAULT_POLL_INTERVAL_MS = 1000

/** True when the run has already decided how it ended. */
export function isTerminalRunStatus(status: string): boolean {
  return (TERMINAL_RUN_STATUSES as readonly string[]).includes(status)
}

export interface PollRunOptions {
  attempts?: number
  intervalMs?: number
  /** Delay between two fetches; tests pass a no-op so they do not wait. */
  sleep?: (ms: number) => Promise<void>
  /** Called with every fetched state, so the caller can show `running` meanwhile. */
  onPoll?: (run: JobRunItem) => void
}

export interface PollRunResult {
  /** The last state that was fetched, terminal or not. */
  run: JobRunItem
  /** True when the bounded polling ran out before the run finished. */
  pending: boolean
}

/**
 * Fetches one run until it reaches a terminal status or the attempt budget is
 * spent. The first fetch happens immediately, so a run that already finished (or
 * never queued) answers without waiting a full interval.
 */
export async function pollRun(
  runId: number,
  fetchRun: (id: number) => Promise<JobRunItem>,
  options: PollRunOptions = {}
): Promise<PollRunResult> {
  const attempts = Math.max(1, options.attempts ?? DEFAULT_POLL_ATTEMPTS)
  const intervalMs = Math.max(0, options.intervalMs ?? DEFAULT_POLL_INTERVAL_MS)
  const sleep = options.sleep ?? wait
  let run: JobRunItem | undefined
  for (let attempt = 0; attempt < attempts; attempt += 1) {
    run = await fetchRun(runId)
    options.onPoll?.(run)
    if (isTerminalRunStatus(run.status)) {
      return { run, pending: false }
    }
    if (attempt < attempts - 1) {
      await sleep(intervalMs)
    }
  }
  // attempts >= 1 guarantees a value here.
  return { run: run as JobRunItem, pending: true }
}

export type RunOutcomeKind = 'success' | 'error' | 'warning' | 'info'

export interface RunOutcome {
  kind: RunOutcomeKind
  text: string
}

/**
 * Turns a finished run into the sentence the operator sees. A skipped run is not a
 * failure: it means the previous execution of the same task had not finished, so it
 * is reported as a warning with that reason instead of an error without one.
 */
export function runOutcome(run: JobRunItem): RunOutcome {
  switch (run.status) {
    case 'success':
      return {
        kind: 'success',
        text: `执行成功，耗时 ${formatDuration(run.durationMs)}`,
      }
    case 'failure':
      return { kind: 'error', text: `执行失败：${reason(run)}` }
    case 'timeout':
      return { kind: 'error', text: `执行超时：${reason(run)}` }
    case 'skipped':
      return { kind: 'warning', text: `已跳过：${overlapReason(run)}` }
    default:
      return {
        kind: 'info',
        text: `执行状态：${jobStatusLabel(run.status)}`,
      }
  }
}

/** The failure reason, or a plain statement when the record carries none. */
function reason(run: JobRunItem): string {
  return run.errorMessage || '未记录原因'
}

/**
 * Why a trigger was dropped. The scheduler writes `overlap` as the summary of a run
 * it refused to start while the same task was executing; anything else is shown as
 * the scheduler wrote it, rather than guessed at.
 */
function overlapReason(run: JobRunItem): string {
  if (run.resultSummary === 'overlap') {
    return '上一轮执行尚未结束，按重叠策略未启动'
  }
  return run.resultSummary || '任务正在执行中'
}

function wait(ms: number): Promise<void> {
  return new Promise((resolve) => {
    setTimeout(resolve, ms)
  })
}
