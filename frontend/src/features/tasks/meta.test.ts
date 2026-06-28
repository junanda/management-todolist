import { describe, expect, it } from 'vitest'
import { formatDate, priorityMeta, statusMeta, tagClass } from './meta'

describe('task meta', () => {
  it('formats an ISO date as a short label', () => {
    expect(formatDate('2026-11-17')).toBe('Nov 17')
  })

  it('returns the original string for an invalid date', () => {
    expect(formatDate('not-a-date')).toBe('not-a-date')
  })

  it('picks a deterministic chip color per tag', () => {
    expect(tagClass('Work')).toBe(tagClass('Work'))
  })

  it('maps statuses to display labels', () => {
    expect(statusMeta.not_started.label).toBe('To Do')
    expect(statusMeta.in_progress.label).toBe('In Progress')
    expect(statusMeta.done.label).toBe('Done')
  })

  it('maps priorities to display labels', () => {
    expect(priorityMeta.high.label).toBe('High')
    expect(priorityMeta.low.label).toBe('Low')
  })
})
