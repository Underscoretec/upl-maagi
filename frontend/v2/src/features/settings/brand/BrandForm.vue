<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { CircleAlert, Info } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { brandKeys, getBrand, updateBrand, type ApiBrandSettings } from '@/features/branding/api'
import { isApiError } from '@/lib/api'
import { focusFirstError } from '@/lib/focusFirstError'
import { toTypedSchema } from '@/lib/zodSchema'
import BrandColorsCard from './BrandColorsCard.vue'
import BrandDetailsCard from './BrandDetailsCard.vue'
import BrandImagesCard from './BrandImagesCard.vue'
import BrandPreview from './BrandPreview.vue'
import BrandReset from './BrandReset.vue'
import { brandErrorKey } from './errors'
import type { ImageName } from './image'
import {
  brandChanges,
  brandSchema,
  brandValues,
  NO_IMAGE_CHANGE,
  type BrandFormValues,
  type BrandValues,
} from './schema'
import { profileSuggestions, type BrandSuggestions } from './suggestions'

const props = defineProps<{ brand: ApiBrandSettings }>()
const emit = defineEmits<{ reset: [] }>()

const { t } = useI18n()
const toast = useToast()
const auth = useAuthStore()
const queryClient = useQueryClient()

/** What the server has. */
const saved = shallowRef<BrandValues>(brandValues(props.brand))

const { handleSubmit, resetForm, setFieldValue, values, submitCount } = useForm({
  validationSchema: computed(() => toTypedSchema(brandSchema(saved.value))),
  initialValues: { ...saved.value, ...NO_IMAGE_CHANGE },
})

/** The saved images: signed links from the server, or what was just uploaded. */
const images = shallowRef<Record<ImageName, string>>({
  logo: props.brand.logo_url ?? '',
  stamp: props.brand.stamp_url ?? '',
})
const shown = computed(() => {
  const form = values as BrandFormValues
  return { logo: form.logo ?? images.value.logo, stamp: form.stamp ?? images.value.stamp }
})

// A signed link lasts an hour: ask for new ones once, not for ever.
const renewed = new Set<ImageName>()
async function renewLinks(name: ImageName) {
  if (renewed.has(name)) return
  renewed.add(name)
  try {
    const brand = await getBrand()
    images.value = { logo: brand?.logo_url ?? '', stamp: brand?.stamp_url ?? '' }
  } catch {
    // The card already says the image cannot be shown.
  }
}

/** Filled in from the agency profile, and not saved yet. */
const suggested = shallowRef<BrandSuggestions>({})
const agency = useCurrentAgency()
const stopSuggesting = watch(
  () => agency.data.value,
  (data) => {
    if (!data) return
    const offered = profileSuggestions(data, saved.value)
    // Never over something typed while the profile was loading.
    const used = Object.entries(offered).filter(
      ([field]) => !values[field as keyof BrandSuggestions],
    )
    for (const [field, value] of used) {
      setFieldValue(field as keyof BrandSuggestions, value, false)
    }
    suggested.value = Object.fromEntries(used)
    queueMicrotask(() => stopSuggesting())
  },
  { immediate: true },
)
const hasSuggestions = computed(() => Object.keys(suggested.value).length > 0)

const differsFrom = (base: BrandValues) =>
  Object.keys(brandChanges(values as BrandFormValues, base)).length > 0
/** There is something to save: typed, or only suggested. */
const dirty = computed(() => differsFrom(saved.value))
/** The person changed something: only that is worth a warning before leaving. */
const edited = computed(() => differsFrom({ ...saved.value, ...suggested.value }))

function removeSuggestions() {
  for (const [field, value] of Object.entries(suggested.value)) {
    const name = field as keyof BrandSuggestions
    // A suggestion that was then edited is the person's own.
    if (values[name] === value) setFieldValue(name, saved.value[name], false)
  }
  suggested.value = {}
}
const sending = shallowRef(false)
const failure = shallowRef('')
/** The server refused this person: saving again cannot work. */
const refused = shallowRef(false)

const guard = useLeaveGuard(
  // Never hold back the way to the sign-in page.
  computed(() => edited.value && !sending.value && auth.isAuthenticated),
  // The other tab replaces this form.
  { asksOnUpdate: (to, from) => to.query.tab !== from.query.tab },
)

