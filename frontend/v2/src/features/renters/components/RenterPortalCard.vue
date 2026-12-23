<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, LoaderCircle, Mail } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { useRenterActions, type InvitationAction } from '../composables/useRenterDetail'
import { renterEnumLabel, renterInvitationVariant } from '../display'
import { renterErrorKey } from '../errors'
import type { ApiRenter } from '../types'
import RenterSection from './RenterSection.vue'

const props = defineProps<{ renter: ApiRenter }>()

const { t, te } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const { invitation } = useRenterActions(() => props.renter.id)

const status = computed(() => props.renter.invitation_status || 'none')
const hasAccess = computed(() => !!props.renter.user_id || status.value === 'accepted')
const action = computed<InvitationAction | null>(() => {
  if (hasAccess.value || !props.renter.email) return null
  return status.value === 'pending' || status.value === 'expired' ? 'resend' : 'send'
})
const canWrite = computed(() => auth.can('renters:write'))
const confirming = ref(false)

async function run(kind: InvitationAction) {
  if (invitation.isPending.value) return
  try {
    await invitation.mutateAsync(kind)
    toast.success(t(`renters.detail.portal.done.${kind}`))
  } catch {
    // Shown in the card.
  }
  confirming.value = false
}
</script>

<template>
  <RenterSection :title="t('renters.detail.sections.portal')">
    <div class="flex flex-wrap items-center gap-2">
      <Badge :variant="hasAccess ? 'success' : renterInvitationVariant(status)">
        {{ renterEnumLabel(t, te, 'invitation', hasAccess ? 'accepted' : status) }}
      </Badge>
      <p class="text-sm text-muted-foreground">
        {{ t(hasAccess ? 'renters.detail.portal.hasAccess' : 'renters.detail.portal.noAccess') }}
      </p>
    </div>
    <p v-if="!hasAccess && !renter.email" class="text-sm font-medium">
      {{ t('renters.detail.portal.emailRequired') }}
    </p>
    <Alert v-if="invitation.error.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t(renterErrorKey(invitation.error.value)) }}</AlertDescription>
    </Alert>
    <div v-if="canWrite && !hasAccess" class="flex flex-wrap gap-2">
      <Button
        v-if="action"
        variant="outline"
        size="sm"
        class="rounded-full"
        :disabled="invitation.isPending.value"
        data-testid="invite-renter"
        @click="run(action)"
      >
        <LoaderCircle v-if="invitation.isPending.value" class="animate-spin" aria-hidden="true" />
        <Mail v-else aria-hidden="true" />
        {{ t(`renters.detail.portal.${action}`) }}
      </Button>
      <Button
        v-if="status === 'pending'"
        variant="ghost"
        size="sm"
        class="rounded-full"
        :disabled="invitation.isPending.value"
        data-testid="revoke-invitation"
        @click="confirming = true"
      >
        {{ t('renters.detail.portal.revoke') }}
      </Button>
    </div>
    <ConfirmActionDialog
      :open="confirming"
      :title="t('renters.detail.portal.revokeTitle')"
      :description="t('renters.detail.portal.revokeDescription')"
      :confirm-label="t('renters.detail.portal.revoke')"
      destructive
      :pending="invitation.isPending.value"
      @confirm="run('revoke')"
      @cancel="confirming = false"
    />
  </RenterSection>
</template>
