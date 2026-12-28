<script setup lang="ts">
import { computed, watch } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { useFieldArray, useFormValues, useSetFieldValue, useSubmitCount } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { formatMajor } from '../display'
import { commissionTypesFor, parseNumber, type EngagementFormInput } from '../schema'
import { TIER_MODES, type CommissionType } from '../types'

/**
 * The agency's commission, inside the parent's useForm (engagementFormSchema):
 * a percentage, a fixed amount per period, or bands of the monthly rent (sale
 * price). Amounts are in major units of the agency's currency.
 */
const props = defineProps<{
  currency: string
  /** Editing: the saved type, kept as an option (tax engagements with a percentage). */
  savedType?: CommissionType
  disabled?: boolean
}>()

const { t, locale } = useI18n()
const values = useFormValues<EngagementFormInput>()
const setType = useSetFieldValue<CommissionType>('commission_type')
const submitCount = useSubmitCount()
const live = computed(() => submitCount.value > 0)

const service = computed(() => values.value.engagement_type ?? 'rental')
const types = computed(() => commissionTypesFor(service.value, props.savedType))

// A service that doesn't offer the chosen type switches to its first one (tax → fixed).
watch(types, (allowed) => {
  const current = values.value.commission_type
  if (current && !allowed.includes(current) && allowed[0]) setType(allowed[0])
})

const { fields: tiers, insert, remove } = useFieldArray<{ up_to: string; rate: string }>('tiers')

/** "Up to 500,000 F CFA", "Above 500,000 F CFA": what each band covers, from the limits typed. */
function bandLabel(index: number): string {
  const rows = values.value.tiers ?? []
  const last = index === rows.length - 1
  const money = (text: string | undefined) => {
    const n = parseNumber(text ?? '')
    return Number.isFinite(n) ? formatMajor(n, props.currency, locale.value) : '…'
  }
  if (last) {
    return index === 0
      ? t('engagements.commission.band.all')
      : t('engagements.commission.band.above', { limit: money(rows[index - 1]?.up_to) })
  }
  return t('engagements.commission.band.upTo', { limit: money(rows[index]?.up_to) })
}

/** A new band goes before the open-ended last one. */
function addTier() {
  insert(Math.max(0, tiers.value.length - 1), { up_to: '', rate: '' })
}
</script>

