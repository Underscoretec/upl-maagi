<template>
  <div :class="embedded ? '' : 'p-6 max-w-4xl mx-auto'">
    <!-- Page Header (hidden when embedded inside the Configuration shell section) -->
    <div v-if="!embedded" class="mb-8">
      <div class="flex items-center gap-4 mb-2">
        <button
          class="text-gray-500 hover:text-gray-700"
          data-testid="back-to-configuration"
          @click="router.push({ name: 'agency-configuration' })"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
        </button>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('accountingSettings.title') }}</h1>
      </div>
      <p class="text-sm text-gray-500 ml-9">{{ t('accountingSettings.subtitle') }}</p>
      <!-- Cross-link to the parallel customizations framework preview (PR-4). -->
      <router-link
        :to="{ name: 'customizations' }"
        class="ml-9 inline-block mt-2 text-xs text-primary-600 hover:text-primary-800"
        data-testid="link-to-customizations-preview"
      >
        {{ t('customizations.openFromClassic') }}
      </router-link>
    </div>

    <div class="space-y-6">
      <!-- Existing Accounting (attribution mode) section -->
      <SettingsPanel :title="t('accountingSettings.title')" :description="t('accountingSettings.subtitle')">
          <form @submit.prevent="handleSave" class="space-y-5">
            <!-- Attribution Mode Select -->
            <div>
              <label for="as-attribution-mode" class="block text-sm font-medium text-gray-700">
                {{ t('accountingSettings.attributionMode.label') }}
              </label>
              <select
                id="as-attribution-mode"
                v-model="selectedMode"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option value="clearance">{{ t('accountingSettings.attributionMode.options.clearance') }}</option>
                <option value="deposit">{{ t('accountingSettings.attributionMode.options.deposit') }}</option>
              </select>

              <!-- Contextual help text — updates as the user changes the selection -->
              <p class="mt-2 text-xs text-gray-500">
                {{ t(`accountingSettings.attributionMode.help.${selectedMode}`) }}
              </p>
            </div>

            <!-- Save Button -->
            <div class="flex justify-end pt-2">
              <button
                type="submit"
                :disabled="saving"
                class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
              >
                {{ saving ? t('accountingSettings.saving') : t('accountingSettings.save') }}
              </button>
            </div>
          </form>
      </SettingsPanel>

      <!-- 3.1.2 — PaymentProfile editor -->
      <LeaseDefaultsEditor
        :initial="leaseDefaults.paymentProfile ?? undefined"
        @saved="onProfileSaved"
      />

      <!-- 3.1.3 — Fee catalog editor -->
      <FeeCatalogEditor
        :initial="leaseDefaults.feeCatalog ?? []"
        @saved="onFeeCatalogSaved"
      />

      <!-- Payment Method Catalog Phase 2, Stage C — payment methods editor.
           Self-loads its provenance-tagged read on mount (unlike the two
           editors above, which receive :initial from this parent). -->
      <PaymentMethodCatalogEditor @saved="onPaymentMethodCatalogSaved" />

      <!-- Renter payment policy (pay-toward-account): partial / overpay opt-out. -->
      <SettingsPanel
        :title="t('accountingSettings.renterPolicy.title')"
        :description="t('accountingSettings.renterPolicy.subtitle')"
      >
        <div class="space-y-4 max-w-2xl">
          <label class="flex items-start gap-3 cursor-pointer">
            <input type="checkbox" v-model="renterPolicy.allowPartialPayments" class="mt-1 h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
            <span>
              <span class="block text-sm font-medium text-gray-900">{{ t('accountingSettings.renterPolicy.allowPartial') }}</span>
              <span class="block text-xs text-gray-500">{{ t('accountingSettings.renterPolicy.allowPartialHelp') }}</span>
            </span>
          </label>
          <label class="flex items-start gap-3 cursor-pointer">
            <input type="checkbox" v-model="renterPolicy.allowOverpayment" class="mt-1 h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
            <span>
              <span class="block text-sm font-medium text-gray-900">{{ t('accountingSettings.renterPolicy.allowOverpay') }}</span>
              <span class="block text-xs text-gray-500">{{ t('accountingSettings.renterPolicy.allowOverpayHelp') }}</span>
            </span>
          </label>
          <button
            type="button"
            class="btn-primary text-sm px-4 py-1.5"
            :disabled="renterPolicySaving"
            @click="saveRenterPolicy"
          >
            {{ renterPolicySaving ? t('accountingSettings.saving') : t('accountingSettings.save') }}
          </button>
        </div>
      </SettingsPanel>

      <!-- Generation schedules (axis F/D): when renter invoices + owner statements generate. -->
      <GenerationScheduleEditor @saved="onGenerationScheduleSaved" />
    </div>

    <!-- Success Toast -->
    <div
      v-if="showSuccess"
      class="fixed bottom-4 right-4 z-50 rounded-md bg-green-50 border border-green-200 p-4 shadow-lg"
      role="alert"
    >
      <div class="flex">
        <svg class="h-5 w-5 text-green-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.857-9.809a.75.75 0 00-1.214-.882l-3.483 4.79-1.88-1.88a.75.75 0 10-1.06 1.061l2.5 2.5a.75.75 0 001.137-.089l4-5.5z" clip-rule="evenodd" />
        </svg>
        <p class="ml-3 text-sm text-green-800">{{ t('accountingSettings.saveSuccess') }}</p>
      </div>
    </div>

    <!-- Error Toast -->
    <div
      v-if="saveError"
      class="fixed bottom-4 right-4 z-50 rounded-md bg-red-50 border border-red-200 p-4 shadow-lg"
      role="alert"
    >
      <div class="flex">
        <svg class="h-5 w-5 text-red-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
        </svg>
        <p class="ml-3 text-sm text-red-800">{{ errorMessage }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { accountingSettingsApi } from '@/services/accountingSettingsApi'
import type { AttributionMode } from '@/services/accountingSettingsApi'
import { MAAGIApiError } from '@/services/apiClient'
import { leaseDefaultsApi, type LeaseDefaults, type PaymentProfile, type CatalogFee } from '@/services/leaseDefaultsApi'
import SettingsPanel from '../components/SettingsPanel.vue'
import LeaseDefaultsEditor from '../components/LeaseDefaultsEditor.vue'
import FeeCatalogEditor from '../components/FeeCatalogEditor.vue'
import PaymentMethodCatalogEditor from '../components/PaymentMethodCatalogEditor.vue'
import GenerationScheduleEditor from '../components/GenerationScheduleEditor.vue'
import { renterPaymentPolicyApi, type RenterPaymentPolicy } from '@/services/renterPaymentPolicyApi'

// When embedded inside the Configuration shell's Finance & Payments section the
// page header/back-link are hidden and the outer padding is dropped so it sits
// flush in the section pane. Standalone route use keeps the full page chrome.
defineProps<{ embedded?: boolean }>()

const { t } = useI18n()
const router = useRouter()

const selectedMode = ref<AttributionMode>('clearance')
const saving = ref(false)
const showSuccess = ref(false)
const saveError = ref(false)
const errorMessage = ref('')

// Phase 3.1 — lease defaults state
const leaseDefaults = ref<LeaseDefaults>({ paymentProfile: undefined, feeCatalog: [] })
function onProfileSaved(profile: PaymentProfile) {
  leaseDefaults.value = { ...leaseDefaults.value, paymentProfile: profile }
  showSuccess.value = true
  setTimeout(() => { showSuccess.value = false }, 3000)
}
function onFeeCatalogSaved(fees: CatalogFee[]) {
  leaseDefaults.value = { ...leaseDefaults.value, feeCatalog: fees }
  showSuccess.value = true
  setTimeout(() => { showSuccess.value = false }, 3000)
}
function onPaymentMethodCatalogSaved() {
  showSuccess.value = true
  setTimeout(() => { showSuccess.value = false }, 3000)
}
function onGenerationScheduleSaved() {
  showSuccess.value = true
  setTimeout(() => { showSuccess.value = false }, 3000)
}

async function loadSettings() {
  try {
    const settings = await accountingSettingsApi.getAccountingSettings()
    selectedMode.value = settings.attributionMode
  } catch {
    // Fall back to default — clearance is the backend default for new tenants
  }
}

async function handleSave() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.accounting'),
  })
  if (!reason) return
  saving.value = true
  saveError.value = false
  errorMessage.value = ''

  try {
    const updated = await accountingSettingsApi.updateAccountingSettings(selectedMode.value, reason)
    selectedMode.value = updated.attributionMode
    showSuccess.value = true
    setTimeout(() => { showSuccess.value = false }, 3000)
  } catch (err) {
    const code = err instanceof MAAGIApiError ? err.code : undefined
    const i18nKey = code ? `accountingSettings.errors.${code}` : undefined
    const localized = i18nKey ? t(i18nKey) : undefined
    errorMessage.value = (localized && localized !== i18nKey)
      ? localized
      : t('accountingSettings.saveError')
    saveError.value = true
    setTimeout(() => { saveError.value = false }, 4000)
  } finally {
    saving.value = false
  }
}