const form = ref<HTMLFormElement | null>(null)

const save = handleSubmit(
  async (next) => {
    const changes = brandChanges(next as BrandFormValues, saved.value)
    if (sending.value || !Object.keys(changes).length) return
    sending.value = true
    failure.value = ''
    try {
      await updateBrand(changes)
    } catch (error) {
      // What was typed stays in the form.
      failure.value = brandErrorKey(error, 'save')
      refused.value = isApiError(error) && error.status === 403
      return
    } finally {
      sending.value = false
    }
    // The images are not part of the cached brand: their new links come from the server.
    const fields = Object.fromEntries(
      Object.entries(changes).filter(([key]) => !/^(logo|stamp)_/.test(key)),
    ) as Partial<BrandValues>
    images.value = shown.value
    suggested.value = {}
    saved.value = brandValues({ ...saved.value, ...fields })
    resetForm({ values: { ...saved.value, ...NO_IMAGE_CHANGE } })
    toast.success(t('settings.brand.saved'))
    // The workspace repaints in the new colour at once, then the server is asked.
    await queryClient.cancelQueries({ queryKey: brandKeys.current() })
    queryClient.setQueryData<ApiBrandSettings | null>(brandKeys.current(), (old) => ({
      ...old,
      ...fields,
    }))
    await queryClient.invalidateQueries({ queryKey: brandKeys.current() })
  },
  () => focusFirstError(form.value),
)

function discard() {
  failure.value = ''
  resetForm({ values: { ...saved.value, ...suggested.value, ...NO_IMAGE_CHANGE } })
}
</script>

<template>
  <form ref="form" class="grid gap-4" novalidate data-testid="brand-form" @submit="save">
    <Alert v-if="failure" variant="destructive" role="alert" data-testid="brand-save-error">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ t(failure) }}</AlertDescription>
    </Alert>

    <div
      class="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem] xl:grid-cols-[minmax(0,1fr)_24rem]"
    >
      <!-- Locked while saving, so nothing typed meanwhile is thrown away. The scroll
           margin keeps a focused field clear of the save bar. -->
      <fieldset
        class="grid min-w-0 gap-4 [&_input]:scroll-mb-20 [&_textarea]:scroll-mb-20"
        :disabled="sending || refused"
      >
        <Alert v-if="hasSuggestions" role="status" data-testid="brand-suggestions">
          <Info aria-hidden="true" />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t('settings.brand.suggestions.text') }}
            <Button
              type="button"
              variant="outline"
              size="sm"
              data-testid="brand-suggestions-remove"
              @click="removeSuggestions"
            >
              {{ t('settings.brand.suggestions.remove') }}
            </Button>
          </AlertDescription>
        </Alert>
        <BrandDetailsCard :validate-live="submitCount > 0" />
        <BrandImagesCard
          :saved="images"
          :disabled="sending || refused"
          @broken="renewLinks"
          @loaded="renewed.delete($event)"
        />
        <BrandColorsCard :validate-live="submitCount > 0" :disabled="sending || refused" />
      </fieldset>
      <BrandPreview
        :values="values as BrandValues"
        :logo="shown.logo"
        :stamp="shown.stamp"
        class="lg:sticky lg:top-4"
      />
    </div>

    <BrandReset :disabled="sending || refused" @done="emit('reset')" />

    <!-- Stays in reach on a long form. -->
    <div
      class="sticky bottom-0 z-10 flex flex-wrap items-center justify-end gap-2 border-t bg-workspace py-3"
    >
      <p class="mr-auto text-sm text-muted-foreground" aria-live="polite">
        {{ edited ? t('settings.brand.unsaved') : '' }}
      </p>
      <Button
        v-if="edited"
        type="button"
        variant="outline"
        shape="pill"
        class="min-h-11 sm:min-h-9"
        :disabled="sending"
        data-testid="brand-discard"
        @click="discard"
      >
        {{ t('settings.brand.discard') }}
      </Button>
      <Button
        type="submit"
        shape="pill"
        class="min-h-11 sm:min-h-9"
        :disabled="!dirty || sending || refused"
        data-testid="brand-save"
      >
        <Spinner v-if="sending" />
        {{ t('settings.brand.save') }}
      </Button>
    </div>
  </form>
  <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
</template>
