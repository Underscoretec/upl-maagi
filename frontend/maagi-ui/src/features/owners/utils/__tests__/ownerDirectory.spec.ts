import { describe, it, expect } from 'vitest'
import {
  breakdownRows,
  buildListParams,
  clearGroup,
  columnsStorageKey,
  countFilterGroups,
  defaultColumnPrefs,
  defaultState,
  displayPhone,
  displayedColumns,
  dropColumn,
  emptyFilters,
  isPlaceholderPhone,
  categoryTone,
  engagementTypesOf,
  taxProfileTone,
  loadColumnPrefs,
  moveColumn,
  ownersToCsv,
  primaryContactOf,
  sanitizeColumnPrefs,
  saveColumnPrefs,
  stateFromQuery,
  stateToQuery,
  type DirectoryOwner,
} from '../ownerDirectory'

describe('filter groups', () => {
  it('counts groups, not values', () => {
    const f = emptyFilters()
    expect(countFilterGroups(f)).toBe(0)
    f.categories = ['succession', 'joint_tenancy']
    f.properties = 'with'
    expect(countFilterGroups(f)).toBe(2)
  })

  it('a named contact without a name does not count', () => {
    const f = { ...emptyFilters(), contact: 'person' as const, contactName: '  ' }
    expect(countFilterGroups(f)).toBe(0)
    expect(countFilterGroups({ ...f, contactName: 'Hélène' })).toBe(1)
  })

  it('clears one group', () => {
    const f = { ...emptyFilters(), categories: ['company'], contact: 'person' as const, contactName: 'X' }
    expect(clearGroup(f, 'contact').contactName).toBe('')
    expect(clearGroup(f, 'categories').categories).toEqual([])
  })
})

describe('query building', () => {
  it('sends only what restricts, search as typed', () => {
    const s = defaultState()
    expect(buildListParams(s)).toEqual({ page: 1, page_size: 25, status: 'active' })
    s.status = 'all'
    s.search = '  Hélène N’Dri '
    s.filters = {
      ...emptyFilters(), categories: ['succession', 'joint_tenancy'], contact: 'missing', properties: 'without',
      engagement: 'none', taxProfile: 'incomplete', payoutAccount: 'missing', documents: 'complete',
    }
    s.page = 3
    expect(buildListParams(s)).toEqual({
      page: 3, page_size: 25, search: 'Hélène N’Dri', categories: 'succession,joint_tenancy', contact: 'missing',
      properties: 'without', engagement: 'none', tax_profile: 'incomplete', payout_account: 'missing', documents: 'complete',
    })
  })

  it('a specific person uses contact_name', () => {
    const s = defaultState()
    s.filters = { ...emptyFilters(), contact: 'person', contactName: ' Fatou ' }
    const p = buildListParams(s)
    expect(p.contact_name).toBe('Fatou')
    expect(p.contact).toBeUndefined()
  })
})

describe('URL round trip', () => {
  it('keeps the defaults out of the URL', () => {
    expect(stateToQuery(defaultState())).toEqual({})
  })

  it('restores filters, status, search and page', () => {
    const s = defaultState()
    s.status = 'all'
    s.search = 'kone'
    s.page = 2
    s.pageSize = 50
    s.filters = { ...emptyFilters(), categories: ['company'], contact: 'person', contactName: 'Aya', documents: 'incomplete' }
    const back = stateFromQuery(stateToQuery(s))
    expect(back).toEqual(s)
  })

  it('drops invalid values', () => {
    const s = stateFromQuery({ status: 'weird', props: 'maybe', eng: ['rental', 'tax'], page: '-4', size: '7' })
    expect(s.status).toBe('active')
    expect(s.filters.properties).toBe('')
    expect(s.filters.engagement).toBe('rental')
    expect(s.page).toBe(1)
    expect(s.pageSize).toBe(25)
  })
})

