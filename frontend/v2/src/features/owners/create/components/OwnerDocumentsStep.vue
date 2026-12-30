<script setup lang="ts">
import { computed, ref } from 'vue'
import { Building2, IdCard, Plus, Trash2, User } from '@lucide/vue'
import { useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormFieldControl from '@/components/FormFieldControl.vue'
import FormSection from '@/components/FormSection.vue'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useWizardValues } from '../composables/useWizardValues'
import { ownerKind, wizardOwnerName, withSalutation } from '../wizard'

/**
 * Documents & tax (maagi-ui's OwnerTaxStep): the owner's tax number, and up
 * to two identity documents, a national ID and a passport. For an
 * organisation or an estate they are the representative's.
 */
/** Editing: identity numbers cannot be changed here, and a blank tax number keeps the stored one. */
defineProps<{ editing?: boolean; /** The stored tax number's last four characters. */ currentTax?: string }>()

const { t } = useI18n()
const values = useWizardValues()
const kind = computed(() => ownerKind(values.value.owner_type))

type IdField = 'national_id' | 'passport_number'
const ID_FIELDS: IdField[] = ['national_id', 'passport_number']
const setters: Record<IdField, (value: string) => void> = {
  national_id: useSetFieldValue<string>('national_id'),
  passport_number: useSetFieldValue<string>('passport_number'),
}
const rows = ref<IdField[]>(
  values.value.national_id && values.value.passport_number
    ? ['national_id', 'passport_number']
    : values.value.passport_number
      ? ['passport_number']
      : ['national_id'],
)

const ownerName = computed(() => wizardOwnerName(values.value, t) || t('owners.wizard.preview.unnamed'))
const representative = computed(
  () =>
    withSalutation(values.value.manager_salutation, values.value.manager_name, t) ||
    t('owners.wizard.documents.representativeFallback'),
)
const profileTitle = computed(() =>
  t(`owners.wizard.documents.profile.${kind.value === 'person' ? 'person' : values.value.owner_type === 'succession' ? 'estate' : 'organization'}`),
)
const typesFor = (row: IdField) => {
  const other = rows.value.find((r) => r !== row)
  return ID_FIELDS.filter((field) => field === row || field !== other)
}

function changeType(index: number, next: unknown) {
  const previous = rows.value[index]
  if (!previous || typeof next !== 'string' || next === previous) return
  const carried = values.value[previous] ?? ''
  setters[previous]('')
  rows.value[index] = next as IdField
  setters[next as IdField](carried)
}
function addRow() {
  rows.value.push(rows.value.includes('national_id') ? 'passport_number' : 'national_id')
}
function removeRow(index: number) {
  const [removed] = rows.value.splice(index, 1)
  if (removed) setters[removed]('')
}
const d = (key: string, params?: Record<string, unknown>) =>
  t(`owners.wizard.documents.${key}`, params ?? {})
</script>

<template>
  <FormSection :title="profileTitle">
    <div class="flex items-center gap-3">
      <span class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
        <component :is="kind === 'person' ? User : Building2" class="size-5" aria-hidden="true" />
      </span>
      <div class="min-w-0">
        <p class="truncate font-medium" data-testid="owner-documents-name">{{ ownerName }}</p>
        <p class="truncate text-xs text-muted-foreground">{{ t(`owners.types.${values.owner_type}`) }}</p>
      </div>
    </div>
    <FormFieldControl
      name="tax_id"
      :label="t('owners.form.fields.taxId')"
      :description="
        editing && currentTax ? d('taxHintCurrent', { last4: currentTax }) : d('taxHint')
      "
      class="max-w-md"
    />
    <p v-if="kind === 'estate'" class="text-sm text-muted-foreground">{{ d('estateNote') }}</p>
  </FormSection>

  <FormSection
    v-if="!editing"
    :title="d(kind === 'person' ? 'idTitlePerson' : 'idTitle')"
    :description="d('idSubtitle')"
    data-testid="owner-identification"
  >
    <p v-if="kind !== 'person'" class="text-sm font-medium" data-testid="owner-id-for">
      {{ d('idFor', { name: representative }) }}
    </p>
    <div
      v-for="(row, index) in rows"
      :key="row"
      class="grid items-start gap-4 sm:grid-cols-[14rem_1fr_auto]"
    >
      <div class="grid gap-2">
        <Label :for="`owner-id-type-${index}`">{{ d('docType') }}</Label>
        <Select :model-value="row" @update:model-value="changeType(index, $event)">
          <SelectTrigger :id="`owner-id-type-${index}`" class="w-full" :data-testid="`owner-id-type-${index}`">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="field in typesFor(row)" :key="field" :value="field">
              {{ t(`owners.form.fields.${field === 'national_id' ? 'nationalId' : 'passport'}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <FormField v-slot="{ componentField }" :name="row">
        <FormItem>
          <FormLabel>{{ d('docNumber') }}</FormLabel>
          <FormControl>
            <Input v-bind="componentField" autocomplete="off" :data-testid="`field-${row}`" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <Button type="button"
        v-if="rows.length > 1"
        variant="ghost"
        size="icon"
        class="sm:mt-5.5"
        :aria-label="d('removeDocument')"
        :data-testid="`owner-id-remove-${index}`"
        @click="removeRow(index)"
      >
        <Trash2 aria-hidden="true" />
      </Button>
    </div>
    <Button type="button"
      v-if="rows.length < 2"
      variant="ghost"
      size="sm"
      class="-ml-2 w-fit"
      data-testid="owner-id-add"
      @click="addRow"
    >
      <Plus aria-hidden="true" />
      {{ d('addDocument') }}
    </Button>
    <p class="flex items-center gap-2 text-xs text-muted-foreground">
      <IdCard class="size-4" aria-hidden="true" />
      {{ d('privacy') }}
    </p>
  </FormSection>
</template>
