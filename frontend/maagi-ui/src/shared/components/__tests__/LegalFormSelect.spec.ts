import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { chooseSelectOption, openSelectMenu, selectMenuValues } from '@/test-utils/selectMenu'
import legalFormFr from '@/locales/enhanced/fr/legal_form.json'
import legalFormEn from '@/locales/enhanced/en/legal_form.json'

const api = vi.hoisted(() => ({ getUISchema: vi.fn() }))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: api }))

import LegalFormSelect from '../LegalFormSelect.vue'
import { resetLegalFormsCache } from '@/composables/useLegalForms'

const opt = (value: string, en: string, descr: string, extra: Record<string, unknown> = {}) => ({
  value,
  labelKey: `country_forms.business.legal_forms.${value}`,
  translations: { en, fr: en },
  descriptions: { en: descr, fr: descr },
  ...extra,
})

const schema = {
  name: 'business_registration',
  empty: false,
  fields: [
    {
      key: 'legal_form',
      input: 'select',
      required: true,
      options: [
        opt('entreprise_individuelle', 'Sole proprietorship', 'Entreprise individuelle'),
        opt('sarl', 'SARL', 'Société à responsabilité limitée'),
        opt('sa_conseil_administration', 'SA with a board of directors', 'Société anonyme', {
          group: 'sa',
          variantTranslations: { en: 'Board of directors', fr: 'Conseil d’administration' },
        }),
        opt('sa_administrateur_general', 'SA with a general administrator', 'Société anonyme', {
          group: 'sa',
          variantTranslations: { en: 'General administrator', fr: 'Administrateur général' },
        }),
        opt('sci', 'SCI', 'Société civile immobilière', { aliases: ['S.C.I'] }),
        opt('other', 'Other', 'Specify another legal form'),
      ],
      optionGroups: [{ value: 'sa', translations: { en: 'SA', fr: 'SA' }, descriptions: { en: 'Société anonyme', fr: 'Société anonyme' }, variantLabelKey: 'party_legal_form.governance' }],
    },
  ],
}

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { legal_form: { label: 'Legal form', not_specified: 'Not specified', ...legalFormEn }, party_legal_form: { governance: 'Governance structure' } }, fr: { legal_form: { label: 'Forme juridique', not_specified: 'Non précisée', ...legalFormFr } } },
})

let wrapper: VueWrapper | undefined
afterEach(() => {
  wrapper?.unmount()
  document.body.innerHTML = ''
})

async function mountSelect(modelValue = '') {
  wrapper = mount(LegalFormSelect, {
    props: { modelValue, id: 'lf' },
    attrs: { 'data-testid': 'lf-select' },
    global: { plugins: [i18n] },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}
const emitted = (w: VueWrapper) => w.emitted('update:modelValue')!.map((e) => e[0])

beforeEach(() => {
  resetLegalFormsCache()
  api.getUISchema.mockResolvedValue(schema)
})

describe('LegalFormSelect', () => {
  it('lists Not specified first, groups the SA variants once and leaves out the sole proprietorship', async () => {
    await mountSelect()
    await openSelectMenu('lf-select')
    expect(selectMenuValues('lf-select')).toEqual(['', 'sarl', 'sa', 'sci', 'other'])
    const sa = document.querySelector('[data-testid="lf-select-option-sa"]')!
    expect(sa.textContent).toContain('SA')
    expect(sa.textContent).toContain('Société anonyme')
  })

  it('finds SCI by its full designation, ignoring accents and case', async () => {
    await mountSelect()
    await openSelectMenu('lf-select')
    const input = document.querySelector<HTMLInputElement>('[data-testid="lf-select-search"]')!
    input.value = 'societe civile immobiliere'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(selectMenuValues('lf-select')).toEqual(['sci'])
    input.value = 'conseil'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(selectMenuValues('lf-select')).toEqual(['sa'])
  })

  it('choosing SA shows the governance field and stores the member chosen there', async () => {
    const w = await mountSelect()
    expect(w.find('[data-testid="lf-select-governance"]').exists()).toBe(false)
    await chooseSelectOption('lf-select', 'sa')
    expect(emitted(w)).toEqual([''])
    expect(w.get('[data-testid="legal-form-governance-field"]').text()).toContain('Governance structure')
    await chooseSelectOption('lf-select-governance', 'sa_administrateur_general')
    expect(emitted(w).at(-1)).toBe('sa_administrateur_general')
    expect(selectMenuValues('lf-select-governance')).toEqual([])
    await openSelectMenu('lf-select-governance')
    expect(selectMenuValues('lf-select-governance')).toEqual(['', 'sa_conseil_administration', 'sa_administrateur_general'])
    expect(document.querySelector('[data-testid="lf-select-governance-option-sa_administrateur_general"]')!.textContent).toContain('General administrator')
  })

  it('shows a stored SA variant as SA with the governance preselected', async () => {
    const w = await mountSelect('sa_conseil_administration')
    expect(w.get('[data-testid="lf-select"]').text()).toContain('SA')
    expect(w.get('[data-testid="lf-select-governance"]').text()).toContain('Board of directors')
  })

  it('clears the governance when the legal form changes away from SA', async () => {
    const w = await mountSelect('sa_administrateur_general')
    await chooseSelectOption('lf-select', 'sci')
    expect(emitted(w).at(-1)).toBe('sci')
    await w.setProps({ modelValue: 'sci' })
    expect(w.find('[data-testid="lf-select-governance"]').exists()).toBe(false)
  })

  it('goes back to no legal form with Not specified', async () => {
    const w = await mountSelect('sarl')
    await chooseSelectOption('lf-select', '')
    expect(emitted(w)).toEqual([''])
  })

  it('renders nothing when the country lists no legal form', async () => {
    api.getUISchema.mockResolvedValue({ name: 'business_registration', empty: true, fields: [] })
    const w = await mountSelect()
    expect(w.find('[data-testid="lf-select"]').exists()).toBe(false)
  })
})
