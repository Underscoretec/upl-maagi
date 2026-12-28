<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, Plus, Trash2 } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import CurrencyText from '@/components/CurrencyText.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import FormSection from '@/components/FormSection.vue'
import PhoneInput from '@/components/PhoneInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { FALLBACK_CURRENCY, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { todayUtc } from '@/features/engagements/display'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { getProspect, prospectErrorKey, prospectKeys, submitApplication } from '../api'
import { prospectName } from '../display'
import { prospectSavedNotice } from '../notice'
import { adultBefore, applicationSchema, emptyApplication, toApplicationPayload } from '../schema'
import { EMPLOYMENT_STATUSES, REFERENCE_RELATIONSHIPS } from '../types'

/**
 * Leasing → Prospects → one prospect → Application: who the applicant is,
 * where they lived, their work and income, people who know them, and their
 * consent to the credit check. Sent, the prospect becomes an applicant.
 */
const props = defineProps<{ id: string }>()

const { t, te } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const { currency: agencyCurrency, loaded: agencyLoaded } = useAgencyCurrency()
const today = todayUtc()

const prospect = useQuery({
  queryKey: computed(() => prospectKeys.detail(props.id)),
  queryFn: ({ signal }) => getProspect(props.id, signal),
})
const currency = computed(
  () =>
    prospect.data.value?.budget_range?.currency ||
    (agencyLoaded.value ? agencyCurrency.value : '') ||
    FALLBACK_CURRENCY,
)
const name = computed(() =>
  prospect.data.value ? prospectName(t, te, prospect.data.value, true) : '',
)

const { handleSubmit, meta, isSubmitting } = useForm({
  validationSchema: computed(() => toTypedSchema(applicationSchema(currency.value, today))),
  initialValues: emptyApplication(),
})
const { fields, push, remove } = useFieldArray<{
  name: string
  relationship: string
  phone: string
  years_known: string
}>('references')

const errorKey = ref<string | null>(null)
const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))

