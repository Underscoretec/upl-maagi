<script setup lang="ts">
import { computed, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useAuthStore } from '@/features/auth/store'
import { listOwnerDirectory, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { EXPENSE_CATEGORIES } from '@/features/owners/types'
import { listProperties, propertyKeys } from '@/features/properties/api'
import { AUTO } from '../schemas'
import {
  AGENCY_PURPOSES,
  FINANCE_BEARER_TYPES,
  FUNDING_SOURCES,
  OWNER_SHARE_PURPOSES,
  isOwnerShare,
} from '../types'

/**
 * The fields of the new-expense form (POST /expenses). The page owns the form;
 * this renders it in four blocks: who bears it, what it is, the money, and the
 * optional accounting details. What does not apply to the chosen bearer is hidden
 * and reset (an agency expense has no owner, no property and no funding source).
 */
const { t } = useI18n()
const auth = useAuthStore()
// The pickers read /owners and /properties: without those permissions the
// requests would only fail, so they are not sent and the field says why.
const canPickOwner = computed(() => auth.can('owners:read'))
const canPickProperty = computed(() => auth.can('properties:read'))

const bearer = useFieldValue<string>('bearer_type')
const ownerId = useFieldValue<string>('owner_id')
const share = computed(() => isOwnerShare(bearer.value ?? 'owner'))
const setOwner = useSetFieldValue<string>('owner_id')
const setProperty = useSetFieldValue<string>('property_id')
const setPurpose = useSetFieldValue<string>('purpose')
const setFunding = useSetFieldValue<string>('funded_by')

const owners = useQuery({
  queryKey: ownerKeys.directory(),
  queryFn: ({ signal }) => listOwnerDirectory(signal),
  staleTime: 5 * 60_000,
  enabled: canPickOwner,
})
const ownerOptions = computed(() =>
  (owners.data.value?.items ?? [])
    .map((o) => ({ value: o.id, label: ownerDisplayName(o) }))
    .sort((a, b) => a.label.localeCompare(b.label)),
)

// The owner's properties, asked from the server once an owner is chosen.
const properties = useQuery({
  queryKey: computed(() => propertyKeys.list({ page: 1, ownerId: ownerId.value })),
  queryFn: ({ signal }) => listProperties({ page: 1, ownerId: ownerId.value }, signal),
  enabled: computed(() => canPickProperty.value && share.value && !!ownerId.value),
})
const propertyOptions = computed(() =>
  (properties.data.value?.items ?? []).map((p) => ({ value: p.id, label: p.title })),
)

const purposes = computed(() => (share.value ? OWNER_SHARE_PURPOSES : AGENCY_PURPOSES))

// A change of bearer or owner makes the dependent choices meaningless: reset them.
watch(bearer, () => {
  setPurpose(AUTO)
  setFunding(AUTO)
  setProperty('')
  if (!share.value) setOwner('')
})
watch(ownerId, () => setProperty(''))
</script>

<template>
  <div class="grid gap-5">
    <FormSection
      :title="t('finance.create.sections.bearer')"
      :description="t('finance.create.sections.bearerHint')"
    >
      <div class="grid items-start gap-4 sm:grid-cols-2">
        <FormField v-slot="{ componentField }" name="bearer_type">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.bearerType') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-bearer-type">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="b in FINANCE_BEARER_TYPES" :key="b" :value="b">
                  {{ t(`owners.expenses.bearers.${b}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-if="share" v-slot="{ componentField }" name="owner_id">
          <FormItem>
            <FormLabel
              >{{ t('finance.create.fields.owner')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-owner">
                  <SelectValue
                    :placeholder="
                      owners.isPending.value
                        ? t('finance.create.loading')
                        : t('finance.create.fields.ownerPlaceholder')
                    "
                  />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="o in ownerOptions" :key="o.value" :value="o.value">
                  {{ o.label }}
                </SelectItem>
              </SelectContent>
            </Select>
            <p
              v-if="!canPickOwner || owners.isError.value"
              class="text-sm text-destructive"
              role="alert"
              data-testid="expense-owner-error"
            >
              {{
                t(canPickOwner ? 'finance.create.ownersError' : 'finance.create.ownersForbidden')
              }}
            </p>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="share && ownerId && canPickProperty"
          v-slot="{ componentField }"
          name="property_id"
        >
          <FormItem class="sm:col-span-2">
            <FormLabel>{{ t('finance.create.fields.property') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-property">
                  <SelectValue :placeholder="t('finance.create.fields.propertyPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="p in propertyOptions" :key="p.value" :value="p.value">
                  {{ p.label }}
                </SelectItem>
              </SelectContent>
            </Select>
            <p
              v-if="properties.isSuccess.value && propertyOptions.length === 0"
              class="text-xs text-muted-foreground"
            >
              {{ t('finance.create.noProperties') }}
            </p>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </FormSection>

    <FormSection :title="t('finance.create.sections.expense')">
      <div class="grid items-start gap-4 sm:grid-cols-2">
        <FormField v-slot="{ componentField }" name="category">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.category') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-category">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="c in EXPENSE_CATEGORIES" :key="c" :value="c">
                  {{ t(`owners.expenses.categories.${c}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="subcategory">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.subcategory') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="100" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="description">
          <FormItem class="sm:col-span-2">
            <FormLabel
              >{{ t('finance.create.fields.description')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Textarea rows="3" maxlength="2000" aria-required="true" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="reference">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.reference') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="100" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </FormSection>

    <FormSection :title="t('finance.create.sections.money')">
      <div class="grid items-start gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <FormField v-slot="{ componentField }" name="amount">
          <FormItem>
            <FormLabel
              >{{ t('finance.create.fields.amount')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Input
                inputmode="decimal"
                autocomplete="off"
                aria-required="true"
                v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="tax_amount">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.tax') }}</FormLabel>
            <FormControl
              ><Input inputmode="decimal" autocomplete="off" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="currency">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.currency') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="3" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="incurred_date">
          <FormItem>
            <FormLabel
              >{{ t('finance.create.fields.incurredDate')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl><Input type="date" v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="due_date">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.dueDate') }}</FormLabel>
            <FormControl><Input type="date" v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </FormSection>

    <FormSection
      :title="t('finance.create.sections.accounting')"
      :description="t('finance.create.sections.accountingHint')"
    >
      <div class="grid items-start gap-4 sm:grid-cols-2">
        <FormField v-slot="{ componentField }" name="purpose">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.purpose') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-purpose">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem :value="AUTO">{{ t('finance.create.automatic') }}</SelectItem>
                <SelectItem v-for="p in purposes" :key="p" :value="p">
                  {{ t(`owners.expenses.purposes.${p}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-if="share" v-slot="{ componentField }" name="funded_by">
          <FormItem>
            <FormLabel>{{ t('finance.create.fields.fundedBy') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-funded-by">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem :value="AUTO">{{ t('finance.create.automatic') }}</SelectItem>
                <SelectItem v-for="f in FUNDING_SOURCES" :key="f" :value="f">
                  {{ t(`owners.expenses.funding.${f}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </FormSection>
  </div>
</template>
