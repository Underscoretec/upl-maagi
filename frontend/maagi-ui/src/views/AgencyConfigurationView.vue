<template>
  <div class="agency-configuration-view p-6 max-w-[1600px] mx-auto">
    <!-- Header — mirrors the sibling Data Management page (no breadcrumb). -->
    <div>
      <h1 class="text-2xl font-bold text-gray-900">{{ t('configuration.pageTitle') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('configuration.pageSubtitle') }}</p>
    </div>

    <!-- Underline tab bar (same treatment as Data Management). -->
    <div class="mt-5 border-b border-gray-200">
      <nav class="-mb-px flex gap-8 overflow-x-auto" role="tablist" aria-label="Configuration tabs">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          role="tab"
          :data-testid="`cfg-tab-${tab.key}`"
          class="whitespace-nowrap border-b-2 pb-3 text-sm font-medium focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded-t"
          :class="activeTab === tab.key
            ? 'border-primary-600 text-primary-600'
            : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'"
          :aria-selected="activeTab === tab.key"
          :aria-current="activeTab === tab.key ? 'page' : undefined"
          @click="setTab(tab.key)"
        >
          {{ t(tab.labelKey) }}
        </button>
      </nav>
    </div>

    <div class="mt-6">
      <!-- OVERVIEW: area cards + context rail -->
      <div
        v-if="activeTab === 'overview'"
        class="grid grid-cols-1 lg:grid-cols-[1fr_20rem] gap-7 items-start"
        data-testid="cfg-section-overview"
      >
        <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-4 self-start content-start auto-rows-min">
          <button
            v-for="area in areas"
            :key="area.key"
            type="button"
            :data-testid="`cfg-area-${area.key}`"
            class="text-left bg-white border border-gray-200 rounded-2xl p-5 shadow-sm hover:shadow-md hover:border-gray-300 transition flex flex-col focus:outline-none focus:ring-2 focus:ring-primary-200"
            @click="setTab(area.key)"
          >
            <span
              class="w-10 h-10 rounded-xl flex items-center justify-center mb-3"
              :class="area.chip"
              v-html="area.icon"
            ></span>
            <h3 class="text-[15px] font-semibold text-gray-900">{{ t(`configuration.areas.${area.key}.title`) }}</h3>
            <p class="mt-1 mb-3 text-xs text-gray-500 leading-relaxed flex-1">{{ t(`configuration.areas.${area.key}.desc`) }}</p>
            <span class="self-end text-gray-300 text-lg leading-none">›</span>
          </button>
        </div>

        <aside class="space-y-4" data-testid="cfg-overview-rail">
          <!-- Agency information — name + Edit profile (brand/profile lives behind it). -->
          <div class="bg-white border border-gray-200 rounded-2xl p-5 shadow-sm">
            <div class="flex items-center gap-2 mb-3">
              <svg class="w-5 h-5 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7">
                <rect x="4" y="3" width="16" height="18" rx="1.5" /><path d="M9 7h2M13 7h2M9 11h2M13 11h2M9 15h2M13 15h2" />
              </svg>
              <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.agencyInfo.title') }}</span>
            </div>
            <p class="text-sm font-semibold text-gray-900">{{ agencyName }}</p>
            <p class="mt-1 mb-4 text-xs text-gray-500">{{ t('configuration.agencyInfo.summary') }}</p>
            <button
              type="button"
              data-testid="cfg-edit-profile"
              class="w-full inline-flex items-center justify-center gap-2 rounded-lg border border-gray-300 px-3 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="brandingCard?.openEditor()"
            >
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 20h4L18 10l-4-4L4 16z" /><path stroke-linecap="round" stroke-linejoin="round" d="M13 7l4 4" />
              </svg>
              {{ t('configuration.agencyInfo.editProfile') }}
            </button>
          </div>

          <!-- Country defaults — read-only, sourced from the tenant's country pack. -->
          <div class="bg-white border border-gray-200 rounded-2xl p-5 shadow-sm" data-testid="cfg-country-defaults">
            <div class="flex items-start gap-2 mb-3">
              <span v-if="flag" class="text-xl leading-none shrink-0" aria-hidden="true">{{ flag }}</span>
              <svg v-else class="w-5 h-5 text-indigo-600 shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7">
                <circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3c2.5 2.5 2.5 15 0 18M12 3c-2.5 2.5-2.5 15 0 18" />
              </svg>
              <span class="text-[15px] font-semibold text-gray-900 leading-snug">
                {{ t('configuration.countryDefaults.title') }}<template v-if="country"> · {{ country }}</template>
              </span>
            </div>
            <dl class="divide-y divide-gray-100">
              <div class="flex justify-between items-center py-2.5 text-sm">
                <dt class="text-gray-500">{{ t('configuration.countryDefaults.currency') }}</dt>
                <dd class="font-semibold text-gray-900">{{ currency }}</dd>
              </div>
              <div class="flex justify-between items-center py-2.5 text-sm">
                <dt class="text-gray-500">{{ t('configuration.countryDefaults.timezone') }}</dt>
                <dd class="font-semibold text-gray-900">{{ timezone }}</dd>
              </div>
              <div class="flex justify-between items-center py-2.5 text-sm">
                <dt class="text-gray-500">{{ t('configuration.countryDefaults.language') }}</dt>
                <dd class="font-semibold text-gray-900">{{ language }}</dd>
              </div>
              <div class="flex justify-between items-center py-2.5 text-sm">
                <dt class="text-gray-500">{{ t('configuration.countryDefaults.regulatory') }}</dt>
                <dd>
                  <span class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-500">
                    <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><rect x="4" y="10" width="16" height="10" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" /></svg>
                    {{ t('configuration.countryDefaults.locked') }}
                  </span>
                </dd>
              </div>
            </dl>
          </div>
        </aside>
      </div>

      <!-- BILLING: Rent schedule & move-in | Renewal | Fee catalog -->
      <div v-else-if="activeTab === 'billing'" class="space-y-6" data-testid="cfg-section-billing">
        <div class="flex flex-wrap gap-3">
          <button
            v-for="sub in billSubTabs"
            :key="sub.key"
            type="button"
            :data-testid="`cfg-bill-subtab-${sub.key}`"
            class="inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-sm font-semibold focus:outline-none"
            :class="billSubTab === sub.key ? 'border-primary-300 bg-primary-50 text-primary-700' : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50'"
            @click="billSubTab = sub.key"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" v-html="sub.icon"></svg>
            {{ t(sub.labelKey) }}
          </button>
        </div>
        <ConfigTermsPanel v-if="billSubTab === 'terms'" />
        <div v-else-if="billSubTab === 'firstInvoice'" class="space-y-6">
          <ConfigFirstInvoicePanel />
          <ConfigDepositCustodyPanel @saved="flashSuccess" />
        </div>
        <ConfigRenewalPanel v-else-if="billSubTab === 'renewal'" />
        <AgencyDefaultCommissionCard v-else-if="billSubTab === 'commissions'" />
        <FeeCatalogEditor v-else :initial="leaseDefaults.feeCatalog ?? []" @saved="onFeeCatalogSaved" />
      </div>

      <!-- PAYMENTS: collection accounts | payment methods (+ renter payment policy) -->
      <div v-else-if="activeTab === 'payments'" class="space-y-6" data-testid="cfg-section-payments">
        <div class="flex flex-wrap gap-3">
          <button
            v-for="sub in paySubTabs"
            :key="sub.key"
            type="button"
            :data-testid="`cfg-pay-subtab-${sub.key}`"
            class="inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-sm font-semibold focus:outline-none"
            :class="paySubTab === sub.key ? 'border-primary-300 bg-primary-50 text-primary-700' : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50'"
            @click="paySubTab = sub.key"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" v-html="sub.icon"></svg>
            {{ t(sub.labelKey) }}
          </button>
        </div>

        <div v-if="paySubTab === 'collection'" class="grid grid-cols-1 xl:grid-cols-[1fr_340px] gap-6">
          <CollectionAccountsPanel class="min-w-0 self-start" @saved="flashSuccess" />
          <aside class="self-start bg-[#EEF4FF] border border-[#DCE8FF] rounded-2xl p-4" data-testid="cfg-collection-about">
            <div class="flex items-center gap-2 mb-1.5">
              <svg class="w-4 h-4 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
              <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.collectionAccounts.about.title') }}</span>
            </div>
            <p class="text-xs text-gray-600 leading-relaxed mb-3">{{ t('configuration.collectionAccounts.about.body') }}</p>
            <ul class="space-y-1.5">
              <li v-for="b in ['b1', 'b2', 'b4', 'b3']" :key="b" class="flex items-start gap-2 text-xs text-gray-600">
                <svg class="w-4 h-4 text-emerald-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" /><path d="M8 12l2.5 2.5L16 9" /></svg>
                {{ t(`configuration.collectionAccounts.about.${b}`) }}
              </li>
            </ul>
          </aside>
        </div>

        <div v-else class="grid grid-cols-1 xl:grid-cols-[1fr_340px] gap-6">
          <PaymentMethodCatalogEditor class="min-w-0 self-start" @saved="flashSuccess" @configure="setTab('integrations')" />
        <aside class="space-y-4 self-start">
          <!-- About payment methods -->
          <div class="bg-[#EEF4FF] border border-[#DCE8FF] rounded-2xl p-4">
            <div class="flex items-center gap-2 mb-1.5">
              <svg class="w-4 h-4 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
              <span class="text-[15px] font-semibold text-gray-900">{{ t('paymentMethodCatalog.about.title') }}</span>
            </div>
            <p class="text-xs text-gray-600 leading-relaxed mb-3">{{ t('paymentMethodCatalog.about.body') }}</p>
            <ul class="space-y-1.5">
              <li v-for="b in ['b1', 'b2', 'b3']" :key="b" class="flex items-center gap-2 text-xs text-gray-600">
                <svg class="w-4 h-4 text-emerald-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" /><path d="M8 12l2.5 2.5L16 9" /></svg>
                {{ t(`paymentMethodCatalog.about.${b}`) }}
              </li>
            </ul>
          </div>
          <ConfigRenterPolicyPanel @saved="flashSuccess" />
        </aside>
        </div>
      </div>

      <!-- PAYOUTS & STATEMENTS: attribution + generation schedule + month-end close -->
      <div v-else-if="activeTab === 'payouts'" class="space-y-6" data-testid="cfg-section-payouts">
        <ConfigPayoutAttributionPanel @saved="flashSuccess" />
        <GenerationScheduleEditor @saved="flashSuccess" />
        <ConfigOwnerReviewRulesPanel @saved="flashSuccess" />
        <ConfigCloseChecklistPanel />
        <ConfigDeclarationFeePanel @saved="flashSuccess" />
        <ConfigReceiptLookupPanel @saved="flashSuccess" />
      </div>

      <!-- DOCUMENTS & NUMBERING: Numbering | Templates sub-tabs (keeps each list short). -->
      <div v-else-if="activeTab === 'documents'" class="space-y-6" data-testid="cfg-section-documents">
        <div class="flex flex-wrap gap-3">
          <button
            v-for="sub in docSubTabs"
            :key="sub.key"
            type="button"
            :data-testid="`cfg-doc-subtab-${sub.key}`"
            class="inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-sm font-semibold focus:outline-none"
            :class="docSubTab === sub.key ? 'border-primary-300 bg-primary-50 text-primary-700' : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50'"
            @click="docSubTab = sub.key"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" v-html="sub.icon"></svg>
            {{ t(sub.labelKey) }}
          </button>
        </div>
        <ConfigNumberingPanel v-if="docSubTab === 'numbering'" />
        <template v-else>
          <DocumentPrintSettingsPanel />
          <PartyTitlesSettingsPanel />
          <ConfigTemplatesPanel />
        </template>
      </div>

      <!-- WORKFLOWS — mockup-style cards: optional stage toggles + flow preview. -->
      <div v-else-if="activeTab === 'workflows'" class="space-y-6" data-testid="cfg-section-workflows">
        <ConfigWorkflowsPanel @saved="flashSuccess" />
        <ConfigApprovalsPanel @saved="flashSuccess" />
      </div>

      <!-- INTEGRATIONS: payment gateways + messaging/delivery -->
      <div v-else-if="activeTab === 'integrations'" class="space-y-6" data-testid="cfg-section-integrations">
        <div class="flex flex-wrap gap-3">
          <button
            v-for="sub in intSubTabs"
            :key="sub.key"
            type="button"
            :data-testid="`cfg-int-subtab-${sub.key}`"
            class="inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-sm font-semibold focus:outline-none"
            :class="intSubTab === sub.key ? 'border-primary-300 bg-primary-50 text-primary-700' : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50'"
            @click="intSubTab = sub.key"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" v-html="sub.icon"></svg>
            {{ t(sub.labelKey) }}
          </button>
        </div>
        <PaymentGatewaySettings v-if="intSubTab === 'gateways'" embedded />
        <PaymentLinksSettingsPanel v-else-if="intSubTab === 'links'" />
        <MessagingChannelsPanel v-else />
      </div>
    </div>

    <!-- Success / error toasts (for the inline attribution + renter-policy panels) -->
    <div v-if="showSuccess" class="fixed bottom-4 right-4 z-50 rounded-md bg-green-50 border border-green-200 p-4 shadow-lg" role="alert">
      <p class="text-sm text-green-800">{{ t('configuration.saved') }}</p>
    </div>
    <div v-if="saveError" class="fixed bottom-4 right-4 z-50 rounded-md bg-red-50 border border-red-200 p-4 shadow-lg" role="alert">
      <p class="text-sm text-red-800">{{ errorMessage }}</p>
    </div>

    <!-- Agency profile & branding editor (modal only), opened by "Edit profile". -->
    <BrandingCard ref="brandingCard" headless />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { leaseDefaultsApi, type LeaseDefaults, type CatalogFee } from '@/services/leaseDefaultsApi'
