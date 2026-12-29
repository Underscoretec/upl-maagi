/**
 * The payout methods the agency can offer for an owner, from its payment method catalog: the enabled mobile
 * money providers, and "Other" only when the agency has configured a method of its own besides the standard
 * ones. When the catalog cannot be read no provider is guessed: the drawer then asks for the provider's name.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { paymentMethodCatalogApi, type PaymentMethodCatalogEntry } from '@/services/paymentMethodCatalogApi'
import { isMobileMoneyMethodCode } from '@/utils/mobileMoneyMethod'

export interface PayoutOption {
  value: string
  label: string
}

/** Provider and custom-method options from a catalog; pure so it is tested directly. */
export function payoutOptionsFromCatalog(catalog: PaymentMethodCatalogEntry[], french: boolean) {
  const label = (m: PaymentMethodCatalogEntry) => (french ? m.label_fr : m.label_en) || m.label_en || m.code
  const enabled = catalog.filter((m) => m.enabled)
  return {
    providers: enabled.filter((m) => isMobileMoneyMethodCode(m.code)).map((m) => ({ value: label(m), label: label(m) })),
    others: enabled.filter((m) => m.source === 'custom').map((m) => ({ value: label(m), label: label(m) })),
  }
}

export function usePayoutMethods() {
  const { locale } = useI18n()
  const catalog = ref<PaymentMethodCatalogEntry[]>([])
  const loaded = ref(false)

  onMounted(async () => {
    try {
      catalog.value = (await paymentMethodCatalogApi.get()) ?? []
    } catch {
      catalog.value = []
    } finally {
      loaded.value = true
    }
  })

  const options = computed(() => payoutOptionsFromCatalog(catalog.value, locale.value.startsWith('fr')))
  return {
    loaded,
    mobileProviders: computed(() => options.value.providers),
    otherMethods: computed(() => options.value.others),
  }
}
