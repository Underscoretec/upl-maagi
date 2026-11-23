import { describe, it, expect, vi, beforeAll, afterAll } from 'vitest'

// ---------------------------------------------------------------------------
// Mock vue-i18n before importing the module under test.
// We exercise the "passed locale" path in most tests, which doesn't call
// useI18n(). The mock is present so the import itself doesn't throw.
// ---------------------------------------------------------------------------
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    locale: { value: 'en' },
  }),
}))

import { formatCalendarDate, formatTimestamp, formatMonthYear } from '../date'

// ---------------------------------------------------------------------------
// Timezone fixture: override process.env.TZ to simulate Pacific time so we
// can confirm UTC-pinned calendar dates don't shift to the previous day.
// ---------------------------------------------------------------------------
const ORIGINAL_TZ = process.env.TZ

beforeAll(() => {
  process.env.TZ = 'America/Los_Angeles'
})

afterAll(() => {
  process.env.TZ = ORIGINAL_TZ
})

// ---------------------------------------------------------------------------
// formatCalendarDate
// ---------------------------------------------------------------------------

describe('formatCalendarDate', () => {
  it('formats 2026-01-01T00:00:00Z as French date (Jan 1, not Dec 31)', () => {
    const result = formatCalendarDate('2026-01-01T00:00:00Z', { locale: 'fr' })
    // Must show January 1st — not December 31st — even in Pacific (UTC-8)
    expect(result).toContain('2026')
    expect(result).toContain('1')
    // Should contain French month abbreviation for January
    expect(result).toMatch(/janv/i)
  })

  it('formats 2026-01-01T00:00:00Z as English date (Jan 1, not Dec 31)', () => {
    const result = formatCalendarDate('2026-01-01T00:00:00Z', { locale: 'en' })
    expect(result).toContain('2026')
    expect(result).toContain('1')
    expect(result).toMatch(/Jan/i)
  })

  it('does not show Dec 31 when formatting 2026-01-01 midnight UTC in Pacific TZ', () => {
    const result = formatCalendarDate('2026-01-01T00:00:00Z', { locale: 'en' })
    // "Dec 31" would be the wrong result from a local-tz shift
    expect(result).not.toMatch(/Dec.*31|31.*Dec/i)
    expect(result).not.toMatch(/déc.*31|31.*déc/i)
  })

  it('returns "-" for null', () => {
    expect(formatCalendarDate(null)).toBe('-')
  })

  it('returns "-" for undefined', () => {
    expect(formatCalendarDate(undefined)).toBe('-')
  })

  it('returns "-" for empty string', () => {
    expect(formatCalendarDate('')).toBe('-')
  })

  it('returns "-" for invalid date string', () => {
    expect(formatCalendarDate('not-a-date')).toBe('-')
  })

  it('accepts a Date object', () => {
    const d = new Date('2026-06-15T00:00:00Z')
    const result = formatCalendarDate(d, { locale: 'en' })
    expect(result).toContain('2026')
    expect(result).toContain('15')
  })

  it('formats a mid-month date correctly', () => {
    const result = formatCalendarDate('2026-03-15T00:00:00Z', { locale: 'fr' })
    expect(result).toContain('15')
    expect(result).toContain('2026')
    expect(result).toMatch(/mars/i)
  })
})

// ---------------------------------------------------------------------------
// formatTimestamp — uses LOCAL timezone (Pacific in this test run)
// A midnight-UTC instant becomes the previous day in Pacific (UTC-8)
// ---------------------------------------------------------------------------

describe('formatTimestamp', () => {
  it('shows local time for a real instant (midnight UTC = evening Pacific)', () => {
    // 2026-01-01T00:00:00Z = 2025-12-31T16:00:00 in Pacific (UTC-8)
    const result = formatTimestamp('2026-01-01T00:00:00Z', { locale: 'en' })
    // The local date in Pacific is Dec 31, 2025
    expect(result).toMatch(/Dec.*31.*2025|31.*Dec.*2025/i)
    // Should include time component
    expect(result).toMatch(/\d{1,2}:\d{2}/)
  })

  it('returns "-" for null', () => {
    expect(formatTimestamp(null)).toBe('-')
  })

  it('returns "-" for undefined', () => {
    expect(formatTimestamp(undefined)).toBe('-')
  })

  it('returns "-" for invalid date string', () => {
    expect(formatTimestamp('garbage')).toBe('-')
  })
})

// ---------------------------------------------------------------------------
// formatMonthYear
// ---------------------------------------------------------------------------

describe('formatMonthYear', () => {
  it('returns month and year without a day (French)', () => {
    const result = formatMonthYear('2026-01-01T00:00:00Z', { locale: 'fr' })
    expect(result).toContain('2026')
    expect(result).toMatch(/janv/i)
    // Must not contain a day digit followed by whitespace at the start
    expect(result).not.toMatch(/^\d+\s/)
  })

  it('returns month and year without a day (English)', () => {
    const result = formatMonthYear('2026-01-01T00:00:00Z', { locale: 'en' })
    expect(result).toContain('2026')
    expect(result).toMatch(/Jan/i)
  })

  it('returns "-" for null', () => {
    expect(formatMonthYear(null)).toBe('-')
  })
})
