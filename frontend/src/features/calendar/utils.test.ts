import { describe, expect, it } from 'vitest'
import { formatLongDate, fromISODate, toISODate } from './utils'

describe('calendar utils', () => {
  it('formats a Date as local YYYY-MM-DD', () => {
    expect(toISODate(new Date(2026, 10, 17))).toBe('2026-11-17')
  })

  it('parses YYYY-MM-DD to a local midnight Date', () => {
    const d = fromISODate('2026-11-17')
    expect(d.getFullYear()).toBe(2026)
    expect(d.getMonth()).toBe(10) // November = index 10
    expect(d.getDate()).toBe(17)
  })

  it('round-trips without timezone drift', () => {
    expect(toISODate(fromISODate('2026-01-05'))).toBe('2026-01-05')
  })

  it('formats a long, human-friendly date', () => {
    expect(formatLongDate('2026-11-17')).toContain('Nov 17')
  })
})
