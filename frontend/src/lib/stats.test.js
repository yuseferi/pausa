import { describe, it, expect } from 'vitest'
import {
  breaksOnDay,
  computeStreak,
  formatBreakDuration,
  formatDayRange,
  hasAnyActivity,
  shortMonthDay,
  summarizeDays,
  weekdayLabel,
} from './stats'

const day = (date, overrides = {}) => ({
  date,
  taken: 0,
  skipped: 0,
  postponed: 0,
  natural: 0,
  breakSeconds: 0,
  ...overrides,
})

describe('stats helpers', () => {
  it('counts taken and natural breaks but not skips', () => {
    expect(breaksOnDay(day('2026-01-01', { taken: 2, natural: 1, skipped: 5 }))).toBe(3)
    expect(breaksOnDay(null)).toBe(0)
  })

  it('detects any activity across days', () => {
    expect(hasAnyActivity([day('2026-01-01'), day('2026-01-02')])).toBe(false)
    expect(hasAnyActivity([day('2026-01-01', { skipped: 1 })])).toBe(true)
    expect(hasAnyActivity([])).toBe(false)
  })

  it('summarizes a range', () => {
    const days = [
      day('2026-01-01', { taken: 2, natural: 1, breakSeconds: 120 }),
      day('2026-01-02', { skipped: 1, postponed: 2 }),
      day('2026-01-03', { taken: 1, breakSeconds: 20 }),
    ]
    expect(summarizeDays(days)).toEqual({
      taken: 3,
      natural: 1,
      skipped: 1,
      postponed: 2,
      breaks: 4,
      breakSeconds: 140,
      activeDays: 2,
    })
  })

  it('computes a streak ending today', () => {
    const days = [
      day('2026-01-01', { taken: 1 }),
      day('2026-01-02', { taken: 1 }),
      day('2026-01-03', { skipped: 1 }),
      day('2026-01-04', { natural: 1 }),
      day('2026-01-05', { taken: 2 }),
    ]
    // Jan 3 gap breaks the older run; Jan 4-5 are consecutive.
    expect(computeStreak(days)).toBe(2)
  })

  it('keeps a streak alive when today has no break yet', () => {
    const days = [
      day('2026-01-01', { taken: 1 }),
      day('2026-01-02', { taken: 1 }),
      day('2026-01-03'), // today, still quiet
    ]
    expect(computeStreak(days)).toBe(2)
  })

  it('returns zero for empty history or no breaks', () => {
    expect(computeStreak([])).toBe(0)
    expect(computeStreak([day('2026-01-01'), day('2026-01-02')])).toBe(0)
  })

  it('formats break durations', () => {
    expect(formatBreakDuration(0)).toBe('0m')
    expect(formatBreakDuration(20)).toBe('20s')
    expect(formatBreakDuration(60)).toBe('1m')
    expect(formatBreakDuration(125)).toBe('2m 5s')
    expect(formatBreakDuration(3600)).toBe('1h')
    expect(formatBreakDuration(3660)).toBe('1h 1m')
  })

  it('formats day labels without UTC shifts', () => {
    expect(weekdayLabel('2026-01-04')).toBe('Sun') // 2026-01-04 is a Sunday
    expect(shortMonthDay('2026-01-04')).toBe('Jan 4')
    expect(weekdayLabel('')).toBe('')
    expect(
      formatDayRange([day('2026-01-01'), day('2026-01-07')])
    ).toBe('Jan 1 – Jan 7')
    expect(formatDayRange([day('2026-01-01')])).toBe('Jan 1')
    expect(formatDayRange([])).toBe('')
  })
})
