<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Lock, Plus } from '@lucide/vue'
import { useSetFieldValue, useSubmitCount } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { ALWAYS_MULTI_UNIT, CREATE_PROPERTY_TYPES, usePropertyFormValues } from '../schema'

/** Step 1: what the property is, its size, and where it is. */
/** `locked` (editing a saved property): the type and units cannot change through PUT. */
const props = defineProps<{ locked?: boolean }>()

const { t, locale } = useI18n()
const values = usePropertyFormValues()
const submitCount = useSubmitCount()
const setUnitConfiguration = useSetFieldValue<'single' | 'multiple'>('unit_configuration')

/** Validate on blur; after a first attempt, also while typing. */
const live = computed(() => submitCount.value > 0)

// A saved property keeps its type even when the new-property list does not offer it.
const typeOptions = computed<string[]>(() =>
  props.locked &&
  values.value.property_type &&
  !CREATE_PROPERTY_TYPES.includes(values.value.property_type as never)
    ? [...CREATE_PROPERTY_TYPES, values.value.property_type]
    : [...CREATE_PROPERTY_TYPES],
)

const alwaysMulti = computed(() => ALWAYS_MULTI_UNIT.includes(values.value.property_type))
watch(alwaysMulti, (multi) => {
  if (multi) setUnitConfiguration('multiple')
})

const countryName = computed(() => {
  try {
    return (
      new Intl.DisplayNames([locale.value], { type: 'region' }).of(values.value.country) ??
      values.value.country
    )
  } catch {
    return values.value.country
  }
})

// The cadastral fields stay folded until asked for, or when they hold something.
const cadastralOpen = ref(
  !!(
    values.value.cadastral_reference ||
    values.value.lot_number ||
    values.value.block ||
    values.value.parcel
  ),
)
</script>

