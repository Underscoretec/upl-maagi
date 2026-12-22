<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDate, formatMoney } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import { prospectEnumLabel } from '../display'
import type { ApiProspectDetail } from '../types'

/** What the applicant told the agency: identity, work and income, references, consent. */
const props = defineProps<{ prospect: ApiProspectDetail }>()

const { t, te, locale } = useI18n()
const p = computed(() => props.prospect.personal_info ?? {})
const e = computed(() => props.prospect.employment_info ?? {})
const refs = computed(() => props.prospect.references ?? [])
const label = (group: string, value?: string) =>
  value ? prospectEnumLabel(t, te, `application.${group}`, value) : '—'

const rows = computed(() =>
  [
    {
      id: 'dateOfBirth',
      value: p.value.date_of_birth ? formatDate(p.value.date_of_birth, locale.value) : '',
    },
    { id: 'nationality', value: p.value.nationality },
    {
      id: 'idDocument',
      value: p.value.id_type
        ? `${label('idTypes', p.value.id_type)} ${p.value.id_number ?? ''}`.trim()
        : '',
    },
    {
      id: 'maritalStatus',
      value: p.value.marital_status ? label('maritalStatuses', p.value.marital_status) : '',
    },
    {
      id: 'children',
      value: p.value.number_of_children != null ? String(p.value.number_of_children) : '',
    },
    {
      id: 'previousAddress',
      value: [
        p.value.previous_address?.street,
        p.value.previous_address?.city,
        p.value.previous_address?.country,
      ]
        .filter(Boolean)
        .join(', '),
    },
    {
      id: 'employment',
      value: e.value.employment_status
        ? label('employmentStatuses', e.value.employment_status)
        : '',
    },
    {
      id: 'employer',
      value: [e.value.employer_name, e.value.job_title].filter(Boolean).join(' · '),
    },
    {
      id: 'income',
      value: e.value.monthly_income?.amount
        ? formatMoney(e.value.monthly_income, locale.value)
        : '',
    },
    { id: 'yearsEmployed', value: e.value.years_employed ? String(e.value.years_employed) : '' },
    {
      id: 'emergency',
      value: p.value.emergency_contact?.name
        ? `${p.value.emergency_contact.name} · ${formatPhone(p.value.emergency_contact.phone_number)}`
        : '',
    },
  ].filter((row) => row.value),
)
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="prospect-application">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-base">{{ t('prospects.application.cardTitle') }}</h2>
        <span class="flex gap-2">
          <Badge v-if="prospect.consent_credit_check" variant="success">{{
            t('prospects.application.consentGiven')
          }}</Badge>
          <Badge v-if="e.income_verified" variant="info">{{
            t('prospects.application.incomeVerified')
          }}</Badge>
        </span>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-5 px-4 sm:px-6">
      <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
        <div v-for="row in rows" :key="row.id" class="grid min-w-0 content-start gap-1">
          <dt class="text-muted-foreground">{{ t(`prospects.application.fields.${row.id}`) }}</dt>
          <dd class="font-medium break-words">{{ row.value }}</dd>
        </div>
      </dl>
      <div v-if="refs.length" class="grid gap-2">
        <h3 class="text-sm font-medium">{{ t('prospects.application.references') }}</h3>
        <ul class="divide-y rounded-lg border text-sm">
          <li v-for="(r, i) in refs" :key="i" class="grid gap-0.5 px-3 py-2">
            <span class="font-medium">{{ r.name }}</span>
            <span class="text-muted-foreground">
              {{ label('relationships', r.relationship) }} · {{ formatPhone(r.phone) }} ·
              {{ t('prospects.application.yearsKnown', { n: r.years_known }, r.years_known) }}
            </span>
          </li>
        </ul>
      </div>
    </CardContent>
  </Card>
</template>
