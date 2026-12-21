<script setup lang="ts">
import { LoaderCircle, UserRound } from '@lucide/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import OwnerDetailSection from './OwnerDetailSection.vue'

/**
 * The owner's portal access. The design invites only after the identity is
 * approved; the backend does not require it, so this rule lives in the UI.
 */
const props = defineProps<{
  /** none | pending | accepted | expired */
  invitationStatus: string
  hasLinkedUser: boolean
  /** id_verification_status */
  identityStatus: string
  canInvite: boolean
  pending: boolean
}>()
const emit = defineEmits<{ invite: [] }>()

const { t, te } = useI18n()

const statusLabel = computed(() =>
  te(`owners.detail.portal.status.${props.invitationStatus}`)
    ? t(`owners.detail.portal.status.${props.invitationStatus}`)
    : props.invitationStatus,
)
const identityOk = computed(() => props.identityStatus === 'verified')
const resend = computed(
  () => props.invitationStatus === 'pending' || props.invitationStatus === 'expired',
)
const disabled = computed(() => props.pending || !identityOk.value)
</script>

<template>
  <OwnerDetailSection :title="t('owners.detail.portal.title')">
    <template #actions>
      <Badge
        :variant="hasLinkedUser || invitationStatus === 'accepted' ? 'success' : 'muted'"
        data-testid="owner-portal-status"
      >
        {{ hasLinkedUser ? t('owners.detail.portal.status.accepted') : statusLabel }}
      </Badge>
    </template>
    <div class="flex flex-wrap items-center justify-between gap-3 text-sm">
      <span class="flex items-center gap-2 text-muted-foreground">
        <UserRound class="size-4" aria-hidden="true" />
        <template v-if="hasLinkedUser">{{ t('owners.detail.portal.linked') }}</template>
        <template v-else-if="!identityOk">{{ t('owners.detail.portal.afterIdentity') }}</template>
        <template v-else>{{ t('owners.detail.portal.ready') }}</template>
      </span>
      <Button
        v-if="canInvite && !hasLinkedUser"
        shape="pill"
        :disabled="disabled"
        data-testid="owner-invite"
        @click="emit('invite')"
      >
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ resend ? t('owners.detail.portal.resend') : t('owners.detail.portal.send') }}
      </Button>
    </div>
  </OwnerDetailSection>
</template>