<template>
  <div class="grid gap-5" data-testid="engagement-commission">
    <FormField v-slot="{ componentField }" name="commission_type">
      <FormItem>
        <FormLabel>{{ t('engagements.commission.type') }}</FormLabel>
        <FormControl>
          <RadioGroup
            v-bind="componentField"
            class="grid gap-2 sm:grid-cols-3"
            :disabled="disabled"
            data-testid="commission-type"
          >
            <Label
              v-for="type in types"
              :key="type"
              class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
            >
              <RadioGroupItem
                :value="type"
                class="mt-0.5"
                :data-testid="`commission-type-${type}`"
              />
              <span class="text-sm font-medium">
                {{ t(`engagements.commission.types.${service}.${type}`) }}
              </span>
            </Label>
          </RadioGroup>
        </FormControl>
        <FormDescription v-if="service === 'tax'">
          {{ t('engagements.commission.taxHint') }}
        </FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField
      v-if="values.commission_type === 'percent'"
      v-slot="{ componentField }"
      name="commission_rate"
      :validate-on-model-update="live"
    >
      <FormItem class="sm:max-w-60">
        <FormLabel>
          {{ t(`engagements.commission.rateLabel.${service}`)
          }}<span class="text-destructive">*</span>
        </FormLabel>
        <InputGroup>
          <FormControl>
            <InputGroupInput
              inputmode="decimal"
              autocomplete="off"
              aria-required="true"
              :disabled="disabled"
              data-testid="commission-rate"
              v-bind="componentField"
            />
          </FormControl>
          <InputGroupAddon align="inline-end"><InputGroupText>%</InputGroupText></InputGroupAddon>
        </InputGroup>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField
      v-else-if="values.commission_type === 'fixed'"
      v-slot="{ componentField }"
      name="commission_amount"
      :validate-on-model-update="live"
    >
      <FormItem class="sm:max-w-72">
        <FormLabel>
          {{ t(`engagements.commission.amountLabel.${service}`)
          }}<span class="text-destructive">*</span>
        </FormLabel>
        <InputGroup>
          <FormControl>
            <InputGroupInput
              inputmode="decimal"
              autocomplete="off"
              aria-required="true"
              :disabled="disabled"
              data-testid="commission-amount"
              v-bind="componentField"
            />
          </FormControl>
          <InputGroupAddon align="inline-end">
            <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
          </InputGroupAddon>
        </InputGroup>
        <FormDescription>{{ t('engagements.commission.amountHint') }}</FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <fieldset v-else class="grid gap-3" :disabled="disabled" data-testid="commission-tiers">
      <legend class="mb-2 text-sm font-medium">{{ t('engagements.commission.tiers') }}</legend>
      <div
        v-for="(tier, index) in tiers"
        :key="tier.key"
        class="grid items-start gap-2 rounded-lg border p-3 sm:grid-cols-[minmax(0,1fr)_8rem_auto]"
        data-testid="commission-tier"
      >
        <FormField
          v-if="index < tiers.length - 1"
          v-slot="{ componentField }"
          :name="`tiers[${index}].up_to`"
          :validate-on-model-update="live"
        >
          <FormItem>
            <FormLabel>{{ t(`engagements.commission.upTo.${service}`) }}</FormLabel>
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  :data-testid="`tier-limit-${index}`"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end">
                <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
              </InputGroupAddon>
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>
        <div v-else class="grid gap-2">
          <span class="text-sm font-medium">{{ t(`engagements.commission.base.${service}`) }}</span>
          <p class="flex h-8 items-center text-sm text-muted-foreground">{{ bandLabel(index) }}</p>
        </div>

        <FormField
          v-slot="{ componentField }"
          :name="`tiers[${index}].rate`"
          :validate-on-model-update="live"
        >
          <FormItem>
            <FormLabel>{{ t('engagements.commission.rate') }}</FormLabel>
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  :aria-label="t('engagements.commission.rateFor', { band: bandLabel(index) })"
                  :data-testid="`tier-rate-${index}`"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end"
                ><InputGroupText>%</InputGroupText></InputGroupAddon
              >
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="mt-6 text-muted-foreground"
          :disabled="tiers.length <= 1"
          :aria-label="t('engagements.commission.removeTier', { band: bandLabel(index) })"
          :data-testid="`tier-remove-${index}`"
          @click="remove(index)"
        >
          <Trash2 />
        </Button>
      </div>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="w-fit rounded-full"
        data-testid="tier-add"
        @click="addTier"
      >
        <Plus />
        {{ t('engagements.commission.addTier') }}
      </Button>

      <FormField v-slot="{ componentField }" name="tier_mode">
        <FormItem class="mt-2">
          <FormLabel>{{ t('engagements.commission.mode') }}</FormLabel>
          <FormControl>
            <RadioGroup v-bind="componentField" class="grid gap-2 sm:grid-cols-2">
              <Label
                v-for="mode in TIER_MODES"
                :key="mode"
                class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
              >
                <RadioGroupItem :value="mode" class="mt-0.5" :data-testid="`tier-mode-${mode}`" />
                <span class="grid gap-0.5">
                  <span class="text-sm font-medium">{{
                    t(`engagements.commission.modes.${mode}.title`)
                  }}</span>
                  <span class="text-xs text-muted-foreground">
                    {{ t(`engagements.commission.modes.${mode}.help`) }}
                  </span>
                </span>
              </Label>
            </RadioGroup>
          </FormControl>
        </FormItem>
      </FormField>
    </fieldset>
  </div>
</template>
