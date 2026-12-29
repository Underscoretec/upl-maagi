import { describe, it, expect } from 'vitest'
import { formatPostalLine, formatPostalLines, postalLinesOf, postalTemplate } from '../postalAddress'

const spec = {
  format: '{line1}\n{line2}\n{postal_code} {locality}\n{region}',
  formatBy: 'kind',
  formats: {
    po_box: '{line2}\n{line1} {postal_code} {locality}\n{region}',
    street: '{line1}\n{line2}\n{postal_code} {locality}\n{region}',
  },
}

describe('formatPostalLines', () => {
  it('prints a PO box on one line, with line 2 above it', () => {
    expect(formatPostalLines(spec, { kind: 'po_box', line1: '01 BP 2456', locality: 'Abidjan 01' })).toEqual(['01 BP 2456 Abidjan 01'])
    expect(formatPostalLines(spec, { kind: 'po_box', line1: '01 BP 2456', line2: 'c/o Koné', locality: 'Abidjan 01' })).toEqual(['c/o Koné', '01 BP 2456 Abidjan 01'])
  })

  it('prints a street address on separate lines and drops an empty one', () => {
    expect(formatPostalLines(spec, { kind: 'street', line1: '12 rue des Jardins', locality: 'Abidjan' })).toEqual(['12 rue des Jardins', 'Abidjan'])
    expect(formatPostalLines(spec, { kind: 'street', line1: '12 rue des Jardins', line2: 'Apt 4', locality: 'Abidjan' })).toEqual(['12 rue des Jardins', 'Apt 4', 'Abidjan'])
  })

  it('prints an overseas address with the postal code before the locality and the region after', () => {
    expect(
      formatPostalLines(spec, { kind: 'street', line1: '12 rue de Rivoli', postal_code: '75001', locality: 'Paris', region: 'Île-de-France', country: 'FR' }),
    ).toEqual(['12 rue de Rivoli', '75001 Paris', 'Île-de-France'])
  })

  it('falls back to the default format when the kind has none', () => {
    expect(postalTemplate(spec, { kind: 'other' })).toBe(spec.format)
    expect(formatPostalLines(spec, { line1: 'A', locality: 'B' })).toEqual(['A', 'B'])
  })

  it('collapses spaces and keeps leading zeros and accents', () => {
    expect(formatPostalLines(spec, { kind: 'po_box', line1: '  08   BP  0042 ', locality: ' Abidjan   08' })).toEqual(['08 BP 0042 Abidjan 08'])
  })

  it('accepts a plain template string and joins lines for the text form', () => {
    expect(formatPostalLine('{zone} BP {box} {city} {zone}', { zone: '08', box: '2422', city: 'Abidjan' })).toBe('08 BP 2422 Abidjan 08')
    expect(formatPostalLine(spec, { kind: 'street', line1: 'A', line2: 'B', locality: 'C' })).toBe('A\nB\nC')
  })

  it('prints the parts in order when there is no format', () => {
    expect(formatPostalLines(undefined, { kind: 'po_box', line1: 'A', locality: 'B' })).toEqual(['A B'])
  })
})

describe('postalLinesOf', () => {
  it('splits the stored line', () => {
    expect(postalLinesOf('a\n b \n\nc')).toEqual(['a', 'b', 'c'])
    expect(postalLinesOf(undefined)).toEqual([])
  })
})

describe('compileAddressParser', () => {
  const parse = "(?i)^(?P<line1>(?:[0-9]{1,2} )?B\\.? ?P\\.? ?[0-9]{1,6}) (?P<locality>\\pL[\\pL0-9 '’.-]*)$"
  it('reads a one-line post office box with the pack regex (Go syntax) and adds the parse values', async () => {
    const { compileAddressParser } = await import('../postalAddress')
    const read = compileAddressParser(parse, { kind: 'po_box' })!
    expect(read('22 Bp 1765 Abidjan 22')).toEqual({ kind: 'po_box', line1: '22 Bp 1765', locality: 'Abidjan 22' })
  })

  it('is null without a regex, for an invalid one, and when the street does not read', async () => {
    const { compileAddressParser } = await import('../postalAddress')
    expect(compileAddressParser(undefined)).toBeNull()
    expect(compileAddressParser('(?P<a>')).toBeNull()
    expect(compileAddressParser(parse)!('12 rue des Palmiers')).toBeNull()
  })
})
