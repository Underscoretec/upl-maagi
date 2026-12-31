<script setup lang="ts">
import { computed, ref, watch } from 'vue'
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
import { getRenterDetail, isRenterId, renterKeys } from '@/features/renters/api'
import { getUiSchema, visibleOptions } from '@/features/renters/countryForms'
import { renterEnumLabel } from '@/features/renters/display'
import { isPersonType, RENTER_TYPES } from '@/features/renters/types'
import { leaseKeys, listActiveRenters } from '../../api'
import RenterTaxNumberPrompt from '../../components/RenterTaxNumberPrompt.vue'
import type { ApiRenterOption } from '../../types'
import { Checkbox } from '@/components/ui/checkbox'
import LeaseNewRenterDetails from './LeaseNewRenterDetails.vue'
import LeasePartiesField from './LeasePartiesField.vue'
import LeaseProspectField from './LeaseProspectField.vue'
import LeaseRenterTaxNumber from './LeaseRenterTaxNumber.vue'

/**
 * Who rents: an existing active renter (field `renter_id`), an approved
 * prospect (`prospect_id`), or, when `allowNew`, a renter created with the
 * lease (`new_renter`).
 */
const props = defineProps<{ allowNew: boolean }>()
const modes = computed(() =>
  props.allowNew ? (['existing', 'new', 'prospect'] as const) : (['existing', 'prospect'] as const),
)

const { t, te } = useI18n()
const mode = useFieldValue<'existing' | 'new' | 'prospect'>('renter_mode')
const renterId = useFieldValue<string>('renter_id')
const renterType = useFieldValue<string>('new_renter.renter_type')
const draft = useFieldValue<boolean>('save_draft')
const withholds = useFieldValue<boolean>('withholding')
const setRenterId = useSetFieldValue<string>('renter_id')

const chosen = ref<ApiRenterOption | null>(null)
const changing = ref(false)
const picking = computed(() => changing.value || !renterId.value)

// Opened from a renter's page (?renterId=): read that renter to show who is chosen.
const preset = useQuery({
  queryKey: computed(() => renterKeys.detail(renterId.value ?? '')),
  queryFn: ({ signal }) => getRenterDetail(renterId.value!, signal),
  enabled: computed(() => !chosen.value && isRenterId(renterId.value)),
  retry: false,
})
watch(
  [() => preset.data.value, () => preset.isError.value],
  ([renter, failed]) => {
    if (chosen.value) return
    // Only an active renter can take a lease: otherwise pick from the list.
    if (renter?.status === 'active') chosen.value = renter
    else if (renter || failed) setRenterId('')
  },
  { immediate: true },
)

// The categories the agency's country lists, else the usual ones.
const categorySchema = useQuery({
  queryKey: ['ui-schemas', 'renter_category'],
  queryFn: ({ signal }) => getUiSchema('renter_category', signal),
  enabled: computed(() => mode.value === 'new'),
  staleTime: Infinity,
  retry: false,
})
const categories = computed(() => {
  const listed = visibleOptions(categorySchema.data.value, 'category').map((option) => option.value)
  return listed.length ? listed : RENTER_TYPES
})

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
  setRenterId(id)
  changing.value = false
}

/** The renter's name: the company's, else the person's. */
function renterName(r: ApiRenterOption): string {
  const person = [r.first_name, r.last_name].filter(Boolean).join(' ')
  return r.company_name || r.full_name || person || r.email || r.id
}
const renterLine = (r: ApiRenterOption) =>
  [r.renter_code, r.email, r.phone].filter(Boolean).join(' · ')
</script>

<template>
  <FormField v-slot="{ value, handleChange }" name="save_draft">
    <FormItem class="flex items-start gap-3 rounded-lg border p-3">
      <FormControl>
        <Checkbox
          :model-value="value"
          data-testid="lease-form-draft"
          @update:model-value="handleChange"
        />
      </FormControl>
      <div class="grid gap-0.5">
        <FormLabel>{{ t('leases.form.draft.label') }}</FormLabel>
        <p class="text-sm text-muted-foreground">{{ t('leases.form.draft.hint') }}</p>
      </div>
    </FormItem>
  </FormField>

  <template v-if="!draft">
    <FormField v-slot="{ componentField }" name="renter_mode">
      <FormItem>
        <FormLabel class="sr-only">{{ t('leases.form.renterMode') }}</FormLabel>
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
      <RenterTaxNumberPrompt v-if="withholds && renterId" :key="renterId" :renter-id="renterId" />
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

      <Skeleton v-else-if="!picking" class="h-16" />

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

    <LeaseProspectField v-else-if="mode === 'prospect'" />

    <div v-else class="grid gap-4" data-testid="lease-form-new-renter">
      <FormField v-slot="{ componentField }" name="new_renter.renter_type">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.category') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full sm:w-72" data-testid="lease-form-renter-category">
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="value in categories" :key="value" :value="value">
                {{ renterEnumLabel(t, te, 'types', value) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>

      <FormField
        v-if="!isPersonType(renterType)"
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
              <PhoneInput aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
      <LeaseRenterTaxNumber v-if="renterType !== 'individual'" />
      <LeaseNewRenterDetails />
    </div>

    <FormField v-slot="{ value, handleChange }" name="send_portal_invite">
      <FormItem class="flex items-start gap-3">
        <FormControl>
          <Checkbox :model-value="value" @update:model-value="handleChange" />
        </FormControl>
        <div class="grid gap-0.5">
          <FormLabel>{{ t('leases.form.invite.label') }}</FormLabel>
          <p class="text-sm text-muted-foreground">{{ t('leases.form.invite.hint') }}</p>
        </div>
      </FormItem>
    </FormField>
  </template>

  <LeasePartiesField />
</template>
