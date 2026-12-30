<script setup lang="ts">
import { computed } from 'vue'
import { Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { formatDate, formatNumber } from '@/lib/format'
import { categoryLabel } from '../display'
import {
  contractorActions,
  contractorName,
  contractorStatus,
  contractorVariant,
  type ContractorAction,
} from '../requests/contractors'
import type { Contractor } from '../requests/types'

/** One contractor, over the list. No `contractor`: the link names one we do not have. */
const props = defineProps<{ contractor?: Contractor }>()
const emit = defineEmits<{ close: []; edit: []; change: [action: ContractorAction] }>()

const { t, te, locale } = useI18n()
const words = (group: string, value: string) =>
  te(`${group}.${value}`) ? t(`${group}.${value}`) : value

const facts = computed(() => {
  const item = props.contractor
  if (!item) return []
  return [
    {
      id: 'businessType',
      value: words('maintenance.requests.contractor.types', item.businessType),
    },
    {
      id: 'rating',
      value: item.rating
        ? item.rating.toLocaleString(locale.value, { maximumFractionDigits: 1 })
        : '',
    },
    { id: 'jobs', value: formatNumber(item.completedJobs, locale.value) },
    { id: 'registered', value: formatDate(item.createdAt, locale.value) },
  ]
})
</script>

<template>
  <Sheet :open="true" @update:open="(open) => !open && emit('close')">
    <SheetContent class="w-full gap-0 overflow-y-auto sm:max-w-lg" data-testid="contractor-panel">
      <SheetHeader class="border-b">
        <SheetTitle class="pr-8 wrap-anywhere">
          {{ contractor ? contractorName(contractor) : t('maintenance.contractors.title') }}
        </SheetTitle>
        <SheetDescription class="wrap-anywhere">
          {{ contractor ? contractor.contact : t('maintenance.contractors.errors.notFound') }}
        </SheetDescription>
      </SheetHeader>

      <div v-if="contractor" class="grid gap-5 p-4 text-sm">
        <div class="flex flex-wrap gap-2">
          <Badge :variant="contractorVariant(contractor.status)">
            {{ words('maintenance.contractors.statuses', contractorStatus(contractor.status)) }}
          </Badge>
          <Badge v-if="contractor.emergency" variant="tag-danger">
            {{ t('maintenance.requests.contractor.emergency') }}
          </Badge>
        </div>

        <section class="grid gap-1.5">
          <h3 class="font-semibold">{{ t('maintenance.contractors.detail.contact') }}</h3>
          <a
            v-if="contractor.email"
            :href="`mailto:${encodeURIComponent(contractor.email)}`"
            class="wrap-anywhere underline-offset-4 hover:underline"
          >
            {{ contractor.email }}
          </a>
          <a
            v-if="contractor.phone"
            :href="`tel:${contractor.phone.replace(/[^+\d]/g, '')}`"
            class="underline-offset-4 hover:underline"
          >
            {{ contractor.phone }}
          </a>
          <span v-if="!contractor.email && !contractor.phone" class="text-muted-foreground">—</span>
        </section>

        <section class="grid gap-1.5">
          <h3 class="font-semibold">{{ t('maintenance.contractors.columns.specialties') }}</h3>
          <div class="flex flex-wrap gap-1">
            <Badge v-for="name in contractor.specialties" :key="name" variant="muted">
              {{ categoryLabel(name, t) }}
            </Badge>
            <span v-if="!contractor.specialties.length" class="text-muted-foreground">—</span>
          </div>
        </section>

        <dl class="grid grid-cols-2 gap-3 rounded-xl border p-3">
          <div v-for="fact in facts" :key="fact.id">
            <dt class="text-xs text-muted-foreground">
              {{ t(`maintenance.contractors.detail.${fact.id}`) }}
            </dt>
            <dd class="font-medium wrap-anywhere">{{ fact.value || '—' }}</dd>
          </div>
        </dl>

        <section v-if="contractor.notes" class="grid gap-1.5">
          <h3 class="font-semibold">{{ t('maintenance.contractors.form.notes') }}</h3>
          <p class="whitespace-pre-line wrap-anywhere">{{ contractor.notes }}</p>
        </section>

        <div class="flex flex-wrap gap-2 border-t pt-4">
          <Button size="sm" shape="pill" data-testid="contractor-panel-edit" @click="emit('edit')">
            <Pencil aria-hidden="true" />{{ t('maintenance.contractors.edit') }}
          </Button>
          <Button
            v-for="action in contractorActions(contractor.status)"
            :key="action"
            variant="outline"
            size="sm"
            shape="pill"
            :data-testid="`contractor-panel-${action}`"
            @click="emit('change', action)"
          >
            {{ t(`maintenance.contractors.status.${action}.confirm`) }}
          </Button>
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>
