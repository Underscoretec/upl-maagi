<template>
  <div :class="embedded ? '' : 'p-6 max-w-4xl mx-auto'">
    <!-- Page Header (hidden when embedded in the Configuration shell section) -->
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
        <h1 class="text-2xl font-bold text-gray-900">{{ t('paymentGateways.title') }}</h1>
      </div>
      <p class="text-sm text-gray-500 ml-9">{{ t('paymentGateways.subtitle') }}</p>
    </div>

    <!-- Access denied — no read permission at all -->
    <div v-if="!canRead" data-testid="pg-access-denied" class="bg-white shadow rounded-lg p-6 text-center">
      <p class="text-sm text-gray-500">{{ t('paymentGateways.accessDenied') }}</p>
    </div>

    <template v-else>
      <!-- Loading -->
      <div v-if="loading" data-testid="pg-loading" class="bg-white shadow rounded-lg p-6 text-center text-sm text-gray-500">
        {{ t('common.loading') }}
      </div>

      <!-- 403 / load error -->
      <div v-else-if="loadError" data-testid="pg-load-error" class="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
        {{ loadError }}
      </div>

      <template v-else>
        <!-- Read-only notice for payment_gateways:read-only users -->
        <div v-if="!canManage" data-testid="pg-readonly-notice" class="mb-4 rounded-md bg-blue-50 border border-blue-200 p-3 text-sm text-blue-700">
          {{ t('paymentGateways.readOnlyNotice') }}
        </div>

        <!-- Gateway catalog: every gateway offered in the agency's country, set up or not -->
        <div class="mb-6">
          <div class="mb-4">
            <h2 class="text-lg font-medium text-gray-900">{{ t('paymentGateways.catalogTitle') }}</h2>
            <p class="mt-1 text-sm text-gray-500">{{ t('paymentGateways.catalogSubtitle') }}</p>
          </div>

          <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <section
              v-for="entry in catalog"
              :key="entry.provider"
              :data-testid="`pg-card-${entry.provider}`"
              class="flex flex-col rounded-2xl border bg-white p-5 shadow-sm"
              :class="entry.configs.some((g) => g.enabled) ? 'border-emerald-200' : 'border-gray-200'"
            >
              <header class="flex items-start gap-3">
                <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-sm font-bold" :class="providerTint(entry.provider)">
                  {{ providerMonogram(entry.provider) }}
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <h3 class="font-semibold text-gray-900">{{ providerLabel(entry.provider) }}</h3>
                    <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="statusChip(entry).cls"
                      :data-testid="`pg-status-${entry.provider}`">{{ t(`paymentGateways.status.${statusChip(entry).key}`) }}</span>
                  </div>
                  <p class="mt-0.5 text-sm text-gray-500">{{ t(`paymentGateways.descriptions.${entry.provider}`, '') }}</p>
                </div>
              </header>

              <!-- Configured environments -->
              <ul v-if="entry.configs.length" class="mt-4 space-y-3">
                <li v-for="gw in entry.configs" :key="gw.id" :data-testid="`pg-row-${gw.provider}`"
                  class="rounded-xl border border-gray-100 bg-gray-50 p-3">
                  <div class="flex flex-wrap items-center gap-2">
                    <button
                      v-if="canManage"
                      type="button"
                      role="switch"
                      :aria-checked="gw.enabled"
                      :aria-label="t(gw.enabled ? 'paymentGateways.actions.disable' : 'paymentGateways.actions.enable', { provider: providerLabel(gw.provider) })"
                      :disabled="togglingId === gw.id"
                      :data-testid="`pg-toggle-${gw.provider}`"
                      class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
                      :class="gw.enabled ? 'bg-primary-600' : 'bg-gray-200'"
                      @click="toggleEnabled(gw)"
                    >
                      <span class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow transition"
                        :class="gw.enabled ? 'translate-x-4' : 'translate-x-0'" />
                    </button>
                    <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                      :class="gw.environment === 'live' ? 'bg-amber-100 text-amber-800' : 'bg-gray-200 text-gray-700'">
                      {{ t(`paymentGateways.environment.${gw.environment}`) }}
                    </span>
                    <span class="text-xs text-gray-500">{{ t(gw.enabled ? 'paymentGateways.status.enabled' : 'paymentGateways.status.disabled') }}</span>
                    <div class="ml-auto flex gap-1">
                      <button v-if="canManage" type="button" :data-testid="`pg-test-${gw.provider}`"
                        class="rounded-md px-2 py-1 text-xs font-medium text-primary-600 hover:bg-primary-50 disabled:opacity-50"
                        :disabled="testingId === gw.id" @click="testConnection(gw)">
                        {{ t(testingId === gw.id ? 'paymentGateways.test.running' : 'paymentGateways.test.action') }}
                      </button>
                      <button v-if="canManage" type="button" :data-testid="`pg-edit-${gw.provider}`"
                        class="rounded-md px-2 py-1 text-xs font-medium text-gray-700 hover:bg-gray-100" @click="startEdit(gw)">
                        {{ t('paymentGateways.actions.edit') }}
                      </button>
                    </div>
                  </div>
                  <dl class="mt-2 grid grid-cols-1 gap-x-4 gap-y-0.5 text-xs text-gray-500 sm:grid-cols-2">
                    <div><dt class="inline font-medium">{{ fixedFieldLabel(gw.provider, 'merchantId') }}:</dt> <dd class="inline">{{ gw.merchant_id || '—' }}</dd></div>
                    <div><dt class="inline font-medium">{{ t('paymentGateways.fields.apiKey') }}:</dt> <dd class="inline font-mono">{{ gw.api_key_masked || '—' }}</dd></div>
                  </dl>

                  <!-- Connection test result -->
                  <div v-if="testResults[gw.id]" class="mt-2 rounded-md border p-2 text-xs"
                    :class="testResults[gw.id].ok ? 'border-green-200 bg-green-50' : 'border-red-200 bg-red-50'"
                    :data-testid="`pg-test-result-${gw.provider}`">
                    <p class="font-medium" :class="testResults[gw.id].ok ? 'text-green-800' : 'text-red-800'">
                      {{ t(testResults[gw.id].ok ? 'paymentGateways.test.passed' : 'paymentGateways.test.failed') }}
                    </p>
                    <ul class="mt-1 space-y-0.5">
                      <li v-for="check in testResults[gw.id].checks" :key="check.step" class="flex gap-1.5" :data-testid="`pg-test-step-${check.step}`">
                        <span :class="check.ok ? 'text-green-700' : 'text-red-700'" aria-hidden="true">{{ check.ok ? '✓' : '✗' }}</span>
                        <span class="text-gray-800">{{ t(`paymentGateways.test.steps.${check.step}`, check.step) }}</span>
                        <span v-if="!check.ok && check.code" class="text-gray-600">— {{ t(`paymentGateways.test.codes.${check.code}`, check.code) }}</span>
                        <span v-if="!check.ok && check.detail" class="break-all text-gray-500">({{ check.detail }})</span>
                      </li>
                    </ul>
                  </div>
                </li>
              </ul>

              <div v-if="canManage && missingEnvironment(entry)" class="mt-4">
                <button type="button" :data-testid="`pg-setup-${entry.provider}`"
                  class="inline-flex items-center rounded-lg px-3 py-1.5 text-sm font-medium"
                  :class="entry.configs.length ? 'text-primary-600 hover:bg-primary-50' : 'bg-primary-600 text-white hover:bg-primary-700'"
                  @click="startAdd(entry.provider, missingEnvironment(entry))">
                  {{ entry.configs.length ? t('paymentGateways.actions.addEnvironment', { environment: t(`paymentGateways.environment.${missingEnvironment(entry)}`) }) : t('paymentGateways.actions.setUp') }}
                </button>
              </div>
            </section>
          </div>
          <p v-if="catalog.length === 0" data-testid="pg-empty" class="py-6 text-center text-sm italic text-gray-500">
            {{ t('paymentGateways.empty') }}
          </p>
        </div>
        <!-- Add / edit form, in a modal -->
        <TransitionRoot as="template" :show="showForm && canManage">
          <Dialog as="div" class="relative z-50" @close="closeDialog">
            <TransitionChild as="template" enter="ease-out duration-200" enter-from="opacity-0" enter-to="opacity-100"
              leave="ease-in duration-150" leave-from="opacity-100" leave-to="opacity-0">
              <div class="fixed inset-0 bg-black/30 transition-opacity" />
            </TransitionChild>
            <div class="fixed inset-0 z-10 overflow-y-auto">
              <div class="flex min-h-full items-center justify-center p-4">
                <TransitionChild as="template" enter="ease-out duration-200" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
                  leave="ease-in duration-150" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
                  <DialogPanel data-testid="pg-form" class="w-full max-w-2xl transform rounded-2xl bg-white p-6 text-left shadow-xl transition-all">
                    <div class="mb-1 flex items-start justify-between gap-3">
                            <DialogTitle as="h2" class="text-lg font-medium text-gray-900">
                              {{ editingId ? t('paymentGateways.form.editTitle', { provider: providerLabel(form.provider) }) : t('paymentGateways.form.setUpTitle', { provider: providerLabel(form.provider) }) }}
                            </DialogTitle>
                            <button type="button" class="rounded-md p-1 text-gray-400 hover:text-gray-600" :aria-label="t('common.close', 'Close')"
                              data-testid="pg-form-close" @click="closeDialog">
                              <XMarkIcon class="h-5 w-5" aria-hidden="true" />
                            </button>
                          </div>
                    <p v-if="editingId" class="text-xs text-gray-500 mb-4">{{ t('paymentGateways.form.editSecretHint') }}</p>
                    <p v-else class="text-xs text-gray-500 mb-4">{{ t('paymentGateways.form.addHint') }}</p>

                    <form class="space-y-4" @submit.prevent="handleSave">
                      <!-- The provider is chosen from its card in the catalog. -->
                      <!-- Environment -->
                      <div>
                        <label for="pg-environment" class="block text-sm font-medium text-gray-700">
                          {{ t('paymentGateways.fields.environment') }}
                        </label>
                        <select
                          id="pg-environment"
                          v-model="form.environment"
                          data-testid="pg-form-environment"
                          class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        >
                          <option value="sandbox">{{ t('paymentGateways.environment.sandbox') }}</option>
                          <option value="live">{{ t('paymentGateways.environment.live') }}</option>
                        </select>
                      </div>

                      <!-- Merchant ID -->
                      <div>
                        <label for="pg-merchant-id" class="block text-sm font-medium text-gray-700">
                          {{ fixedFieldLabel(form.provider, 'merchantId') }}
                        </label>
                        <input
                          id="pg-merchant-id"
                          v-model.trim="form.merchant_id"
                          type="text"
                          data-testid="pg-form-merchant-id"
                          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        />
                      </div>

                      <!-- Base URL -->
                      <div>
                        <label for="pg-base-url" class="block text-sm font-medium text-gray-700">
                          {{ t('paymentGateways.fields.baseUrl') }}
                        </label>
                        <input
                          id="pg-base-url"
                          v-model.trim="form.base_url"
                          type="text"
                          placeholder="https://api.example.com"
                          data-testid="pg-form-base-url"
                          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        />
                      </div>

                      <!-- Secrets -->
                      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        <div>
                          <label for="pg-api-key" class="block text-sm font-medium text-gray-700">
                            {{ fixedFieldLabel(form.provider, 'apiKey') }}
                          </label>
                          <input
                            id="pg-api-key"
                            v-model="form.api_key"
                            type="password"
                            autocomplete="off"
                            :placeholder="editingId ? t('paymentGateways.form.keepStoredPlaceholder') : ''"
                            data-testid="pg-form-api-key"
                            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                        </div>
                        <div>
                          <label for="pg-secret-key" class="block text-sm font-medium text-gray-700">
                            {{ fixedFieldLabel(form.provider, 'secretKey') }}
                          </label>
                          <input
                            id="pg-secret-key"
                            v-model="form.secret_key"
                            type="password"
                            autocomplete="off"
                            :placeholder="editingId ? t('paymentGateways.form.keepStoredPlaceholder') : ''"
                            data-testid="pg-form-secret-key"
                            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                        </div>
                        <div>
                          <label for="pg-webhook-secret" class="block text-sm font-medium text-gray-700">
                            {{ t('paymentGateways.fields.webhookSecret') }}
                          </label>
                          <input
                            id="pg-webhook-secret"
                            v-model="form.webhook_secret"
                            type="password"
                            autocomplete="off"
                            :placeholder="editingId ? t('paymentGateways.form.keepStoredPlaceholder') : ''"
                            data-testid="pg-form-webhook-secret"
                            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                        </div>
                      </div>
                      <p v-if="editingId" class="text-xs text-gray-500 -mt-2">
                        {{ t('paymentGateways.form.blankKeepsStored') }}
                      </p>

                      <!-- Provider-specific fields (from GET /available fields) -->
                      <div v-if="extraFields.length" class="space-y-4 border-t pt-4" data-testid="pg-form-extra-fields">
                        <div v-for="field in extraFields" :key="field.key">
                          <label :for="`pg-extra-${field.key}`" class="block text-sm font-medium text-gray-700">
                            {{ t(`paymentGateways.fields.${field.key}`, field.key) }}
                            <span v-if="field.required" class="text-red-500" aria-hidden="true">*</span>
                          </label>
                          <textarea
                            v-if="field.kind === 'pem'"
                            :id="`pg-extra-${field.key}`"
                            v-model="form.extra_secrets[field.key]"
                            rows="4"
                            autocomplete="off"
                            spellcheck="false"
                            :placeholder="extraPlaceholder(field)"
                            :data-testid="`pg-form-extra-${field.key}`"
                            class="mt-1 block w-full rounded-md border-gray-300 font-mono text-xs shadow-sm focus:border-primary-500 focus:ring-primary-500"
                          />
                          <input
                            v-else-if="field.secret"
                            :id="`pg-extra-${field.key}`"
                            v-model="form.extra_secrets[field.key]"
                            type="password"
                            autocomplete="off"
                            :placeholder="extraPlaceholder(field)"
                            :data-testid="`pg-form-extra-${field.key}`"
                            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                          <input
                            v-else
                            :id="`pg-extra-${field.key}`"
                            v-model.trim="form.settings[field.key]"
                            :type="field.kind === 'url' ? 'url' : 'text'"
                            :data-testid="`pg-form-extra-${field.key}`"
                            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                        </div>
                      </div>

                      <!-- Enabled toggle -->
                      <div class="flex items-center gap-3">
                        <button
                          type="button"
                          role="switch"
                          :aria-checked="form.enabled"
                          data-testid="pg-form-enabled"
                          class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                          :class="form.enabled ? 'bg-primary-600' : 'bg-gray-200'"
                          @click="form.enabled = !form.enabled"
                        >
                          <span
                            class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                            :class="form.enabled ? 'translate-x-5' : 'translate-x-0'"
                          />
                        </button>
                        <span class="text-sm text-gray-700">{{ t('paymentGateways.fields.enabled') }}</span>
                      </div>

                      <!-- Error -->
                      <div v-if="formError" data-testid="pg-form-error" class="rounded-md bg-red-50 p-3 text-sm text-red-700">
                        {{ formError }}
                      </div>

                      <!-- Actions -->
                      <div class="flex justify-end gap-3 pt-2 border-t">
                        <button
                          type="button"
                          class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
                          data-testid="pg-form-cancel"
                          @click="cancelForm"
                        >
                          {{ t('common.cancel') }}
                        </button>
                        <button
                          type="submit"
                          :disabled="saving || (!editingId && !form.provider)"
                          data-testid="pg-form-save"
                          class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
                        >
                          {{ saving ? t('common.saving') : t('common.save') }}
                        </button>
                      </div>
                    </form>
                  </DialogPanel>
                </TransitionChild>
              </div>
            </div>
          </Dialog>
        </TransitionRoot>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import {
  paymentGatewayApi,
  PAYMENT_GATEWAY_PROVIDERS,
  type PaymentGatewayConfig,
  type PaymentGatewayProvider,
  type PaymentGatewayEnvironment,
  type ProviderField,
  type ConnectionTestResult,
} from '@/services/paymentGatewayApi'
import { MAAGIApiError } from '@/services/apiClient'

