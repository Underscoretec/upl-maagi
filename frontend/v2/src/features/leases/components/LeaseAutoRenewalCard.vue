<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { optOutRenewal } from '../api'
import type { ApiLease } from '../types'
import RejectReasonDialog from './RejectReasonDialog.vue'

/** Whether an active lease renews by itself, and turning that off (the API cannot turn it on). */
const props = defineProps<{ lease: ApiLease }>()

const { t } = useI18n()
const auth = useAuthStore()
const enabled = computed(() => !!props.lease.lease_terms?.auto_renewal)
const asking = shallowRef(false)

const E = 'leases.detail.autoRenewal.errors'
function errorKeyOf(error: unknown) {
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 400 || error.status === 404) return `${E}.changed`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-auto-renewal">
    <CardHeader class="flex flex-wrap items-center justify-between gap-2 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.autoRenewal.title') }}</h2>
      </CardTitle>
      <Badge :variant="enabled ? 'warning' : 'muted'">
        {{ t(`leases.detail.autoRenewal.${enabled ? 'on' : 'off'}`) }}
      </Badge>
    </CardHeader>
    <CardContent class="grid justify-items-start gap-3 px-4 text-sm sm:px-6">
      <p class="text-muted-foreground">
        {{ t(`leases.detail.autoRenewal.${enabled ? 'onHint' : 'offHint'}`) }}
      </p>
      <!-- The API checks no permission here: this hides the button, it does not protect. -->
      <Button
        v-if="enabled && auth.can('leases:write')"
        variant="outline"
        size="sm"
        data-testid="auto-renewal-off"
        @click="asking = true"
      >
        {{ t('leases.detail.autoRenewal.turnOff') }}
      </Button>
    </CardContent>
    <RejectReasonDialog
      v-if="asking"
      :title="t('leases.detail.autoRenewal.dialogTitle')"
      :description="t('leases.detail.autoRenewal.dialogDescription')"
      :success="t('leases.detail.autoRenewal.success')"
      :submit-label="t('leases.detail.autoRenewal.turnOff')"
      :reject="(reason: string) => optOutRenewal(lease.id, reason)"
      :error-key-of="errorKeyOf"
      @close="asking = false"
    />
  </Card>
</template>
