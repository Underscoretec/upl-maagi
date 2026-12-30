<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, CircleAlert, FilePen } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useAuthStore } from '@/features/auth/store'
import { getOwner, ownerKeys } from '@/features/owners/api'
import type { ApiOwner } from '@/features/owners/types'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createProperty,
  createUnitsBulk,
  deletePropertyImage,
  deleteUnit,
  fetchPropertyImage,
  photoThumbnailSource,
  isDraft,
  propertyKeys,
  publishProperty,
  setPrimaryPropertyImage,
  updateProperty,
  updateUnit,
  uploadPropertyImage,
} from '../../api'
import { propertyNotice, type PropertyNotice } from '../../created'
import type { ApiProperty, ApiUnit } from '../../types'
import {
  propertyErrorTarget,
  propertyToFormValues,
  toCreatePropertyPayload,
  toUpdatePropertyPayload,
  type PropertyErrorTarget,
} from '../payload'
import { releasePreview, type PickedPhoto } from '../photos'
import {
  EMPTY_PROPERTY,
  makePropertyFormSchema,
  STEP_FIELDS,
  stepOf,
  stepsFor,
  type PropertyFormField,
  type Step,
} from '../schema'
import {
  chunk,
  defaultUnitType,
  rowChanges,
  rowToPayload,
  unitToRow,
  UNIT_FIELDS,
  type UnitRow,
} from '../units'
import { ensureAgencyFigures, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import CreateStepper from './CreateStepper.vue'
import DescriptionStep from './DescriptionStep.vue'
import FeaturesStep from './FeaturesStep.vue'
import OwnerStep from './OwnerStep.vue'
import ReviewStep from './ReviewStep.vue'
import UnitsStep from './UnitsStep.vue'
import { Spinner } from '@/components/ui/spinner'

/**
 * The property wizard: description, owner, features and photos, units (only
 * for a multi-unit property), review.
 * - New (no `property`): POST /properties, then the photos (one POST each)
 *   and the units (POST .../units/bulk, 100 at a time). "Save as draft" sends
 *   what is there with status "draft" (no owner or city needed yet; both are
 *   needed to leave draft: 400 property_draft_incomplete).
 * - Edit: PUT /properties/{id}, then the photo changes and the unit changes
 *   (PUT or DELETE /units/{id} for saved units, bulk for new ones). The type,
 *   the units setting and the owner cannot change through PUT: shown locked.
 * - Edit a draft: PUT never changes the status, so "Save and publish" then
 *   sends PATCH /status (needs properties:approve); "Save as draft" keeps it
 *   a draft. Without that permission the form says who can publish it.
 * When some units fail, the property is kept and the form stays open on the
 * units, now editing the saved property, so they can be fixed and sent again.
 * Otherwise, back to the list with a confirmation.
 */
const props = defineProps<{ property?: ApiProperty; units?: ApiUnit[] }>()

const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const auth = useAuthStore()

// The units' money: the saved units' currency, else the agency's (GET /tenants/current).
const agency = useAgencyCurrency()
const savedCurrency = props.units?.find((unit) => unit.market_rent)?.market_rent?.currency
const currency = computed(() => savedCurrency ?? agency.currency.value)

const {
  handleSubmit,
  isSubmitting,
  meta,
  values,
  validate,
  validateField,
  setFieldError,
  setFieldValue,
} = useForm({
  // Rebuilt when the agency's currency arrives: the rent's decimals depend on it.
  validationSchema: computed(() => toTypedSchema(makePropertyFormSchema(currency.value))),
  initialValues: {
    ...(props.property
      ? propertyToFormValues(props.property)
      : { ...EMPTY_PROPERTY, country: agency.country.value }),
    units: (props.units ?? []).map(unitToRow),
  },
  // Each step unmounts the others' fields: keep what was entered in them.
  keepValuesOnUnmount: true,
})

// A new property is in the agency's country, read-only: follow it once it loads.
watch(agency.country, (country) => {
  if (!props.property && !saved.value) setFieldValue('country', country)
})

/** The property as saved: given when editing, set once a new one is created. */
const saved = ref<ApiProperty | null>(props.property ?? null)
const editing = computed(() => !!saved.value)
/** Editing a draft: it can be kept a draft or published. */
const draftSaved = computed(() => !!saved.value && isDraft(saved.value))
const canPublish = computed(() => auth.can('properties:approve'))

const steps = computed(() => stepsFor(values.unit_configuration))
const current = ref(0)
const step = computed<Step>(() => steps.value[current.value] ?? 'description')
const last = computed(() => current.value === steps.value.length - 1)
const owner = ref<ApiOwner | null>(null)
const drafting = ref(false)
const busy = computed(() => isSubmitting.value || drafting.value)
const error = ref<{ key: string; params?: Record<string, unknown> } | null>(null)

// Edit: the current owner, for the summary (GET /owners/{id}).
const ownerQuery = useQuery({
  queryKey: computed(() => ownerKeys.detail(props.property?.owner_id ?? '')),
  queryFn: ({ signal }) => getOwner(props.property!.owner_id, signal),
  enabled: computed(() => !!props.property?.owner_id),
})
const shownOwner = computed(() => owner.value ?? ownerQuery.data.value ?? null)

// --- Photos ----------------------------------------------------------------
// Edit: the property's photos, cover first, previewed from authenticated downloads.
const existing: PickedPhoto[] = (props.property?.images ?? [])
  .filter((image) => image.is_active !== false)
  .sort(
    (a, b) =>
      Number(b.is_primary) - Number(a.is_primary) || (a.sort_order ?? 0) - (b.sort_order ?? 0),
  )
  .map((image) => ({ id: `image-${image.id}`, url: '', imageId: image.id }))
const photos = ref<PickedPhoto[]>(existing.map((photo) => ({ ...photo })))
const deletedImages = new Set<string>()
let cover = props.property?.images?.find((image) => image.is_primary)?.id
const previewAbort = new AbortController()
for (const image of props.property?.images ?? []) {
  const download = fetchPropertyImage(photoThumbnailSource(image), previewAbort.signal)
  const set = (url: string) => {
    const photo = photos.value.find((item) => item.imageId === image.id)
    if (photo) photo.url = url
  }
  if (!download) set(photoThumbnailSource(image))
  else download.then((blob) => set(URL.createObjectURL(blob))).catch(() => {})
}

const photosChanged = computed(
  () =>
    photos.value.length !== existing.length ||
    photos.value.some((photo, index) => photo.imageId !== existing[index]?.imageId),
)

// --- Units -----------------------------------------------------------------
// The table's rows are the form's `units` field (an array of rows, see UnitsStep).
const unitRows = computed<UnitRow[]>(() => values.units ?? [])
/** The saved units as last sent, by id: to find what changed or was removed. */
const savedUnits = new Map(unitRows.value.map((row) => [row.id!, { ...row }]))
const multiUnit = computed(() => values.unit_configuration === 'multiple')
const unitDefaultType = computed(() => defaultUnitType(values.property_type))

/**
 * Check every cell of the table with the form's schema, and show only their
 * errors: one silent pass (cell by cell would run the schema thousands of
 * times on a big table; a full pass would flag the steps not reached yet).
 */
async function checkUnits() {
  if (!multiUnit.value) return true
  const { errors } = await validate({ mode: 'silent' })
  const paths = unitRows.value.flatMap((_, index) =>
    UNIT_FIELDS.map((field) => `units[${index}].${field}` as const),
  )
  for (const path of paths) setFieldError(path, errors[path])
  return paths.every((path) => !errors[path])
}

// ---------------------------------------------------------------------------
const guard = useLeaveGuard(
  computed(() => (meta.value.dirty || photosChanged.value) && !busy.value),
)

const top = ref<HTMLElement | null>(null)
async function goTo(target: number | Step) {
  current.value = typeof target === 'number' ? target : Math.max(0, steps.value.indexOf(target))
  await nextTick()
  top.value?.scrollIntoView?.({ block: 'start' })
}

async function validateFields(fields: readonly PropertyFormField[]) {
  const results = await Promise.all(fields.map((field) => validateField(field)))
  return results.every((result) => result.valid)
}

async function next() {
  error.value = null
  if (step.value === 'units') {
    if (!(await checkUnits())) {
      error.value = { key: 'properties.units.errors.fixRows' }
      return
    }
  } else if (!(await validateFields(STEP_FIELDS[step.value]))) {
    return
  }
  await goTo(current.value + 1)
}

function back() {
  if (current.value > 0) void goTo(current.value - 1)
  else void router.push({ name: 'agency.properties' })
}

/**
 * Apply the photo changes to a saved property: delete the removed ones,
 * upload the new ones, and make the first photo the cover. Failures are
 * counted, not thrown: the property itself is saved.
 */
async function syncPhotos(propertyId: string): Promise<number> {
  let failed = 0
  const kept = new Set(photos.value.map((photo) => photo.imageId).filter(Boolean))
  for (const photo of existing) {
    const id = photo.imageId!
    if (kept.has(id) || deletedImages.has(id)) continue
    await deletePropertyImage(propertyId, id).then(
      () => deletedImages.add(id),
      () => (failed += 1),
    )
  }
  for (const [index, photo] of photos.value.entries()) {
    if (!photo.file || photo.uploaded) continue
    await uploadPropertyImage(propertyId, photo.file, index === 0).then(
      () => (photo.uploaded = true),
      () => (failed += 1),
    )
  }
  const first = photos.value[0]
  if (first?.imageId && first.imageId !== cover) {
    await setPrimaryPropertyImage(propertyId, first.imageId).then(
      () => (cover = first.imageId),
      () => (failed += 1),
    )
  }
  return failed
}

const reason = (err: unknown) =>
  isApiError(err) && typeof err.details === 'string'
    ? err.details
    : t('properties.units.errors.unknown')

/**
 * Apply the unit changes to a saved property: delete the removed units, update
 * the changed ones, create the new ones in batches. Each failure is put on its
 * row (a removed unit that could not be deleted comes back). Returns how many failed.
 */
async function syncUnits(propertyId: string, money: string): Promise<number> {
  if (!multiUnit.value) return 0
  let failed = 0
  // The form's values are read-only: work on copies, then put them back in the form.
  const rows = unitRows.value.map((row) => ({ ...row }))
  const kept = new Set(rows.map((row) => row.id).filter(Boolean))
  for (const [id, before] of savedUnits) {
    if (kept.has(id)) continue
    try {
      await deleteUnit(id)
      savedUnits.delete(id)
    } catch (err) {
      rows.push({ ...before, error: reason(err) })
      failed += 1
    }
  }
  for (const row of rows) {
    const before = row.id ? savedUnits.get(row.id) : undefined
    const changes = before && rowChanges(row, before, money)
    if (!row.id || !changes) continue
    try {
      await updateUnit(row.id, changes)
      savedUnits.set(row.id, { ...row, error: undefined })
      row.error = undefined
    } catch (err) {
      row.error = reason(err)
      failed += 1
    }
  }
  for (const batch of chunk(rows.filter((row) => !row.id))) {
    try {
      const result = await createUnitsBulk(
        propertyId,
        batch.map((row) => rowToPayload(row, money)),
      )
      const failures = new Map((result.failed ?? []).map((item) => [item.index, item.error]))
      batch.forEach((row, index) => {
        if (failures.has(index)) {
          row.error = failures.get(index)
          failed += 1
          return
        }
        const unit = result.created?.find((item) => item.unit_number === row.unit_number.trim())
        row.id = unit?.id
        row.status = unit?.status
        row.error = undefined
        if (row.id) savedUnits.set(row.id, { ...row })
      })
    } catch (err) {
      for (const row of batch) row.error = reason(err)
      failed += batch.length
    }
  }
  setFieldValue('units', rows)
  return failed
}

async function save(draft: boolean) {
  error.value = null
  // Rents become minor units with the currency's decimals, and a new property takes
  // the agency's country: never guess them. Wait for the agency's own values
  // (usually already loaded), or stop. Editing a property without unit rents needs none.
  let money = currency.value
  const needsAgency =
    (!saved.value && !props.property) ||
    (!savedCurrency && multiUnit.value && unitRows.value.length > 0)
  if (needsAgency) {
    try {
      const figures = await ensureAgencyFigures()
      money = savedCurrency ?? figures.currency
      // A new property is in the agency's country (the field is read-only).
      if (!saved.value && !props.property) setFieldValue('country', figures.country)
      await nextTick()
    } catch {
      error.value = { key: 'properties.create.errors.agencyUnavailable' }
      return
    }
  }
  if (!(await checkUnits())) {
    await goTo('units')
    error.value = { key: 'properties.units.errors.fixRows' }
    return
  }
  try {
    const wasNew = !saved.value
    const property = saved.value
      ? await updateProperty(saved.value.id, toUpdatePropertyPayload(values, saved.value))
      : await createProperty(toCreatePropertyPayload(values, { draft }))
    saved.value = property
    const failedPhotos = await syncPhotos(property.id)
    const failedUnits = await syncUnits(property.id, money)
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
      // A new property changes its owner's count.
      queryClient.invalidateQueries({ queryKey: ownerKeys.all }),
    ])
    if (failedUnits) {
      // Keep the form open on the units: the next save updates this property and retries them.
      await goTo('units')
      error.value = {
        key: wasNew ? 'properties.units.errors.partialNew' : 'properties.units.errors.partial',
        params: { count: failedUnits, title: property.title },
      }
      return
    }
    // Everything is saved. PUT keeps the status: publishing a draft is its own request.
    let published = false
    if (!draft && isDraft(property) && canPublish.value) {
      try {
        saved.value = await publishProperty(property.id)
        published = true
      } catch (err) {
        error.value = {
          key: !isApiError(err)
            ? 'properties.edit.publish.failed'
            : err.status === 403
              ? 'properties.edit.publish.forbidden'
              : err.code === 'property_draft_incomplete'
                ? 'properties.edit.publish.incomplete'
                : 'properties.edit.publish.failed',
          params: { title: property.title },
        }
        return
      }
    }
    guard.release()
    const action: PropertyNotice['action'] = published
      ? 'published'
      : props.property
        ? 'updated'
        : draft
          ? 'drafted'
          : 'created'
    propertyNotice.value = { action, property: saved.value ?? property, failedPhotos }
    await router.push({ name: 'agency.properties' })
  } catch (err) {
    const target: PropertyErrorTarget = isApiError(err)
      ? propertyErrorTarget(err.status, err.code, err.details)
      : { key: 'properties.create.errors.generic' }
    if (target.field && target.step) {
      await goTo(target.step)
      setFieldError(target.field as PropertyFormField, target.key)
    } else {
      error.value = { key: target.key }
    }
  }
}

