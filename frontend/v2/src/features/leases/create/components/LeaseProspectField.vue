<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { listApprovedProspects } from '../../api'

/** An approved prospect (field `prospect_id`): they become the renter with this lease. */
const { t } = useI18n()
const list = useQuery({
  // Under 'prospects', so converting one anywhere reloads this list.
  queryKey: ['prospects', 'approved-for-lease'],
  queryFn: ({ signal }) => listApprovedProspects(signal),
})
const prospects = computed(() => list.data.value ?? [])
</script>

<template>
  <FormField v-slot="{ componentField }" name="prospect_id">
    <FormItem>
      <FormLabel>
        {{ t('leases.form.prospect.label') }}<span class="text-destructive">*</span>
      </FormLabel>
      <Skeleton v-if="list.isPending.value" class="h-24" />
      <Alert v-else-if="list.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.form.prospect.loadError') }}
          <Button type="button" variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Empty v-else-if="!prospects.length" class="rounded-lg border border-solid">
        <EmptyDescription>{{ t('leases.form.prospect.none') }}</EmptyDescription>
      </Empty>
      <FormControl v-else>
        <RadioGroup
          v-bind="componentField"
          class="max-h-72 gap-0 overflow-y-auto rounded-lg border"
        >
          <div v-for="p in prospects" :key="p.id" class="border-b last:border-b-0">
            <Label
              class="flex cursor-pointer items-center gap-3 px-3 py-2.5 font-normal has-data-checked:bg-primary/5"
            >
              <!-- The server would reuse their lease and ignore this form. -->
              <RadioGroupItem
                :value="p.id"
                :disabled="!!p.lease_id"
                :data-testid="`lease-form-prospect-${p.id}`"
              />
              <span class="grid min-w-0 flex-1 gap-0.5">
                <span class="truncate text-sm font-medium">
                  {{ p.first_name }} {{ p.last_name }}
                </span>
                <span class="truncate text-xs text-muted-foreground">{{ p.email }}</span>
              </span>
            </Label>
            <p v-if="p.lease_id" class="px-3 pb-2.5 pl-10 text-xs text-muted-foreground">
              {{ t('leases.form.prospect.hasOffer') }}
              <RouterLink
                :to="{ name: 'agency.prospects.view', params: { id: p.id } }"
                class="text-primary underline"
              >
                {{ t('leases.form.prospect.open') }}
              </RouterLink>
            </p>
          </div>
        </RadioGroup>
      </FormControl>
      <p
        v-if="prospects.length"
        class="text-sm text-muted-foreground"
        data-testid="lease-form-prospect-signed"
      >
        {{ t('leases.form.prospect.signedHint') }}
      </p>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