import { tenantApi, type Tenant } from '@/services/tenantApi'
import { countryFlag, countryName } from '@/features/admin/utils/country'
// Reused editors (unchanged) — recomposed into the new tabbed IA.
import ConfigTermsPanel from '@/features/settings/components/ConfigTermsPanel.vue'
import ConfigFirstInvoicePanel from '@/features/settings/components/ConfigFirstInvoicePanel.vue'
import ConfigDeclarationFeePanel from '@/features/settings/components/ConfigDeclarationFeePanel.vue'
import ConfigReceiptLookupPanel from '@/features/settings/components/ConfigReceiptLookupPanel.vue'
import ConfigDepositCustodyPanel from '@/features/settings/components/ConfigDepositCustodyPanel.vue'
import FeeCatalogEditor from '@/features/settings/components/FeeCatalogEditor.vue'
import AgencyDefaultCommissionCard from '@/features/settings/components/AgencyDefaultCommissionCard.vue'
import PaymentMethodCatalogEditor from '@/features/settings/components/PaymentMethodCatalogEditor.vue'
import CollectionAccountsPanel from '@/features/settings/components/CollectionAccountsPanel.vue'
import GenerationScheduleEditor from '@/features/settings/components/GenerationScheduleEditor.vue'
import ConfigOwnerReviewRulesPanel from '@/features/settings/components/ConfigOwnerReviewRulesPanel.vue'
import ConfigRenterPolicyPanel from '@/features/settings/components/ConfigRenterPolicyPanel.vue'
import ConfigPayoutAttributionPanel from '@/features/settings/components/ConfigPayoutAttributionPanel.vue'
import ConfigNumberingPanel from '@/features/settings/components/ConfigNumberingPanel.vue'
import ConfigCloseChecklistPanel from '@/features/settings/components/ConfigCloseChecklistPanel.vue'
import ConfigApprovalsPanel from '@/features/settings/components/ConfigApprovalsPanel.vue'
import ConfigRenewalPanel from '@/features/settings/components/ConfigRenewalPanel.vue'
import PaymentGatewaySettings from '@/features/settings/views/PaymentGatewaySettings.vue'
import ConfigWorkflowsPanel from '@/features/settings/components/ConfigWorkflowsPanel.vue'
import ConfigTemplatesPanel from '@/features/settings/components/ConfigTemplatesPanel.vue'
import MessagingChannelsPanel from '@/features/settings/components/MessagingChannelsPanel.vue'
import PaymentLinksSettingsPanel from '@/features/settings/components/PaymentLinksSettingsPanel.vue'
import DocumentPrintSettingsPanel from '@/features/settings/components/DocumentPrintSettingsPanel.vue'
import PartyTitlesSettingsPanel from '@/features/settings/components/PartyTitlesSettingsPanel.vue'
import BrandingCard from '@/components/configuration/BrandingCard.vue'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

