<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Search, UserRound } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import PhoneInput from '@/components/PhoneInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { listProspects, prospectKeys } from '@/features/prospects/api'
import { prospectName } from '@/features/prospects/display'
import { leaseKeys, listActiveRenters } from '../../api'
import type { ApiRenterOption } from '../../types'

/**
 * Who rents: an existing active renter (field `renter_id`), or, when
 * `allowNew`, a renter created with the lease (`new_renter`), or, when
 * `allowProspect`, an approved prospect converted with it (`prospect_id`).
 * The chosen existing renter is the `renter` model (its type decides the
 * withholding).
 */
const props = defineProps<{ allowNew: boolean; allowProspect?: boolean }>()
const chosenRenter = defineModel<ApiRenterOption | null>('renter', { default: null })

const { t, te } = useI18n()
const mode = useFieldValue<'existing' | 'new' | 'prospect'>('renter_mode')
const modes = computed(() => [
  'existing' as const,
  ...(props.allowNew ? (['new'] as const) : []),
  ...(props.allowProspect ? (['prospect'] as const) : []),
])
const renterId = useFieldValue<string>('renter_id')
const renterType = useFieldValue<'individual' | 'company'>('new_renter.renter_type')
const setRenterId = useSetFieldValue<string>('renter_id')

const chosen = ref<ApiRenterOption | null>(null)
const changing = ref(false)
const picking = computed(() => changing.value || !renterId.value)

const search = ref('')
const debounced = refDebounced(search, 300)
const term = computed(() => debounced.value.trim())
const list = useQuery({
  queryKey: computed(() => leaseKeys.renterOptions(term.value)),
  queryFn: ({ signal }) => listActiveRenters(term.value, signal),
  placeholderData: keepPreviousData,
  enabled: computed(() => mode.value === 'existing' && picking.value),
})
const renters = computed(() => list.data.value?.items ?? [])
const more = computed(() => Math.max(0, (list.data.value?.total ?? 0) - renters.value.length))

function choose(id: string) {
  const picked = renters.value.find((item) => item.id === id)
  if (!picked) return
  chosen.value = picked
  chosenRenter.value = picked
  setRenterId(id)
  changing.value = false
}

// --- approved prospects (the old app's third way) ------------------------------------
const prospectFilters = { page: 1, status: 'approved' as const }
const prospects = useQuery({
  queryKey: prospectKeys.list(prospectFilters),
  queryFn: ({ signal }) => listProspects(prospectFilters, signal),
  enabled: computed(() => mode.value === 'prospect'),
})
const approvedProspects = computed(() => prospects.data.value?.items ?? [])

/** The renter's name: the company's, else the person's. */
function renterName(r: ApiRenterOption): string {
  const person = [r.first_name, r.last_name].filter(Boolean).join(' ')
  return r.company_name || r.full_name || person || r.email || r.id
}
const renterLine = (r: ApiRenterOption) =>
  [r.renter_code, r.email, r.phone].filter(Boolean).join(' · ')
</script>

