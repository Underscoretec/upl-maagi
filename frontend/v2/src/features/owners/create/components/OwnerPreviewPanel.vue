<script setup lang="ts">
import { computed } from 'vue'
import { Banknote, Building2, FileText, Layers, Mail, MapPin, MonitorSmartphone, Phone, User } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatPhone } from '@/lib/phone'
import { useOwnerCountryLists } from '../composables/useOwnerCountryLists'
import { useWizardValues } from '../composables/useWizardValues'
import { documentOwnerName, ownerKind, withSalutation, wizardOwnerName } from '../wizard'

/**
 * The side panel of the first two steps (maagi-ui's OwnerPreviewPanel). Step 1:
 * a person's card and the onboarding checklist, or how documents will name an
 * organisation or an estate; then the envelope's label when the country asks
 * for a postal address. Step 2: a summary of the owner.
 */
const props = defineProps<{
  step: 'details' | 'documents'
  accounts: number
  /** Editing: no onboarding checklist. */
  editing?: boolean
}>()

const { t } = useI18n()
const values = useWizardValues()
const kind = computed(() => ownerKind(values.value.owner_type))
const { legalFormLabel, asksPostalAddress } = useOwnerCountryLists()

const mode = computed(() =>
  props.step === 'documents' ? 'summary' : kind.value === 'person' ? 'preview' : 'document',
)
const unnamed = computed(() => t('owners.wizard.preview.unnamed'))
const ownerName = computed(() => wizardOwnerName(values.value, t))
const documentName = computed(() => documentOwnerName(values.value, t))
const initials = computed(
  () =>
    (ownerName.value || '')
      .split(/\s+/)
      .filter((part) => part && !part.endsWith('.'))
      .slice(-2)
      .map((part) => part[0]?.toUpperCase())
      .join('') || '?',
)
const representative = computed(() =>
  withSalutation(values.value.manager_salutation, values.value.manager_name, t),
)
const typeLine = computed(() =>
  [
    t(`owners.types.${values.value.owner_type}`),
    kind.value === 'organization' && values.value.legal_form ? legalFormLabel(values.value.legal_form) : '',
  ]
    .filter(Boolean)
    .join(' · '),
)
/** The postal address as the envelope reads, line by line. */
const mailingLines = computed(() => {
  const v = values.value
  if (v.postal_later || !v.address_line1.trim()) return []
  return [
    // The number carries its own prefix ("01 BP 4521"): no address type in front.
    v.address_line1.trim(),
    v.address_line2.trim(),
    [v.address_postal_code.trim(), v.address_locality.trim()].filter(Boolean).join(' '),
    v.address_region.trim(),
  ].filter(Boolean)
})

const checklist = computed(() => {
  const s = (key: string) => t(`owners.wizard.status.${key}`)
  const taxed = !!values.value.tax_id.trim()
  return [
    { key: 'documents', icon: FileText, label: t('owners.wizard.steps.documents'), status: s(taxed ? 'complete' : 'pending'), variant: taxed ? 'success' : 'warning' },
    { key: 'bank', icon: Banknote, label: t('owners.wizard.onboarding.bankAccount'), status: s(props.accounts ? 'added' : 'optional'), variant: props.accounts ? 'success' : 'muted' },
    { key: 'portal', icon: MonitorSmartphone, label: t('owners.wizard.onboarding.portal'), status: s(values.value.send_invitation ? 'on' : 'off'), variant: 'muted' },
  ] as const
})
const p = (key: string) => t(`owners.wizard.preview.${key}`)
</script>

