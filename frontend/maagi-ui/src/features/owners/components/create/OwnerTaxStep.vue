<template>
  <div class="space-y-8">
    <section aria-labelledby="tax-profile-heading">
      <h2 id="tax-profile-heading" class="text-lg font-semibold text-gray-900">{{ profileTitle }}</h2>

      <div class="mt-4 flex items-center gap-3">
        <span class="flex h-11 w-11 flex-none items-center justify-center rounded-lg bg-primary-50 text-primary-700">
          <component :is="kind === 'person' ? UserIcon : BuildingOffice2Icon" class="h-6 w-6" aria-hidden="true" />
        </span>
        <div class="min-w-0">
          <p class="truncate font-semibold text-gray-900" data-testid="owner-tax-owner-name">{{ ownerName || t('owner.create.wizard.preview.unnamed') }}</p>
          <p class="truncate text-xs text-gray-500">{{ categoryLabel }}</p>
        </div>
      </div>

      <div class="mt-5 max-w-md">
        <TaxNumberInput
          id="ownerTaxNumber"
          v-model="form.taxId"
          testid="owner-tax-number"
          :placeholder="current?.taxLast4 ? t('tax_number.leaveBlank') : ''"
          :disabled="removeTax"
        />
        <!-- On the edit page the stored number is only shown masked; it can be replaced or removed. -->
        <div v-if="current?.taxLast4" class="mt-1 flex items-center gap-3 text-xs text-gray-500">
          <span data-testid="owner-tax-number-current">{{ t('tax_number.current', { value: '••••' + current.taxLast4 }) }}</span>
          <button
            v-if="!removeTax"
            type="button"
            class="text-red-600 hover:underline"
            data-testid="owner-tax-number-remove"
            @click="removeTaxNumber"
          >{{ t('tax_number.remove') }}</button>
          <template v-else>
            <span class="text-amber-700">{{ t('tax_number.removed') }}</span>
            <button type="button" class="text-primary-600 hover:underline" @click="removeTax = false">{{ t('tax_number.undoRemove') }}</button>
          </template>
        </div>
      </div>
      <p v-if="kind === 'estate'" class="mt-2 text-sm text-gray-500">{{ t('owner.create.wizard.tax.estateNote') }}</p>
    </section>

    <section class="border-t border-gray-100 pt-6" aria-labelledby="identification-heading" data-testid="owner-identification">
      <h2 id="identification-heading" class="flex items-center gap-2 text-base font-semibold text-gray-900">
        <IdentificationIcon class="h-5 w-5 text-gray-500" aria-hidden="true" />
        {{ kind === 'person' ? t('owner.create.wizard.tax.idTitlePerson') : t('owner.create.wizard.tax.idTitle') }}
        <span class="text-sm font-normal text-gray-500">({{ t('common.optional') }})</span>
        <span v-if="current" class="ml-auto flex items-center text-xs font-normal text-amber-600">
          <LockClosedIcon class="mr-1 h-4 w-4" aria-hidden="true" />
          {{ t('owner.sensitiveInfo') }}
        </span>
      </h2>
      <p class="mt-1 text-sm text-gray-500">{{ current ? t('owner.identityDocumentsEditDescription') : t('owner.identityDocumentsDescription') }}</p>
      <!-- The identification belongs to the person named here, not to the organisation -->
      <p v-if="kind !== 'person'" class="mt-3 text-sm font-medium text-gray-800" data-testid="owner-tax-representative-name">
        {{ t('owner.create.wizard.tax.idFor', { name: representativeName || t('owner.create.wizard.tax.representativeFallback') }) }}
      </p>

      <div class="mt-4 space-y-3">
        <div
          v-for="(row, index) in rows"
          :key="row"
          class="grid grid-cols-1 items-end gap-4 sm:grid-cols-[14rem_1fr_auto]"
        >
          <div>
            <label :for="`idType-${index}`" class="label">{{ t('owner.create.wizard.tax.docType') }}</label>
            <SelectMenu
              :id="`idType-${index}`"
              :model-value="row"
              :options="typesFor(row).map((k) => ({ value: k, label: typeLabel(k) }))"
              :data-testid="`owner-id-type-${index}`"
              @update:model-value="(v: string) => changeRowType(index, v as IdKind)"
            />
          </div>
          <div>
            <label :for="`idNumber-${index}`" class="label">{{ t('owner.create.wizard.tax.docNumber') }}</label>
            <input
              :id="`idNumber-${index}`"
              :value="valueOf(row)"
              type="text"
              class="input"
              autocomplete="off"
              :placeholder="currentOf(row) ? t('owner.leaveBlankToKeep') : t('owner.create.wizard.tax.docNumberPlaceholder')"
              :data-testid="row === 'national_id' ? 'national-id-input' : 'passport-number-input'"
              @input="setValue(row, ($event.target as HTMLInputElement).value)"
            />
            <p v-if="currentOf(row)" class="mt-1 text-xs text-gray-500">{{ t('owner.currentValue') }}: {{ currentOf(row) }}</p>
          </div>
          <button
            v-if="rows.length > 1"
            type="button"
            class="h-11 px-2 text-sm text-red-600 hover:text-red-800"
            :data-testid="`owner-id-remove-${index}`"
            @click="removeRow(index)"
          >
            {{ t('owner.create.wizard.tax.removeDocument') }}
          </button>
        </div>
      </div>

      <button
        v-if="rows.length < 2"
        type="button"
        class="mt-3 text-sm font-medium text-primary-700 hover:text-primary-800"
        data-testid="owner-id-add"
        @click="addRow"
      >
        + {{ t('owner.create.wizard.tax.addDocument') }}
      </button>

      <p v-if="current" class="mt-4 flex items-start gap-2 rounded-md border border-amber-200 bg-amber-50 p-3 text-xs text-amber-700">
        <ExclamationTriangleIcon class="h-4 w-4 flex-none" aria-hidden="true" />
        {{ t('owner.identityDocumentsWarning') }}
      </p>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingOffice2Icon, ExclamationTriangleIcon, IdentificationIcon, LockClosedIcon, UserIcon } from '@heroicons/vue/24/outline'
