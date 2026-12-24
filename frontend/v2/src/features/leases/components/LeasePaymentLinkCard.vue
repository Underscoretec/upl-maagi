<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert, Copy } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatDate } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { leaseKeys } from '../api'
import {
  issuePaymentLink,
  LINK_CHANNELS,
  listPaymentLinks,
  paymentLinkErrorKey,
  revokePaymentLink,
} from '../paymentLinks'

/** Send the renter a link to pay without signing in, and see what became of the last one. */
const props = defineProps<{ leaseId: string }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const auth = useAuthStore()
const queryClient = useQueryClient()

const key = computed(() => [...leaseKeys.detail(props.leaseId), 'payment-links'] as const)
const links = useQuery({
  queryKey: key,
  queryFn: ({ signal }) => listPaymentLinks(props.leaseId, signal),
})
const latest = computed(() => links.data.value?.[0] ?? null)
const active = computed(() => latest.value?.state === 'active')
const refresh = () => queryClient.invalidateQueries({ queryKey: key.value })

/** The new link, for copying. Only here: it holds the token. */
const url = shallowRef('')
const errorKey = shallowRef<string | null>(null)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(z.object({ channel: z.enum(LINK_CHANNELS) })),
  initialValues: { channel: 'none' as const },
})
const send = handleSubmit(async ({ channel }) => {
  errorKey.value = null
  url.value = ''
  try {
    const issued = await issuePaymentLink(props.leaseId, channel)
    if (channel === 'none') url.value = issued.url
    else toast.success(t('leases.detail.payLink.sent', { to: issued.sent_to || '—' }))
  } catch (error) {
    errorKey.value = paymentLinkErrorKey(error)
  }
  await refresh()
})

const revoking = shallowRef(false)
async function revoke(id: string) {
  revoking.value = true
  errorKey.value = null
  try {
    await revokePaymentLink(id)
    url.value = ''
    toast.success(t('leases.detail.payLink.revoked'))
  } catch (error) {
    errorKey.value = paymentLinkErrorKey(error)
  }
  await refresh()
  revoking.value = false
}

async function copy() {
  try {
    await navigator.clipboard.writeText(url.value)
    toast.success(t('leases.detail.payLink.copied'))
  } catch {
    toast.error(t('leases.detail.payLink.copyFailed'))
  }
}

const label = (group: 'states' | 'channels', value: string) => {
  const path = `leases.detail.payLink.${group}.${value}`
  return te(path) ? t(path) : value
}
const day = (iso: string) => formatDate(iso, locale.value)
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-payment-link">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.payLink.title') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <p class="text-muted-foreground">{{ t('leases.detail.payLink.intro') }}</p>
      <Skeleton v-if="links.isPending.value" class="h-12" />
      <Alert v-else-if="links.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(paymentLinkErrorKey(links.error.value)) }}
          <Button variant="outline" size="sm" @click="links.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div v-else-if="latest" class="grid gap-1 rounded-lg border px-3 py-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-medium">{{ label('channels', latest.channel) }}</span>
          <span v-if="latest.sent_to" class="break-all">{{ latest.sent_to }}</span>
          <Badge :variant="active ? 'warning' : 'muted'" class="ml-auto">
            {{ label('states', latest.state) }}
          </Badge>
        </div>
        <p class="text-muted-foreground">
          {{ t('leases.detail.payLink.created', { date: day(latest.created_at) }) }} ·
          {{
            latest.opened_at
              ? t('leases.detail.payLink.opened', { date: day(latest.opened_at) })
              : t('leases.detail.payLink.notOpened')
          }}
        </p>
        <p v-if="latest.used_at">
          {{ t('leases.detail.payLink.paid', { date: day(latest.used_at) }) }}
        </p>
        <p v-else-if="active" class="text-muted-foreground">
          {{ t('leases.detail.payLink.expires', { date: day(latest.expires_at) }) }}
        </p>
        <Button
          v-if="active && auth.can('financial:update')"
          variant="ghost"
          size="sm"
          class="justify-self-start text-destructive hover:text-destructive"
          :disabled="revoking"
          data-testid="payment-link-revoke"
          @click="revoke(latest.id)"
        >
          {{ t('leases.detail.payLink.revoke') }}
        </Button>
      </div>
      <p v-else class="text-muted-foreground">{{ t('leases.detail.payLink.empty') }}</p>

      <div v-if="url" class="grid gap-2 rounded-lg bg-primary/5 p-3">
        <p>{{ t('leases.detail.payLink.copyHint') }}</p>
        <div class="flex gap-2">
          <Input
            :model-value="url"
            readonly
            :aria-label="t('leases.detail.payLink.url')"
            data-testid="payment-link-url"
          />
          <Button variant="outline" :aria-label="t('leases.detail.payLink.copy')" @click="copy">
            <Copy />
          </Button>
        </div>
      </div>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        v-if="auth.can('financial:create')"
        class="flex flex-wrap items-end gap-2"
        data-testid="payment-link-form"
        @submit="send"
      >
        <FormField v-slot="{ componentField }" name="channel">
          <FormItem class="min-w-40 flex-1">
            <FormLabel>{{ t('leases.detail.payLink.sendBy') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="c in LINK_CHANNELS" :key="c" :value="c">
                  {{ t(`leases.detail.payLink.channels.${c}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
          </FormItem>
        </FormField>
        <Button type="submit" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t(`leases.detail.payLink.${active ? 'replace' : 'create'}`) }}
        </Button>
        <p v-if="active" class="w-full text-muted-foreground">
          {{ t('leases.detail.payLink.replaceNote') }}
        </p>
      </form>
    </CardContent>
  </Card>
</template>