<template>
  <aside class="grid content-start gap-4" data-testid="owner-preview-panel">
    <!-- Step 1, a person -->
    <Card v-if="mode === 'preview'">
      <CardHeader>
        <CardTitle>{{ p('title') }}</CardTitle>
        <CardDescription>{{ p('subtitle') }}</CardDescription>
      </CardHeader>
      <CardContent class="grid gap-4">
        <div class="flex items-center gap-3">
          <span
            class="flex size-12 shrink-0 items-center justify-center rounded-full bg-primary/10 font-semibold text-primary"
            aria-hidden="true"
          >
            {{ initials }}
          </span>
          <div class="min-w-0">
            <p class="truncate font-medium" data-testid="owner-preview-name">{{ ownerName || unnamed }}</p>
            <p class="truncate text-sm text-muted-foreground">{{ typeLine }}</p>
          </div>
        </div>
        <dl class="grid gap-2 text-sm">
          <div v-if="values.email" class="flex items-center gap-2">
            <dt class="sr-only">{{ t('owners.wizard.review.email') }}</dt>
            <Mail class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            <dd class="truncate" data-testid="owner-preview-email">{{ values.email }}</dd>
          </div>
          <div v-if="values.phone" class="flex items-center gap-2">
            <dt class="sr-only">{{ t('owners.wizard.review.phone') }}</dt>
            <Phone class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            <dd class="truncate" data-testid="owner-preview-phone">{{ formatPhone(values.phone) }}</dd>
          </div>
        </dl>
      </CardContent>
    </Card>

    <!-- Step 1, an organisation or an estate -->
    <Card v-else-if="mode === 'document'">
      <CardHeader>
        <CardTitle>{{ p('documentTitle') }}</CardTitle>
        <CardDescription>{{ p('documentSubtitle') }}</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-col items-center gap-4 text-center">
        <span class="flex size-16 items-center justify-center rounded-xl bg-primary/10 text-primary" aria-hidden="true">
          <component :is="kind === 'estate' ? Layers : Building2" class="size-8" />
        </span>
        <p class="font-semibold" data-testid="owner-document-preview">{{ documentName || unnamed }}</p>
      </CardContent>
    </Card>

    <!-- Step 2 -->
    <Card v-else>
      <CardHeader>
        <CardTitle>{{ p('summaryTitle') }}</CardTitle>
      </CardHeader>
      <CardContent class="grid gap-3">
        <div class="flex items-center gap-3">
          <span class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
            <component :is="kind === 'person' ? User : Building2" class="size-5" />
          </span>
          <div class="min-w-0">
            <p class="truncate font-medium" data-testid="owner-summary-name">{{ ownerName || unnamed }}</p>
            <p class="truncate text-xs text-muted-foreground">{{ typeLine }}</p>
          </div>
        </div>
        <p v-if="mailingLines.length" class="flex items-center gap-2 text-sm">
          <MapPin class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span class="truncate">{{ mailingLines.join(', ') }}</span>
        </p>
        <dl v-if="kind !== 'person' && representative" class="flex justify-between gap-3 text-sm">
          <dt class="text-muted-foreground">
            {{ t(kind === 'estate' ? 'owners.wizard.estate.representative' : 'owners.wizard.representative.title') }}
          </dt>
          <dd class="truncate text-right font-medium" data-testid="owner-summary-representative">{{ representative }}</dd>
        </dl>
      </CardContent>
    </Card>

    <Card v-if="mode === 'preview' && !editing" data-testid="owner-onboarding-checklist">
      <CardHeader>
        <CardTitle>{{ t('owners.wizard.onboarding.title') }}</CardTitle>
        <CardDescription>{{ t('owners.wizard.onboarding.subtitle') }}</CardDescription>
      </CardHeader>
      <CardContent>
        <ul class="divide-y rounded-lg border text-sm">
          <li v-for="item in checklist" :key="item.key" class="flex items-center justify-between gap-2 px-3 py-2.5">
            <span class="flex items-center gap-2">
              <component :is="item.icon" class="size-4 text-muted-foreground" aria-hidden="true" />
              {{ item.label }}
            </span>
            <Badge :variant="item.variant" :data-testid="`owner-onboarding-${item.key}`">{{ item.status }}</Badge>
          </li>
        </ul>
      </CardContent>
    </Card>

    <Card v-if="mode !== 'summary' && asksPostalAddress" data-testid="owner-mailing-label">
      <CardHeader>
        <CardTitle class="flex items-center gap-2">
          <Mail class="size-4 text-primary" aria-hidden="true" />
          {{ p('mailingLabel') }}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <address v-if="mailingLines.length" class="rounded-lg border bg-muted/40 p-3 text-sm not-italic leading-6">
          <span class="block font-medium">{{ ownerName || unnamed }}</span>
          <span v-for="line in mailingLines" :key="line" class="block">{{ line }}</span>
        </address>
        <p v-else class="text-sm text-muted-foreground">{{ p('mailingEmpty') }}</p>
      </CardContent>
    </Card>
  </aside>
</template>