<template>
  <FormField v-if="modes.length > 1" v-slot="{ componentField }" name="renter_mode">
    <FormItem>
      <FormLabel>{{ t('leases.form.renterModeLabel') }}</FormLabel>
      <FormControl>
        <RadioGroup
          v-bind="componentField"
          class="grid gap-2 sm:grid-cols-3"
          data-testid="lease-form-renter-mode"
        >
          <Label
            v-for="value in modes"
            :key="value"
            class="flex cursor-pointer items-center gap-3 rounded-lg border p-3 font-normal hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
          >
            <RadioGroupItem :value="value" :data-testid="`lease-form-renter-mode-${value}`" />
            <span class="text-sm font-medium">{{ t(`leases.form.renterModes.${value}`) }}</span>
          </Label>
        </RadioGroup>
      </FormControl>
    </FormItem>
  </FormField>

  <template v-if="mode === 'existing'">
    <div
      v-if="!picking && chosen"
      class="flex flex-wrap items-center gap-3 rounded-lg border p-3"
      data-testid="lease-form-renter"
    >
      <span
        class="flex size-9 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
        aria-hidden="true"
      >
        <UserRound class="size-4" />
      </span>
      <div class="grid min-w-0 flex-1 gap-0.5">
        <span class="truncate font-medium">{{ renterName(chosen) }}</span>
        <span class="truncate text-xs text-muted-foreground">{{ renterLine(chosen) }}</span>
      </div>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="rounded-full"
        data-testid="lease-form-change-renter"
        @click="changing = true"
      >
        {{ t('leases.form.changeRenter') }}
      </Button>
    </div>

    <FormField v-else v-slot="{ componentField }" name="renter_id">
      <FormItem>
        <Label for="lease-renter-search">
          {{ t('leases.form.renterSearch') }}<span class="text-destructive">*</span>
        </Label>
        <FormLabel class="sr-only">{{ t('leases.form.renterList') }}</FormLabel>
        <InputGroup>
          <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
          <InputGroupInput
            id="lease-renter-search"
            v-model="search"
            type="search"
            autocomplete="off"
            :placeholder="t('leases.form.renterSearchPlaceholder')"
            data-testid="lease-form-renter-search"
          />
        </InputGroup>

        <Alert v-if="list.isError.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t('leases.form.rentersLoadError') }}
            <Button
              type="button"
              variant="outline"
              size="sm"
              :disabled="list.isFetching.value"
              @click="list.refetch()"
            >
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>

        <div v-else-if="list.isPending.value" class="grid gap-2 rounded-lg border p-2">
          <Skeleton v-for="n in 3" :key="n" class="h-11" />
        </div>

        <Empty
          v-else-if="renters.length === 0"
          class="rounded-lg border border-solid"
          data-testid="lease-form-no-renters"
        >
          <EmptyDescription>
            {{
              t(
                term
                  ? 'leases.form.noRentersFound'
                  : allowNew
                    ? 'leases.form.noRentersCreate'
                    : 'leases.form.noRenters',
              )
            }}
          </EmptyDescription>
        </Empty>

        <FormControl v-else>
          <RadioGroup
            v-bind="componentField"
            class="max-h-72 gap-0 overflow-y-auto rounded-lg border"
            data-testid="lease-form-renter-list"
            @update:model-value="(id) => choose(String(id))"
          >
            <Label
              v-for="item in renters"
              :key="item.id"
              class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
            >
              <RadioGroupItem :value="item.id" :data-testid="`lease-form-renter-${item.id}`" />
              <span class="grid min-w-0 flex-1 gap-0.5">
                <span class="truncate text-sm font-medium">{{ renterName(item) }}</span>
                <span class="truncate text-xs text-muted-foreground">{{ renterLine(item) }}</span>
              </span>
            </Label>
          </RadioGroup>
        </FormControl>
        <p v-if="more > 0" class="text-xs text-muted-foreground">
          {{ t('leases.form.moreRenters', more) }}
        </p>
        <FormMessage />
        <Button
          v-if="changing && chosen"
          type="button"
          variant="ghost"
          size="sm"
          class="w-fit"
          @click="changing = false"
        >
          {{ t('leases.form.keepRenter') }}
        </Button>
      </FormItem>
    </FormField>
  </template>

  <FormField v-else-if="mode === 'prospect'" v-slot="{ componentField }" name="prospect_id">
    <FormItem data-testid="lease-form-prospect-picker">
      <FormLabel>
        {{ t('leases.form.prospect') }}<span class="text-destructive">*</span>
      </FormLabel>
      <Alert v-if="prospects.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.form.prospectsLoadError') }}
          <Button type="button" variant="outline" size="sm" @click="prospects.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Select v-else v-bind="componentField" :disabled="prospects.isPending.value">
        <FormControl>
          <SelectTrigger class="w-full" data-testid="lease-form-prospect">
            <SelectValue :placeholder="t('leases.form.prospectPlaceholder')" />
          </SelectTrigger>
        </FormControl>
        <SelectContent position="popper">
          <SelectItem v-for="p in approvedProspects" :key="p.id" :value="p.id">
            {{ prospectName(t, te, p, true) }}<template v-if="p.email"> · {{ p.email }}</template>
          </SelectItem>
        </SelectContent>
      </Select>
      <p
        v-if="prospects.isSuccess.value && approvedProspects.length === 0"
        class="text-xs text-muted-foreground"
      >
        {{ t('leases.form.noProspects') }}
      </p>
      <FormMessage />
    </FormItem>
  </FormField>

  <div v-else class="grid gap-4" data-testid="lease-form-new-renter">
    <FormField v-slot="{ componentField }" name="new_renter.renter_type">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.type') }}</FormLabel>
        <FormControl>
          <RadioGroup v-bind="componentField" class="flex flex-wrap gap-4">
            <Label
              v-for="value in ['individual', 'company'] as const"
              :key="value"
              class="flex cursor-pointer items-center gap-2 font-normal"
            >
              <RadioGroupItem :value="value" :data-testid="`lease-form-renter-type-${value}`" />
              {{ t(`leases.form.newRenter.types.${value}`) }}
            </Label>
          </RadioGroup>
        </FormControl>
      </FormItem>
    </FormField>

    <FormField
      v-if="renterType === 'company'"
      v-slot="{ componentField }"
      name="new_renter.company_name"
    >
      <FormItem>
        <FormLabel>
          {{ t('leases.form.newRenter.companyName') }}<span class="text-destructive">*</span>
        </FormLabel>
        <FormControl>
          <Input
            autocomplete="organization"
            data-testid="lease-form-renter-company"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <div v-else class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="new_renter.first_name">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.newRenter.firstName') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <Input
              autocomplete="given-name"
              data-testid="lease-form-renter-first-name"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="new_renter.last_name">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.newRenter.lastName') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <Input
              autocomplete="family-name"
              data-testid="lease-form-renter-last-name"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="new_renter.email">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.newRenter.email') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <Input
              type="email"
              autocomplete="email"
              data-testid="lease-form-renter-email"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="new_renter.phone">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.newRenter.phone') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <PhoneInput
              aria-required="true"
              data-testid="lease-form-renter-phone"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </div>
</template>