async function loadLeaseDefaults() {
  try {
    leaseDefaults.value = await leaseDefaultsApi.get()
  } catch {
    leaseDefaults.value = { paymentProfile: undefined, feeCatalog: [] }
  }
}

// Renter payment policy (pay-toward-account) — both default ON.
const renterPolicy = ref<RenterPaymentPolicy>({ allowPartialPayments: true, allowOverpayment: true })
const renterPolicySaving = ref(false)

async function loadRenterPolicy() {
  try {
    renterPolicy.value = await renterPaymentPolicyApi.get()
  } catch {
    renterPolicy.value = { allowPartialPayments: true, allowOverpayment: true }
  }
}

async function saveRenterPolicy() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.renterPaymentPolicy'),
  })
  if (!reason) return
  renterPolicySaving.value = true
  try {
    renterPolicy.value = await renterPaymentPolicyApi.update(renterPolicy.value, reason)
    showSuccess.value = true
    setTimeout(() => { showSuccess.value = false }, 3000)
  } catch {
    errorMessage.value = t('accountingSettings.saveError')
    saveError.value = true
    setTimeout(() => { saveError.value = false }, 4000)
  } finally {
    renterPolicySaving.value = false
  }
}

onMounted(() => {
  loadSettings()
  loadLeaseDefaults()
  loadRenterPolicy()
})
</script>
