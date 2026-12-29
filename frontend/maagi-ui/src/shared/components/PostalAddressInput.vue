<template>
  <fieldset
    v-if="!isEmpty"
    class="min-w-0"
    :class="framed ? 'rounded-xl border border-gray-200 p-4' : ''"
    data-testid="postal-address-input"
  >
    <legend :class="framed ? 'px-1 text-sm font-semibold text-gray-900' : 'label'">{{ t('country_forms.postal_address.group') }}</legend>
    <p v-if="framed" class="-mt-1 mb-3 text-xs text-gray-500">{{ t('country_forms.postal_address.where') }}</p>

    <div v-if="!deferred" class="space-y-4">
      <!-- PO box | Street address -->
      <div
        v-if="kindOptions.length > 1"
        class="rounded-[10px] border border-[#E2E8F0] bg-gray-50 p-0.5"
        :class="framed ? 'grid grid-cols-2' : 'inline-flex'"
        role="radiogroup"
        :aria-label="t('country_forms.postal_address.kind')"
        data-testid="postal-address-kind"
      >
        <button
          v-for="opt in kindOptions"
          :key="opt.value"
          type="button"
          role="radio"
          :aria-checked="kind === opt.value"
          :disabled="disabled"
          class="rounded-[8px] px-4 py-1.5 text-sm font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50"
          :class="kind === opt.value ? 'bg-white text-primary-700 shadow-sm ring-1 ring-primary-200' : 'text-gray-600 hover:text-gray-900'"
          :data-testid="`postal-address-kind-${opt.value}`"
          @click="setKind(opt.value)"
        >
          {{ opt.label }}
        </button>
      </div>

      <div :data-testid="'postal-address-line1'">
        <label :for="inputId('line1')" class="mb-1 block text-sm font-medium text-gray-700">
          {{ label('line1') }}<span class="text-red-500" aria-hidden="true"> *</span>
        </label>
        <input
          :id="inputId('line1')"
          type="text"
          class="input"
          :class="{ 'input-error': errors.line1 }"
          :value="values.line1 ?? ''"
          :maxlength="maxLength('line1')"
          :disabled="disabled"
          :aria-invalid="!!errors.line1"
          :aria-describedby="describedBy('line1')"
          @input="onInput('line1', ($event.target as HTMLInputElement).value)"
        />
        <p v-if="line1Hint" :id="`${inputId('line1')}-hint`" class="mt-1 text-xs text-gray-500">{{ line1Hint }}</p>
        <p v-if="errors.line1" :id="`${inputId('line1')}-error`" class="mt-1 text-xs text-red-600" role="alert">{{ errors.line1 }}</p>
      </div>

      <div v-if="hasField('line2')" data-testid="postal-address-line2">
        <label :for="inputId('line2')" class="mb-1 block text-sm font-medium text-gray-700">{{ label('line2') }}</label>
        <input
          :id="inputId('line2')"
          type="text"
          class="input"
          :value="values.line2 ?? ''"
          :maxlength="maxLength('line2')"
          :disabled="disabled"
          @input="onInput('line2', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div data-testid="postal-address-locality">
          <label :for="inputId('locality')" class="mb-1 block text-sm font-medium text-gray-700">
            {{ label('locality') }}<span class="text-red-500" aria-hidden="true"> *</span>
          </label>
          <input
            :id="inputId('locality')"
            type="text"
            class="input"
            :class="{ 'input-error': errors.locality }"
            :value="values.locality ?? ''"
            :maxlength="maxLength('locality')"
            :disabled="disabled"
            :aria-invalid="!!errors.locality"
            :aria-describedby="describedBy('locality')"
            @input="onInput('locality', ($event.target as HTMLInputElement).value)"
          />
          <p v-if="errors.locality" :id="`${inputId('locality')}-error`" class="mt-1 text-xs text-red-600" role="alert">{{ errors.locality }}</p>
        </div>
        <div v-if="hasField('country')">
          <label :for="inputId('country')" class="mb-1 block text-sm font-medium text-gray-700">
            {{ label('country') }}<span class="text-red-500" aria-hidden="true"> *</span>
          </label>
          <SelectMenu
            :id="inputId('country')"
            :model-value="country"
            :options="countryOptions"
            :disabled="disabled"
            data-testid="postal-address-country"
            @update:model-value="setCountry"
          />
        </div>
      </div>

      <!-- Only for a destination abroad: the agency's own country has no region or ZIP to ask -->
      <div v-if="abroad" class="grid grid-cols-1 gap-4 sm:grid-cols-2" data-testid="postal-address-abroad">
        <div v-if="hasField('region')" data-testid="postal-address-region">
          <label :for="inputId('region')" class="mb-1 block text-sm font-medium text-gray-700">{{ label('region') }}</label>
          <input
            :id="inputId('region')"
            type="text"
            class="input"
            :value="values.region ?? ''"
            :maxlength="maxLength('region')"
            :disabled="disabled"
            @input="onInput('region', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div v-if="hasField('postal_code')" data-testid="postal-address-postal_code">
          <label :for="inputId('postal_code')" class="mb-1 block text-sm font-medium text-gray-700">{{ label('postal_code') }}</label>
          <input
            :id="inputId('postal_code')"
            type="text"
            class="input"
            :value="values.postal_code ?? ''"
            :maxlength="maxLength('postal_code')"
            :disabled="disabled"
            @input="onInput('postal_code', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>
    </div>

    <label v-if="deferrable" class="flex items-start gap-2 text-sm text-gray-700" :class="deferred ? '' : 'mt-4'">
      <input v-model="deferred" type="checkbox" class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600" data-testid="postal-address-later" />
      <span>
        <span class="font-medium text-gray-900">{{ t('country_forms.postal_address.later') }}</span>
        <span class="block text-xs text-gray-500">{{ t('country_forms.postal_address.later_hint') }}</span>
      </span>
    </label>

    <p v-if="showPreview && previewLines.length" class="mt-3 whitespace-pre-line text-sm text-gray-600" data-testid="postal-address-preview">
      <span class="text-gray-500">{{ t('country_forms.postal_address.preview') }}</span>
      <span class="ml-1 font-medium text-gray-900">{{ previewLines.join('\n') }}</span>
    </p>
  </fieldset>
