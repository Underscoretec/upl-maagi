<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { ArrowLeft, Building2, Check, ChevronRight, CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { listPropertyUnits } from '@/features/properties/api'
import { renterDisplayName } from '@/features/renters/display'
import type { ApiRenterListItem } from '@/features/renters/types'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { maintenanceKeys } from '../api'
import RequestPhotos from '../components/RequestPhotos.vue'
import RequestRenterField from '../components/RequestRenterField.vue'
import { categoryLabel } from '../display'
import {
  CREATE_CATEGORIES,
  createErrorKey,
  createRequest,
  createSchema,
  listRenterLeases,
  toCreatePayload,
  uploadPhotos,
  type CreateValues,
} from '../requests/create'
import { REQUEST_PRIORITIES } from '../requests/types'

/** Operations → Maintenance requests → Create Request, on behalf of a renter. */
const { t, locale } = useI18n()
const router = useRouter()
const toast = useToast()
const queryClient = useQueryClient()

const form = useForm<CreateValues>({
  initialValues: {
    renter_id: '',
    lease_id: '',
    unit_id: '',
    title: '',
    description: '',
    location: '',
    category: '',
    priority: '',
    preferred_date: '',
    emergency_contact: '',
    warranty: false,
  },
  validationSchema: toTypedSchema(createSchema),
})

const renter = ref<ApiRenterListItem | null>(null)
const photos = ref<File[]>([])

const leases = useQuery({
  queryKey: computed(() => ['maintenance', 'renter-leases', renter.value?.id ?? '']),
  queryFn: ({ signal }) => listRenterLeases(renter.value!.id, signal),
  enabled: computed(() => !!renter.value),
})
const lease = computed(() => leases.data.value?.find((item) => item.id === form.values.lease_id))

/** A lease carries its unit; another one of the property can be picked. */
function chooseLease(id: string) {
  form.setFieldValue('lease_id', id)
  form.setFieldValue('unit_id', leases.data.value?.find((l) => l.id === id)?.unit_id ?? '')
}
function chooseRenter(next: ApiRenterListItem | null) {
  renter.value = next
  form.setFieldValue('renter_id', next?.id ?? '')
  form.setFieldValue('lease_id', '', false)
  form.setFieldValue('unit_id', '')
}
watch(
  () => leases.data.value,
  (items) => {
    if (items?.length === 1 && !form.values.lease_id) chooseLease(items[0]!.id)
  },
)

const units = useQuery({
  queryKey: computed(() => ['maintenance', 'units', lease.value?.property_id ?? '']),
  queryFn: ({ signal }) => listPropertyUnits(lease.value!.property_id, signal),
  enabled: computed(() => !!lease.value),
})
const unitOptions = computed(() =>
  [...(units.data.value ?? [])].sort((a, b) =>
    a.unit_number.localeCompare(b.unit_number, undefined, { numeric: true }),
  ),
)

const mutation = useMutation({
  mutationFn: async (values: CreateValues) => {
    const who = renter.value!
    const id = await createRequest(
      toCreatePayload(values, {
        propertyId: lease.value!.property_id,
        renter: { name: renterDisplayName(who), email: who.email ?? '', phone: who.phone ?? '' },
      }),
    )
    // The request exists: a failed upload must not read as a failed creation.
    const photosSaved = photos.value.length
      ? await uploadPhotos(id, photos.value).then(
          () => true,
          () => false,
        )
      : true
    return { id, photosSaved }
  },
  onSuccess: async ({ id, photosSaved }) => {
    void queryClient.invalidateQueries({ queryKey: maintenanceKeys.all })
    if (photosSaved) toast.success(t('maintenance.requests.create.done'))
    else toast.warning(t('maintenance.requests.create.photosFailed'))
    guard.release()
    await router.replace({ name: 'agency.maintenanceRequests.view', params: { id } })
  },
})
const errorKey = computed(() => (mutation.error.value ? createErrorKey(mutation.error.value) : ''))
const busy = computed(() => mutation.isPending.value || mutation.isSuccess.value)

const submit = form.handleSubmit((values) => {
  if (!busy.value && lease.value) mutation.mutate(values)
})

const dirty = computed(() => form.meta.value.dirty || photos.value.length > 0)
const guard = useLeaveGuard(dirty)

const list = { name: 'agency.maintenanceRequests' }
const today = new Date().toLocaleDateString('en-CA')
</script>

<template>
  <div class="mx-auto grid w-full min-w-0 max-w-screen-2xl gap-4 py-2" data-testid="create-page">
    <div>
      <Button variant="ghost" size="sm" as-child>
        <RouterLink :to="list" data-testid="create-back">
          <ArrowLeft aria-hidden="true" />{{ t('maintenance.requests.create.back') }}
        </RouterLink>
      </Button>
      <h1 class="sr-only">{{ t('maintenance.requests.create.title') }}</h1>
    </div>

    <form class="@container grid gap-4" novalidate data-testid="create-form" @submit="submit">
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="create-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <div class="grid items-start gap-4 @3xl:grid-cols-2">
        <div class="grid min-w-0 gap-4">
          <FormSection
            :title="t('maintenance.requests.create.renterSection')"
            :description="t('maintenance.requests.create.renterHelp')"
          >
            <FormField name="renter_id">
              <FormItem>
                <FormControl>
                  <RequestRenterField :model-value="renter" @update:model-value="chooseRenter" />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </FormSection>

          <FormSection
            :title="t('maintenance.requests.create.leaseSection')"
            :description="t('maintenance.requests.create.leaseHelp')"
          >
            <FormField name="lease_id">
              <FormItem>
                <p v-if="!renter" class="text-table text-muted-foreground">
                  {{ t('maintenance.requests.create.chooseRenterFirst') }}
                </p>
                <Alert v-else-if="leases.isError.value" variant="destructive" role="alert">
                  <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
                    {{ t('maintenance.requests.create.leasesError') }}
                    <Button type="button" variant="outline" size="sm" @click="leases.refetch()">
                      {{ t('common.retry') }}
                    </Button>
                  </AlertDescription>
                </Alert>
                <Skeleton v-else-if="leases.isPending.value" class="h-16 rounded-lg" />
                <p
                  v-else-if="!leases.data.value?.length"
                  class="text-table"
                  data-testid="create-no-lease"
                >
                  {{ t('maintenance.requests.create.noLeases') }}
                </p>
                <ul v-else class="grid gap-2">
                  <li v-for="item in leases.data.value" :key="item.id">
                    <Button
                      type="button"
                      variant="outline"
                      class="h-auto w-full justify-start gap-3 rounded-lg p-3 text-left font-normal whitespace-normal"
                      :class="item.id === form.values.lease_id && 'border-primary bg-primary/5'"
                      :aria-pressed="item.id === form.values.lease_id"
                      data-testid="create-lease"
                      @click="chooseLease(item.id)"
                    >
                      <Building2 class="size-5 text-primary" aria-hidden="true" />
                      <span class="grid min-w-0 flex-1 gap-0.5 wrap-anywhere">
                        <span class="flex flex-wrap items-center gap-2 font-medium">
                          {{ item.property_name }}
                          <Badge v-if="item.property_code" variant="muted">
                            {{ item.property_code }}
                          </Badge>
                        </span>
                        <span class="text-xs text-muted-foreground">
                          <template v-if="item.unit_number">
                            {{ t('maintenance.requests.unit', { unit: item.unit_number }) }}
                            |
                          </template>
                          {{ item.lease_number }} -
                          {{ formatMoney(item.monthly_rent, locale) }}
                        </span>
                      </span>
                      <Check
                        v-if="item.id === form.values.lease_id"
                        class="text-primary"
                        aria-hidden="true"
                      />
                    </Button>
                  </li>
                </ul>
                <FormMessage />
              </FormItem>
            </FormField>

            <FormField
              v-if="lease && unitOptions.length"
              v-slot="{ value, handleChange }"
              name="unit_id"
            >
              <FormItem>
                <FormLabel>{{ t('maintenance.requests.create.unit') }}</FormLabel>
                <FormControl>
                  <NativeSelect
                    class="w-full"
                    :model-value="value"
                    data-testid="create-unit"
                    @update:model-value="handleChange"
                  >
                    <NativeSelectOption value="">
                      {{ t('maintenance.requests.create.noUnit') }}
                    </NativeSelectOption>
                    <NativeSelectOption v-for="unit in unitOptions" :key="unit.id" :value="unit.id">
                      {{ unit.unit_number }}
                    </NativeSelectOption>
                  </NativeSelect>
                </FormControl>
                <p class="text-xs text-muted-foreground">
                  {{ t('maintenance.requests.create.unitHelp') }}
                </p>
              </FormItem>
            </FormField>
          </FormSection>

          <FormSection
            :title="t('maintenance.requests.create.photos')"
            :description="t('maintenance.requests.create.photosHelp')"
          >
            <RequestPhotos v-model="photos" :disabled="busy" />
          </FormSection>
        </div>

        <div class="grid min-w-0 gap-4">
          <FormSection :title="t('maintenance.requests.create.detailsSection')">
            <FormField v-slot="{ componentField }" name="title">
              <FormItem>
                <FormLabel>{{ t('maintenance.requests.create.fields.title') }} *</FormLabel>
                <FormControl>
                  <Input
                    v-bind="componentField"
                    :placeholder="t('maintenance.requests.create.placeholders.title')"
                    maxlength="200"
                    aria-required="true"
                    data-testid="create-title"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="description">
              <FormItem>
                <FormLabel>{{ t('maintenance.requests.create.fields.description') }} *</FormLabel>
                <FormControl>
                  <Textarea
                    v-bind="componentField"
                    rows="4"
                    :placeholder="t('maintenance.requests.create.placeholders.description')"
                    maxlength="2000"
                    aria-required="true"
                    data-testid="create-description"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" name="location">
              <FormItem>
                <FormLabel>{{ t('maintenance.requests.create.fields.location') }} *</FormLabel>
                <FormControl>
                  <Input
                    v-bind="componentField"
                    :placeholder="t('maintenance.requests.create.placeholders.location')"
                    maxlength="200"
                    aria-required="true"
                    data-testid="create-location"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <div class="grid items-start gap-4 sm:grid-cols-2">
              <FormField v-slot="{ value, handleChange }" name="category">
                <FormItem>
                  <FormLabel>{{ t('maintenance.requests.create.fields.category') }} *</FormLabel>
                  <FormControl>
                    <NativeSelect
                      class="w-full"
                      :model-value="value"
                      aria-required="true"
                      data-testid="create-category"
                      @update:model-value="handleChange"
                    >
                      <NativeSelectOption value="">
                        {{ t('maintenance.requests.create.select') }}
                      </NativeSelectOption>
                      <NativeSelectOption
                        v-for="category in CREATE_CATEGORIES"
                        :key="category"
                        :value="category"
                      >
                        {{ categoryLabel(category, t) }}
                      </NativeSelectOption>
                    </NativeSelect>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              </FormField>
              <FormField v-slot="{ value, handleChange }" name="priority">
                <FormItem>
                  <FormLabel>{{ t('maintenance.requests.create.fields.priority') }} *</FormLabel>
                  <FormControl>
                    <NativeSelect
                      class="w-full"
                      :model-value="value"
                      aria-required="true"
                      data-testid="create-priority"
                      @update:model-value="handleChange"
                    >
                      <NativeSelectOption value="">
                        {{ t('maintenance.requests.create.select') }}
                      </NativeSelectOption>
                      <NativeSelectOption
                        v-for="priority in REQUEST_PRIORITIES"
                        :key="priority"
                        :value="priority"
                      >
                        {{ t(`maintenance.requests.priorities.${priority}`) }}
                      </NativeSelectOption>
                    </NativeSelect>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              </FormField>
            </div>
            <FormField v-slot="{ value, handleChange }" name="preferred_date">
              <FormItem>
                <FormLabel>{{ t('maintenance.requests.create.fields.preferredDate') }}</FormLabel>
                <FormControl>
                  <DatePicker
                    :model-value="value"
                    :min="today"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </FormSection>

          <FormSection :title="t('maintenance.requests.create.optionsSection')">
            <FormField v-slot="{ componentField }" name="emergency_contact">
              <FormItem>
                <FormLabel>{{
                  t('maintenance.requests.create.fields.emergencyContact')
                }}</FormLabel>
                <FormControl>
                  <Input
                    v-bind="componentField"
                    type="tel"
                    :placeholder="t('maintenance.requests.create.placeholders.emergencyContact')"
                    maxlength="50"
                    data-testid="create-emergency"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ value, handleChange }" name="warranty">
              <FormItem class="flex items-center gap-2">
                <FormControl>
                  <Checkbox
                    :model-value="value"
                    data-testid="create-warranty"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <FormLabel class="font-normal">
                  {{ t('maintenance.requests.create.fields.warranty') }}
                </FormLabel>
              </FormItem>
            </FormField>
          </FormSection>
        </div>
      </div>

      <div class="flex justify-end gap-2">
        <Button variant="outline" shape="pill" as-child>
          <RouterLink :to="list" data-testid="create-cancel">{{ t('common.cancel') }}</RouterLink>
        </Button>
        <Button type="submit" shape="pill" :disabled="busy" data-testid="create-submit">
          <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
          {{ t('maintenance.create') }}
          <ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
