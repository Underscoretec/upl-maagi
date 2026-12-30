<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import {
  Building2,
  Check,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  LoaderCircle,
  X,
} from '@lucide/vue'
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
import { focusFirstError } from '@/lib/focusFirstError'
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
    tenant_visible: true,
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
    // A lease that ended while the form was open is no longer a choice.
    const chosen = form.values.lease_id
    if (items && chosen && !items.some((item) => item.id === chosen)) chooseLease('')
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

const formElement = ref<HTMLFormElement | null>(null)
const submit = form.handleSubmit(
  (values) => {
    if (!busy.value && lease.value) mutation.mutate(values)
  },
  () => focusFirstError(formElement.value),
)

const dirty = computed(() => form.meta.value.dirty || photos.value.length > 0)
const guard = useLeaveGuard(dirty)

const list = { name: 'agency.maintenanceRequests' }
const today = new Date().toLocaleDateString('en-CA')
</script>

<template>
  <div
    class="grid w-full min-w-0 gap-2 short:gap-1 short:-mb-2 md:max-h-[56rem] md:min-h-full md:grid-rows-[auto_1fr]"
    data-testid="create-page"
  >
    <div>
      <Button variant="ghost" size="sm" as-child>
        <RouterLink :to="list" data-testid="create-back">
          <ChevronLeft aria-hidden="true" />{{ t('maintenance.requests.create.back') }}
        </RouterLink>
      </Button>
      <h1 class="sr-only">{{ t('maintenance.requests.create.title') }}</h1>
    </div>

    <!-- Compact, to fit the screen: smaller labels and tighter fields than other forms.
         Phones keep 16 px inputs, so the browser does not zoom into them. -->
    <form
      ref="formElement"
      class="@container flex flex-col gap-3 short:gap-2 **:data-[slot=form-item]:gap-1 **:data-[slot=form-label]:text-xs"
      novalidate
      data-testid="create-form"
      @submit="submit"
    >
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="create-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <div
        class="grid flex-1 items-start gap-5 short:gap-3 @3xl:items-stretch @3xl:grid-cols-[minmax(0,9fr)_minmax(0,10fr)]"
      >
        <div class="flex min-w-0 flex-col gap-4 short:gap-3">
          <FormSection
            compact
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
            compact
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
                <Skeleton v-else-if="leases.isPending.value" class="h-12 rounded-lg" />
                <p
                  v-else-if="!leases.data.value?.length"
                  class="text-table"
                  data-testid="create-no-lease"
                >
                  {{ t('maintenance.requests.create.noLeases') }}
                </p>
                <!-- A renter with many leases scrolls here, not the whole page. -->
                <ul v-else class="grid max-h-40 gap-2 overflow-y-auto p-px">
                  <li v-for="item in leases.data.value" :key="item.id">
                    <Button
                      type="button"
                      variant="outline"
                      class="h-auto w-full justify-start gap-3 rounded-lg p-2 text-left font-normal whitespace-normal short:p-1.5"
                      :class="item.id === form.values.lease_id && 'border-primary bg-primary/5'"
                      :aria-pressed="item.id === form.values.lease_id"
                      data-testid="create-lease"
                      @click="chooseLease(item.id)"
                    >
                      <span
                        class="grid size-10 shrink-0 place-content-center rounded-md bg-primary/10 short:size-8"
                        aria-hidden="true"
                      >
                        <Building2 class="size-5 text-primary" />
                      </span>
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
                      <span
                        v-if="item.id === form.values.lease_id"
                        class="grid size-7 shrink-0 place-content-center rounded-sm border bg-background"
                        aria-hidden="true"
                      >
                        <Check class="text-primary" />
                      </span>
                    </Button>
                  </li>
                </ul>
                <FormMessage />
              </FormItem>
            </FormField>

            <p
              v-if="lease && units.isError.value"
              class="flex flex-wrap items-center gap-2 text-xs text-destructive"
              role="alert"
              data-testid="create-units-error"
            >
              {{ t('maintenance.requests.create.unitsError') }}
              <Button type="button" variant="outline" size="sm" @click="units.refetch()">
                {{ t('common.retry') }}
              </Button>
            </p>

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
            compact
            :title="t('maintenance.requests.create.photos')"
            class="flex-1 *:data-[slot=card-content]:flex *:data-[slot=card-content]:flex-1 *:data-[slot=card-content]:flex-col"
            :description="t('maintenance.requests.create.photosHelp')"
          >
            <RequestPhotos v-model="photos" :disabled="busy" />
          </FormSection>
        </div>

        <div class="flex min-w-0 flex-col gap-4 short:gap-3">
          <FormSection
            compact
            class="flex-1 *:data-[slot=card-content]:flex *:data-[slot=card-content]:flex-1 *:data-[slot=card-content]:flex-col"
            :title="t('maintenance.requests.create.detailsSection')"
            :description="t('maintenance.requests.create.locateHelp')"
          >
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
              <FormItem class="flex flex-1 flex-col">
                <FormLabel>{{ t('maintenance.requests.create.fields.description') }} *</FormLabel>
                <FormControl>
                  <Textarea
                    v-bind="componentField"
                    rows="2"
                    class="min-h-24 flex-1 short:min-h-14"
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
            <!-- Short screens put the date on this row, to fit without scrolling. -->
            <div class="grid items-start gap-3 sm:grid-cols-2 short:@3xl:grid-cols-3">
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
              <FormField v-slot="{ value, handleChange }" name="preferred_date">
                <FormItem class="sm:col-span-2 short:@3xl:col-span-1">
                  <FormLabel>{{ t('maintenance.requests.create.fields.preferredDate') }}</FormLabel>
                  <div class="flex items-center gap-1">
                    <FormControl>
                      <DatePicker
                        class="min-w-0 flex-1"
                        :model-value="value"
                        :min="today"
                        @update:model-value="handleChange"
                      />
                    </FormControl>
                    <Button
                      v-if="value"
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      :aria-label="t('maintenance.requests.create.clearDate')"
                      data-testid="create-date-clear"
                      @click="handleChange('')"
                    >
                      <X aria-hidden="true" />
                    </Button>
                  </div>
                  <FormMessage />
                </FormItem>
              </FormField>
            </div>
          </FormSection>

          <FormSection
            compact
            :title="t('maintenance.requests.create.optionsSection')"
            :description="t('maintenance.requests.create.locateHelp')"
          >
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
            <div class="flex flex-wrap gap-x-6 gap-y-3">
              <FormField v-slot="{ value, handleChange }" name="tenant_visible">
                <FormItem class="flex items-center gap-2">
                  <FormControl>
                    <Checkbox
                      :model-value="value"
                      data-testid="create-visible"
                      @update:model-value="handleChange"
                    />
                  </FormControl>
                  <FormLabel class="font-normal">
                    {{ t('maintenance.requests.create.fields.tenantVisible') }}
                  </FormLabel>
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
            </div>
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