// Hide the page header + drop page padding when embedded inside the
// Configuration shell's Finance & Payments section.
defineProps<{ embedded?: boolean }>()

const { t } = useI18n()
const router = useRouter()
const { hasPermission } = useRolePermissions()

const canRead = computed(() => hasPermission('payment_gateways', 'read'))
const canManage = computed(() => hasPermission('payment_gateways', 'manage'))

const gateways = ref<PaymentGatewayConfig[]>([])
const availableProviders = ref<PaymentGatewayProvider[]>([])
const providerFields = ref<Partial<Record<PaymentGatewayProvider, ProviderField[]>>>({})
const loading = ref(false)
const loadError = ref('')
const togglingId = ref<string | null>(null)
const testingId = ref<string | null>(null)
const testResults = ref<Record<string, ConnectionTestResult>>({})

const showForm = ref(false)
const editingId = ref<string | null>(null)
const saving = ref(false)
const formError = ref('')

interface FormState {
  provider: PaymentGatewayProvider
  environment: PaymentGatewayEnvironment
  merchant_id: string
  base_url: string
  api_key: string
  secret_key: string
  webhook_secret: string
  /** Provider-specific settings and secrets, keyed by field key. */
  settings: Record<string, string>
  extra_secrets: Record<string, string>
  enabled: boolean
}

