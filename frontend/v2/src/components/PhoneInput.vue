<script setup lang="ts">
import { computed, ref, useAttrs, watch } from 'vue'
import { Globe } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
} from '@/components/ui/select'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import { countryByDialCode, countryByIso, countryName, sortedCountries } from '@/lib/countries'
import { examplePhone, formatPhone, splitPhone, toE164 } from '@/lib/phone'

/**
 * A phone number: the country (flag and dial code) and the number as that
 * country writes it. v-model is the full international number ("+2250707…"),
 * or what was typed while it is not one yet, so the form's schema can say
 * what is wrong (see `phoneError` in lib/phone). Starts at the agency's
 * country (GET /settings/dial-code); its frequent countries are listed first.
 *
 * Attributes (id, aria-*) go to the number input, so FormControl labels it.
 */
defineOptions({ inheritAttrs: false })

const props = defineProps<{ modelValue?: string; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: string]; blur: [event: FocusEvent] }>()

const { t, locale } = useI18n()
const defaults = usePhoneDefaults()

/**
 * What goes to the number input: id, aria-*, name. Not the form's onInput /
 * onChange (vee-validate's componentField has them, meant for a plain input):
 * they would store the raw typed text ("01…") over the international number
 * this field emits.
 */
const attrs = useAttrs()
const inputAttrs = computed(() =>
  Object.fromEntries(
    Object.entries(attrs).filter(([key]) => key !== 'onInput' && key !== 'onChange'),
  ),
)

/** "intl" = no country: the number must start with "+". */
const INTL = 'intl'
const country = ref(INTL)
const national = ref('')

const countries = computed(() => sortedCountries(locale.value))
const preferred = computed(() =>
  defaults.preferred.value
    .map((iso) => countryByIso(iso))
    .filter((c): c is NonNullable<typeof c> => !!c),
)
/** Every other country, by name; the frequent ones are listed above. */
const others = computed(() =>
  countries.value.filter((c) => !preferred.value.some((p) => p.iso2 === c.iso2)),
)
const selected = computed(() => countryByIso(country.value === INTL ? undefined : country.value))
const placeholder = computed(() => examplePhone(selected.value?.iso2) || '+225 07 12 34 56 78')

function assemble(): string {
  const digits = national.value.replace(/[\s\-().]/g, '')
  if (!digits) return ''
  if (!selected.value || digits.startsWith('+') || digits.startsWith('00')) return digits
  return toE164(digits, selected.value.iso2) ?? `${selected.value.dialCode}${digits}`
}

function load(value: string) {
  const parts = splitPhone(value)
  if (parts.country && countryByIso(parts.country)) {
    country.value = parts.country
    national.value = parts.national
    return
  }
  // A country the list does not have: keep the whole number with its "+", shown under
  // "Intl", so editing it never drops the country code. An empty value keeps the country.
  if (value.trim().startsWith('+')) {
    country.value = INTL
    national.value = formatPhone(value.trim())
  } else national.value = parts.national
}

load(props.modelValue ?? '')

watch(
  () => props.modelValue ?? '',
  (value) => {
    if (value !== assemble()) load(value)
  },
)

/** The agency's country, once known, for an empty field nobody has touched. */
watch(
  () => [defaults.country.value, defaults.dialCode.value] as const,
  ([iso, dial]) => {
    if (country.value !== INTL || national.value) return
    const c = countryByIso(iso) ?? countryByDialCode(dial)
    if (c) country.value = c.iso2
  },
  { immediate: true },
)

function onCountry(value: unknown) {
  country.value = typeof value === 'string' ? value : INTL
  emit('update:modelValue', assemble())
}

function onNumber(value: string | number) {
  national.value = String(value)
  // A pasted "+33 6…" picks its own country.
  if (national.value.trim().startsWith('+')) {
    const parts = splitPhone(national.value.trim())
    if (parts.country && countryByIso(parts.country)) {
      country.value = parts.country
      national.value = parts.national
    }
  }
  emit('update:modelValue', assemble())
}

function onBlur(event: FocusEvent) {
  // A complete number is shown in its country's grouping.
  const full = assemble()
  if (selected.value && toE164(full)) national.value = splitPhone(full).national
  emit('blur', event)
}
</script>

<template>
  <InputGroup :data-disabled="disabled || undefined">
    <InputGroupAddon class="pl-1">
      <Select :model-value="country" :disabled="disabled" @update:model-value="onCountry">
        <SelectTrigger
          size="sm"
          class="border-0 bg-transparent px-1.5 shadow-none focus-visible:ring-0 dark:bg-transparent"
          :aria-label="t('common.phone.country')"
          data-testid="phone-country"
        >
          <span v-if="selected" class="text-foreground tabular-nums">
            <span aria-hidden="true">{{ selected.flag }}</span> {{ selected.dialCode }}
          </span>
          <span v-else class="flex items-center gap-1 text-foreground">
            <Globe class="size-4" aria-hidden="true" />{{ t('common.phone.intlShort') }}
          </span>
        </SelectTrigger>
        <SelectContent position="popper" align="start" class="max-h-72">
          <SelectItem :value="INTL">{{ t('common.phone.international') }}</SelectItem>
          <template v-if="preferred.length">
            <SelectSeparator />
            <SelectGroup>
              <SelectLabel>{{ t('common.phone.frequent') }}</SelectLabel>
              <SelectItem v-for="c in preferred" :key="`p-${c.iso2}`" :value="c.iso2">
                {{ c.flag }} {{ countryName(c, locale) }} ({{ c.dialCode }})
              </SelectItem>
            </SelectGroup>
          </template>
          <SelectSeparator />
          <SelectGroup>
            <SelectLabel>{{ t('common.phone.allCountries') }}</SelectLabel>
            <SelectItem v-for="c in others" :key="c.iso2" :value="c.iso2">
              {{ c.flag }} {{ countryName(c, locale) }} ({{ c.dialCode }})
            </SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
    </InputGroupAddon>
    <InputGroupInput
      v-bind="inputAttrs"
      type="tel"
      autocomplete="tel-national"
      inputmode="tel"
      :model-value="national"
      :placeholder="placeholder"
      :disabled="disabled"
      data-testid="phone-number"
      @update:model-value="onNumber"
      @blur="onBlur"
    />
  </InputGroup>
</template>
