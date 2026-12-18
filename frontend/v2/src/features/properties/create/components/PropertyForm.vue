<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { ChevronLeft, ChevronRight, CircleAlert, FilePen, LoaderCircle } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { getOwner, ownerKeys } from '@/features/owners/api'
import type { ApiOwner } from '@/features/owners/types'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createProperty,
  deletePropertyImage,
  fetchPropertyImage,
  propertyKeys,
  setPrimaryPropertyImage,
  updateProperty,
  uploadPropertyImage,
} from '../../api'
import { propertyNotice, type PropertyNotice } from '../../created'
import type { ApiProperty } from '../../types'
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
  propertyFormSchema,
  STEP_FIELDS,
  STEPS,
  stepOf,
  type PropertyFormField,
  type Step,
} from '../schema'
import CreateStepper from './CreateStepper.vue'
import DescriptionStep from './DescriptionStep.vue'
import FeaturesStep from './FeaturesStep.vue'
import OwnerStep from './OwnerStep.vue'
import ReviewStep from './ReviewStep.vue'

/**
 * The property wizard, in four steps (description, owner, features and
 * photos, review).
 * - New (no `property`): POST /properties, then one POST per photo. "Save as
 *   draft" sends what is there with status "draft" (not in the API yet).
 * - Edit: PUT /properties/{id}, then the photo changes (removed ones deleted,
 *   new ones uploaded, the cover set). The type, the units and the owner cannot
 *   change through PUT, so they are shown locked.
 * Either way, back to the list with a confirmation.
 */
const props = defineProps<{ property?: ApiProperty }>()

const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const editing = computed(() => !!props.property)

const { handleSubmit, isSubmitting, meta, values, validateField, setFieldError } = useForm({
  validationSchema: toTypedSchema(propertyFormSchema),
  initialValues: props.property ? propertyToFormValues(props.property) : EMPTY_PROPERTY,
  // Each step unmounts the others' fields: keep what was entered in them.
  keepValuesOnUnmount: true,
})

const current = ref(0)
const step = computed<Step>(() => STEPS[current.value]!)
const last = computed(() => current.value === STEPS.length - 1)
const owner = ref<ApiOwner | null>(null)
const drafting = ref(false)
const busy = computed(() => isSubmitting.value || drafting.value)
const errorKey = ref<string | null>(null)

// Edit: the current owner, for the summary (GET /owners/{id}).
const ownerQuery = useQuery({
  queryKey: computed(() => ownerKeys.detail(props.property?.owner_id ?? '')),
  queryFn: ({ signal }) => getOwner(props.property!.owner_id, signal),
  enabled: computed(() => !!props.property?.owner_id),
})
const shownOwner = computed(() => owner.value ?? ownerQuery.data.value ?? null)

// Edit: the property's photos, cover first, previewed from authenticated downloads.
const existing: PickedPhoto[] = (props.property?.images ?? [])
  .filter((image) => image.is_active !== false)
  .sort(
    (a, b) =>
      Number(b.is_primary) - Number(a.is_primary) || (a.sort_order ?? 0) - (b.sort_order ?? 0),
  )
  .map((image) => ({ id: `image-${image.id}`, url: '', imageId: image.id }))
const photos = ref<PickedPhoto[]>(existing.map((photo) => ({ ...photo })))
const originalCover = props.property?.images?.find((image) => image.is_primary)?.id
const previewAbort = new AbortController()
for (const image of props.property?.images ?? []) {
  const download = fetchPropertyImage(image.thumbnail_url || image.image_url, previewAbort.signal)
  const set = (url: string) => {
    const photo = photos.value.find((item) => item.imageId === image.id)
    if (photo) photo.url = url
  }
  if (!download) set(image.thumbnail_url || image.image_url)
  else download.then((blob) => set(URL.createObjectURL(blob))).catch(() => {})
}

const photosChanged = computed(
  () =>
    photos.value.length !== existing.length ||
    photos.value.some((photo, index) => photo.imageId !== existing[index]?.imageId),
)

const guard = useLeaveGuard(
  computed(() => (meta.value.dirty || photosChanged.value) && !busy.value),
)

