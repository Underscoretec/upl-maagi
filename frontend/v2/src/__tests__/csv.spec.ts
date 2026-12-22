import { describe, expect, it } from 'vitest'

import { neutralizeCell, neutralizeCsvColumns, parseCsv, toCsv } from '../lib/csv'

describe('csv', () => {
  it('reads quoted fields, doubled quotes and line breaks inside quotes', () => {
    expect(parseCsv('a,b\n1,"x, y"\n2,"say ""hi"""\n3,"two\nlines"\n')).toEqual([
      ['a', 'b'],
      ['1', 'x, y'],
      ['2', 'say "hi"'],
      ['3', 'two\nlines'],
    ])
  })

  it('reads Windows line endings, a missing final newline and empty fields', () => {
    expect(parseCsv('a,b,c\r\n1,,3')).toEqual([
      ['a', 'b', 'c'],
      ['1', '', '3'],
    ])
    expect(parseCsv('')).toEqual([])
  })

  it('writes back what it read', () => {
    const text = 'id,name\n1,"Koné, Awa"\n2,"say ""hi"""\n3,"two\nlines"\n'
    expect(toCsv(parseCsv(text))).toBe(text)
  })

  it('puts an apostrophe before anything a spreadsheet would run as a formula', () => {
    for (const risky of ['=SUM(A1)', '+1+1', '-2+3', '@cmd', '\tx', '\rx']) {
      expect(neutralizeCell(risky)).toBe(`'${risky}`)
    }
    for (const safe of ['Awa Koné', 'a=b', '1+1', '', ' =x', "'quoted"]) {
      expect(neutralizeCell(safe)).toBe(safe)
    }
  })

  it('makes only the named columns safe', () => {
    const text =
      'id,owner_name,phone,email\n1,"=HYPERLINK(""http://evil"")",+2250700000000,a@b.c\n2,Awa,+225,-x@b.c\n'
    const rows = parseCsv(neutralizeCsvColumns(text, ['owner_name', 'email']))
    expect(rows[1]).toEqual(['1', `'=HYPERLINK("http://evil")`, '+2250700000000', 'a@b.c'])
    // The phone column was not named: a phone is only digits and a leading plus.
    expect(rows[2]).toEqual(['2', 'Awa', '+225', "'-x@b.c"])
  })

  it('keeps a stray quote as a character, so one bad line cannot swallow the next', () => {
    expect(parseCsv('a,b\n1,say "hi" now\n2,ok\n')).toEqual([
      ['a', 'b'],
      ['1', 'say "hi" now'],
      ['2', 'ok'],
    ])
  })

  it('leaves a file alone when no named column is there, or when it is empty', () => {
    expect(neutralizeCsvColumns('a,b\n=1,2\n', ['owner_name'])).toBe('a,b\n=1,2\n')
    expect(neutralizeCsvColumns('', ['owner_name'])).toBe('')
  })
})
