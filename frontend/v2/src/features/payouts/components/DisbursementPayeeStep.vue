<script setup lang="ts">
import { type Component } from 'vue'
import {
  Inbox,
  Landmark,
  LoaderCircle,
  Search,
  UserRound,
  UserRoundCheck,
  UsersRound,
} from '@lucide/vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { formatMoney } from '@/lib/format'
import { isNamedPayee } from '../schemas'
import { PAYEE_TYPES, type MoneyAmount, type PayeeType } from '../types'

/**
 * Step 1, who is paid: the payee type, then a payee picked from the list
 * (owners with what they have available, vendors with approved bills to pay,
 * renters by search) or, for the tax authority and "other", a name.
 */
export interface PayeeOption {
  id: string
  name: string
  sub: string
  amount: MoneyAmount | null
  amountLabel: string
  /** Cannot be paid now (owes the agency, no approved bill). */
  disabled: boolean
  /** A vendor with nothing approved: offer to record a bill. */
  recordBill?: boolean
}

defineProps<{
  payeeType: PayeeType
  options: PayeeOption[]
  loading: boolean
  error: boolean
}>()
const search = defineModel<string>('search', { required: true })
const emit = defineEmits<{
  changeType: [type: PayeeType]
  select: [option: PayeeOption]
  recordBill: []
}>()

const { t, locale } = useI18n()
const payeeId = useFieldValue<string>('payee_id')

const ICONS: Record<PayeeType, Component> = {
  owner: UserRoundCheck,
  vendor: UsersRound,
  renter: UserRound,
  tax_authority: Landmark,
  other: Inbox,
}

function onChoose(id: unknown, options: PayeeOption[]) {
  const option = options.find((o) => o.id === id)
  if (option) emit('select', option)
}
</script>

<template>
  <div class="grid gap-4" data-testid="disbursement-payee-step">
    <ToggleGroup
      type="single"
      :model-value="payeeType"
      class="w-full flex-wrap rounded-full bg-muted p-1"
      :aria-label="t('payouts.new.payTo')"
      @update:model-value="(v) => v && emit('changeType', v as PayeeType)"
    >
      <ToggleGroupItem
        v-for="type in PAYEE_TYPES"
        :key="type"
        :value="type"
        class="h-8 flex-1 rounded-full! px-3 text-[0.8125rem] font-normal text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm"
        :data-testid="`payee-type-${type}`"
      >
        <component :is="ICONS[type]" aria-hidden="true" />
        {{ t(`payouts.payeeTypes.${type}`) }}
      </ToggleGroupItem>
    </ToggleGroup>
    <p class="-mt-2 text-xs text-muted-foreground" data-testid="payee-type-hint">
      {{ t(`payouts.new.hint.${payeeType}`) }}
    </p>

    <!-- Tax authority / other: a name, no record to pick. -->
    <FormField v-if="isNamedPayee(payeeType)" v-slot="{ componentField }" name="payee_name">
      <FormItem>
        <FormLabel
          >{{ t(`payouts.new.nameLabel.${payeeType}`)
          }}<span class="text-destructive">*</span></FormLabel
        >
        <FormControl>
          <Input
            maxlength="200"
            autocomplete="off"
            :placeholder="t('payouts.new.namePlaceholder')"
            aria-required="true"
            data-testid="payee-free-name"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <template v-else>
      <InputGroup class="h-10 rounded-sm">
        <InputGroupAddon>
          <LoaderCircle v-if="loading" class="animate-spin" aria-hidden="true" />
          <Search v-else aria-hidden="true" />
        </InputGroupAddon>
        <InputGroupInput
          v-model="search"
          type="search"
          :aria-label="t('payouts.new.searchLabel')"
          :placeholder="t('payouts.new.searchPlaceholder')"
          data-testid="payee-search"
        />
      </InputGroup>

      <FormField name="payee_id">
        <FormItem>
          <FormLabel class="sr-only">{{ t('payouts.new.payTo') }}</FormLabel>
          <p v-if="error" class="py-6 text-center text-sm text-destructive" role="alert">
            {{ t('payouts.new.loadFailed') }}
          </p>
          <p
            v-else-if="loading && options.length === 0"
            class="py-6 text-center text-sm text-muted-foreground"
          >
            {{ t('payouts.new.loading') }}
          </p>
          <p
            v-else-if="options.length === 0"
            class="py-6 text-center text-sm text-muted-foreground"
            data-testid="payee-empty"
          >
            {{ search ? t('payouts.new.noResults') : t(`payouts.new.empty.${payeeType}`) }}
          </p>
          <FormControl v-else>
            <RadioGroup
              :model-value="payeeId ?? ''"
              class="max-h-80 gap-0 divide-y overflow-y-auto rounded-xl border"
              data-testid="payee-options"
              @update:model-value="onChoose($event, options)"
            >
              <div
                v-for="option in options"
                :key="option.id"
                class="flex items-center gap-3 px-4 py-2.5 transition-colors"
                :class="[payeeId === option.id && 'bg-primary/5', option.disabled && 'opacity-60']"
              >
                <RadioGroupItem
                  :id="`payee-${option.id}`"
                  :value="option.id"
                  :disabled="option.disabled"
                  :data-testid="`payee-option-${option.id}`"
                />
                <Label
                  :for="`payee-${option.id}`"
                  class="grid min-w-0 flex-1 cursor-pointer gap-0.5 font-normal"
                >
                  <span class="truncate text-sm">{{ option.name }}</span>
                  <span v-if="option.sub" class="text-xs text-muted-foreground">{{
                    option.sub
                  }}</span>
                </Label>
                <span v-if="option.amount" class="grid justify-items-end text-sm tabular-nums">
                  <span :class="option.disabled && 'text-destructive'">{{
                    formatMoney(option.amount, locale)
                  }}</span>
                  <span class="text-xs text-muted-foreground">{{ option.amountLabel }}</span>
                </span>
                <Button
                  v-else-if="option.recordBill"
                  variant="link"
                  size="xs"
                  class="h-auto p-0"
                  as-child
                >
                  <RouterLink
                    :to="{ name: 'agency.expenses.new' }"
                    :data-testid="`payee-record-bill-${option.id}`"
                    @click="emit('recordBill')"
                  >
                    {{ t('payouts.new.recordBill') }}
                  </RouterLink>
                </Button>
              </div>
            </RadioGroup>
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </template>
  </div>
</template>
