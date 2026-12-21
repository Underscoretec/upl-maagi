<template>
  <div class="phone-input">
    <!-- One bordered box: the country part on the left, the number filling the
         rest. It sets its own sizes so a page's own .input styles can't stretch it. -->
    <div
      class="phone-input__box flex w-full items-stretch rounded-md border bg-white shadow-sm focus-within:ring-1"
      :class="[
        showError ? 'border-red-500 focus-within:border-red-500 focus-within:ring-red-500' : 'border-gray-300 focus-within:border-primary-500 focus-within:ring-primary-500',
        disabled ? 'bg-gray-50' : '',
      ]"
    >
      <!-- The closed picker shows only the flag and dial code so it always fits;
           the native list underneath keeps full country names, keyboard and
           mobile pickers. -->
      <div
        class="phone-input__country relative flex flex-none items-center gap-1 whitespace-nowrap border-r border-gray-200 pl-3 pr-2 text-sm text-gray-900"
        :class="{ 'opacity-50': disabled }"
        :title="selectedCountry ? displayName(selectedCountry) : t('phoneInput.international', 'International')"
      >
        <span aria-hidden="true" data-testid="phone-input-country-display">
          {{ selectedCountry ? `${selectedCountry.flag} ${selectedCountry.dialCode}` : `🌐 ${t('phoneInput.internationalShort', 'Intl')}` }}
        </span>
        <svg class="h-4 w-4 text-gray-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 011.06.02L10 11.17l3.71-3.94a.75.75 0 111.08 1.04l-4.25 4.5a.75.75 0 01-1.08 0l-4.25-4.5a.75.75 0 01.02-1.06z" clip-rule="evenodd" />
        </svg>
        <select
          :id="id ? `${id}-country` : undefined"
          :value="selectedIso2"
          class="absolute inset-0 h-full w-full cursor-pointer opacity-0 disabled:cursor-not-allowed"
          :disabled="disabled"
          :aria-label="t('phoneInput.countryLabel', 'Country')"
          data-testid="phone-input-country"
          @change="onCountryChange"
        >
          <option value="" data-testid="phone-input-country-international">
            🌐 {{ t('phoneInput.international', 'International') }}
          </option>
          <optgroup v-if="preferredList.length" :label="t('phoneInput.preferred', 'Frequent')" data-testid="phone-input-preferred">
            <option
              v-for="c in preferredList"
              :key="`p-${c.iso2}`"
              :value="c.iso2"
              :data-testid="`phone-input-preferred-${c.iso2}`"
            >
              {{ c.flag }} {{ displayName(c) }} ({{ c.dialCode }})
            </option>
          </optgroup>
          <optgroup :label="t('phoneInput.allCountries', 'All countries')">
            <option
              v-for="c in sortedCountries"
              :key="c.iso2"
              :value="c.iso2"
              :data-testid="`phone-input-country-${c.iso2}`"
            >
              {{ c.flag }} {{ displayName(c) }} ({{ c.dialCode }})
            </option>
          </optgroup>
        </select>
      </div>
      <input
        :id="id"
        ref="numberInput"
        type="tel"
        autocomplete="tel-national"
        class="phone-input__number block w-auto min-w-0 flex-1 rounded-r-md border-0 bg-transparent px-3 py-2 text-sm text-gray-900 placeholder-gray-400 shadow-none focus:outline-none focus:ring-0 disabled:cursor-not-allowed"
        :value="localNumber"
        :placeholder="effectivePlaceholder"
        :required="required"
        :disabled="disabled"
        :aria-invalid="showError ? 'true' : undefined"
        :aria-describedby="describedBy"
        data-testid="phone-input-number"
        @input="onLocalChange"
        @blur="onBlur"
        @invalid="touched = true"
      />
    </div>
    <p
      v-if="showError"
      :id="errorId"
      class="mt-1 text-sm text-red-600"
      role="alert"
      data-testid="phone-input-error"
    >
      {{ errorMessage }}
    </p>
  </div>
</template>

