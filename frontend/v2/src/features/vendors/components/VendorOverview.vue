<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { mailHref, phoneHref } from '../display'
import type { Vendor } from '../types'

/** The details tab: contact and terms, and the bank details on the vendor record. */
const props = defineProps<{ vendor: Vendor }>()

const { t } = useI18n()

interface Fact {
  id: string
  value?: string | null
  href?: string
}

const details = computed<Fact[]>(() => {
  const v = props.vendor
  return [
    { id: 'email', value: v.email, href: mailHref(v.email) },
    { id: 'phone', value: v.phone, href: phoneHref(v.phone) },
    { id: 'taxId', value: v.tax_id },
    { id: 'paymentTerms', value: v.payment_terms },
    { id: 'notes', value: v.notes },
  ]
})
/** Only what is filled in; numbers arrive already masked. */
const bank = computed<Fact[]>(() => {
  const b = props.vendor.bank_details
  return [
    { id: 'bankName', value: b?.bank_name },
    { id: 'accountHolder', value: b?.account_holder },
    { id: 'accountNumber', value: b?.account_number },
    { id: 'iban', value: b?.iban },
    { id: 'swift', value: b?.swift_code },
    { id: 'routing', value: b?.routing_code },
  ].filter((fact) => fact.value)
})

const sections = computed(() => [
  { id: 'details', facts: details.value },
  { id: 'bank', facts: bank.value },
])
</script>

<template>
  <div class="grid items-start gap-4 @3xl:grid-cols-2">
    <section
      v-for="section in sections"
      :key="section.id"
      class="min-w-0 rounded-xl border bg-card p-4"
      :data-testid="`vendor-section-${section.id}`"
    >
      <h2 class="mb-3 text-sm font-semibold">{{ t(`vendors.detail.sections.${section.id}`) }}</h2>
      <p v-if="!section.facts.length" class="text-table text-muted-foreground">
        {{ t('vendors.detail.noBank') }}
      </p>
      <dl v-else class="grid gap-x-4 gap-y-3 text-table sm:grid-cols-2">
        <div
          v-for="fact in section.facts"
          :key="fact.id"
          class="grid min-w-0 content-start gap-0.5"
          :class="fact.id === 'notes' && 'sm:col-span-2'"
        >
          <dt class="text-xs text-muted-foreground">{{ t(`vendors.detail.fields.${fact.id}`) }}</dt>
          <dd class="font-medium whitespace-pre-line wrap-anywhere">
            <a
              v-if="fact.href"
              :href="fact.href"
              class="rounded-sm text-primary-accent underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              {{ fact.value }}
            </a>
            <template v-else>{{ fact.value || '—' }}</template>
          </dd>
        </div>
      </dl>
    </section>
  </div>
</template>
