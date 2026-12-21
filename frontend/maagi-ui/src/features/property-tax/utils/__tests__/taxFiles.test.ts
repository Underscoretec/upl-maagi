import { describe, expect, it } from 'vitest'
import {
  activeNotice,
  instalmentTone,
  liveInstalments,
  noticeLines,
  noticeTotal,
  selectableYears,
  type DgiNotice,
  type FiscalYear,
  type Instalment
} from '../taxFiles'

const notice = (status: DgiNotice['status']): DgiNotice => ({ status } as DgiNotice)
const instalment = (status: Instalment['status']): Instalment => ({ status } as Instalment)

describe('taxFiles helpers', () => {
  it('finds the notice in force, never a cancelled one', () => {
    expect(activeNotice([notice('cancelled'), notice('recorded')])?.status).toBe('recorded')
    expect(activeNotice([notice('cancelled')])).toBeUndefined()
    expect(activeNotice(null)).toBeUndefined()
  })

  it('keeps cancelled and waived instalments out of the live list', () => {
    const live = liveInstalments([instalment('paid'), instalment('cancelled'), instalment('waived'), instalment('overdue')])
    expect(live.map((i) => i.status)).toEqual(['paid', 'overdue'])
  })

  it('adds the notice amounts, ignoring blanks and negatives', () => {
    expect(noticeTotal({ irf: 300000, ipf: 0, tvha: 20001, penalties: NaN })).toBe(320001)
    expect(noticeTotal({ irf: -5, ipf: 10, tvha: 0, penalties: undefined })).toBe(10)
  })

  it('sends one line per tax with an amount, in the order of the year\'s taxes', () => {
    const components = [{ code: 'ipf', label: 'IPF' }, { code: 'irf', label: 'IRF' }, { code: 'tvha' }, { code: 'penalties' }]
    expect(noticeLines(components, { irf: 300000, ipf: 0, tvha: 20001, penalties: undefined, other: 99 })).toEqual([
      { component: 'irf', amount: 300000 },
      { component: 'tvha', amount: 20001 }
    ])
    // Another country's taxes work the same way: nothing in the screen names IRF, IPF or TVHA.
    expect(noticeLines([{ code: 'council_tax' }, { code: 'penalties' }], { council_tax: 1200, penalties: 50 })).toEqual([
      { component: 'council_tax', amount: 1200 },
      { component: 'penalties', amount: 50 }
    ])
  })

  it('colours instalment statuses', () => {
    expect(instalmentTone('paid')).toBe('green')
    expect(instalmentTone('overdue')).toBe('red')
    expect(instalmentTone('due')).toBe('amber')
    expect(instalmentTone('cancelled')).toBe('gray')
    expect(instalmentTone('pending')).toBe('blue')
  })

  it('offers the opened years plus this year and next, newest first', () => {
    const opened = [{ fiscal_year: 2025 } as FiscalYear, { fiscal_year: 2027 } as FiscalYear]
    expect(selectableYears(opened, new Date('2026-12-19'))).toEqual([2027, 2026, 2025])
    expect(selectableYears([], new Date('2026-12-19'))).toEqual([2027, 2026])
  })
})