function emptyForm(): FormState {
  return {
    provider: 'wave',
    environment: 'sandbox',
    merchant_id: '',
    base_url: '',
    api_key: '',
    secret_key: '',
    webhook_secret: '',
    settings: {},
    extra_secrets: {},
    enabled: false,
  }
}

const form = ref<FormState>(emptyForm())

/** One catalog entry per gateway offered in the agency's country (plus any
 *  configured one no longer offered), with its configured environments. */
const catalog = computed(() => {
  const providers = [...availableProviders.value]
  for (const gw of gateways.value) if (!providers.includes(gw.provider)) providers.push(gw.provider)
  // The test gateway goes last, after the real ones.
  providers.sort((a, b) => Number(a === 'mock_momo') - Number(b === 'mock_momo'))
  return providers.map((provider) => ({
    provider,
    configs: gateways.value.filter((g) => g.provider === provider).sort((a, b) => a.environment.localeCompare(b.environment)),
  }))
})

type CatalogEntry = { provider: PaymentGatewayProvider; configs: PaymentGatewayConfig[] }

/** Connected (an enabled environment), disabled (set up, none enabled) or not set up. */
function statusChip(entry: CatalogEntry): { key: string; cls: string } {
  if (entry.configs.some((g) => g.enabled)) return { key: 'connected', cls: 'bg-emerald-100 text-emerald-800' }
  if (entry.configs.length) return { key: 'disabled', cls: 'bg-gray-100 text-gray-600' }
  return { key: 'notSetUp', cls: 'bg-amber-50 text-amber-700' }
}