const top = ref<HTMLElement | null>(null)
async function goTo(index: number) {
  current.value = index
  await nextTick()
  top.value?.scrollIntoView?.({ block: 'start' })
}

async function validateFields(fields: readonly PropertyFormField[]) {
  const results = await Promise.all(fields.map((field) => validateField(field)))
  return results.every((result) => result.valid)
}

async function next() {
  errorKey.value = null
  if (await validateFields(STEP_FIELDS[step.value])) await goTo(current.value + 1)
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
    if (photo.imageId && !kept.has(photo.imageId)) {
      await deletePropertyImage(propertyId, photo.imageId).catch(() => (failed += 1))
    }
  }
  for (const [index, photo] of photos.value.entries()) {
    if (!photo.file) continue
    await uploadPropertyImage(propertyId, photo.file, index === 0).catch(() => (failed += 1))
  }
  const cover = photos.value[0]
  if (cover?.imageId && cover.imageId !== originalCover) {
    await setPrimaryPropertyImage(propertyId, cover.imageId).catch(() => (failed += 1))
  }
  return failed
}

async function save(draft: boolean) {
  errorKey.value = null
  try {
    const property = props.property
      ? await updateProperty(props.property.id, toUpdatePropertyPayload(values, props.property))
      : await createProperty(toCreatePropertyPayload(values, { draft }))
    guard.release()
    const failedPhotos = await syncPhotos(property.id)
    const action: PropertyNotice['action'] = editing.value
      ? 'updated'
      : draft
        ? 'drafted'
        : 'created'
    propertyNotice.value = { action, property, failedPhotos }
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
      // A new property changes its owner's count.
      queryClient.invalidateQueries({ queryKey: ownerKeys.all }),
    ])
    await router.push({ name: 'agency.properties' })
  } catch (error) {
    const target: PropertyErrorTarget = isApiError(error)
      ? propertyErrorTarget(error.status, error.code, error.details)
      : { key: 'properties.create.errors.generic' }
    if (target.field && target.step) {
      await goTo(STEPS.indexOf(target.step))
      setFieldError(target.field as PropertyFormField, target.key)
    } else {
      errorKey.value = target.key
    }
  }
}

const onSubmit = handleSubmit(
  () => save(false),
  async ({ errors }) => {
    // A field on an earlier step is wrong (e.g. changed after review): show it there.
    const first = Object.keys(errors).find((field) => errors[field as PropertyFormField])
    if (first && stepOf(first) !== step.value) await goTo(STEPS.indexOf(stepOf(first)))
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
    <CreateStepper :current="current" @go="goTo" />

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="property-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <form
      class="grid gap-5"
      novalidate
      data-testid="property-form"
      @submit.prevent="last ? onSubmit() : next()"
    >
      <h2 class="sr-only" aria-live="polite">
        {{ t('properties.create.steps.progress', { n: current + 1, total: STEPS.length }) }}:
        {{ t(`properties.create.steps.${step}`) }}
      </h2>

      <DescriptionStep v-if="step === 'description'" :locked="editing" />
      <OwnerStep
        v-else-if="step === 'owner'"
        v-model:owner="owner"
        :locked-owner="editing ? shownOwner : undefined"
      />
      <FeaturesStep v-else-if="step === 'features'" v-model:photos="photos" />
      <ReviewStep
        v-else
        :owner="shownOwner"
        :photos="photos"
        :editing="editing"
        @edit="(target) => goTo(STEPS.indexOf(target))"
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
          <Button
            v-if="!editing"
            type="button"
            variant="outline"
            class="rounded-full"
            :disabled="busy"
            data-testid="property-draft"
            @click="saveDraft"
          >
            <LoaderCircle v-if="drafting" class="animate-spin" />
            <FilePen v-else />
            {{ t('properties.create.actions.draft') }}
          </Button>
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="{ name: 'agency.properties' }">
              {{ t('properties.create.actions.cancel') }}
            </RouterLink>
          </Button>
          <Button type="submit" class="rounded-full" :disabled="busy" data-testid="property-next">
            <LoaderCircle v-if="isSubmitting" class="animate-spin" />
            {{ t(submitKey) }}
            <ChevronRight v-if="!isSubmitting" />
          </Button>
        </div>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
