<!--
  MessagingChannelsPanel — how the platform delivers messages to renters
  (email, SMS, WhatsApp): payment links, notices, sign-in codes. The providers
  are platform-wide, so this is read-only for an agency. Reads the real setup
  from GET /notifications/channels (no secrets).
-->
<template>
  <div class="space-y-4" data-testid="messaging-channels-panel">
    <div>
      <h2 class="text-lg font-medium text-gray-900">{{ t('configuration.messaging.title') }}</h2>
      <p class="mt-1 max-w-3xl text-sm text-gray-500">{{ t('configuration.messaging.subtitle') }}</p>
    </div>

    <div v-if="loading" class="rounded-2xl border border-gray-200 bg-white p-6 text-sm text-gray-400">…</div>
    <p v-else-if="error" class="rounded-2xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">{{ t('configuration.messaging.loadError') }}</p>

    <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-3">
      <section v-for="ch in channels" :key="ch.channel" :data-testid="`msg-channel-${ch.channel}`"
        class="flex flex-col rounded-2xl border bg-white p-5 shadow-sm"
        :class="ch.configured && !ch.test_mode ? 'border-emerald-200' : 'border-gray-200'">
        <header class="flex items-center gap-3">
          <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl" :class="tint(ch.channel)">
            <component :is="icon(ch.channel)" class="h-5 w-5" aria-hidden="true" />
          </span>
          <div class="min-w-0">
            <h3 class="font-semibold text-gray-900">{{ t(`configuration.messaging.channel.${ch.channel}`) }}</h3>
            <span class="mt-0.5 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="state(ch).cls"
              :data-testid="`msg-state-${ch.channel}`">{{ t(`configuration.messaging.state.${state(ch).key}`) }}</span>
          </div>
        </header>
        <p class="mt-3 text-sm text-gray-600">{{ t(`configuration.messaging.explain.${state(ch).key}`, { provider: providerName(ch) }) }}</p>
        <p class="mt-2 text-xs text-gray-400">{{ t(`configuration.messaging.uses.${ch.channel}`) }}</p>
      </section>
    </div>

    <p class="text-xs text-gray-500">{{ t('configuration.messaging.platformNote') }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChatBubbleLeftRightIcon, DevicePhoneMobileIcon, EnvelopeIcon } from '@heroicons/vue/24/outline'
import { apiClient } from '@/services/apiClient'

interface ChannelStatus {
  channel: 'email' | 'sms' | 'whatsapp'
  provider: string
  configured: boolean
  test_mode: boolean
}

const { t } = useI18n()
const channels = ref<ChannelStatus[]>([])
const loading = ref(true)
const error = ref(false)

function state(ch: ChannelStatus): { key: string; cls: string } {
  if (!ch.configured) return { key: 'notConfigured', cls: 'bg-gray-100 text-gray-600' }
  if (ch.test_mode) return { key: 'testMode', cls: 'bg-amber-50 text-amber-700' }
  return { key: 'active', cls: 'bg-emerald-100 text-emerald-800' }
}

function providerName(ch: ChannelStatus): string {
  return ch.provider === 'smtp' ? 'SMTP' : ch.provider
}

function icon(channel: string) {
  return { email: EnvelopeIcon, sms: DevicePhoneMobileIcon, whatsapp: ChatBubbleLeftRightIcon }[channel] ?? EnvelopeIcon
}

function tint(channel: string): string {
  return { email: 'bg-blue-50 text-blue-600', sms: 'bg-violet-50 text-violet-600', whatsapp: 'bg-emerald-50 text-emerald-600' }[channel] ?? 'bg-gray-100 text-gray-600'
}

onMounted(async () => {
  try {
    const res = await apiClient.get('/notifications/channels')
    channels.value = res.data?.data?.items ?? []
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
})
</script>
