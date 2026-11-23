<template>
  <div class="phone-input flex gap-2">
    <select
      :id="id ? `${id}-country` : undefined"
      :value="selectedIso2"
      class="input phone-input__country w-40 flex-shrink-0"
      :disabled="disabled"
      :aria-label="t('phoneInput.countryLabel', 'Country')"
      data-testid="phone-input-country"
      @change="onCountryChange"
    >
      <option value="" data-testid="phone-input-country-international">
        🌐 {{ t('phoneInput.international', 'International') }}
      </option>
      <option
        v-for="c in sortedCountries"
        :key="c.iso2"
        :value="c.iso2"
        :data-testid="`phone-input-country-${c.iso2}`"
      >
        {{ c.flag }} {{ displayName(c) }} ({{ c.dialCode }})
      </option>
    </select>
    <input
      :id="id"
      type="tel"
      class="input phone-input__number flex-1 min-w-0"
      :value="localNumber"
      :placeholder="effectivePlaceholder"
      :required="required"
      :disabled="disabled"
      :aria-describedby="hintId"
      data-testid="phone-input-number"
      @input="onLocalChange"
    />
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
 *  1. If `modelValue` is a non-empty E.164 string → parse it (longest
 *     dial-code prefix match) and use the parsed country.
 *  2. Else if `defaultDialCode` prop is provided → match it to a
 *     country (usually supplied by the parent from
 *     customizationsApi.getDefaultDialCode()).
 *  3. Else → International ("" / no country), which forces the user
 *     to select a country before typing a number that gets prefixed.
 *
 * Emits `update:modelValue` with the assembled E.164 string on every
 * change. Emits `""` when both the country and local number are empty
 * (so form validators can detect "empty phone" consistently).
 */

import { computed, ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCountries, type Country } from '@/composables/useCountries'

interface Props {
  /** E.164 string (or "" when empty). Two-way bound via v-model. */
  modelValue: string
  /** Fallback dial code to seed the picker when modelValue is empty.
   *  Typically supplied by the parent from getDefaultDialCode(). */
  defaultDialCode?: string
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

const props = withDefaults(defineProps<Props>(), {
  defaultDialCode: '',
  id: undefined,
  placeholder: undefined,
  disabled: false,
  required: false,
  hintId: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()
const { sortedCountries, getByIso, getByDialCode, displayName } = useCountries()

const selectedIso2 = ref('')
const localNumber = ref('')

const selectedCountry = computed<Country | undefined>(() =>
  selectedIso2.value ? getByIso(selectedIso2.value) : undefined,
)

const effectivePlaceholder = computed(() => {
  if (props.placeholder) return props.placeholder
  if (selectedCountry.value) return `${selectedCountry.value.dialCode} XX XX XX XX`
  return t('phoneInput.numberPlaceholder', '+225 07 12 34 56 78')
})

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
  return `${country.dialCode}${local}`
}

// ─── Sync from parent → child (initial mount + external changes) ─────────────

function syncFromModel(value: string) {
  const parsed = parseE164(value)
  selectedIso2.value = parsed.country?.iso2 ?? ''
  localNumber.value = parsed.local
}

// Initial mount: seed from modelValue OR from defaultDialCode fallback.
onMounted(() => {
  if (props.modelValue) {
    syncFromModel(props.modelValue)
  } else if (props.defaultDialCode) {
    const country = getByDialCode(props.defaultDialCode)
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
  () => props.defaultDialCode,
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
  emit('update:modelValue', assembleE164())
}
</script>