describe('column preferences', () => {
  it('has the default columns of the design', () => {
    expect(displayedColumns(defaultColumnPrefs())).toEqual(['type', 'contact', 'properties', 'status'])
  })

  it('drops unknown keys and duplicates, appends missing columns hidden', () => {
    const p = sanitizeColumnPrefs({ order: ['status', 'bogus', 'status', 'email'], visible: ['status', 'bogus', 'owner'] })
    expect(p.order.slice(0, 2)).toEqual(['status', 'email'])
    expect(p.order).toHaveLength(9)
    expect(p.visible).toEqual(['status'])
    expect(sanitizeColumnPrefs('nope')).toEqual(defaultColumnPrefs())
    expect(sanitizeColumnPrefs({ order: ['x'], visible: [] })).toEqual(defaultColumnPrefs())
  })

  it('is stored per agency and user', () => {
    const store = new Map<string, string>()
    const storage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) }
    const a = columnsStorageKey('agency-a', 'user-1')
    const b = columnsStorageKey('agency-b', 'user-1')
    const c = columnsStorageKey('agency-a', 'user-2')
    expect(new Set([a, b, c]).size).toBe(3)
    const prefs = { ...defaultColumnPrefs(), visible: ['email' as const, 'status' as const] }
    saveColumnPrefs(a, prefs, storage)
    expect(loadColumnPrefs(a, storage).visible).toEqual(['email', 'status'])
    expect(loadColumnPrefs(b, storage)).toEqual(defaultColumnPrefs())
    expect(loadColumnPrefs(c, storage)).toEqual(defaultColumnPrefs())
  })

  it('survives corrupt storage', () => {
    expect(loadColumnPrefs('k', { getItem: () => '{not json' })).toEqual(defaultColumnPrefs())
  })

  it('moves by button and by drop', () => {
    const o = defaultColumnPrefs().order
    expect(moveColumn(o, 'contact', -1).slice(0, 2)).toEqual(['contact', 'type'])
    expect(moveColumn(o, 'type', -1)).toEqual(o)
    expect(dropColumn(o, 'type', 'properties').slice(0, 3)).toEqual(['contact', 'properties', 'type'])
    expect(dropColumn(o, 'properties', 'type').slice(0, 3)).toEqual(['properties', 'type', 'contact'])
  })
})

describe('placeholder phone detection', () => {
  it('flags numbers whose national part is all zeros', () => {
    expect(isPlaceholderPhone('+2250000000000')).toBe(true)
    expect(isPlaceholderPhone('+225 00 00 00 00 00')).toBe(true)
    expect(isPlaceholderPhone('0000000000')).toBe(true)
    expect(isPlaceholderPhone('+2250707080021')).toBe(false)
    expect(isPlaceholderPhone('')).toBe(false)
    expect(isPlaceholderPhone(null)).toBe(false)
  })

  it('shows a formatted phone, nothing for missing or placeholder', () => {
    expect(displayPhone('+2250707080021')).toBe('+225 07 07 08 0021')
    expect(displayPhone('+2250000000000')).toBeNull()
    expect(displayPhone(undefined)).toBeNull()
  })
})

describe('primary contact', () => {
  const base: DirectoryOwner = { id: '1', owner_type: 'company', company_name: 'SCI Alpha', phone: '+2250707080021' }

  it('uses the contact when present', () => {
    const c = primaryContactOf({ ...base, primary_contact: { full_name: 'Aya N’Guessan', phone: '+2250000000000' } })
    expect(c).toMatchObject({ kind: 'contact', name: 'Aya N’Guessan', phone: null })
  })

  it('a person is their own contact', () => {
    const c = primaryContactOf({ id: '2', owner_type: 'individual', first_name: 'Aïcha', last_name: 'Koné', phone: '+2250707080021' })
    expect(c).toMatchObject({ kind: 'self', name: 'Aïcha Koné', phone: '+225 07 07 08 0021' })
  })

  it('an organisation without a contact has none', () => {
    expect(primaryContactOf(base).kind).toBe('none')
  })
})