<script setup lang="ts">
/**
 * PhoneInput — country picker + local-number input, bound to a single
 * E.164 string via v-model.
 *
 * Storage form is always E.164 (`+225712345678`). Internally the
 * component splits that into a country selection + a local-number
 * string for edit ergonomics, and reassembles on every change.
 *
 * Country default resolution order:
 *  1. If `modelValue` is a non-empty E.164 string → parse it and use
 *     its country.
 *  2. Else if `defaultDialCode` prop is provided → match it to a
 *     country.
 *  3. Else, when the prop is not given at all → the agency's default
 *     (usePhoneDefaults, loaded once per page).
 *  4. Else → International ("" / no country), which forces the user
 *     to select a country before typing a number that gets prefixed.
 *
 * The agency's preferred countries (its own first) are listed above
 * the full list; `preferredCountries` overrides them.
 *
 * The local number is read the way the chosen country writes it
 * (libphonenumber-js): Côte d'Ivoire keeps its leading 0, France
 * drops it.
 *
 * Emits `update:modelValue` with the assembled E.164 string on every
 * change. Emits `""` when both the country and local number are empty
 * (so form validators can detect "empty phone" consistently).
 */

import { computed, ref, watch, onMounted, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCountries, type Country } from '@/composables/useCountries'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import { exampleNationalNumber, formatNational, phoneProblem, toE164 } from '@/utils/phone'
import { parsePhoneNumberFromString } from 'libphonenumber-js/max'

interface Props {
  /** E.164 string (or "" when empty). Two-way bound via v-model. */
  modelValue: string
  /** Fallback dial code to seed the picker when modelValue is empty.
   *  When not given, the agency's default is used. */
  defaultDialCode?: string
  /** ISO 3166 codes listed first in the picker; defaults to the agency's. */
  preferredCountries?: string[]
  /** Whose defaults fill in what the parent does not pass: the signed-in
   *  agency's, or the platform's on pages used before sign-in. */
  defaultsScope?: 'agency' | 'platform'
  /** Optional DOM id for the number input (label `for=`, etc.). */
  id?: string
  /** Localized placeholder shown when the number field is empty.
   *  Defaults to the picked country's dial code as a hint. */
  placeholder?: string
  disabled?: boolean
  required?: boolean
  /** Optional id of the hint element (used for aria-describedby). */
  hintId?: string
}

/**
 * Validation: the number is checked against the chosen country's numbering
 * plan (libphonenumber-js). While it is invalid the number input carries a
 * custom validity, so the browser refuses to submit the surrounding form, and
 * a message shows under the field once it has been left or submitted.
 * `update:valid` reports the same state to forms that submit without a <form>.
 */

