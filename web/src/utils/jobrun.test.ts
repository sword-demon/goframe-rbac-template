import { describe, expect, it } from 'vitest'
import {
  formatDuration,
  jobStatusLabel,
  jobStatusTagType,
  overlapPolicyLabel,
  triggerTypeLabel,
} from './jobrun'

describe('job run presentation', () => {
  it('labels every status the scheduler writes', () => {
    for (const status of [
      'queued',
      'running',
      'success',
      'failure',
      'skipped',
      'timeout',
    ]) {
      expect(jobStatusLabel(status)).not.toBe(status)
      expect(jobStatusTagType(status)).toBeTruthy()
    }
  })

  it('passes an unknown status through instead of calling it a success', () => {
    expect(jobStatusLabel('exploded')).toBe('exploded')
    expect(jobStatusTagType('exploded')).toBe('warning')
  })

  it('marks failures, timeouts and skips distinctly', () => {
    expect(jobStatusTagType('success')).toBe('success')
    expect(jobStatusTagType('failure')).toBe('danger')
    expect(jobStatusTagType('timeout')).toBe('danger')
    expect(jobStatusTagType('skipped')).toBe('info')
  })

  it('labels how a run was triggered', () => {
    expect(triggerTypeLabel('schedule')).toBe('定时')
    expect(triggerTypeLabel('manual')).toBe('手动')
    expect(triggerTypeLabel('unknown')).toBe('unknown')
  })

  it('labels both overlap policies and passes an unknown one through', () => {
    expect(overlapPolicyLabel('skip')).toContain('跳过')
    expect(overlapPolicyLabel('allow')).toBe('允许并发')
    expect(overlapPolicyLabel('explode')).toBe('explode')
  })

  it('switches duration units at one second', () => {
    expect(formatDuration(0)).toBe('0 ms')
    expect(formatDuration(37)).toBe('37 ms')
    expect(formatDuration(1000)).toBe('1.0 s')
    expect(formatDuration(12650)).toBe('12.7 s')
  })
})