/** The environment still to set up for a gateway ('' when both exist). */
function missingEnvironment(entry: CatalogEntry): PaymentGatewayEnvironment | '' {
  const envs = entry.configs.map((g) => g.environment)
  if (!envs.includes('sandbox')) return 'sandbox'
  if (!envs.includes('live')) return 'live'
  return ''
}

const PROVIDER_STYLE: Record<string, { mono: string; tint: string }> = {
  wave: { mono: 'W', tint: 'bg-cyan-100 text-cyan-800' },
  orange_money: { mono: 'OM', tint: 'bg-orange-100 text-orange-700' },
  mtn_momo: { mono: 'MTN', tint: 'bg-yellow-100 text-yellow-800' },
  pispi: { mono: 'PI', tint: 'bg-indigo-100 text-indigo-700' },
  mock_momo: { mono: 'T', tint: 'bg-gray-100 text-gray-600' },
}
function providerMonogram(p: string): string {
  return PROVIDER_STYLE[p]?.mono ?? p.slice(0, 2).toUpperCase()
}
function providerTint(p: string): string {
  return PROVIDER_STYLE[p]?.tint ?? 'bg-gray-100 text-gray-600'
}

/** Providers not already configured — the add-new picker only offers these. */
const addableProviders = computed(() =>
  availableProviders.value.filter((p) => !gateways.value.some((gw) => gw.provider === p))
)

