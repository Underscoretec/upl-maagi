import { describe, expect, it } from 'vitest'
import {
  activeNotice,
  amountFromBase,
  emptyNoticeLine,
  findNatureCode,
  incompleteLines,
  instalmentTone,
  liveInstalments,
  normalizeArticleNumber,
  noticeLines,
  noticeTotal,
  rateToBps,
  selectableYears,
  type NoticeLineDraft,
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

  const line = (over: Partial<NoticeLineDraft>): NoticeLineDraft => ({ ...emptyNoticeLine(), ...over })

  it('adds the line amounts, ignoring blanks and negatives', () => {
    expect(noticeTotal([line({ amount: 300000 }), line({ amount: 0 }), line({ amount: 20001 }), line({ amount: NaN })])).toBe(320001)
    expect(noticeTotal([line({ amount: -5 }), line({ amount: 10 }), line({ amount: null })])).toBe(10)
  })

  it('computes a line amount from base and rate in percent', () => {
    expect(rateToBps(1)).toBe(100)
    expect(rateToBps(0.2)).toBe(20)
    expect(rateToBps(null)).toBeUndefined()
    expect(amountFromBase(29700000, 1)).toBe(297000)
    expect(amountFromBase(1000, 0.15)).toBe(2)
    expect(amountFromBase(null, 1)).toBeNull()
    expect(amountFromBase(1000, null)).toBeNull()
  })

  it('sends the lines as printed, with base and rate only when typed', () => {
    const lines = [
      line({ nature_code: ' 000 ', nature_label: ' Terrain nu ', base: 29700000, rate: 1, amount: 297000 }),
      line({ nature_code: '101', amount: 5 }),
      line({ nature_code: '', amount: 0 })
    ]
    expect(noticeLines(lines)).toEqual([
      { nature_code: '000', nature_label: 'Terrain nu', base: 29700000, rate_bps: 100, amount: 297000 },
      { nature_code: '101', amount: 5 }
    ])
    expect(incompleteLines(lines)).toBe(0)
    expect(incompleteLines([line({ amount: 5 }), line({ nature_code: '000' })])).toBe(2)
  })

  it('finds a nature code the country pack knows', () => {
    const codes = [{ code: '000', label: 'Terrain nu' }, { code: '101', label: 'Bâti', component: 'irf' }]
    expect(findNatureCode(codes, ' 101 ')?.component).toBe('irf')
    expect(findNatureCode(codes, '999')).toBeUndefined()
    expect(findNatureCode(codes, '')).toBeUndefined()
  })

  it('normalises the article number and refuses anything but digits', () => {
    expect(normalizeArticleNumber(' 2026 000 123 456 7 ')).toBe('20260001234567')
    expect(normalizeArticleNumber('')).toBe('')
    expect(normalizeArticleNumber('2026-1')).toBeNull()
  })

  it('colours instalment statuses', () => {
    expect(instalmentTone('paid')).toBe('green')
    expect(instalmentTone('overdue')).toBe('red')
    expect(instalmentTone('due')).toBe('amber')
    expect(instalmentTone('partial')).toBe('violet')
    expect(instalmentTone('cancelled')).toBe('gray')
    expect(instalmentTone('pending')).toBe('blue')
  })

  it('offers the opened years plus this year and next, newest first', () => {
    const opened = [{ fiscal_year: 2025 } as FiscalYear, { fiscal_year: 2027 } as FiscalYear]
    expect(selectableYears(opened, new Date('2026-12-19'))).toEqual([2027, 2026, 2025])
    expect(selectableYears([], new Date('2026-12-19'))).toEqual([2027, 2026])
  })
})
