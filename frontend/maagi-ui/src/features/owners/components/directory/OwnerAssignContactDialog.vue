<template>
  <DsDialog :open="open" :close-label="t('common.close')" :title="t('ownerDirectory.assign.title')" :subtitle="t('ownerDirectory.assign.subtitle', { count: owners.length }, owners.length)" testid="owner-assign-dialog" @close="emit('close')">
    <form id="assign-contact-form" class="space-y-4" novalidate @submit.prevent="submit">
      <div class="flex gap-3">
        <div class="w-28 flex-none">
          <label for="assignSalutation" class="label">{{ t('owner.representatives.form.salutation') }}</label>
          <SalutationSelect id="assignSalutation" v-model="form.salutation" class="input" data-testid="assign-salutation" />
        </div>
        <div class="min-w-0 flex-1">
          <label for="assignName" class="label">{{ t('owner.representatives.form.fullName') }} *</label>
          <input id="assignName" v-model="form.full_name" type="text" class="input min-h-[44px]" required data-testid="assign-name" :aria-invalid="showError" />
        </div>
      </div>
      <div>
        <label for="assignPhone" class="label">{{ t('owner.representatives.form.phone') }}</label>
        <PhoneInput id="assignPhone" v-model="form.phone" />
      </div>
      <p v-if="showError" class="text-sm text-red-600" role="alert">{{ t('ownerDirectory.assign.nameRequired') }}</p>

      <div class="rounded-lg bg-gray-50 p-3 text-sm" data-testid="assign-preview">
        <p class="font-semibold text-gray-900">{{ t('ownerDirectory.assign.preview') }}</p>
        <ul class="mt-1 space-y-0.5 text-gray-700">
          <li v-for="o in previewOwners" :key="o.id" class="break-words">
            {{ nameOf(o) }}
            <span v-if="alreadyHas(o)" class="text-gray-500">· {{ t('ownerDirectory.reasons.alreadyContact') }}</span>
          </li>
        </ul>
        <p v-if="owners.length > previewOwners.length" class="mt-1 text-gray-500">{{ t('ownerDirectory.assign.more', { count: owners.length - previewOwners.length }) }}</p>
      </div>
    </form>
    <template #footer>
      <DsButton variant="secondary" @click="emit('close')">{{ t('common.cancel') }}</DsButton>
      <DsButton type="submit" form="assign-contact-form" data-testid="assign-submit">{{ t('ownerDirectory.assign.submit') }}</DsButton>
    </template>
  </DsDialog>
</template>

<script setup lang="ts">
/** Assign contact: one person becomes the primary contact of every selected owner. */
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import type { DirectoryOwner } from '../../utils/ownerDirectory'
import { DsButton, DsDialog } from '@/shared/components/ds'

export interface AssignContactInput {
  salutation: string
  full_name: string
  phone: string
}

const props = defineProps<{ open: boolean; owners: DirectoryOwner[] }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'submit', input: AssignContactInput): void }>()

const { t } = useI18n()
const form = reactive<AssignContactInput>({ salutation: '', full_name: '', phone: '' })
const showError = ref(false)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      form.salutation = ''
      form.full_name = ''
      form.phone = ''
      showError.value = false
    }
  },
)

const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)
const previewOwners = computed(() => props.owners.slice(0, 5))
const alreadyHas = (o: DirectoryOwner) =>
  !!form.full_name.trim() && (o.primary_contact?.full_name ?? '').trim().toLowerCase() === form.full_name.trim().toLowerCase()

function submit() {
  if (!form.full_name.trim()) {
    showError.value = true
    return
  }
  emit('submit', { salutation: form.salutation, full_name: form.full_name.trim(), phone: form.phone })
}
</script>
