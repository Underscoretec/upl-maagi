<!--
  PaymentLinksSettingsPanel — the agency's payment link setup: send a link with
  every rent notice (on by default), the channel tried first, and how long a
  link sent by hand stays valid. Knobs payments.links.*, saved through the
  generic config write (PATCH /settings/config, with a change reason).
-->
<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm flex flex-col" data-testid="payment-links-settings">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center flex-shrink-0">
        <LinkIcon class="w-5 h-5" aria-hidden="true" />
      </span>
      <div class="min-w-0">
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.paymentLinks.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('configuration.paymentLinks.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

    <div v-else class="px-5 py-2">
      <!-- Send with rent notices -->
      <div class="grid grid-cols-1 sm:grid-cols-[220px_1fr] gap-2 sm:gap-4 items-start py-3.5 border-b border-gray-50">
        <span class="text-sm font-medium text-gray-700 pt-0.5">{{ t('configuration.paymentLinks.autoSend') }}</span>
        <div class="flex items-start gap-3">
          <button type="button" role="switch" :aria-checked="autoSend" data-testid="plset-auto-send"
            :aria-label="t('configuration.paymentLinks.autoSend')"
            class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            :class="autoSend ? 'bg-primary-600' : 'bg-gray-300'" @click="autoSend = !autoSend">
            <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="autoSend ? 'translate-x-4' : ''"></span>
          </button>
          <span class="text-xs text-gray-500">{{ t('configuration.paymentLinks.autoSendHelp') }}</span>
        </div>
      </div>

      <!-- Channel tried first -->
      <div class="grid grid-cols-1 sm:grid-cols-[220px_1fr] gap-2 sm:gap-4 items-start py-3.5 border-b border-gray-50">
        <span class="text-sm font-medium text-gray-700 pt-1.5">{{ t('configuration.paymentLinks.channel') }}</span>
        <div>
          <div class="inline-flex flex-wrap gap-2">
            <button v-for="ch in CHANNELS" :key="ch" type="button" :data-testid="`plset-channel-${ch}`"
              class="rounded-lg border px-4 py-2 text-sm font-medium"
              :class="channel === ch ? 'border-primary-600 bg-primary-50 text-primary-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
              @click="channel = ch">{{ t(`payLink.agency.channel.${ch}`) }}</button>
          </div>
          <p class="mt-1.5 text-xs text-gray-500">{{ t('configuration.paymentLinks.channelHelp') }}</p>
        </div>
      </div>

      <!-- Validity -->
      <div class="grid grid-cols-1 sm:grid-cols-[220px_1fr] gap-2 sm:gap-4 items-start py-3.5">
        <label for="plset-validity" class="text-sm font-medium text-gray-700 pt-2">{{ t('configuration.paymentLinks.validity') }}</label>
        <div>
          <select id="plset-validity" v-model.number="validityHours" data-testid="plset-validity"
            class="rounded-lg border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500">
            <option v-for="h in VALIDITY_CHOICES" :key="h" :value="h">{{ validityLabel(h) }}</option>
          </select>
          <p class="mt-1.5 text-xs text-gray-500">{{ t('configuration.paymentLinks.validityHelp') }}</p>
        </div>
      </div>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="plset-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" data-testid="plset-error">{{ error }}</span>
      <button type="button" data-testid="plset-save"
        class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty" @click="save">
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { LinkIcon } from '@heroicons/vue/24/outline'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'

const KEYS = {
  autoSend: 'payments.links.auto_send_with_notice',
  channel: 'payments.links.channel',
  validity: 'payments.links.manual_validity_hours',
} as const
const CHANNELS = ['whatsapp', 'sms', 'email'] as const
type Channel = (typeof CHANNELS)[number]
// 24 hours to 14 days (the knob's bounds).
const VALIDITY_CHOICES = [24, 48, 72, 120, 168, 240, 336]

const { t } = useI18n()
const autoSend = ref(true)
const channel = ref<Channel>('whatsapp')
const validityHours = ref(72)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
let loaded = { autoSend: true, channel: 'whatsapp' as Channel, validity: 72 }

const isDirty = computed(
  () => autoSend.value !== loaded.autoSend || channel.value !== loaded.channel || validityHours.value !== loaded.validity
)

function validityLabel(h: number): string {
  return h < 48 ? t('configuration.paymentLinks.hours', { n: h }) : t('configuration.paymentLinks.days', { n: h / 24 })
}

async function load(): Promise<void> {
  try {
    const eff = await configApi.getEffective()
    const value = (k: string) => eff.knobs.find((x) => x.key === k)?.value
    const a = value(KEYS.autoSend)
    const c = value(KEYS.channel)
    const v = Number(value(KEYS.validity))
    autoSend.value = typeof a === 'boolean' ? a : true
    channel.value = CHANNELS.includes(c as Channel) ? (c as Channel) : 'whatsapp'
    validityHours.value = VALIDITY_CHOICES.includes(v) ? v : 72
  } catch {
    // defaults
  }
  loaded = { autoSend: autoSend.value, channel: channel.value, validity: validityHours.value }
}

async function save(): Promise<void> {
  const reason = await requestChangeReason({ kind: 'save', summary: t('changeReason.summary.settings') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnobs(
      [
        { key: KEYS.autoSend, value: autoSend.value },
        { key: KEYS.channel, value: channel.value },
        { key: KEYS.validity, value: validityHours.value },
      ],
      reason
    )
    loaded = { autoSend: autoSend.value, channel: channel.value, validity: validityHours.value }
    saved.value = true
    setTimeout(() => {
      saved.value = false
    }, 3000)
  } catch {
    error.value = t('configuration.paymentLinks.saveError')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  loading.value = false
})
</script>
