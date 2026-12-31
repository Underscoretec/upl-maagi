<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatDateTime, formatMoney } from '@/lib/format'
import RenterDeleteDialog from '../components/RenterDeleteDialog.vue'
import RenterFacts from '../components/RenterFacts.vue'
import RenterHeader from '../components/RenterHeader.vue'
import RenterIdentityCard from '../components/RenterIdentityCard.vue'
import RenterLeasesCard from '../components/RenterLeasesCard.vue'
import RenterPostalAddressDialog from '../components/RenterPostalAddressDialog.vue'
import RenterPortalCard from '../components/RenterPortalCard.vue'
import RenterRepresentativesCard from '../components/RenterRepresentativesCard.vue'
import RenterSection from '../components/RenterSection.vue'
import { asksPostalAddress, optionLabel } from '../countryForms'
import { useUiSchema } from '../composables/useCountryForms'
import { useRenterActions, useRenterDetail } from '../composables/useRenterDetail'
import { renterEnumLabel } from '../display'
import { isRetryable, renterErrorKey } from '../errors'
import { isPersonType, type ApiRenter } from '../types'

/** Portfolio → Renters → one renter (`renters/:id`). */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const toast = useToast()
const detail = useRenterDetail(() => props.id)
const { verify } = useRenterActions(() => props.id)
const renter = computed(() => detail.data.value)
const deleting = ref<ApiRenter | null>(null)
const toList = () => ({ name: 'agency.renters', params: { locale: locale.value } })

async function runVerify() {
  if (verify.isPending.value) return
  try {
    await verify.mutateAsync()
    toast.success(t('renters.detail.verified'))
  } catch {
    // Shown under the header.
  }
}

const link = (scheme: 'tel' | 'mailto', value?: string | null) =>
  value ? `${scheme}:${value}` : undefined
const auth = useAuthStore()
/** Where an empty section is filled in. */
const editTo = computed(() => ({
  name: 'agency.renters.edit',
  params: { locale: locale.value, id: props.id },
}))
const blank = (facts: { value?: unknown }[]) => facts.every((fact) => !fact.value)

const postalSchema = useUiSchema('postal_address')
/** The agency's country wants an address for this kind of renter. */
const asksAddress = computed(
  () =>
    !!renter.value &&
    asksPostalAddress(postalSchema.data.value, isPersonType(renter.value.renter_type)),
)
const editingAddress = shallowRef(false)

const contact = computed(() => {
  const r = renter.value
  if (!r) return []
  const title = r.salutation && te(`renters.salutations.${r.salutation}`)
  return [
    { label: t('renters.detail.fields.phone'), value: r.phone, href: link('tel', r.phone) },
    {
      label: t('renters.detail.fields.secondaryPhone'),
      value: r.secondary_phone,
      href: link('tel', r.secondary_phone),
    },
    { label: t('renters.detail.fields.email'), value: r.email, href: link('mailto', r.email) },
    {
      label: t('renters.detail.fields.address'),
      value:
        r.postal_address?.line || (asksAddress.value ? t('renters.detail.postal.pending') : ''),
    },
    {
      label: t('renters.detail.fields.legalForm'),
      value:
        !isPersonType(r.renter_type) && r.legal_form ? optionLabel(r.legal_form, locale.value) : '',
    },
    { label: t('renters.detail.fields.taxNumber'), value: r.tax_number },
    {
      label: t('renters.detail.fields.contactPerson'),
      value:
        r.contact_person_name &&
        [title ? t(`renters.salutations.${r.salutation}`) : '', r.contact_person_name]
          .filter(Boolean)
          .join(' '),
    },
  ]
})
const employment = computed(() => {
  const r = renter.value
  if (!r) return []
  const job = r.employment_info
  return [
    { label: t('renters.detail.fields.employer'), value: job?.employer_name },
    { label: t('renters.detail.fields.jobTitle'), value: job?.job_title },
    {
      label: t('renters.detail.fields.employmentType'),
      value: job?.employment_type && renterEnumLabel(t, te, 'employmentTypes', job.employment_type),
    },
    {
      label: t('renters.detail.fields.startDate'),
      value: job?.start_date && formatDate(job.start_date, locale.value),
    },
    {
      label: t('renters.detail.fields.monthlyIncome'),
      value: r.monthly_income?.amount ? formatMoney(r.monthly_income, locale.value) : '',
    },
  ]
})
const emergency = computed(() => {
  const person = renter.value?.emergency_contact
  return [
    { label: t('renters.detail.fields.name'), value: person?.name },
    { label: t('renters.detail.fields.relationship'), value: person?.relationship },
    {
      label: t('renters.detail.fields.phone'),
      value: person?.phone,
      href: link('tel', person?.phone),
    },
    {
      label: t('renters.detail.fields.email'),
      value: person?.email,
      href: link('mailto', person?.email),
    },
  ]
})
const system = computed(() => {
  const r = renter.value
  if (!r) return []
  const moment = (value?: string) => (value ? formatDateTime(value, locale.value) : '')
  return [
    { label: t('renters.detail.fields.created'), value: moment(r.created_at) },
    { label: t('renters.detail.fields.updated'), value: moment(r.updated_at) },
    { label: t('renters.detail.fields.id'), value: r.id },
  ]
})
</script>

