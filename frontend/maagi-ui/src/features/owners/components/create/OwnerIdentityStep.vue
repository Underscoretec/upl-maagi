<template>
  <div class="space-y-8">
    <!-- Owner type -->
    <section aria-labelledby="owner-type-heading">
      <h2 id="owner-type-heading" class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.type.title') }}</h2>
      <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.type.subtitle') }}</p>
      <OwnerTypeCards :model-value="form.ownerType" :options="categoryOptions" @select="(v) => emit('change-type', v)" />
      <p v-if="errors.ownerType" class="mt-1 text-sm text-red-600">{{ errors.ownerType }}</p>
    </section>

    <!-- Natural person -->
    <template v-if="kind === 'person'">
      <section aria-labelledby="personal-heading" data-testid="owner-identity-block">
        <h2 id="personal-heading" class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.person.title') }}</h2>
        <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.person.subtitle') }}</p>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-[9rem_1fr_1fr]">
          <div>
            <label for="salutation" class="label">{{ t('salutation.label') }}</label>
            <SalutationSelect id="salutation" v-model="form.salutation" data-testid="salutation-select" />
          </div>
          <div>
            <label for="firstName" class="label">{{ t('owner.firstName') }} *</label>
            <input
              id="firstName"
              v-model="form.firstName"
              type="text"
              class="input"
              :class="{ 'input-error': errors.firstName }"
              :aria-invalid="!!errors.firstName"
              autocomplete="given-name"
            />
            <p v-if="errors.firstName" class="mt-1 text-sm text-red-600">{{ errors.firstName }}</p>
          </div>
          <div>
            <label for="lastName" class="label">{{ t('owner.lastName') }} *</label>
            <input
              id="lastName"
              v-model="form.lastName"
              type="text"
              class="input"
              :class="{ 'input-error': errors.lastName }"
              :aria-invalid="!!errors.lastName"
              autocomplete="family-name"
            />
            <p v-if="errors.lastName" class="mt-1 text-sm text-red-600">{{ errors.lastName }}</p>
          </div>
        </div>
      </section>
    </template>

    <!-- Organisation (company, association, public body, other) -->
    <template v-else-if="kind === 'organization'">
      <section aria-labelledby="org-heading" data-testid="owner-identity-block">
        <h2 id="org-heading" class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.company.title') }}</h2>
        <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.company.subtitle') }}</p>
        <div class="space-y-4">
          <div>
            <label for="companyName" class="label">{{ t('owner.create.wizard.company.registeredName') }} *</label>
            <input
              id="companyName"
              v-model="form.companyName"
              type="text"
              class="input"
              :class="{ 'input-error': errors.companyName }"
              :aria-invalid="!!errors.companyName"
              data-testid="owner-company-name"
            />
            <p v-if="errors.companyName" class="mt-1 text-sm text-red-600">{{ errors.companyName }}</p>
          </div>
          <div>
            <label for="ownerDisplayName" class="label">{{ t('ownerDirectory.displayName.label') }}</label>
            <input
              id="ownerDisplayName"
              v-model="form.displayName"
              type="text"
              class="input"
              :placeholder="derivedDisplayName"
              aria-describedby="ownerDisplayNameHint"
              data-testid="owner-display-name"
            />
            <p id="ownerDisplayNameHint" class="mt-1 text-xs text-gray-500">
              {{ derivedDisplayName ? t('ownerDirectory.displayName.placeholderHint', { name: derivedDisplayName }) : t('ownerDirectory.displayName.hint') }}
            </p>
          </div>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <LegalFormSelect
              id="ownerLegalForm"
              :model-value="form.legalForm"
              data-testid="owner-legal-form"
              @update:model-value="(v: string) => applyLegalFormChange(form, v)"
            />
            <!-- The kind of the legal form, when the country's rules name some (e.g. the kind of SCI) -->
            <LegalFormSubcategorySelect
              v-if="form.legalForm"
              id="ownerLegalFormSubcategory"
              v-model="form.taxpayerSubcategory"
              :legal-form="form.legalForm"
              testid="owner-legal-form-subcategory"
            />
          </div>
        </div>
      </section>
    </template>

    <!-- Estate -->
    <template v-else>
      <section aria-labelledby="estate-heading" data-testid="owner-identity-block">
        <h2 id="estate-heading" class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.estate.title') }}</h2>
        <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.estate.subtitle') }}</p>
        <label for="companyName" class="label">{{ t('owner.create.wizard.estate.label') }} *</label>
        <input
          id="companyName"
          v-model="form.companyName"
          type="text"
          class="input"
          :class="{ 'input-error': errors.companyName }"
          :aria-invalid="!!errors.companyName"
          :placeholder="t('owner.create.wizard.estate.labelPlaceholder')"
          data-testid="owner-company-name"
        />
        <p v-if="errors.companyName" class="mt-1 text-sm text-red-600">{{ errors.companyName }}</p>
        <button
          type="button"
          class="mt-2 text-sm font-medium text-primary-700 hover:text-primary-800 disabled:cursor-not-allowed disabled:text-gray-400"
          :disabled="!form.deceasedName.trim()"
          data-testid="owner-estate-fill-label"
          @click="fillEstateLabel"
        >
          {{ t('owner.create.wizard.estate.fillFromDeceased') }}
        </button>
        <div class="mt-4">
          <label for="ownerDisplayName" class="label">{{ t('ownerDirectory.displayName.label') }}</label>
          <input
            id="ownerDisplayName"
            v-model="form.displayName"
            type="text"
            class="input"
            :placeholder="derivedDisplayName"
            aria-describedby="ownerDisplayNameHint"
            data-testid="owner-display-name"
          />
          <p id="ownerDisplayNameHint" class="mt-1 text-xs text-gray-500">
            {{ derivedDisplayName ? t('ownerDirectory.displayName.placeholderHint', { name: derivedDisplayName }) : t('ownerDirectory.displayName.hint') }}
          </p>
        </div>
      </section>
    </template>

    <!-- Contact -->
    <section aria-labelledby="contact-heading">
      <h2 id="contact-heading" class="text-base font-semibold text-gray-900">
        {{ kind === 'estate' ? t('owner.create.wizard.estate.representativeContact') : t('owner.create.wizard.contact.title') }}
      </h2>
      <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.contact.subtitle') }}</p>

      <!-- Estate: the representative comes first, the contact is theirs -->
      <div v-if="kind === 'estate'" class="mb-4 grid grid-cols-1 gap-4 sm:grid-cols-[9rem_1fr]" data-testid="owner-legal-representative">
        <div>
          <label for="managerSalutation" class="label">{{ t('salutation.label') }}</label>
          <SalutationSelect id="managerSalutation" v-model="form.managerSalutation" data-testid="manager-salutation-select" />
        </div>
        <div>
          <label for="designatedContact" class="label">{{ t('owner.create.wizard.estate.representativeName') }} *</label>
          <input
            id="designatedContact"
            v-model="form.managerName"
            type="text"
            class="input"
            :class="{ 'input-error': errors.managerName }"
            :aria-invalid="!!errors.managerName"
            data-testid="designated-contact-input"
          />
          <p v-if="errors.managerName" class="mt-1 text-sm text-red-600">{{ errors.managerName }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="email" class="label">{{ emailLabel }} *</label>
          <input
            id="email"
            v-model="form.email"
            type="email"
            class="input"
            :class="{ 'input-error': errors.email }"
            :aria-invalid="!!errors.email"
            autocomplete="email"
            data-testid="owner-email"
          />
          <p v-if="errors.email" class="mt-1 text-sm text-red-600">{{ errors.email }}</p>
        </div>
        <div>
          <label for="phone" class="label">{{ t('owner.phone') }}</label>
          <PhoneInput id="phone" v-model="form.phone" @update:valid="(v: boolean) => emit('phone-validity', 'phone', v)" />
          <p v-if="errors.phone" class="mt-1 text-sm text-red-600" role="alert">{{ errors.phone }}</p>
        </div>
      </div>
      <OwnerDuplicateNotice :matches="emailMatches" kind="email" />
      <OwnerDuplicateNotice :matches="phoneMatches" kind="phone" />

      <div v-if="secondaryOpen" class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="secondaryPhone" class="label">{{ t('owner.create.secondaryPhone') }}</label>
          <PhoneInput id="secondaryPhone" v-model="form.secondaryPhone" @update:valid="(v: boolean) => emit('phone-validity', 'secondaryPhone', v)" />
        </div>
      </div>
      <button
        v-else
        type="button"
        class="mt-3 text-sm font-medium text-primary-700 hover:text-primary-800"
        data-testid="owner-add-phone"
        @click="secondaryOpen = true"
      >
        + {{ t('owner.create.wizard.contact.addPhone') }}
      </button>

      <div v-if="asksPostalAddress" class="mt-5" data-testid="owner-postal-address">
        <PostalAddressInput v-model="form.postalAddress" v-model:deferred="form.postalDeferred" :deferrable="allowDeferral" framed :show-preview="false" />
      </div>
    </section>

    <!-- Legal representative (company and other organisations) -->
    <section v-if="kind === 'organization'" aria-labelledby="rep-heading" data-testid="owner-legal-representative">
      <h2 id="rep-heading" class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.representative.title') }}</h2>
      <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.representative.subtitle') }}</p>
      <div class="grid grid-cols-1 gap-4" :class="capacityAvailable ? 'sm:grid-cols-[9rem_1fr_1fr]' : 'sm:grid-cols-[9rem_1fr]'">
        <div>
          <label for="managerSalutation" class="label">{{ t('salutation.label') }}</label>
          <SalutationSelect id="managerSalutation" v-model="form.managerSalutation" data-testid="manager-salutation-select" />
        </div>
        <div>
          <label for="designatedContact" class="label">{{ t('owner.create.wizard.representative.fullName') }} *</label>
          <input
            id="designatedContact"
            v-model="form.managerName"
            type="text"
            class="input"
            :class="{ 'input-error': errors.managerName }"
            :aria-invalid="!!errors.managerName"
            data-testid="designated-contact-input"
          />
          <p v-if="errors.managerName" class="mt-1 text-sm text-red-600">{{ errors.managerName }}</p>
        </div>
        <div v-if="capacityAvailable">
          <label for="managerCapacity" class="label">{{ t('representative_capacity.label') }}</label>
          <SelectMenu
            id="managerCapacity"
            v-model="form.managerCapacity"
            :options="capacityOptions"
            data-testid="manager-capacity-select"
          />
        </div>
      </div>
    </section>

    <!-- Deceased (estate) -->
    <section v-if="kind === 'estate'" aria-labelledby="deceased-heading">
      <h2 id="deceased-heading" class="text-base font-semibold text-gray-900">
        {{ t('owner.create.wizard.estate.deceasedTitle') }}
        <span class="ml-1 text-sm font-normal text-gray-500">({{ t('common.optional') }})</span>
      </h2>
      <p class="mb-3 mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.estate.deceasedSubtitle') }}</p>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-[9rem_1fr]">
        <div>
          <label for="deceasedSalutation" class="label">{{ t('salutation.label') }}</label>
          <SalutationSelect id="deceasedSalutation" v-model="form.deceasedSalutation" data-testid="deceased-salutation-select" />
        </div>
        <div>
          <label for="deceasedName" class="label">{{ t('owner.create.wizard.estate.deceasedName') }}</label>
          <input id="deceasedName" v-model="form.deceasedName" type="text" class="input" data-testid="owner-succession-deceased-name" />
        </div>
      </div>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="deathDate" class="label">{{ t('owner.create.wizard.estate.deathDate') }}</label>
          <input id="deathDate" v-model="form.deathDate" type="date" :max="today" class="input" data-testid="owner-succession-death-date" />
        </div>
        <div>
          <label for="heirCount" class="label">{{ t('owner.create.wizard.estate.heirCount') }}</label>
          <input id="heirCount" v-model="form.heirCount" type="number" min="1" step="1" inputmode="numeric" class="input" data-testid="owner-succession-heir-count" />
        </div>
      </div>
    </section>

    <!-- Designated contact (natural persons): collapsed until needed -->
    <section v-if="kind === 'person'" class="rounded-lg border border-gray-200" data-testid="owner-legal-representative">
      <button
        type="button"
        class="flex w-full items-center justify-between gap-3 px-4 py-3 text-left"
        :aria-expanded="designatedOpen"
        aria-controls="designated-contact-panel"
        data-testid="owner-designated-toggle"
        @click="designatedOpen = !designatedOpen"
      >
        <span class="flex items-center gap-2 text-sm font-semibold text-gray-900">
          <EnvelopeIcon class="h-5 w-5 text-gray-500" aria-hidden="true" />
          {{ t('owner.create.wizard.designated.title') }}
          <span class="rounded bg-gray-100 px-1.5 py-0.5 text-xs font-normal text-gray-600">{{ t('common.optional') }}</span>
        </span>
        <component :is="designatedOpen ? MinusIcon : PlusIcon" class="h-5 w-5 text-gray-500" aria-hidden="true" />
      </button>
      <div v-if="designatedOpen" id="designated-contact-panel" class="border-t border-gray-100 px-4 pb-4 pt-3">
        <p class="mb-3 text-sm text-gray-500">{{ t('owner.designatedContactHelp') }}</p>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-[9rem_1fr]">
          <div>
            <label for="managerSalutation" class="label">{{ t('salutation.label') }}</label>
            <SalutationSelect id="managerSalutation" v-model="form.managerSalutation" data-testid="manager-salutation-select" />
          </div>
          <div>
            <label for="designatedContact" class="label">{{ t('owner.designatedContact') }}</label>
            <input
              id="designatedContact"
              v-model="form.managerName"
              type="text"
              class="input"
              :placeholder="t('owner.designatedContactPlaceholder')"
              data-testid="designated-contact-input"
            />
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { EnvelopeIcon, MinusIcon, PlusIcon } from '@heroicons/vue/24/outline'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import PostalAddressInput from '@/shared/components/PostalAddressInput.vue'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { useRepresentativeCapacities } from '@/composables/useRepresentativeCapacities'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import LegalFormSubcategorySelect from '@/shared/components/LegalFormSubcategorySelect.vue'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import OwnerTypeCards from './OwnerTypeCards.vue'
import OwnerDuplicateNotice from './OwnerDuplicateNotice.vue'
import type { DuplicateMatch } from '../../composables/useOwnerDuplicates'
import { applyLegalFormChange, categoryKind, type OwnerWizardForm } from '../../utils/ownerWizard'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'

const form = defineModel<OwnerWizardForm>('form', { required: true })
withDefaults(
  defineProps<{
    errors: Record<string, string>
    categoryOptions: PartyCategoryOption[]
    emailMatches: DuplicateMatch[]
    phoneMatches: DuplicateMatch[]
    /** "Provide address later" is offered when creating an owner, not when editing one. */
    allowDeferral?: boolean
  }>(),
  { allowDeferral: true },
)
const emit = defineEmits<{
  (e: 'change-type', value: string): void
  (e: 'phone-validity', field: 'phone' | 'secondaryPhone', valid: boolean): void
}>()

const { t } = useI18n()
const kind = computed(() => categoryKind(form.value.ownerType))
const { options: capacityOptions, available: capacityAvailable } = useRepresentativeCapacities()
const { asks: asksPostal } = usePostalAddressSchema()
const asksPostalAddress = computed(() => asksPostal('owner', kind.value !== 'person'))
const emailLabel = computed(() => {
  if (kind.value === 'organization') return t('owner.create.wizard.company.email')
  if (kind.value === 'estate') return t('owner.create.wizard.estate.representativeEmail')
  return t('owner.email')
})
// What the list will show when no display name is given.
const derivedDisplayName = computed(() => {
  const legal = form.value.companyName.trim()
  const name = ownerDisplayName({ company_name: legal })
  return legal ? name : ''
})
const today = new Date().toISOString().slice(0, 10)

const secondaryOpen = ref(!!form.value.secondaryPhone)
const designatedOpen = ref(!!form.value.managerName)
watch(
  () => form.value.secondaryPhone,
  (v) => v && (secondaryOpen.value = true),
)
watch(
  () => form.value.managerName,
  (v) => v && (designatedOpen.value = true),
)
// The designated-contact row follows the category: a new person starts collapsed.
watch(
  () => form.value.ownerType,
  () => {
    designatedOpen.value = !!form.value.managerName
  },
)

function fillEstateLabel() {
  const name = form.value.deceasedName.trim()
  if (name) form.value.companyName = t('owner.create.wizard.estate.labelTemplate', { name })
}
</script>