const loadErrorKey = computed(() => {
  if (!prospect.isError.value || prospect.data.value) return null
  const err = prospect.error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400))
    return 'prospects.errors.notFound'
  return 'prospects.errors.loadOne'
})
/** Already sent: nothing to fill in here. */
const alreadySent = computed(() => !!prospect.data.value?.application_submitted_at)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    const updated = await submitApplication(props.id, toApplicationPayload(v, currency.value))
    guard.release()
    queryClient.setQueryData(prospectKeys.detail(props.id), updated)
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: prospectKeys.detail(props.id) }),
      queryClient.invalidateQueries({ queryKey: prospectKeys.lists() }),
      queryClient.invalidateQueries({ queryKey: prospectKeys.stats() }),
    ])
    prospectSavedNotice.value = { id: props.id, action: 'applied' }
    await router.push({ name: 'agency.prospects.view', params: { id: props.id } })
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
})
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.prospects.view', params: { id } }">
        <ArrowLeft />
        {{ name || t('agency.nav.pages.prospects') }}
      </RouterLink>
    </Button>

    <header class="grid gap-1">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('prospects.application.title') }}</h1>
      <p class="text-sm text-muted-foreground">
        {{ t('prospects.application.description', { name }) }}
      </p>
    </header>

    <Alert v-if="loadErrorKey" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button variant="outline" size="sm" @click="prospect.refetch()">{{
          t('common.retry')
        }}</Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="prospect.isPending.value" class="grid gap-5" aria-busy="true">
      <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
    </div>

    <Alert v-else-if="alreadySent" role="status" data-testid="application-already-sent">
      <AlertDescription>{{ t('prospects.application.alreadySent') }}</AlertDescription>
    </Alert>

    <template v-else>
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="application-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form class="grid gap-5" novalidate data-testid="application-form" @submit="submit">
        <FormSection :title="t('prospects.application.sections.identity')">
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ componentField }" name="date_of_birth">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.dateOfBirth')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl>
                  <DatePicker
                    :max="adultBefore(today)"
                    data-testid="application-dob"
                    v-bind="componentField"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="number_of_children">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.children') }}</FormLabel>
                <FormControl>
                  <Input inputmode="numeric" autocomplete="off" v-bind="componentField" />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </div>
        </FormSection>

        <FormSection :title="t('prospects.application.sections.address')">
          <FormField v-slot="{ componentField }" name="street">
            <FormItem>
              <FormLabel>
                {{ t('prospects.application.fields.street')
                }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ componentField }" name="city">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.city')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="country">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.country')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </div>
        </FormSection>

        <FormSection :title="t('prospects.application.sections.emergency')">
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ componentField }" name="emergency_name">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.contactName')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="emergency_phone">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.contactPhone')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><PhoneInput v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </div>
        </FormSection>

        <FormSection :title="t('prospects.application.sections.work')">
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <FormField v-slot="{ componentField }" name="employment_status">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.employment')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <Select v-bind="componentField">
                  <FormControl>
                    <SelectTrigger class="w-full" data-testid="application-employment">
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem v-for="v in EMPLOYMENT_STATUSES" :key="v" :value="v">
                      {{ t(`prospects.application.employmentStatuses.${v}`) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="monthly_income">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.income') }}</FormLabel>
                <InputGroup>
                  <FormControl>
                    <InputGroupInput
                      inputmode="decimal"
                      autocomplete="off"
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
            <FormField v-slot="{ componentField }" name="employer_name">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.employerName') }}</FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="job_title">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.jobTitle') }}</FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="employer_contact_name">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.employerContact')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="employer_contact_phone">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.employerPhone')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><PhoneInput v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="years_employed">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.yearsEmployed') }}</FormLabel>
                <FormControl>
                  <Input inputmode="numeric" autocomplete="off" v-bind="componentField" />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ value, handleChange }" type="checkbox" name="income_verified">
              <FormItem class="flex flex-row items-center gap-3 sm:pt-7">
                <FormControl>
                  <Checkbox :model-value="value" @update:model-value="handleChange" />
                </FormControl>
                <FormLabel class="font-normal">{{
                  t('prospects.application.fields.incomeVerified')
                }}</FormLabel>
              </FormItem>
            </FormField>
          </div>
        </FormSection>

        <FormSection
          :title="t('prospects.application.sections.references')"
          :description="t('prospects.application.referencesHint')"
        >
          <div
            v-for="(field, index) in fields"
            :key="field.key"
            class="grid items-start gap-3 rounded-lg border p-3 sm:grid-cols-2"
            data-testid="application-reference"
          >
            <FormField v-slot="{ componentField }" :name="`references[${index}].name`">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.referenceName')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" :name="`references[${index}].relationship`">
              <FormItem>
                <FormLabel>{{ t('prospects.application.fields.relationship') }}</FormLabel>
                <Select v-bind="componentField">
                  <FormControl>
                    <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem v-for="v in REFERENCE_RELATIONSHIPS" :key="v" :value="v">
                      {{ t(`prospects.application.relationships.${v}`) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" :name="`references[${index}].phone`">
              <FormItem>
                <FormLabel>
                  {{ t('prospects.application.fields.contactPhone')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormControl><PhoneInput v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <div class="flex items-end gap-2">
              <FormField v-slot="{ componentField }" :name="`references[${index}].years_known`">
                <FormItem class="flex-1">
                  <FormLabel>{{ t('prospects.application.fields.yearsKnown') }}</FormLabel>
                  <FormControl>
                    <Input inputmode="numeric" autocomplete="off" v-bind="componentField" />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              </FormField>
              <Button
                type="button"
                variant="outline"
                size="icon"
                :disabled="fields.length === 1"
                :aria-label="t('prospects.application.removeReference')"
                @click="remove(index)"
              >
                <Trash2 />
              </Button>
            </div>
          </div>
          <FormField name="references"
            ><FormItem><FormMessage /></FormItem
          ></FormField>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="w-fit rounded-full"
            :disabled="fields.length >= 5"
            data-testid="application-add-reference"
            @click="push({ name: '', relationship: 'former_landlord', phone: '', years_known: '' })"
          >
            <Plus />{{ t('prospects.application.addReference') }}
          </Button>
        </FormSection>

        <FormSection :title="t('prospects.application.sections.consent')">
          <FormField v-slot="{ value, handleChange }" type="checkbox" name="consent_credit_check">
            <FormItem class="flex flex-row items-start gap-3">
              <FormControl>
                <Checkbox
                  :model-value="value"
                  data-testid="application-consent"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <div class="grid gap-1">
                <FormLabel class="font-normal">
                  {{ t('prospects.application.fields.consent')
                  }}<span class="text-destructive">*</span>
                </FormLabel>
                <FormDescription>{{ t('prospects.application.consentHint') }}</FormDescription>
                <FormMessage />
              </div>
            </FormItem>
          </FormField>
        </FormSection>

        <div class="flex flex-wrap items-center justify-end gap-2">
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="{ name: 'agency.prospects.view', params: { id } }">{{
              t('common.cancel')
            }}</RouterLink>
          </Button>
          <Button
            type="submit"
            class="rounded-full"
            :disabled="isSubmitting"
            data-testid="application-submit"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('prospects.application.submit') }}
          </Button>
        </div>
      </form>
    </template>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