<template>
  <div class="grid gap-5">
    <Button as-child variant="ghost" size="sm" class="justify-self-start rounded-full">
      <RouterLink :to="toList()">
        <ArrowLeft aria-hidden="true" />{{ t('renters.detail.back') }}
      </RouterLink>
    </Button>

    <div v-if="detail.isPending.value" class="grid gap-4" data-testid="renter-loading">
      <Skeleton class="h-14 w-72" />
      <Skeleton class="h-40" />
      <Skeleton class="h-40" />
    </div>

    <Alert v-else-if="!renter" variant="destructive" role="alert" data-testid="renter-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(renterErrorKey(detail.error.value)) }}
        <Button
          v-if="isRetryable(detail.error.value)"
          variant="outline"
          size="sm"
          :disabled="detail.isFetching.value"
          @click="detail.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <RenterHeader
        :renter="renter"
        :verifying="verify.isPending.value"
        @verify="runVerify"
        @delete="deleting = renter"
      />
      <Alert v-if="verify.error.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(renterErrorKey(verify.error.value)) }}</AlertDescription>
      </Alert>
      <Alert v-if="detail.isError.value" role="status">
        <CircleAlert />
        <AlertDescription>{{ t('renters.detail.refreshFailed') }}</AlertDescription>
      </Alert>

      <RenterLeasesCard :renter="renter" />
      <div class="grid items-start gap-4 lg:grid-cols-2">
        <RenterSection :title="t('renters.detail.sections.contact')">
          <template v-if="asksAddress && auth.can('renters:write')" #actions>
            <Button
              variant="link"
              size="sm"
              class="h-auto p-0"
              data-testid="renter-postal-edit"
              @click="editingAddress = true"
            >
              {{ t(`renters.detail.postal.${renter.postal_address?.line ? 'edit' : 'complete'}`) }}
            </Button>
          </template>
          <RenterFacts :facts="contact" :empty="t('renters.detail.nothing')" />
        </RenterSection>
        <RenterIdentityCard :renter="renter" />
        <RenterSection
          v-if="isPersonType(renter.renter_type)"
          :title="t('renters.detail.sections.employment')"
        >
          <template v-if="auth.can('renters:write') && blank(employment)" #actions>
            <Button as-child variant="link" size="sm" class="h-auto p-0">
              <RouterLink :to="editTo">{{ t('renters.detail.add') }}</RouterLink>
            </Button>
          </template>
          <RenterFacts :facts="employment" :empty="t('renters.detail.nothing')" />
        </RenterSection>
        <RenterSection :title="t('renters.detail.sections.emergency')">
          <template v-if="auth.can('renters:write') && blank(emergency)" #actions>
            <Button as-child variant="link" size="sm" class="h-auto p-0">
              <RouterLink :to="editTo">{{ t('renters.detail.add') }}</RouterLink>
            </Button>
          </template>
          <RenterFacts :facts="emergency" :empty="t('renters.detail.nothing')" />
        </RenterSection>
      </div>
      <RenterRepresentativesCard :key="renter.id" :renter="renter" />
      <div class="grid items-start gap-4 lg:grid-cols-2">
        <RenterPortalCard :renter="renter" />
        <RenterSection :title="t('renters.detail.sections.system')">
          <RenterFacts :facts="system" />
        </RenterSection>
      </div>
    </template>

    <RenterPostalAddressDialog
      v-if="editingAddress && renter"
      :renter="renter"
      @close="editingAddress = false"
    />
    <RenterDeleteDialog v-model:renter="deleting" @deleted="router.push(toList())" />
  </div>
</template>