import TaxNumberInput from '@/shared/components/TaxNumberInput.vue'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { categoryKind, type OwnerWizardForm } from '../../utils/ownerWizard'

type IdKind = 'national_id' | 'passport'

const form = defineModel<OwnerWizardForm>('form', { required: true })
/** The tax number is being removed (edit page only). */
const removeTax = defineModel<boolean>('removeTax', { default: false })
const props = defineProps<{
  ownerName: string
  representativeName: string
  categoryLabel: string
  /** Edit page: what is stored, masked. A blank field keeps it. */
  current?: { taxLast4?: string; nationalId?: string; passportNumber?: string }
}>()

const { t } = useI18n()
const kind = computed(() => categoryKind(form.value.ownerType))
const profileTitle = computed(() => {
  switch (form.value.ownerType) {
    case 'individual':
    case 'individual_enterprise':
      return t('owner.create.wizard.tax.profilePerson')
    case 'company':
      return t('owner.create.wizard.tax.profileCompany')
    case 'succession':
      return t('owner.create.wizard.tax.profileEstate')
    default:
      return t('owner.create.wizard.tax.profileOrganization')
  }
})

// One document row to start; a second only when another identity document is available.
const hasNational = !!(form.value.nationalId || props.current?.nationalId)
const hasPassport = !!(form.value.passportNumber || props.current?.passportNumber)
const rows = ref<IdKind[]>(
  hasNational && hasPassport ? ['national_id', 'passport'] : hasPassport ? ['passport'] : ['national_id'],
)

const currentOf = (row: IdKind) => (row === 'national_id' ? props.current?.nationalId : props.current?.passportNumber) || ''
function removeTaxNumber() {
  removeTax.value = true
  form.value.taxId = ''
}

const typeLabel = (k: IdKind) => (k === 'national_id' ? t('owner.nationalId') : t('owner.passportNumber'))
const typesFor = (row: IdKind): IdKind[] => {
  const other = rows.value.find((r) => r !== row)
  return (['national_id', 'passport'] as IdKind[]).filter((k) => k === row || k !== other)
}
const valueOf = (row: IdKind) => (row === 'national_id' ? form.value.nationalId : form.value.passportNumber)
function setValue(row: IdKind, value: string) {
  if (row === 'national_id') form.value.nationalId = value
  else form.value.passportNumber = value
}
function changeRowType(index: number, next: IdKind) {
  const prev = rows.value[index]
  if (prev === next) return
  const carried = valueOf(prev)
  setValue(prev, '')
  rows.value[index] = next
  setValue(next, carried)
}
function addRow() {
  const missing: IdKind = rows.value.includes('national_id') ? 'passport' : 'national_id'
  rows.value.push(missing)
}
function removeRow(index: number) {
  const [removed] = rows.value.splice(index, 1)
  setValue(removed, '')
}
</script>