describe('breakdown bars', () => {
  it('lists every offered category, zero counts included, scaled to the largest', () => {
    const rows = breakdownRows(['individual', 'company', 'succession', 'joint_tenancy'], { individual: 92, company: 10, succession: 8 })
    expect(rows.map((r) => r.code)).toEqual(['individual', 'company', 'succession', 'joint_tenancy'])
    expect(rows[0].percent).toBe(100)
    expect(rows[1].percent).toBe(11)
    expect(rows[3]).toEqual({ code: 'joint_tenancy', count: 0, percent: 0 })
  })

  it('keeps a sliver for tiny counts and adds unlisted categories', () => {
    const rows = breakdownRows(['individual'], { individual: 1000, trust: 1 })
    expect(rows[1]).toEqual({ code: 'trust', count: 1, percent: 4 })
  })

  it('handles an empty portfolio', () => {
    expect(breakdownRows(['individual'], {})[0].percent).toBe(0)
  })
})

describe('selected owners CSV', () => {
  it('exports the allowed fields only and guards formulas', () => {
    const owners: DirectoryOwner[] = [
      { id: '1', owner_type: 'company', company_name: '=SUM(A1)', owner_code: 'P-1', email: 'a@b.test', status: 'active', primary_contact: { full_name: 'Aya, N', phone: '+2250707080021' } },
    ]
    const csv = ownersToCsv(owners, {
      header: ['Name', 'Legal', 'Ref', 'Cat', 'Email', 'Phone', 'Contact', 'Contact phone', 'Status'],
      category: (c) => `cat:${c}`,
      status: (s) => `st:${s}`,
      displayName: (o) => o.company_name ?? '',
    })
    const lines = csv.split('\r\n')
    expect(lines).toHaveLength(2)
    expect(lines[1]).toBe("'=SUM(A1),'=SUM(A1),P-1,cat:company,a@b.test,,\"Aya, N\",+225 07 07 08 0021,st:active")
    expect(csv).not.toMatch(/iban|account/i)
  })
})

describe('category pills and phone display', () => {
  it('gives each category its own tint, the same every time', () => {
    const codes = ['individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization', 'succession', 'joint_tenancy']
    expect(new Set(codes.map(categoryTone)).size).toBe(codes.length)
    expect(categoryTone('association')).toBe(categoryTone('nonprofit'))
  })

  it('formats every number the same way, with or without the plus sign', () => {
    expect(displayPhone('+2250707080021')).toBe('+225 07 07 08 0021')
    expect(displayPhone('+225 07 07 08 00 21')).toBe('+225 07 07 08 0021')
    expect(displayPhone('+2250000000000')).toBeNull()
  })
})

describe('sorting', () => {
  it('is left to the backend until a header is clicked, then travels in the query and the URL', () => {
    const s = defaultState()
    expect(buildListParams(s).sort_by).toBeUndefined()
    expect(stateToQuery(s).sort).toBeUndefined()
    s.sortBy = 'name'
    s.sortOrder = 'desc'
    expect(buildListParams(s)).toMatchObject({ sort_by: 'name', sort_order: 'desc' })
    expect(stateFromQuery(stateToQuery(s))).toMatchObject({ sortBy: 'name', sortOrder: 'desc' })
    expect(stateFromQuery({ sort: 'password', order: 'desc' }).sortBy).toBe('')
  })
})

describe('profile columns', () => {
  it('maps the list fields to tones and a stable order', () => {
    expect(taxProfileTone('complete')).toEqual({ tone: 'success', key: 'complete' })
    expect(taxProfileTone('incomplete').tone).toBe('warning')
    expect(taxProfileTone(undefined)).toEqual({ tone: 'neutral', key: 'missing' })
    expect(engagementTypesOf({ engagement_types: ['sales', 'rental'] })).toEqual(['rental', 'sales'])
    expect(engagementTypesOf({})).toEqual([])
  })
})
