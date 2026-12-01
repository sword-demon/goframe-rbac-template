import { describe, expect, it } from 'vitest'
import type { JobRunItem } from '../api/types'
import {
  isTerminalRunStatus,
  pollRun,
  runOutcome,
  TERMINAL_RUN_STATUSES,
} from './jobpoll'

/** A run record with the fields the poller and the outcome read. */
function run(status: string, overrides: Partial<JobRunItem> = {}): JobRunItem {
  return {
    id: 7,
    jobId: 3,
    jobCode: 'system.heartbeat',
    triggerType: 'manual',
    status,
    operatorId: 1,
    queuedAt: '2026-01-01 00:00:00',
    startedAt: '',
    finishedAt: '',
    durationMs: 0,
    claimedBy: '',
    attempt: 1,
    errorMessage: '',
    resultSummary: '',
    ...overrides,
  }
}

/** Serves the given statuses in order, repeating the last one. */
function fetcher(statuses: string[]) {
  const calls: number[] = []
  const fetchRun = async (id: number) => {
    calls.push(id)
    return run(statuses[Math.min(calls.length - 1, statuses.length - 1)])
  }
  return { fetchRun, calls }
}

const noSleep = async () => {}

describe('job run polling', () => {
  it('treats only the four finished statuses as terminal', () => {
    for (const status of TERMINAL_RUN_STATUSES) {
      expect(isTerminalRunStatus(status)).toBe(true)
    }
    expect(isTerminalRunStatus('queued')).toBe(false)
    expect(isTerminalRunStatus('running')).toBe(false)
    expect(isTerminalRunStatus('exploded')).toBe(false)
  })

  it('polls until the run finishes, following queued -> running -> success', async () => {
    const { fetchRun, calls } = fetcher(['queued', 'running', 'success'])
    const result = await pollRun(42, fetchRun, { sleep: noSleep })
    expect(result.pending).toBe(false)
    expect(result.run.status).toBe('success')
    expect(calls).toEqual([42, 42, 42])
  })

  it('stops on the first terminal status instead of polling again', async () => {
    const { fetchRun, calls } = fetcher(['success'])
    const result = await pollRun(1, fetchRun, { sleep: noSleep })
    expect(result.pending).toBe(false)
    expect(calls).toHaveLength(1)
  })

  it('gives up after the attempt budget and reports the run as pending', async () => {
    const { fetchRun, calls } = fetcher(['queued', 'running'])
    const result = await pollRun(1, fetchRun, { attempts: 3, sleep: noSleep })
    expect(result.pending).toBe(true)
    expect(result.run.status).toBe('running')
    expect(calls).toHaveLength(3)
  })

  it('waits between attempts but not after the last one', async () => {
    const delays: number[] = []
    const { fetchRun } = fetcher(['queued', 'queued', 'success'])
    await pollRun(1, fetchRun, {
      attempts: 5,
      intervalMs: 250,
      sleep: async (ms) => {
        delays.push(ms)
      },
    })
    expect(delays).toEqual([250, 250])
  })
})

describe('job run outcome', () => {
  it('reports a success with its duration', () => {
    const outcome = runOutcome(run('success', { durationMs: 12650 }))
    expect(outcome.kind).toBe('success')
    expect(outcome.text).toContain('12.7 s')
  })

  it('reports a failure with the reason the scheduler recorded', () => {
    const outcome = runOutcome(
      run('failure', { errorMessage: 'task "x" is not registered' })
    )
    expect(outcome.kind).toBe('error')
    expect(outcome.text).toContain('task "x" is not registered')
  })

  it('states when a failure carries no reason instead of showing nothing', () => {
    const outcome = runOutcome(run('failure'))
    expect(outcome.kind).toBe('error')
    expect(outcome.text).toContain('未记录原因')
  })

  it('reports a timeout as an error', () => {
    const outcome = runOutcome(
      run('timeout', { errorMessage: 'context deadline exceeded' })
    )
    expect(outcome.kind).toBe('error')
    expect(outcome.text).toContain('超时')
  })

  it('explains a skipped run with the overlap reason, as a warning', () => {
    const outcome = runOutcome(run('skipped', { resultSummary: 'overlap' }))
    expect(outcome.kind).toBe('warning')
    expect(outcome.text).toContain('未启动')
  })

  it('passes an unknown status through without calling it a success', () => {
    const outcome = runOutcome(run('exploded'))
    expect(outcome.kind).toBe('info')
    expect(outcome.text).toContain('exploded')
  })
})
