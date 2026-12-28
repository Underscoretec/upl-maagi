<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { NOTICE_DAYS, UTILITIES } from '../../direct'

/**
 * Additional terms (optional, folded): renewal and notice, the rent increase
 * at renewal, the late fee, the utilities in the rent, pets and subletting.
 */
defineProps<{ currency: string }>()

const { t } = useI18n()
const open = ref(false)
const petsAllowed = useFieldValue<boolean>('pets_allowed')
</script>

<template>
  <Collapsible v-model:open="open" as-child>
    <Card class="py-4 sm:py-6">
      <CardHeader class="px-4 sm:px-6">
        <CollapsibleTrigger
          class="flex w-full items-center justify-between gap-3 rounded-sm text-left focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
          data-testid="lease-form-additional-terms"
        >
          <div class="grid gap-1">
            <CardTitle>
              <h2 class="text-base font-medium">{{ t('leases.form.sections.additionalTerms') }}</h2>
            </CardTitle>
            <CardDescription>{{ t('leases.form.additionalTermsHint') }}</CardDescription>
          </div>
          <ChevronDown
            class="size-4 shrink-0 text-muted-foreground transition-transform"
            :class="open && 'rotate-180'"
            aria-hidden="true"
          />
        </CollapsibleTrigger>
      </CardHeader>
      <CollapsibleContent>
        <CardContent class="grid gap-5 px-4 pt-4 sm:px-6">
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ value, handleChange }" type="checkbox" name="auto_renewal">
              <FormItem class="flex flex-row items-start gap-3">
                <FormControl>
                  <Checkbox
                    id="lease-auto-renewal"
                    :model-value="value"
                    data-testid="lease-form-auto-renewal"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <div class="grid gap-1">
                  <Label for="lease-auto-renewal">{{ t('leases.form.terms.autoRenewal') }}</Label>
                  <FormDescription>{{ t('leases.form.terms.autoRenewalHint') }}</FormDescription>
                </div>
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="notice_days">
              <FormItem>
                <FormLabel>{{ t('leases.form.terms.notice') }}</FormLabel>
                <Select v-bind="componentField">
                  <FormControl>
                    <SelectTrigger class="w-full" data-testid="lease-form-notice">
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent position="popper">
                    <SelectItem v-for="d in NOTICE_DAYS" :key="d" :value="d">
                      {{ t('leases.form.terms.days', Number(d)) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <FormDescription>{{ t('leases.form.terms.noticeHint') }}</FormDescription>
              </FormItem>
            </FormField>
          </div>

          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ componentField }" name="rent_increase">
              <FormItem>
                <FormLabel>{{ t('leases.form.terms.rentIncrease') }}</FormLabel>
                <InputGroup>
                  <FormControl>
                    <InputGroupInput
                      inputmode="decimal"
                      autocomplete="off"
                      placeholder="0"
                      data-testid="lease-form-rent-increase"
                      v-bind="componentField"
                    />
                  </FormControl>
                  <InputGroupAddon align="inline-end"
                    ><InputGroupText>%</InputGroupText></InputGroupAddon
                  >
                </InputGroup>
                <FormDescription>{{ t('leases.form.terms.rentIncreaseHint') }}</FormDescription>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="late_fee">
              <FormItem>
                <FormLabel>{{ t('leases.form.terms.lateFee') }}</FormLabel>
                <InputGroup>
                  <FormControl>
                    <InputGroupInput
                      inputmode="decimal"
                      autocomplete="off"
                      placeholder="0"
                      data-testid="lease-form-late-fee"
                      v-bind="componentField"
                    />
                  </FormControl>
                  <InputGroupAddon align="inline-end">
                    <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
                  </InputGroupAddon>
                </InputGroup>
                <FormDescription>{{ t('leases.form.terms.lateFeeHint') }}</FormDescription>
                <FormMessage />
              </FormItem>
            </FormField>
          </div>

          <FormField v-slot="{ value, handleChange }" name="utilities">
            <FormItem>
              <FormLabel>{{ t('leases.form.terms.utilities') }}</FormLabel>
              <FormDescription>{{ t('leases.form.terms.utilitiesHint') }}</FormDescription>
              <div class="grid grid-cols-2 gap-2 sm:grid-cols-4" data-testid="lease-form-utilities">
                <div v-for="u in UTILITIES" :key="u" class="flex items-center gap-2">
                  <Checkbox
                    :id="`lease-utility-${u}`"
                    :model-value="(value as string[]).includes(u)"
                    :data-testid="`lease-form-utility-${u}`"
                    @update:model-value="
                      (on) =>
                        handleChange(
                          on
                            ? [...(value as string[]), u]
                            : (value as string[]).filter((x) => x !== u),
                        )
                    "
                  />
                  <Label :for="`lease-utility-${u}`" class="font-normal">
                    {{ t(`leases.form.terms.utilityNames.${u}`) }}
                  </Label>
                </div>
              </div>
            </FormItem>
          </FormField>

          <div class="grid gap-3">
            <FormField v-slot="{ value, handleChange }" type="checkbox" name="pets_allowed">
              <FormItem class="flex flex-row items-center gap-3">
                <FormControl>
                  <Checkbox
                    id="lease-pets"
                    :model-value="value"
                    data-testid="lease-form-pets"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <Label for="lease-pets">{{ t('leases.form.terms.pets') }}</Label>
              </FormItem>
            </FormField>
            <div v-if="petsAllowed" class="grid items-start gap-4 sm:grid-cols-2 sm:pl-7">
              <FormField v-slot="{ componentField }" name="pet_deposit">
                <FormItem>
                  <FormLabel>{{ t('leases.form.terms.petDeposit') }}</FormLabel>
                  <InputGroup>
                    <FormControl>
                      <InputGroupInput
                        inputmode="decimal"
                        autocomplete="off"
                        placeholder="0"
                        data-testid="lease-form-pet-deposit"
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
              <FormField v-slot="{ componentField }" name="pet_fee">
                <FormItem>
                  <FormLabel>{{ t('leases.form.terms.petFee') }}</FormLabel>
                  <InputGroup>
                    <FormControl>
                      <InputGroupInput
                        inputmode="decimal"
                        autocomplete="off"
                        placeholder="0"
                        data-testid="lease-form-pet-fee"
                        v-bind="componentField"
                      />
                    </FormControl>
                    <InputGroupAddon align="inline-end">
                      <InputGroupText>{{ t('leases.form.perMonth', { currency }) }}</InputGroupText>
                    </InputGroupAddon>
                  </InputGroup>
                  <FormMessage />
                </FormItem>
              </FormField>
            </div>
          </div>

          <FormField v-slot="{ value, handleChange }" type="checkbox" name="sublet_allowed">
            <FormItem class="flex flex-row items-center gap-3">
              <FormControl>
                <Checkbox
                  id="lease-sublet"
                  :model-value="value"
                  data-testid="lease-form-sublet"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <Label for="lease-sublet">{{ t('leases.form.terms.sublet') }}</Label>
            </FormItem>
          </FormField>
        </CardContent>
      </CollapsibleContent>
    </Card>
  </Collapsible>
</template>
