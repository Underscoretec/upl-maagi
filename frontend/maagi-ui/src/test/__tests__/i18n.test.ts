import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { h } from 'vue'
import enAccounts from '../../locales/enhanced/en/accounts.json'
import frAccounts from '../../locales/enhanced/fr/accounts.json'
import enOwner from '../../locales/enhanced/en/owner.json'
import frOwner from '../../locales/enhanced/fr/owner.json'

// Test component that uses i18n
// The global test setup already installs an en-only i18n plugin that owns `$t`,
// so this component receives the local instance's `t` as a prop instead.
const TestComponent = {
  props: { t: { type: Function, required: true } },
  template: `
    <div>
      <h1>{{ t('financial.dashboard.title') }}</h1>
      <p>{{ t('financial.dashboard.subtitle') }}</p>
      <span>{{ t('navigation.financialManagement') }}</span>
      <span>{{ t('months.january') }}</span>
    </div>
  `
}

describe('Internationalization (i18n)', () => {
  let i18n: any

  beforeEach(() => {
    i18n = createI18n({
      legacy: false,
      locale: 'en',
      messages: {
        en: {
          financial: {
            dashboard: {
              title: 'Financial Dashboard',
              subtitle: 'Manage owner payments, statements, commissions, and transfers'
            }
          },
          navigation: {
            financialManagement: 'Financial Management'
          },
          months: {
            january: 'January'
          }
        },
        fr: {
          financial: {
            dashboard: {
              title: 'Tableau de Bord Financier',
              subtitle: 'Gérer les paiements propriétaires, relevés, commissions et virements'
            }
          },
          navigation: {
            financialManagement: 'Gestion Financière'
          },
          months: {
            january: 'Janvier'
          }
        }
      }
    })
  })

  it('renders English translations correctly', () => {
    i18n.global.locale.value = 'en'
    
    const wrapper = mount(TestComponent, {
      props: { t: (...args: any[]) => (i18n.global.t as any)(...args) }
    })

    expect(wrapper.text()).toContain('Financial Dashboard')
    expect(wrapper.text()).toContain('Manage owner payments, statements, commissions, and transfers')
    expect(wrapper.text()).toContain('Financial Management')
    expect(wrapper.text()).toContain('January')
  })

  it('renders French translations correctly', () => {
    i18n.global.locale.value = 'fr'
    
    const wrapper = mount(TestComponent, {
      props: { t: (...args: any[]) => (i18n.global.t as any)(...args) }
    })

    expect(wrapper.text()).toContain('Tableau de Bord Financier')
    expect(wrapper.text()).toContain('Gérer les paiements propriétaires, relevés, commissions et virements')
    expect(wrapper.text()).toContain('Gestion Financière')
    expect(wrapper.text()).toContain('Janvier')
  })

  it('switches languages dynamically', async () => {
    i18n.global.locale.value = 'en'
    
    const wrapper = mount(TestComponent, {
      props: { t: (...args: any[]) => (i18n.global.t as any)(...args) }
    })

    // Initial English content
    expect(wrapper.text()).toContain('Financial Dashboard')

    // Switch to French
    i18n.global.locale.value = 'fr'
    await wrapper.vm.$nextTick()

    // Should now show French content
    expect(wrapper.text()).toContain('Tableau de Bord Financier')
  })

  it('handles missing translation keys gracefully', () => {
    const TestMissingKey = {
      template: `<div>{{ $t('missing.translation.key') }}</div>`
    }
    
    const wrapper = mount(TestMissingKey, {
      global: {
        plugins: [i18n]
      }
    })

    // Should fall back to the key itself
    expect(wrapper.text()).toContain('missing.translation.key')
  })

  it('supports interpolation', () => {
    const i18nWithInterpolation = createI18n({
      legacy: false,
      locale: 'en',
      messages: {
        en: {
          welcome: 'Welcome {name}!'
        }
      }
    })

    const TestInterpolation = {
      template: `<div>{{ $t('welcome', { name: 'John' }) }}</div>`
    }
    
    const wrapper = mount(TestInterpolation, {
      global: {
        plugins: [i18nWithInterpolation]
      }
    })

    expect(wrapper.text()).toBe('Welcome John!')
  })

  it('supports pluralization', () => {
    const i18nWithPlural = createI18n({
      legacy: false,
      locale: 'en',
      messages: {
        en: {
          itemCount: 'no items | one item | {count} items'
        }
      }
    })

    const TestPlural = {
      template: `
        <div>
          <span>{{ $t('itemCount', 0) }}</span>
          <span>{{ $t('itemCount', 1) }}</span>
          <span>{{ $t('itemCount', 5) }}</span>
        </div>
      `
    }
    
    const wrapper = mount(TestPlural, {
      global: {
        plugins: [i18nWithPlural]
      }
    })

    expect(wrapper.text()).toContain('no items')
    expect(wrapper.text()).toContain('one item')
    expect(wrapper.text()).toContain('5 items')
  })

  it('maintains reactivity when locale changes', async () => {
    const wrapper = mount(TestComponent, {
      props: { t: (...args: any[]) => (i18n.global.t as any)(...args) }
    })

    // Start with English
    i18n.global.locale.value = 'en'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Financial Management')

    // Switch to French
    i18n.global.locale.value = 'fr'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Gestion Financière')

    // Switch back to English
    i18n.global.locale.value = 'en'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Financial Management')
  })
})

