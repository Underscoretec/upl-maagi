<template>
  <div class="p-6 max-w-5xl mx-auto" data-testid="customizations-schemas">
    <!-- Page Header -->
    <div class="mb-6">
      <router-link
        :to="{ name: 'customizations' }"
        class="text-sm text-gray-500 hover:text-gray-700"
        data-testid="back-to-customizations"
      >
        ← {{ t('customizations.title') }}
      </router-link>
      <div class="flex items-center gap-3 mt-2">
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('customizations.schemas.title') }}
        </h1>
        <span
          class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-800 border border-amber-200"
        >
          {{ t('customizations.previewBadge') }}
        </span>
      </div>
      <p class="text-sm text-gray-500 mt-1 max-w-3xl">
        {{ t('customizations.schemas.subtitle') }}
      </p>
    </div>

    <!-- Loading / error -->
    <p v-if="loading" class="text-sm text-gray-500 italic py-6 text-center" data-testid="schemas-loading">
      {{ t('customizations.financial.loading') }}
    </p>
    <div
      v-else-if="error"
      class="rounded-md bg-red-50 border border-red-200 text-red-700 px-4 py-3 text-sm"
      data-testid="schemas-error"
    >
      {{ error }}
    </div>

    <!-- Empty (no schemas declared) -->
    <div
      v-else-if="schemaNames.length === 0"
      class="rounded-md bg-blue-50 border border-blue-200 text-blue-800 px-4 py-3 text-sm"
      data-testid="schemas-empty"
    >
      {{ t('customizations.schemas.emptyPack') }}
    </div>

    <!-- Schemas listing -->
    <template v-else>
      <div class="mb-4 text-xs text-gray-500">
        {{ t('customizations.schemas.count', schemaNames.length) }}
      </div>

      <div class="space-y-6">
        <section
          v-for="name in schemaNames"
          :key="name"
          :data-testid="`schema-${name}`"
          class="bg-white shadow-sm rounded-lg ring-1 ring-gray-200/60"
        >
          <div class="px-5 py-4 border-b border-gray-100 flex items-center justify-between">
            <h2 class="text-base font-semibold text-gray-900">
              {{ schemaDisplayName(name) }}
              <code class="ml-2 font-mono text-xs text-gray-500">{{ name }}</code>
            </h2>
            <span class="text-xs text-gray-500">
              {{ t('customizations.schemas.fieldCount', schemas[name].fields.length) }}
            </span>
          </div>

          <!-- Rendered form preview -->
          <div class="px-5 py-5">
            <p class="text-xs text-gray-500 mb-4">
              {{ t('customizations.schemas.previewHint') }}
            </p>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div
                v-for="field in schemas[name].fields"
                :key="field.key"
                :data-testid="`field-${name}-${field.key}`"
                :class="fieldContainerClass(field)"
              >
                <label class="block text-xs font-medium text-gray-700 mb-1">
                  {{ fieldLabel(field) }}
                  <span v-if="field.required" class="text-red-500">*</span>
                </label>

                <!-- text / email / digital_address / date -->
                <input
                  v-if="['text', 'email', 'digital_address', 'date'].includes(field.input)"
                  :type="inputHtmlType(field.input)"
                  :required="field.required"
                  :pattern="field.validation?.pattern"
                  :maxlength="field.validation?.maxLength"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                  disabled
                />

                <!-- number -->
                <input
                  v-else-if="field.input === 'number'"
                  type="number"
                  :required="field.required"
                  :min="field.validation?.min"
                  :max="field.validation?.max"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                  disabled
                />

                <!-- select -->
                <select
                  v-else-if="field.input === 'select'"
                  :required="field.required"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                  disabled
                >
                  <option value="">{{ t('customizations.schemas.selectPlaceholder') }}</option>
                  <option
                    v-for="opt in field.options ?? []"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.labelKey ? t(opt.labelKey) : opt.value }}
                  </option>
                </select>

                <!-- phone -->
                <input
                  v-else-if="field.input === 'phone'"
                  type="tel"
                  :required="field.required"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-primary-500"
                  disabled
                />

                <!-- readonly_country → static text (localized) -->
                <div
                  v-else-if="field.input === 'readonly_country'"
                  class="w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-600 flex items-center gap-2"
                >
                  <span>🔒</span>
                  <span>{{ countryDisplay(field.value) }}</span>
                </div>

                <!-- checkbox -->
                <label
                  v-else-if="field.input === 'checkbox'"
                  class="inline-flex items-center gap-2 text-sm text-gray-700"
                >
                  <input type="checkbox" class="rounded" disabled />
                  <span>{{ fieldLabel(field) }}</span>
                </label>

                <!-- fallback for unknown input types -->
                <div v-else class="text-xs text-red-600">
                  Unknown input type: <code>{{ field.input }}</code>
                </div>

                <p v-if="field.hintKey" class="mt-1 text-xs text-gray-400 italic">
                  {{ t(field.hintKey) }}
                </p>
                <p v-if="field.validation?.pattern" class="mt-1 text-[10px] text-gray-400 font-mono">
                  pattern: {{ field.validation.pattern }}
                </p>
              </div>
            </div>
          </div>
        </section>
      </div>

      <div class="mt-6 text-xs text-gray-500 italic">
        {{ t('customizations.schemas.deferredNote') }}
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customizationsApi, type UISchema, type UISchemaField } from '@/services/customizationsApi'
import { useCountries } from '@/composables/useCountries'

const { t } = useI18n()

const schemas = ref<Record<string, UISchema>>({})
const loading = ref(true)
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    schemas.value = await customizationsApi.getUISchemas()
  } catch (e: any) {
    error.value = e?.code ?? e?.message ?? 'unknown'
  } finally {
    loading.value = false
  }
})

const schemaNames = computed(() => Object.keys(schemas.value).sort())

function schemaDisplayName(name: string): string {
  const key = `customizations.schemas.names.${name}`
  const translated = t(key)
  return translated === key ? snakeToTitle(name) : translated
}

function snakeToTitle(s: string): string {
  return s
    .split('_')
    .map((w) => (w.length ? w[0].toUpperCase() + w.slice(1) : w))
    .join(' ')
}

function fieldLabel(field: UISchemaField): string {
  if (field.labelKey) {
    const translated = t(field.labelKey)
    if (translated !== field.labelKey) return translated
  }
  return snakeToTitle(field.key)
}

function fieldContainerClass(field: UISchemaField): string {
  // Multi-line inputs (checkbox, readonly_country) get full width; others
  // fit in the two-column grid.
  if (field.input === 'checkbox') return 'sm:col-span-2'
  return ''
}

function inputHtmlType(input: string): string {
  switch (input) {
    case 'email':
      return 'email'
    case 'date':
      return 'date'
    case 'digital_address':
    case 'text':
    default:
      return 'text'
  }
}

// Country display — the pack ships an ISO 3166-1 alpha-2 code as the
// field's `value`. The frontend maps to a display name (localized) via
// the shared useCountries composable.
const { getByIso, displayName } = useCountries()

function countryDisplay(value: unknown): string {
  if (typeof value !== 'string') return '—'
  const country = getByIso(value)
  if (!country) return value
  return displayName(country)
}
</script>
