import { describe, expect, it } from 'vitest'

import type { ApiTemplate } from '@/features/templates/api'
import {
  DOCUMENT_KINDS,
  isCustomisable,
  kindById,
  templateInUse,
} from '@/features/templates/catalog'
import { designComment, readDesign, stripDesign } from '@/features/templates/design/embed'
import { escapeText, generateTemplate } from '@/features/templates/design/generate'
import { designSchema } from '@/features/templates/design/model'
import { PRESETS } from '@/features/templates/design/spec'
import { sampleFor, specFor } from '@/features/templates/design/specs'
import { sampleAgency } from '@/features/templates/design/specs/agency'
import {
  buildContext,
  goFormatCurrency,
  goFormatDate,
  renderTemplate,
} from '@/features/templates/render/runtime'
import { templateProblems } from '@/features/templates/render/safety'

const DESIGNED = DOCUMENT_KINDS.map((k) => k.id).filter((id) => specFor(id))
const BRAND = {
  company_name: 'Iyer & Menon Realty',
  primary_color: '#0F4C81',
  footer_text: 'Thank you.',
}

describe('document template helpers match the backend', () => {
  it('formats currency as formatCurrencyHelper does', () => {
    expect(goFormatCurrency(350000, 'XOF')).toBe('350\u202f000 FCFA')
    expect(goFormatCurrency(1234.5, 'EUR')).toBe('€1,234.50')
  })

  it('formats dates with English month names, and the zero time when unreadable', () => {
    expect(goFormatDate('2026-12-05', 'DD MMM YYYY')).toBe('05 Dec 2026')
    expect(goFormatDate('05/12/2026', 'DD/MM/YYYY')).toBe('05/12/2026')
    expect(goFormatDate('not a date', 'DD MMM YYYY')).toBe('01 Jan 0001')
  })
})

describe('designs travel inside the template', () => {
  it('round-trips a design through the comment, without characters the validator refuses', () => {
    const design = specFor('rent_notice')!.start('modern')
    design.sections.push({
      id: 'text-x',
      kind: 'text',
      visible: true,
      heading: { en: '', fr: '' },
      text: { en: 'Rents/etc/fees ✓ é', fr: 'Loyers' },
      style: 'normal',
    })
    const comment = designComment(design)
    expect(comment).toMatch(/^<!--maagi-design:v1:[A-Za-z0-9_-]+-->$/)
    expect(readDesign(`<!DOCTYPE html>\n${comment}\n<html></html>`)).toEqual(design)
    expect(stripDesign(`${comment}\n<p>x</p>`)).toBe('<p>x</p>')
  })

  it('ignores a damaged design comment', () => {
    expect(readDesign('<!--maagi-design:v1:bm90IGpzb24-->')).toBeNull()
  })
})

describe('generated templates', () => {
  it('escapes typed text so it cannot become markup, template code or a blocked pattern', () => {
    const typed = '<img onerror=x> {{exec}} javascript:alert(1) /etc/passwd'
    const escaped = escapeText(typed)
    expect(escaped).not.toMatch(/[<>{}=:/]/)
  })

  for (const id of DESIGNED) {
    for (const preset of PRESETS) {
      it(`${id} (${preset}) is a valid design that the backend checks accept and that renders`, () => {
        const spec = specFor(id)!
        const design = spec.start(preset)
        expect(designSchema.safeParse(design).success).toBe(true)

        const html = generateTemplate(design, { spec, brand: BRAND })
        expect(templateProblems(html)).toEqual([])

        for (const language of ['en', 'fr'] as const) {
          const { sample, meta } = sampleFor(id)
          const result = renderTemplate(
            html,
            '',
            buildContext({
              data: sample[language],
              branding: BRAND,
              agency: sampleAgency(),
              language,
              meta,
            }),
          )
          expect(result.error).toBeUndefined()
          expect(result.html).not.toContain('01 Jan 0001')
        }
      })
    }
  }

  it('puts sample values where the design asks for them', () => {
    const spec = specFor('rent_notice')!
    const html = generateTemplate(spec.start('classic'), { spec, brand: BRAND })
    const { sample } = sampleFor('rent_notice')
    const out = renderTemplate(
      html,
      '',
      buildContext({ data: sample.en, branding: BRAND, agency: sampleAgency(), language: 'en' }),
    ).html!
    expect(out).toContain('AV-2026-12-00417')
    expect(out).toContain('Ananya Iyer')
    expect(out).toContain('442\u202f500 FCFA')
    // A zero total line (withholding) is left out.
    expect(out).not.toContain('Withholding tax')
  })

  it('groups the owner statement rents by property, with subtotals', () => {
    const spec = specFor('statement')!
    const html = generateTemplate(spec.start('modern'), { spec, brand: BRAND })
    const out = renderTemplate(
      html,
      '',
      buildContext({
        data: sampleFor('statement').sample.en,
        branding: BRAND,
        agency: sampleAgency(),
        language: 'en',
      }),
    ).html!
    expect(out).toContain('class="group"')
    expect(out).toContain('Résidence Les Flamboyants')
    expect(out).toContain('650\u202f000 FCFA')
  })
})

describe('template checks', () => {
  it('finds what the backend refuses', () => {
    const kinds = templateProblems('<div>{{name}<script></script>').map((p) => p.kind)
    expect(kinds).toContain('braces')
    expect(kinds).toContain('unclosedTag')
    expect(kinds).toContain('blockedText')
    expect(templateProblems('<p>{{exec "x"}}</p>').map((p) => p.kind)).toContain('blockedHelper')
  })

  it('counts the CSS too, as RenderableHTML puts it in the page', () => {
    expect(
      templateProblems('<html><head></head><body></body></html>', '.a{}}').map((p) => p.kind),
    ).toContain('braces')
  })
})

describe('which template a document uses', () => {
  const tpl = (over: Partial<ApiTemplate>): ApiTemplate => ({
    id: 'x',
    document_type: 'rent_notice',
    name: 'x',
    is_default: false,
    is_active: true,
    html_template: '<p></p>',
    version_number: 1,
    is_system_template: false,
    created_at: '',
    updated_at: '',
    ...over,
  })
  const kind = kindById('rent_notice')!

  it("uses the agency's default, else the platform's", () => {
    const platform = tpl({ id: 'p', is_system_template: true, is_default: true })
    const own = tpl({ id: 'o', is_default: true })
    expect(templateInUse([platform], kind)?.id).toBe('p')
    expect(templateInUse([platform, own], kind)?.id).toBe('o')
    expect(templateInUse([platform, { ...own, is_active: false }], kind)?.id).toBe('p')
  })

  it('keeps variants and documents the app does not make read only', () => {
    expect(isCustomisable(kind)).toBe(true)
    expect(isCustomisable(kindById('letter:renewal_offer')!)).toBe(false)
    expect(isCustomisable(kindById('work_order')!)).toBe(false)
  })
})