describe('P7f-a: ledger filter and owner badge locale keys', () => {
  it('en/accounts.json contains ledger.filters top-level key', () => {
    expect(enAccounts.ledger.filters).toBeDefined()
    expect(enAccounts.ledger.filters.title).toBe('Filters')
    expect(enAccounts.ledger.filters.date_from).toBe('From')
    expect(enAccounts.ledger.filters.date_to).toBe('To')
    expect(enAccounts.ledger.filters.property).toBe('Property')
    expect(enAccounts.ledger.filters.property_placeholder).toBe('All properties')
    expect(enAccounts.ledger.filters.entry_type).toBe('Entry type')
    expect(enAccounts.ledger.filters.entry_type_options.rent_payment).toBe('Rent payment')
    expect(enAccounts.ledger.filters.entry_type_options.commission).toBe('Commission')
    expect(enAccounts.ledger.filters.entry_type_options.payout).toBe('Disbursement')
    expect(enAccounts.ledger.filters.entry_type_options.opening_balance).toBe('Opening balance')
    expect(enAccounts.ledger.filters.entry_type_options.adjustment).toBe('Adjustment')
    expect(enAccounts.ledger.filters.source).toBe('Source')
    expect(enAccounts.ledger.filters.source_options.import).toBe('Imported')
    expect(enAccounts.ledger.filters.source_options.manual).toBe('Manual')
    expect(enAccounts.ledger.filters.source_options.system).toBe('System')
    expect(enAccounts.ledger.filters.counterparty).toBe('Counterparty')
    expect(enAccounts.ledger.filters.counterparty_placeholder).toBe('Any counterparty')
    expect(enAccounts.ledger.filters.clear).toBe('Clear')
    expect(enAccounts.ledger.filters.apply).toBe('Apply')
    expect(enAccounts.ledger.filters.no_results).toBe('No entries match these filters.')
  })

  it('en/accounts.json contains ledger.errors keys', () => {
    expect(enAccounts.ledger.errors).toBeDefined()
    expect(enAccounts.ledger.errors.invalid_entry_type).toBe('Invalid entry type')
    expect(enAccounts.ledger.errors.invalid_source).toBe('Invalid source')
    expect(enAccounts.ledger.errors.invalid_date_range).toBe('End date must be after start date')
    expect(enAccounts.ledger.errors.invalid_property).toBe('Invalid property ID')
    expect(enAccounts.ledger.errors.load_failed).toBe('Failed to load entries')
  })

  it('fr/accounts.json contains ledger.filters top-level key', () => {
    expect(frAccounts.ledger.filters).toBeDefined()
    expect(frAccounts.ledger.filters.title).toBe('Filtres')
    expect(frAccounts.ledger.filters.date_from).toBe('Du')
    expect(frAccounts.ledger.filters.date_to).toBe('Au')
    expect(frAccounts.ledger.filters.property).toBe('Bien')
    expect(frAccounts.ledger.filters.property_placeholder).toBe('Tous les biens')
    expect(frAccounts.ledger.filters.entry_type_options.payout).toBe('Versement')
    expect(frAccounts.ledger.filters.entry_type_options.opening_balance).toBe('Solde reporté')
    expect(frAccounts.ledger.filters.source_options.import).toBe('Importé')
    expect(frAccounts.ledger.filters.clear).toBe('Effacer')
    expect(frAccounts.ledger.filters.apply).toBe('Appliquer')
    expect(frAccounts.ledger.filters.no_results).toBe('Aucune écriture ne correspond à ces filtres.')
  })

  it('fr/accounts.json contains ledger.errors keys', () => {
    expect(frAccounts.ledger.errors).toBeDefined()
    expect(frAccounts.ledger.errors.invalid_date_range).toBe('La date de fin doit être postérieure à la date de début')
    expect(frAccounts.ledger.errors.load_failed).toBe('Échec du chargement des écritures')
  })

  it('en/owner.json contains badge keys', () => {
    expect(enOwner.badge).toBeDefined()
    expect(enOwner.badge.no_managed_properties).toBe('No managed properties')
    expect(enOwner.badge.no_managed_properties_tooltip).toBe(
      'This owner has no active properties, mandates, or ledger entries.'
    )
  })

  it('fr/owner.json contains badge keys', () => {
    expect(frOwner.badge).toBeDefined()
    expect(frOwner.badge.no_managed_properties).toBe('Aucun bien sous gestion')
    expect(frOwner.badge.no_managed_properties_tooltip).toBe(
      "Ce propriétaire n'a aucun bien, mandat actif, ou écriture comptable."
    )
  })
})