</template>

<script setup lang="ts">
/**
 * The postal address the country pack asks for: a PO box | street address toggle, address lines, the
 * locality beside the country (the agency's own by default) and, only for a destination abroad, the region
 * and postal code. Line 1 and the locality are required once any part is filled; nothing here blocks a save.
 * The country is stored only when it differs from the agency's. With `deferrable`, "Provide address later"
 * hides and clears the fields so the address stays pending.
 */
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import { useCountries } from '@/composables/useCountries'
import { packOptionLabel } from '@/utils/packLabel'
import type { PostalAddress } from '@/utils/postalAddress'

const model = defineModel<PostalAddress | null>({ default: null })
const deferred = defineModel<boolean>('deferred', { default: false })
withDefaults(defineProps<{ disabled?: boolean; deferrable?: boolean; showPreview?: boolean; framed?: boolean }>(), {
  disabled: false,
  deferrable: false,
  showPreview: true,
  framed: false,
})

const { t, te, locale } = useI18n()
const { fields, isEmpty, formatLines } = usePostalAddressSchema()
const { defaults } = usePhoneDefaults()
const { sortedCountries, displayName } = useCountries()
const uid = Math.random().toString(36).slice(2, 8)

const values = computed<Record<string, string>>(() => model.value?.fields ?? {})
const agencyCountry = computed(() => (defaults.value.country ?? '').toUpperCase())

const hasField = (key: string) => fields.value.some((f) => f.key === key)
const field = (key: string) => fields.value.find((f) => f.key === key)
const maxLength = (key: string) => field(key)?.validation?.maxLength
const inputId = (key: string) => `postal-${uid}-${key}`
const label = (key: string) => {
  const f = field(key)
  return f?.labelKey && te(f.labelKey) ? t(f.labelKey) : t(`country_forms.postal_address.${key}`)
}