const props = withDefaults(defineProps<Props>(), {
  defaultDialCode: undefined,
  preferredCountries: undefined,
  defaultsScope: 'agency',
  id: undefined,
  placeholder: undefined,
  disabled: false,
  required: false,
  hintId: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:valid': [value: boolean]
}>()

const { t } = useI18n()
const { sortedCountries, getByIso, getByDialCode, displayName } = useCountries()

const selectedIso2 = ref('')
const localNumber = ref('')

// The agency's defaults, used for whatever the parent does not pass.
const usesAgencyDefaults = props.defaultDialCode === undefined || props.preferredCountries === undefined
const agency = usesAgencyDefaults ? usePhoneDefaults(props.defaultsScope).defaults : ref({ dial_code: '', preferred_countries: [] as string[] })
const effectiveDialCode = computed(() => props.defaultDialCode ?? agency.value.dial_code)
const preferredList = computed<Country[]>(() =>
  (props.preferredCountries ?? agency.value.preferred_countries)
    .map((iso) => getByIso(iso))
    .filter((c): c is Country => !!c),
)

const selectedCountry = computed<Country | undefined>(() =>
  selectedIso2.value ? getByIso(selectedIso2.value) : undefined,
)

const effectivePlaceholder = computed(() => {
  if (props.placeholder) return props.placeholder
  if (selectedCountry.value) return exampleNationalNumber(selectedCountry.value.iso2)
  return t('phoneInput.numberPlaceholder', '+225 07 12 34 56 78')
})

// ─── Validation ──────────────────────────────────────────────────────────────

const numberInput = ref<HTMLInputElement | null>(null)
const touched = ref(false)
const errorId = `phone-input-error-${useId()}`

const problem = computed(() => phoneProblem(localNumber.value, selectedIso2.value || undefined))

const errorMessage = computed(() => {
  const country = selectedCountry.value ? displayName(selectedCountry.value) : ''
  switch (problem.value) {
    case 'country_required':
      return t('phoneInput.errors.countryRequired', 'Choose a country, or start the number with +')
    case 'too_short':
      return t('phoneInput.errors.tooShort', 'This number is too short')
    case 'too_long':
      return t('phoneInput.errors.tooLong', 'This number is too long')
    case 'invalid':
      return country
        ? t('phoneInput.errors.invalidForCountry', { country }, `This is not a valid ${country} number`)
        : t('phoneInput.errors.invalid', 'This is not a valid phone number')
    default:
      return ''
  }
})

const showError = computed(() => touched.value && !!problem.value)
const describedBy = computed(() => [props.hintId, showError.value ? errorId : ''].filter(Boolean).join(' ') || undefined)

watch(
  errorMessage,
  (message) => {
    numberInput.value?.setCustomValidity(message)
    emit('update:valid', !message)
  },
  { immediate: true, flush: 'post' },
)

function onBlur() {
  touched.value = true
  // A complete number is shown in the country's own grouping.
  if (!problem.value && selectedIso2.value) localNumber.value = formatNational(localNumber.value, selectedIso2.value)
}

// ─── Parsing / assembly ──────────────────────────────────────────────────────

/**
 * Parse a full E.164 string into (country, local). Longest-prefix
 * match on dial code — try 4 digits first, then 3, 2, 1. Returns
 * (undefined, "") when the string is empty or malformed.
 */
function parseE164(value: string): { country?: Country; local: string } {
  if (!value) return { local: '' }
  const trimmed = value.replace(/[\s\-()]/g, '')
  if (!trimmed.startsWith('+')) return { local: trimmed }
  // The number's own country when it is a known one (e.g. +1 → US or CA).
  const parsed = parsePhoneNumberFromString(trimmed)
  const known = parsed?.country ? getByIso(parsed.country) : undefined
  if (parsed && known) return { country: known, local: parsed.nationalNumber }
  // Try 4-digit dial code down to 1-digit.
  for (let n = 4; n >= 1; n--) {
    if (trimmed.length < n + 1) continue
    const candidate = trimmed.slice(0, n + 1) // "+" + n digits
    const country = getByDialCode(candidate)
    if (country) {
      return { country, local: trimmed.slice(n + 1) }
    }
  }
  // No known country — keep the whole thing as the local part (user
  // can still edit it) but leave country unselected.
  return { local: trimmed }
}

function assembleE164(): string {
  const country = selectedCountry.value
  const local = localNumber.value.replace(/[\s\-()]/g, '')
  if (!country && !local) return ''
  if (!country) return local // user typed something without a country; keep it verbatim
  // A complete number is read the way the country writes it; while it is
  // still being typed, the digits are kept after the dial code.
  return toE164(local, country.iso2) ?? `${country.dialCode}${local}`
}

// ─── Sync from parent → child (initial mount + external changes) ─────────────

function syncFromModel(value: string) {
  const parsed = parseE164(value)
  selectedIso2.value = parsed.country?.iso2 ?? ''
  localNumber.value = parsed.country ? formatNational(parsed.local, parsed.country.iso2) : parsed.local
}

// Initial mount: seed from modelValue OR from defaultDialCode fallback.
onMounted(() => {
  if (props.modelValue) {
    syncFromModel(props.modelValue)
  } else if (effectiveDialCode.value) {
    const country = getByDialCode(effectiveDialCode.value)
    if (country) selectedIso2.value = country.iso2
  }
})

// External modelValue changes (e.g. parent reset) — re-parse.
watch(
  () => props.modelValue,
  (newVal) => {
    if (newVal !== assembleE164()) {
      syncFromModel(newVal)
    }
  },
)

// If the parent's defaultDialCode arrives late (async fetch), adopt
// it — but ONLY when the user hasn't yet made a selection AND the
// modelValue is still empty.
watch(
  effectiveDialCode,
  (newDialCode) => {
    if (!newDialCode) return
    if (selectedIso2.value) return
    if (props.modelValue) return
    const country = getByDialCode(newDialCode)
    if (country) selectedIso2.value = country.iso2
  },
)

// ─── Handlers ────────────────────────────────────────────────────────────────

function onCountryChange(e: Event) {
  const target = e.target as HTMLSelectElement
  selectedIso2.value = target.value
  emit('update:modelValue', assembleE164())
}

function onLocalChange(e: Event) {
  const target = e.target as HTMLInputElement
  // Preserve the user's spacing/dashes visually — strip only when
  // assembling the E.164 wire string.
  localNumber.value = target.value
  // A pasted "+33 6…" picks its own country.
  if (target.value.trim().startsWith('+')) {
    const parsed = parseE164(target.value)
    if (parsed.country) {
      selectedIso2.value = parsed.country.iso2
      localNumber.value = parsed.local
    }
  }
  emit('update:modelValue', assembleE164())
}
</script>