/** The selected provider's extra fields that apply to the chosen environment. */
const extraFields = computed<ProviderField[]>(() =>
  (providerFields.value[form.value.provider] ?? []).filter(
    (f) => !f.environments?.length || f.environments.includes(form.value.environment)
  )
)

/** The masked stored value of an extra secret on the credential being edited. */
function storedExtraSecret(key: string): string {
  const gw = gateways.value.find((g) => g.id === editingId.value)
  return gw?.extra_secrets_masked?.[key] ?? ''
}

function extraPlaceholder(field: ProviderField): string {
  if (!field.secret) return ''
  const stored = storedExtraSecret(field.key)
  return stored ? `${stored} — ${t('paymentGateways.form.keepStoredPlaceholder')}` : ''
}

/**
 * Label of a fixed field for a provider: a provider-specific wording when one is
 * defined (PI-SPI's merchant id is the agency's payee alias, its secret key the
 * OAuth client secret), else the generic label.
 */
function fixedFieldLabel(provider: string, field: 'merchantId' | 'apiKey' | 'secretKey'): string {
  const key = `paymentGateways.fieldLabels.${provider}.${field}`
  const label = t(key)
  return label !== key ? label : t(`paymentGateways.fields.${field}`)
}

function providerLabel(provider: string): string {
  // Shared with the renter mobile-money picker (payments.mobileMoney.providers.*)
  // so provider naming stays consistent across the whole app.
  return t(`payments.mobileMoney.providers.${provider}`, provider)
}