const kindOptions = computed(() =>
  (field('kind')?.options ?? [])
    .filter((o) => !o.hidden)
    .map((o) => ({ value: o.value, label: packOptionLabel(o.translations, locale.value) ?? (o.labelKey && te(o.labelKey) ? t(o.labelKey) : o.value) })),
)
// The kind and country chosen on the form; they outlive an empty address so the toggle does not snap back.
const kindChoice = ref('')
const countryChoice = ref('')
const kind = computed(() => {
  const chosen = kindChoice.value || values.value.kind
  if (chosen && kindOptions.value.some((o) => o.value === chosen)) return chosen
  return kindOptions.value[0]?.value ?? ''
})

const country = computed(() => (countryChoice.value || agencyCountry.value || '').toUpperCase())
const abroad = computed(() => !!country.value && !!agencyCountry.value && country.value !== agencyCountry.value)
const countryOptions = computed<SelectMenuOption[]>(() =>
  sortedCountries.value.map((c) => ({ value: c.iso2, label: displayName(c), aliases: [c.iso2, c.name.en, c.name.fr] })),
)

const line1Hint = computed(() => {
  const key = `country_forms.postal_address.line1_hint_${kind.value}`
  return te(key) ? t(key) : ''
})

const TEXT_KEYS = ['line1', 'line2', 'locality', 'region', 'postal_code']
const anyFilled = computed(() => TEXT_KEYS.some((k) => (values.value[k] ?? '').trim() !== ''))

const errors = computed<Record<string, string>>(() => {
  const found: Record<string, string> = {}
  if (!anyFilled.value) return found
  for (const key of ['line1', 'locality']) {
    if ((values.value[key] ?? '').trim() === '') found[key] = t('country_forms.errors.required')
  }
  return found
})
const describedBy = (key: string) =>
  [key === 'line1' && line1Hint.value ? `${inputId(key)}-hint` : '', errors.value[key] ? `${inputId(key)}-error` : ''].filter(Boolean).join(' ') || undefined

const previewLines = computed(() => (model.value ? formatLines(values.value) : []))

/** Writes the parts: null when no text part is left (the kind and country alone are not an address). */
function commit(next: Record<string, string>) {
  const cleaned: Record<string, string> = {}
  for (const [k, v] of Object.entries(next)) if (v !== undefined && v !== '') cleaned[k] = v
  if (!TEXT_KEYS.some((k) => (cleaned[k] ?? '').trim() !== '')) {
    model.value = null
    return
  }
  if (kind.value) cleaned.kind = kind.value
  // The country is stored only when it differs from the agency's; the parts of a local address are not asked.
  if (countryChoice.value && countryChoice.value !== agencyCountry.value) cleaned.country = countryChoice.value
  else delete cleaned.country
  if (!abroad.value) {
    delete cleaned.region
    delete cleaned.postal_code
  }
  model.value = { fields: cleaned, line: formatLines(cleaned).join('\n') }
}

function onInput(key: string, value: string) {
  commit({ ...values.value, [key]: value })
}

function setKind(value: string) {
  kindChoice.value = value
  if (model.value) commit({ ...values.value })
}

function setCountry(iso: string) {
  countryChoice.value = iso === agencyCountry.value ? '' : iso
  if (model.value) commit({ ...values.value })
}

// A record loaded for editing brings its own kind and country.
watch(
  () => model.value,
  (v) => {
    if (!v) return
    if (v.fields.kind) kindChoice.value = v.fields.kind
    countryChoice.value = (v.fields.country ?? '').toUpperCase()
  },
  { immediate: true },
)

watch(deferred, (on) => {
  if (on) {
    model.value = null
    kindChoice.value = ''
    countryChoice.value = ''
  }
})

</script>
