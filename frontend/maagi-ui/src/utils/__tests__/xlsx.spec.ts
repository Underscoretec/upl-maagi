import { describe, expect, it } from 'vitest'
import { strFromU8, unzipSync } from 'fflate'
import { buildXlsx, columnName, sheetName } from '../xlsx'

describe('xlsx', () => {
  it('names columns as Excel does', () => {
    expect(columnName(0)).toBe('A')
    expect(columnName(25)).toBe('Z')
    expect(columnName(26)).toBe('AA')
    expect(columnName(27)).toBe('AB')
  })

  it('keeps sheet names Excel accepts', () => {
    expect(sheetName('Post 908 / Plateau', 0)).toBe('Post 908   Plateau')
    expect(sheetName('', 2)).toBe('Sheet3')
    expect(sheetName('x'.repeat(40), 0)).toHaveLength(31)
  })

  it('writes text inline, numbers as numbers, and escapes XML', () => {
    const file = buildXlsx([{ name: 'Register', rows: [['Owner', 'Paid'], ['A & B <SCI>', 150000], [null, 0]] }])
    const parts = unzipSync(file)
    expect(Object.keys(parts)).toEqual(
      expect.arrayContaining(['[Content_Types].xml', 'xl/workbook.xml', 'xl/worksheets/sheet1.xml', 'xl/styles.xml'])
    )
    const sheet = strFromU8(parts['xl/worksheets/sheet1.xml'])
    expect(sheet).toContain('<c r="A1" s="1" t="inlineStr"><is><t xml:space="preserve">Owner</t></is></c>')
    expect(sheet).toContain('A &amp; B &lt;SCI&gt;')
    expect(sheet).toContain('<c r="B2"><v>150000</v></c>')
    expect(sheet).toContain('<c r="B3"><v>0</v></c>')
    expect(sheet).not.toContain('r="A3"')
    expect(strFromU8(parts['xl/workbook.xml'])).toContain('name="Register"')
  })
})