<template>
  <div class="grid items-start gap-5 lg:grid-cols-2">
    <section class="grid gap-6 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <div class="grid gap-4">
        <header class="grid gap-1">
          <h2 class="text-base font-medium">{{ t('properties.create.basics.title') }}</h2>
          <p class="text-sm text-muted-foreground">
            {{ t('properties.create.basics.description') }}
          </p>
        </header>

        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="property_type">
            <FormItem>
              <FormLabel>
                {{ t('properties.create.fields.type') }}<span class="text-destructive">*</span>
              </FormLabel>
              <Select v-bind="componentField" :disabled="props.locked">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="property-type">
                    <SelectValue :placeholder="t('properties.create.placeholders.type')" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem
                    v-for="type in typeOptions"
                    :key="type"
                    :value="type"
                    :data-testid="`property-type-${type}`"
                  >
                    {{ t(`properties.types.${type}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="title" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>
                {{ t('properties.create.fields.title') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  autocomplete="off"
                  aria-required="true"
                  :placeholder="t('properties.create.placeholders.title')"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="unit_configuration">
          <FormItem>
            <FormLabel>
              {{ t('properties.create.fields.unitConfiguration')
              }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <RadioGroup
                v-bind="componentField"
                class="flex flex-wrap gap-2"
                data-testid="unit-configuration"
              >
                <Label
                  v-for="option in ['single', 'multiple'] as const"
                  :key="option"
                  :class="[
                    'flex cursor-pointer items-center gap-2 rounded-sm border px-3 py-2.5 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5',
                    ((option === 'single' && alwaysMulti) || props.locked) &&
                      'pointer-events-none opacity-50',
                  ]"
                >
                  <RadioGroupItem
                    :value="option"
                    :disabled="(option === 'single' && alwaysMulti) || props.locked"
                    :data-testid="`unit-configuration-${option}`"
                  />
                  {{ t(`properties.create.unitConfiguration.${option}`) }}
                </Label>
              </RadioGroup>
            </FormControl>
            <FormDescription>
              {{
                t(
                  props.locked
                    ? 'properties.create.hints.locked'
                    : alwaysMulti
                      ? 'properties.create.hints.alwaysMulti'
                      : 'properties.create.hints.unitConfiguration',
                )
              }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="description" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.description') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                :placeholder="t('properties.create.placeholders.description')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>

      <div class="grid gap-4">
        <header class="grid gap-1">
          <h2 class="text-base font-medium">{{ t('properties.create.details.title') }}</h2>
          <p class="text-sm text-muted-foreground">
            {{ t('properties.create.details.description') }}
          </p>
        </header>
        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="total_area" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>
                {{ t('properties.create.fields.area') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  inputmode="decimal"
                  autocomplete="off"
                  aria-required="true"
                  placeholder="0"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="bedrooms" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>{{ t('properties.create.fields.bedrooms') }}</FormLabel>
              <FormControl>
                <Input
                  inputmode="numeric"
                  autocomplete="off"
                  placeholder="0"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="bathrooms" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>{{ t('properties.create.fields.bathrooms') }}</FormLabel>
              <FormControl>
                <Input
                  inputmode="numeric"
                  autocomplete="off"
                  placeholder="0"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="year_built" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>{{ t('properties.create.fields.yearBuilt') }}</FormLabel>
              <FormControl>
                <Input
                  inputmode="numeric"
                  autocomplete="off"
                  :placeholder="t('properties.create.placeholders.yearBuilt')"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
      </div>

      <div class="grid gap-4">
        <header class="grid gap-1">
          <h2 class="text-base font-medium">{{ t('properties.create.coordinates.title') }}</h2>
          <p class="text-sm text-muted-foreground">
            {{ t('properties.create.coordinates.description') }}
          </p>
        </header>
        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="latitude" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>{{ t('properties.create.fields.latitude') }}</FormLabel>
              <FormControl>
                <Input
                  inputmode="decimal"
                  autocomplete="off"
                  :placeholder="t('properties.create.placeholders.latitude')"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="longitude" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>{{ t('properties.create.fields.longitude') }}</FormLabel>
              <FormControl>
                <Input
                  inputmode="decimal"
                  autocomplete="off"
                  :placeholder="t('properties.create.placeholders.longitude')"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
      </div>
    </section>

    <section class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <header class="grid gap-1">
        <h2 class="text-base font-medium">{{ t('properties.create.address.title') }}</h2>
        <p class="text-sm text-muted-foreground">
          {{ t('properties.create.address.description') }}
        </p>
      </header>

      <div class="grid items-start gap-4 sm:grid-cols-3">
        <!-- PLACEHOLDER: the agency's country is not in the API yet; DEFAULT_COUNTRY stands in. -->
        <div class="grid content-start gap-2">
          <Label for="property-country">
            {{ t('properties.create.fields.country') }}<span class="text-destructive">*</span>
          </Label>
          <div class="relative">
            <Lock
              class="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="property-country"
              :model-value="countryName"
              readonly
              class="bg-muted/40 pl-8"
              :aria-describedby="'property-country-hint'"
              data-testid="property-country"
            />
          </div>
          <p id="property-country-hint" class="sr-only">
            {{ t('properties.create.hints.countryLocked') }}
          </p>
        </div>
        <FormField v-slot="{ componentField }" name="street" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.street') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('properties.create.placeholders.street')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <!-- PLACEHOLDER: no list of cities in the API yet, so the city is typed. -->
        <FormField v-slot="{ componentField }" name="city" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>
              {{ t('properties.create.fields.city') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                aria-required="true"
                :placeholder="t('properties.create.placeholders.city')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>

      <div class="grid items-start gap-4 sm:grid-cols-2">
        <FormField v-slot="{ componentField }" name="landmark" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.landmark') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('properties.create.placeholders.landmark')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="commune" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.commune') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('properties.create.placeholders.commune')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>

      <FormField
        v-slot="{ componentField }"
        name="location_description"
        :validate-on-model-update="live"
      >
        <FormItem>
          <FormLabel>{{ t('properties.create.fields.locationDescription') }}</FormLabel>
          <FormControl>
            <Textarea
              rows="2"
              :placeholder="t('properties.create.placeholders.locationDescription')"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('properties.create.hints.locate') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>

      <button
        v-if="!cadastralOpen"
        type="button"
        class="flex w-fit items-center gap-1 text-sm font-medium text-primary hover:underline"
        data-testid="cadastral-toggle"
        @click="cadastralOpen = true"
      >
        <Plus class="size-4" aria-hidden="true" />
        {{ t('properties.create.address.addCadastral') }}
      </button>
      <div v-else class="grid items-start gap-4 sm:grid-cols-2" data-testid="cadastral-fields">
        <FormField
          v-slot="{ componentField }"
          name="cadastral_reference"
          :validate-on-model-update="live"
        >
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.cadastralReference') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('properties.create.placeholders.cadastralReference')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="lot_number" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.lot') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" placeholder="123" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="block" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.block') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="parcel" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('properties.create.fields.parcel') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" placeholder="456" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </section>
  </div>
</template>
