<!--
  LeasePaymentLinkCard — send the renter a secure link to pay this lease's
  balance without signing in (email, SMS, WhatsApp, or a link to copy), and see
  what happened to it: sent to whom, opened, paid, expired, replaced.
-->
<template>
  <div data-testid="lease-payment-link-card" class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="mb-4">
        <h3 class="text-lg font-medium text-gray-900">{{ t('payLink.agency.title') }}</h3>
        <p class="mt-1 max-w-2xl text-sm text-gray-500">{{ t('payLink.agency.subtitle') }}</p>
      </div>

      <!-- Latest link -->
      <div v-if="loading" class="py-4 text-sm text-gray-400">…</div>
      <div v-else-if="latest" class="mb-4 rounded-md border border-gray-200 p-3 text-sm" data-testid="plc-latest">
        <div class="flex flex-wrap items-center gap-2">
          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="stateClass(latest.state)"
            :data-testid="`plc-state-${latest.state}`">
            {{ t(`payLink.agency.state.${latest.state}`) }}
          </span>
          <span class="text-gray-700">
            {{ latest.channel === 'none'
              ? t('payLink.agency.createdOnly', { date: dt(latest.created_at) })
              : t('payLink.agency.sentVia', { channel: t(`payLink.agency.channel.${latest.channel}`), to: latest.sent_to || '—', date: dt(latest.created_at) }) }}
          </span>
          <span v-if="latest.with_rent_notice" class="inline-flex items-center rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700"
            data-testid="plc-with-notice">{{ t('payLink.agency.withNotice') }}</span>
        </div>
        <ul class="mt-2 space-y-0.5 text-xs text-gray-600">
          <li data-testid="plc-opened">{{ latest.opened_at ? t('payLink.agency.opened', { date: dt(latest.opened_at) }) : t('payLink.agency.notOpened') }}</li>
          <li v-if="latest.used_at">{{ t('payLink.agency.paid', { date: dt(latest.used_at) }) }}</li>
          <li v-else-if="latest.state === 'active'">{{ t('payLink.agency.expires', { date: dt(latest.expires_at) }) }}</li>
        </ul>
        <button v-if="latest.state === 'active'" type="button" data-testid="plc-revoke"
          class="mt-2 text-xs font-medium text-red-600 hover:text-red-800" :disabled="busy" @click="revoke(latest.id)">
          {{ t('payLink.agency.revoke') }}
        </button>
      </div>
      <p v-else class="mb-4 text-sm text-gray-500" data-testid="plc-none">{{ t('payLink.agency.none') }}</p>

      <!-- Copy-once URL (only right after creating a link to copy) -->
      <div v-if="copyUrl" class="mb-4 rounded-md bg-blue-50 p-3 text-sm" data-testid="plc-copy">
        <p class="text-blue-900">{{ t('payLink.agency.copyHint') }}</p>
        <div class="mt-2 flex gap-2">
          <input :value="copyUrl" readonly class="min-w-0 flex-1 rounded border-blue-200 bg-white text-xs" data-testid="plc-copy-url" />
          <button type="button" class="rounded bg-blue-600 px-3 text-xs font-medium text-white" @click="copy">
            {{ copied ? t('payLink.agency.copied') : t('payLink.agency.copy') }}
          </button>
        </div>
      </div>

      <!-- Send -->
      <div v-if="canSend" class="flex flex-wrap items-end gap-2">
        <label class="text-sm">
          <span class="block text-gray-700">{{ t('payLink.agency.sendBy') }}</span>
          <select v-model="channel" class="mt-1 rounded-md border-gray-300 text-sm" data-testid="plc-channel">
            <option v-for="c in channels" :key="c" :value="c">{{ t(`payLink.agency.channel.${c}`) }}</option>
          </select>
        </label>
        <button type="button" data-testid="plc-send" :disabled="busy"
          class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
          @click="send">
          {{ latest?.state === 'active' ? t('payLink.agency.resend') : t('payLink.agency.send') }}
        </button>
      </div>
      <p v-if="canSend && latest?.state === 'active'" class="mt-1 text-xs text-gray-500">{{ t('payLink.agency.replaceNote') }}</p>

      <p v-if="message" class="mt-3 rounded-md p-2 text-sm" :class="messageIsError ? 'bg-red-50 text-red-700' : 'bg-green-50 text-green-800'"
        data-testid="plc-message">{{ message }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { formatDateTime } from '@/utils/date'
import paymentLinkApi, { type PaymentLinkChannel, type PaymentLinkView } from '@/features/renters/services/paymentLinkApi'

const props = defineProps<{ leaseId: string }>()
const { t, locale } = useI18n()
const { hasPermission } = useRolePermissions()

const channels: PaymentLinkChannel[] = ['whatsapp', 'sms', 'email', 'none']
const channel = ref<PaymentLinkChannel>('whatsapp')
const links = ref<PaymentLinkView[]>([])
const loading = ref(true)
const busy = ref(false)
const message = ref('')
const messageIsError = ref(false)
const copyUrl = ref('')
const copied = ref(false)

const latest = computed(() => links.value[0] ?? null)
const canSend = computed(() => hasPermission('financial', 'create'))

function dt(iso?: string | null): string {
  return formatDateTime(iso, locale.value)
}

function stateClass(state: string): string {
  return {
    active: 'bg-blue-100 text-blue-800',
    used: 'bg-green-100 text-green-800',
    expired: 'bg-gray-100 text-gray-600',
    revoked: 'bg-gray-100 text-gray-600',
  }[state] ?? 'bg-gray-100 text-gray-600'
}

/** The backend returns codes; localize them, falling back to a generic message. */
function errorText(err: unknown): string {
  const e = err as { code?: string; response?: { data?: { code?: string } } }
  const code = e?.code ?? e?.response?.data?.code
  const key = code ? `payLink.agency.errors.${code}` : ''
  const localized = key ? t(key) : ''
  return localized && localized !== key ? localized : t('payLink.agency.errors.generic')
}

async function load(): Promise<void> {
  loading.value = true
  try {
    links.value = await paymentLinkApi.list(props.leaseId)
  } catch {
    links.value = []
  } finally {
    loading.value = false
  }
}

async function send(): Promise<void> {
  busy.value = true
  message.value = ''
  copyUrl.value = ''
  copied.value = false
  try {
    const issued = await paymentLinkApi.issue(props.leaseId, channel.value)
    if (channel.value === 'none') {
      copyUrl.value = issued.url
    } else {
      messageIsError.value = false
      message.value = t('payLink.agency.sent', { channel: t(`payLink.agency.channel.${channel.value}`), to: issued.sent_to || '—' })
    }
    await load()
  } catch (err) {
    messageIsError.value = true
    message.value = errorText(err)
  } finally {
    busy.value = false
  }
}

async function revoke(id: string): Promise<void> {
  busy.value = true
  message.value = ''
  try {
    await paymentLinkApi.revoke(id)
    copyUrl.value = ''
    await load()
  } catch (err) {
    messageIsError.value = true
    message.value = errorText(err)
  } finally {
    busy.value = false
  }
}

async function copy(): Promise<void> {
  try {
    await navigator.clipboard.writeText(copyUrl.value)
    copied.value = true
  } catch {
    // clipboard unavailable: the URL stays selectable in the field
  }
}

onMounted(load)
</script>
