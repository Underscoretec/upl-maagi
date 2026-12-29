import { describe, it, expect } from 'vitest'
import { headersMatchTemplate, suggestMapping, TAX_OPENING_FIELDS } from '../fieldMapping'

describe('tax opening position mapping', () => {
  it('maps an agency sheet onto the template', () => {
    const headers = ['N°', 'Propriétaire', 'Compte Contribuable', 'Bien', 'Parcelle', 'Poste Comptable', 'Arriérés antérieurs 2025', 'Impôt 2025',
      'Montant Impot 2026 communiqué', 'Montant impôt 2026 reel', "Ecart d'impôt 2026", 'Montant reglé', 'Reste à payer', 'Observations']
    const m = Object.fromEntries(suggestMapping(headers, 'tax_records').map((x) => [x.sourceHeader, x.targetField]))
    expect(m['Compte Contribuable']).toBe('taxpayer_account')
    expect(m['Parcelle']).toBe('cadastral_reference')
    expect(m['Poste Comptable']).toBe('accounting_post')
    expect(m['Arriérés antérieurs 2025']).toBe('arrears')
    expect(m['Montant Impot 2026 communiqué']).toBe('estimated_total')
    expect(m['Montant impôt 2026 reel']).toBe('notice_total')
    expect(m['Montant reglé']).toBe('paid_to_date')
    expect(m['Reste à payer']).toBe('balance')
    expect(m['Observations']).toBe('internal_notes')
  })

  it('takes a file in the template as is', () => {
    expect(headersMatchTemplate(TAX_OPENING_FIELDS.map((f) => f.name), 'tax_records')).toBe(true)
  })
})