// Agency + country-defaults rail (Overview) — sourced from the tenant's own
// country pack, so the regional values match the tenant info.
const tenant = ref<Tenant | null>(null)
const LANG: Record<string, string> = { fr: 'Français', en: 'English', es: 'Español', pt: 'Português', ar: 'العربية' }
const agencyName = computed(() => tenant.value?.name || '—')
const currency = computed(() => tenant.value?.localization?.currency || '—')
const timezone = computed(() => tenant.value?.localization?.timezone || '—')
const language = computed(() => {
  const raw = tenant.value?.localization?.primary_language || ''
  return LANG[raw.toLowerCase()] || raw || '—'
})
// The ISO 3166-1 alpha-2 code comes straight from the tenant (its `country`
// column / country-pack identity). Flag + localized name via the shared util;
// the postal address name is only a fallback when the code is absent.
const countryCode = computed(() => (tenant.value?.country || '').toUpperCase())
const flag = computed(() => countryFlag(countryCode.value))
const country = computed(() => {
  const name = countryCode.value ? countryName(countryCode.value, String(locale.value)) : ''
  return name || tenant.value?.company_info?.address?.country || ''
})

// Tenant-admin configuration areas → underline tabs. Overview is the landing;
// the other six map 1:1 to the Overview cards.
const tabs = [
  { key: 'overview', labelKey: 'configuration.tabs.overview' },
  { key: 'billing', labelKey: 'configuration.tabs.billing' },
  { key: 'payments', labelKey: 'configuration.tabs.payments' },
  { key: 'payouts', labelKey: 'configuration.tabs.payouts' },
  { key: 'documents', labelKey: 'configuration.tabs.documents' },
  { key: 'workflows', labelKey: 'configuration.tabs.workflows' },
  { key: 'integrations', labelKey: 'configuration.tabs.integrations' },
] as const