const onSubmit = handleSubmit(
  () => save(false),
  async ({ errors }) => {
    // A field on an earlier step is wrong (e.g. changed after review): show it there.
    const first = Object.keys(errors).find((field) => errors[field as PropertyFormField])
    if (first && stepOf(first) !== step.value) await goTo(stepOf(first))
  },
)

/** A draft needs a type and a title; the rest can come later. */
async function saveDraft() {
  if (busy.value) return
  if (!(await validateFields(['property_type', 'title']))) {
    await goTo(0)
    return
  }
  drafting.value = true
  try {
    await save(true)
  } finally {
    drafting.value = false
  }
}

onBeforeUnmount(() => {
  previewAbort.abort()
  for (const photo of photos.value) releasePreview(photo)
})

const submitKey = computed(() => {
  if (!last.value) return 'properties.create.actions.next'
  if (draftSaved.value && canPublish.value) {
    return isSubmitting.value ? 'properties.edit.publish.saving' : 'properties.edit.publish.submit'
  }
  if (editing.value) {
    return isSubmitting.value ? 'properties.edit.saving' : 'properties.edit.save'
  }
  return isSubmitting.value
    ? 'properties.create.actions.submitting'
    : 'properties.create.actions.submit'
})
</script>

<template>
  <div ref="top" class="grid min-w-0 scroll-mt-4 gap-5 py-2">
    <h1 class="sr-only">
      {{
        editing
          ? t('properties.edit.title', { title: property?.title })
          : t('properties.create.title')
      }}
    </h1>
    <CreateStepper :current="current" :steps="steps" @go="goTo" />

    <Alert v-if="error" variant="destructive" role="alert" data-testid="property-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(error.key, error.params ?? {}) }}</AlertDescription>
    </Alert>

    <form
      class="grid grid-cols-1 gap-5"
      novalidate
      data-testid="property-form"
      @submit.prevent="last ? onSubmit() : next()"
    >
      <h2 class="sr-only" aria-live="polite">
        {{ t('properties.create.steps.progress', { n: current + 1, total: steps.length }) }}:
        {{ t(`properties.create.steps.${step}`) }}
      </h2>

      <DescriptionStep v-if="step === 'description'" :locked="editing" />
      <OwnerStep
        v-else-if="step === 'owner'"
        v-model:owner="owner"
        :locked-owner="editing ? shownOwner : undefined"
        :saved-manager-id="saved?.manager_id"
      />
      <FeaturesStep v-else-if="step === 'features'" v-model:photos="photos" />
      <UnitsStep
        v-else-if="step === 'units'"
        :default-type="unitDefaultType"
        :currency="currency"
      />
      <ReviewStep
        v-else
        :owner="shownOwner"
        :photos="photos"
        :units="multiUnit ? unitRows : null"
        :currency="currency"
        :editing="editing"
        @edit="goTo"
      />

      <div class="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          class="rounded-full"
          :disabled="busy"
          data-testid="property-back"
          @click="back"
        >
          <ChevronLeft />
          {{ t('properties.create.actions.back') }}
        </Button>
        <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
          <!-- A saved property's status changes through PATCH /status (needs properties:approve). -->
          <p
            v-if="last && draftSaved && !canPublish"
            class="text-sm text-muted-foreground"
            data-testid="property-publish-hint"
          >
            {{ t('properties.edit.publish.needsApproval') }}
          </p>
          <Button
            v-if="!editing || draftSaved"
            type="button"
            variant="outline"
            class="rounded-full"
            :disabled="busy"
            data-testid="property-draft"
            @click="saveDraft"
          >
            <Spinner v-if="drafting" />
            <FilePen v-else />
            {{ t('properties.create.actions.draft') }}
          </Button>
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="{ name: 'agency.properties' }">
              {{ t('properties.create.actions.cancel') }}
            </RouterLink>
          </Button>
          <Button type="submit" class="rounded-full" :disabled="busy" data-testid="property-next">
            <Spinner v-if="isSubmitting" />
            {{ t(submitKey) }}
            <ChevronRight v-if="!isSubmitting" />
          </Button>
        </div>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