async function load(): Promise<void> {
  if (!canRead.value) return
  loading.value = true
  loadError.value = ''
  try {
    const [list, available] = await Promise.all([
      paymentGatewayApi.list(),
      paymentGatewayApi.available(),
    ])
    gateways.value = list
    availableProviders.value = available.providers ?? PAYMENT_GATEWAY_PROVIDERS
    providerFields.value = available.fields ?? {}
  } catch (err) {
    if (err instanceof MAAGIApiError && err.status === 403) {
      loadError.value = t('paymentGateways.accessDenied')
    } else {
      loadError.value = t('paymentGateways.loadError')
    }
  } finally {
    loading.value = false
  }
}

onMounted(load)

function startAdd(provider?: PaymentGatewayProvider, environment?: PaymentGatewayEnvironment | ''): void {
  form.value = emptyForm()
  if (provider) {
    form.value.provider = provider
  } else if (addableProviders.value.length > 0) {
    form.value.provider = addableProviders.value[0]
  }
  if (environment) form.value.environment = environment
  editingId.value = null
  formError.value = ''
  showForm.value = true
}

/** Escape, the overlay and the close button cancel, except while saving. */
function closeDialog(): void {
  if (!saving.value) cancelForm()
}

function startEdit(gw: PaymentGatewayConfig): void {
  form.value = {
    provider: gw.provider,
    environment: gw.environment,
    merchant_id: gw.merchant_id,
    base_url: gw.base_url,
    api_key: '',
    secret_key: '',
    webhook_secret: '',
    settings: { ...(gw.settings ?? {}) },
    extra_secrets: {},
    enabled: gw.enabled,
  }
  editingId.value = gw.id
  formError.value = ''
  showForm.value = true
}