const ic = (p: string) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" class="w-5 h-5">${p}</svg>`
// Overview cards (six configurable areas). Agency profile & branding is reached
// from the context rail's Edit button, not a card. Chip classes are written as
// full literals so Tailwind's content scanner keeps them (no dynamic class names).
const areas = [
  { key: 'billing', chip: 'bg-indigo-50 text-indigo-600', icon: ic('<path stroke-linecap="round" stroke-linejoin="round" d="M3 11l9-7 9 7"/><path stroke-linecap="round" stroke-linejoin="round" d="M5 10v10h14V10"/>') },
  { key: 'payments', chip: 'bg-green-50 text-green-600', icon: ic('<rect x="2.5" y="6" width="19" height="12" rx="2"/><path d="M2.5 10h19"/>') },
  { key: 'payouts', chip: 'bg-purple-50 text-purple-600', icon: ic('<path stroke-linecap="round" stroke-linejoin="round" d="M3 21h18M5 21V9l7-4 7 4v12M9 21v-7h6v7"/>') },
  { key: 'documents', chip: 'bg-amber-50 text-amber-600', icon: ic('<path stroke-linecap="round" stroke-linejoin="round" d="M7 2.5h7l4 4v15H7z"/><path stroke-linecap="round" stroke-linejoin="round" d="M14 2.5v4h4"/>') },
  { key: 'workflows', chip: 'bg-teal-50 text-teal-600', icon: ic('<circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="6" r="2.5"/><circle cx="12" cy="18" r="2.5"/><path d="M6 8.5v3a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2v-3M12 13.5v2"/>') },
  { key: 'integrations', chip: 'bg-blue-50 text-blue-600', icon: ic('<path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 0 0 7.07 0l2-2a5 5 0 1 0-7.07-7.07l-1.5 1.5"/><path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 0 0-7.07 0l-2 2a5 5 0 1 0 7.07 7.07l1.5-1.5"/>') },
] as const

