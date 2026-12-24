<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import type { LeaseFormValues } from '../create/schema'
import { EDIT_GROUPS, readLease, type EditGroup } from '../editSummary'

/**
 * Everything on the lease before it is saved, by step; a value that changed
 * shows what it was.
 */
const props = defineProps<{
  before: LeaseFormValues
  values: LeaseFormValues
  currency: string
}>()
const emit = defineEmits<{ edit: [step: EditGroup] }>()

const { t, te, locale } = useI18n()

const groups = computed(() => {
  const was = readLease(props.before, props.currency, t, te, locale.value)
  const now = readLease(props.values, props.currency, t, te, locale.value)
  return EDIT_GROUPS.map((id) => ({
    id,
    rows: now[id].map(([label, value], i) => ({ label, value, was: was[id][i]![1] })),
  }))
})
const changed = computed(
  () => groups.value.flatMap((g) => g.rows).filter((r) => r.value !== r.was).length,
)
</script>

<template>
  <div class="grid gap-4" data-testid="lease-edit-review">
    <p class="text-sm font-medium" role="status">
      {{ t('leases.detail.edit.changedCount', changed) }}
    </p>
    <Card v-for="group in groups" :key="group.id" class="py-4">
      <CardHeader class="flex flex-row items-center justify-between gap-2 px-4 sm:px-6">
        <CardTitle>
          <h2 class="text-base font-medium">{{ t(`leases.detail.edit.steps.${group.id}`) }}</h2>
        </CardTitle>
        <Button type="button" variant="ghost" size="sm" @click="emit('edit', group.id)">
          <Pencil />
          {{ t('leases.detail.edit.button') }}
        </Button>
      </CardHeader>
      <CardContent class="px-4 sm:px-6">
        <dl class="grid gap-x-6 sm:grid-cols-2">
          <div
            v-for="row in group.rows"
            :key="row.label"
            class="grid gap-0.5 rounded-md px-2 py-2"
            :class="row.value !== row.was && 'bg-primary/5'"
          >
            <dt class="flex items-center gap-2 text-sm text-muted-foreground">
              {{ row.label }}
              <Badge v-if="row.value !== row.was" variant="secondary">
                {{ t('leases.detail.edit.changed') }}
              </Badge>
            </dt>
            <dd class="flex flex-wrap items-center gap-2 font-medium break-words">
              <template v-if="row.value !== row.was">
                <span class="text-muted-foreground line-through">{{ row.was }}</span>
                <ArrowRight class="size-4 text-muted-foreground" aria-hidden="true" />
              </template>
              <span class="whitespace-pre-line">{{ row.value }}</span>
            </dd>
          </div>
        </dl>
      </CardContent>
    </Card>
  </div>
</template>