function cancelForm(): void {
  showForm.value = false
  editingId.value = null
  formError.value = ''
}

async function handleSave(): Promise<void> {
  saving.value = true
  formError.value = ''
  try {
    await paymentGatewayApi.save(form.value.provider, {
      environment: form.value.environment,
      merchant_id: form.value.merchant_id,
      base_url: form.value.base_url,
      // Blank secret fields are omitted entirely (rather than sent as ''):
      // the backend's "preserve on blank" behavior is keyed off empty-string
      // fields, and omitting vs sending '' has the same effect server-side —
      // this just keeps the payload free of noise for untouched secrets.
      api_key: form.value.api_key || undefined,
      secret_key: form.value.secret_key || undefined,
      webhook_secret: form.value.webhook_secret || undefined,
      ...extraFieldsPayload(),
      enabled: form.value.enabled,
    })
    await load()
    showForm.value = false
    editingId.value = null
  } catch (err) {
    const code = err instanceof MAAGIApiError ? err.code : undefined
    const i18nKey = code ? `paymentGateways.errors.${code}` : undefined
    const localized = i18nKey ? t(i18nKey) : undefined
    formError.value = localized && localized !== i18nKey ? localized : t('paymentGateways.form.saveError')
  } finally {
    saving.value = false
  }
}

/** Settings and extra secrets for the save call; blank secrets are left out (kept). */
function extraFieldsPayload(): { settings?: Record<string, string>; extra_secrets?: Record<string, string> } {
  const fields = providerFields.value[form.value.provider] ?? []
  if (!fields.length) return {}
  const settings: Record<string, string> = {}
  const secrets: Record<string, string> = {}
  for (const f of fields) {
    if (f.secret) {
      const v = form.value.extra_secrets[f.key]?.trim()
      if (v) secrets[f.key] = v
    } else {
      const v = form.value.settings[f.key]?.trim()
      if (v) settings[f.key] = v
    }
  }
  return { settings, extra_secrets: Object.keys(secrets).length ? secrets : undefined }
}

async function testConnection(gw: PaymentGatewayConfig): Promise<void> {
  testingId.value = gw.id
  try {
    testResults.value[gw.id] = await paymentGatewayApi.testConnection(gw.provider, gw.environment)
  } catch {
    testResults.value[gw.id] = {
      provider: gw.provider, environment: gw.environment, ok: false,
      checks: [{ step: 'request', ok: false, code: 'unreachable' }],
    }
  } finally {
    testingId.value = null
  }
}

async function toggleEnabled(gw: PaymentGatewayConfig): Promise<void> {
  togglingId.value = gw.id
  try {
    const updated = await paymentGatewayApi.setEnabled(gw.provider, {
      action: gw.enabled ? 'disable' : 'enable',
      environment: gw.environment,
    })
    const idx = gateways.value.findIndex((g) => g.id === gw.id)
    if (idx !== -1) gateways.value[idx] = updated
  } catch {
    // Non-fatal — the toggle simply stays in its previous state on failure.
    // A full reload would over-correct for a transient network blip.
  } finally {
    togglingId.value = null
  }
}
</script>