// Billing sub-tabs — rent schedule & move-in defaults, renewal, fee catalog.
const billSubTabs = [
  { key: 'terms', labelKey: 'configuration.billingSubtabs.terms', icon: '<rect x="3" y="4" width="18" height="17" rx="2"/><path d="M3 9h18M8 2v4M16 2v4"/>' },
  { key: 'firstInvoice', labelKey: 'configuration.billingSubtabs.firstInvoice', icon: '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><path d="M3.3 7L12 12l8.7-5M12 22V12"/>' },
  { key: 'renewal', labelKey: 'configuration.billingSubtabs.renewal', icon: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 4v4h4"/>' },
  { key: 'feeCatalog', labelKey: 'configuration.billingSubtabs.feeCatalog', icon: '<path d="M20.6 13.4l-7.2 7.2a2 2 0 0 1-2.8 0L2 12V2h10l8.6 8.6a2 2 0 0 1 0 2.8z"/><circle cx="7" cy="7" r="1"/>' },
  { key: 'commissions', labelKey: 'configuration.billingSubtabs.commissions', icon: '<path d="M12 1v22M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>' },
] as const
// A deep link can open a sub-tab directly (?section=billing&sub=commissions).
const initialSub = Array.isArray(route.query.sub) ? route.query.sub[0] : route.query.sub
const billSubTab = ref<string>(billSubTabs.some((b) => b.key === initialSub) ? (initialSub as string) : 'terms')

// Payments sub-tabs — where renters pay (collection accounts) and which methods are accepted.
const paySubTabs = [
  { key: 'collection', labelKey: 'configuration.paymentSubtabs.collection', icon: '<path d="M3 10l9-6 9 6M5 10v9h14v-9M9 19v-5h6v5"/>' },
  { key: 'methods', labelKey: 'configuration.paymentSubtabs.methods', icon: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18"/>' },
] as const
const paySubTab = ref<string>(paySubTabs.some((p) => p.key === initialSub) ? (initialSub as string) : 'collection')

// Integrations sub-tabs — payment gateways, payment links and message channels, same style as Billing.
const intSubTabs = [
  { key: 'gateways', labelKey: 'configuration.integrationSubtabs.gateways', icon: '<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M2 10h20M6 15h4"/>' },
  { key: 'links', labelKey: 'configuration.integrationSubtabs.links', icon: '<path d="M10 13a5 5 0 0 0 7.07 0l3-3a5 5 0 0 0-7.07-7.07l-1.5 1.5"/><path d="M14 11a5 5 0 0 0-7.07 0l-3 3a5 5 0 0 0 7.07 7.07l1.5-1.5"/>' },
  { key: 'messaging', labelKey: 'configuration.integrationSubtabs.messaging', icon: '<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>' },
] as const
const intSubTab = ref<string>('gateways')

// Documents sub-tabs — numbering and templates kept separate (each list is long), same style as Billing.
const docSubTabs = [
  { key: 'numbering', labelKey: 'configuration.docSubtabs.numbering', icon: '<path d="M4 9h16M4 15h16M10 3L8 21M16 3l-2 18"/>' },
  { key: 'templates', labelKey: 'configuration.docSubtabs.templates', icon: '<path d="M7 2.5h7l4 4v15H7z"/><path d="M14 2.5v4h4M10 12h5M10 16h5"/>' },
] as const
const docSubTab = ref<string>('numbering')

const validKeys = tabs.map((t0) => t0.key) as readonly string[]
// Back-compat: old left-rail section keys (and redirects pointing at them) resolve
// into the new tabs so existing deep-links keep working.
const legacyMap: Record<string, string> = {
  organization: 'overview',
  peopleAccess: 'overview',
  financePayments: 'billing',
  leasingWorkflows: 'workflows',
  communications: 'integrations',
  securityIntegrations: 'integrations',
  advanced: 'overview',
}
function tabFromRoute(): string {
  const q = route.query.section
  const s = (Array.isArray(q) ? q[0] : q) ?? ''
  if (validKeys.includes(s)) return s
  if (s in legacyMap) return legacyMap[s]
  return 'overview'
}

const activeTab = ref<string>(tabFromRoute())
function setTab(key: string) {
  activeTab.value = key
  router.replace({ query: { ...route.query, section: key } }).catch(() => {})
}
watch(() => route.query.section, () => { activeTab.value = tabFromRoute() })

// --- shared toast ---
// Agency profile & branding editor (opened from the rail's "Edit profile").
const brandingCard = ref<InstanceType<typeof BrandingCard> | null>(null)

const showSuccess = ref(false)
const saveError = ref(false)
const errorMessage = ref('')
function flashSuccess() {
  showSuccess.value = true
  setTimeout(() => { showSuccess.value = false }, 3000)
}
function flashError(msg: string) {
  errorMessage.value = msg
  saveError.value = true
  setTimeout(() => { saveError.value = false }, 4000)
}

// --- Billing: lease defaults + fee catalog ---
const leaseDefaults = ref<LeaseDefaults>({ paymentProfile: undefined, feeCatalog: [] })
function onFeeCatalogSaved(fees: CatalogFee[]) {
  leaseDefaults.value = { ...leaseDefaults.value, feeCatalog: fees }
  flashSuccess()
}

// Renter payment policy + owner statement attribution now live in their own panels
// (ConfigRenterPolicyPanel / ConfigPayoutAttributionPanel), which load + save themselves.

onMounted(async () => {
  try { tenant.value = await tenantApi.getCurrentTenant() } catch { /* rail falls back to — */ }
  try { leaseDefaults.value = await leaseDefaultsApi.get() } catch { /* defaults */ }
})
</script>

<style scoped></style>
