import { describe, it, expect } from 'vitest'
import {
  CHANGE_REASON_MAX_LENGTH,
  CHANGE_REASON_MIN_LENGTH,
  isValidChangeReason,
  requestChangeReason,
  resolveChangeReason,
  useChangeReason,
  validateChangeReason,
} from '../useChangeReason'

describe('validateChangeReason', () => {
  it('requires a non-blank text', () => {
    expect(validateChangeReason('')).toBe('required')
    expect(validateChangeReason('    ')).toBe('required')
    expect(validateChangeReason(null)).toBe('required')
    expect(validateChangeReason(undefined)).toBe('required')
  })

  it('enforces the minimum length on the trimmed text', () => {
    expect(validateChangeReason('abcd')).toBe('tooShort')
    expect(validateChangeReason('  abcd  ')).toBe('tooShort')
    expect(validateChangeReason('abcde')).toBe('ok')
    expect(CHANGE_REASON_MIN_LENGTH).toBe(5)
  })

  it('enforces the maximum length', () => {
    expect(validateChangeReason('a'.repeat(CHANGE_REASON_MAX_LENGTH))).toBe('ok')
    expect(validateChangeReason('a'.repeat(CHANGE_REASON_MAX_LENGTH + 1))).toBe('tooLong')
    expect(isValidChangeReason('a'.repeat(501))).toBe(false)
  })
})

describe('requestChangeReason', () => {
  it('opens the dialog state with the request and resolves with the trimmed reason', async () => {
    const { state } = useChangeReason()
    const p = requestChangeReason({ kind: 'reset', summary: 'Reset X' })
    expect(state.open).toBe(true)
    expect(state.request.kind).toBe('reset')
    expect(state.request.summary).toBe('Reset X')
    resolveChangeReason('  Rent policy changed  ')
    await expect(p).resolves.toBe('Rent policy changed')
    expect(state.open).toBe(false)
  })

  it('resolves null on cancel so the caller aborts the write', async () => {
    const p = requestChangeReason({ summary: 'x' })
    resolveChangeReason(null)
    await expect(p).resolves.toBeNull()
  })

  it('never resolves an invalid reason (too short is treated as a cancel)', async () => {
    const p = requestChangeReason()
    resolveChangeReason('ab')
    await expect(p).resolves.toBeNull()
  })

  it('cancels an unanswered request when a newer one supersedes it', async () => {
    const first = requestChangeReason({ summary: 'first' })
    const second = requestChangeReason({ summary: 'second' })
    await expect(first).resolves.toBeNull()
    resolveChangeReason('valid reason')
    await expect(second).resolves.toBe('valid reason')
  })
})
