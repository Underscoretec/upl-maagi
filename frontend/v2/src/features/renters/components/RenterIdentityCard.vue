<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, Eye, EyeOff, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/format'
import { useRenterIdentity } from '../composables/useRenterDetail'
import { renterEnumLabel } from '../display'
import { isRetryable, renterErrorKey } from '../errors'
import { isPersonType, type ApiRenter } from '../types'
import RenterFacts from './RenterFacts.vue'
import RenterSection from './RenterSection.vue'

const props = defineProps<{ renter: ApiRenter }>()

const { t, te, locale } = useI18n()
const { masked, number, reveal, hide, isRevealing, revealError, nothingToShow } = useRenterIdentity(
  () => props.renter.id,
)

const identity = computed(() => masked.data.value)
const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '')
const facts = computed(() => {
  const data = identity.value
  const type = data?.government_id_type || props.renter.id_type
  return [
    {
      label: t('renters.detail.fields.registrationNumber'),
      value: isPersonType(props.renter.renter_type) ? '' : props.renter.registration_number,
    },
    {
      label: t('renters.detail.fields.dateOfBirth'),
      value: day(props.renter.date_of_birth || data?.date_of_birth),
    },
    {
      label: t('renters.detail.fields.idType'),
      value: type && renterEnumLabel(t, te, 'idTypes', type),
    },
    {
      label: t('renters.detail.fields.idNumber'),
      value: number.value ?? (data?.government_id || props.renter.id_number_masked),
    },
    { label: t('renters.detail.fields.nationality'), value: data?.nationality },
    { label: t('renters.detail.fields.placeOfBirth'), value: data?.place_of_birth },
    {
      label: t('renters.detail.fields.idVerification'),
      value: data?.identity_verified ? t('renters.verification.verified') : '',
    },
  ]
})
</script>

<template>
  <RenterSection :title="t('renters.detail.sections.identity')">
    <template #actions>
      <Button
        v-if="number"
        variant="outline"
        size="sm"
        class="rounded-full"
        data-testid="hide-identity"
        @click="hide()"
      >
        <EyeOff aria-hidden="true" />{{ t('renters.detail.identity.hide') }}
      </Button>
      <Button
        v-else-if="identity"
        variant="outline"
        size="sm"
        class="rounded-full"
        :disabled="isRevealing"
        data-testid="reveal-identity"
        @click="reveal"
      >
        <LoaderCircle v-if="isRevealing" class="animate-spin" aria-hidden="true" />
        <Eye v-else aria-hidden="true" />{{ t('renters.detail.identity.reveal') }}
      </Button>
    </template>

    <Skeleton v-if="masked.isPending.value" class="h-20" />
    <template v-else>
      <Alert v-if="masked.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(renterErrorKey(masked.error.value)) }}
          <Button
            v-if="isRetryable(masked.error.value)"
            variant="outline"
            size="sm"
            @click="masked.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Alert v-if="revealError" variant="destructive" role="alert" data-testid="reveal-error">
        <CircleAlert />
        <AlertDescription>{{ t(renterErrorKey(revealError)) }}</AlertDescription>
      </Alert>
      <p v-if="nothingToShow" class="text-sm text-muted-foreground" role="status">
        {{ t('renters.detail.identity.noNumber') }}
      </p>
      <RenterFacts :facts="facts" :empty="t('renters.detail.identity.none')" />
      <p v-if="number" class="text-xs text-muted-foreground" role="status">
        {{ t('renters.detail.identity.autoHide') }}
      </p>
    </template>
  </RenterSection>
</template>
