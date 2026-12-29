<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-center justify-center p-4" data-testid="owner-postal-address-dialog">
      <div class="absolute inset-0 bg-gray-900/40" aria-hidden="true" @click="emit('close')" />
      <div
        role="dialog"
        aria-modal="true"
        :aria-label="t('country_forms.postal_address.complete')"
        class="relative max-h-full w-full max-w-xl overflow-y-auto rounded-xl bg-white p-6 shadow-xl"
        @keydown.esc.stop="emit('close')"
      >
        <h2 class="text-lg font-semibold text-gray-900">{{ t('country_forms.postal_address.complete') }}</h2>
        <p class="mt-1 text-sm text-gray-500">{{ t('country_forms.postal_address.complete_hint') }}</p>
        <form class="mt-4" novalidate @submit.prevent="save">
          <PostalAddressInput v-model="address" />
          <p v-if="error" class="mt-3 text-sm text-red-600" role="alert" data-testid="owner-postal-address-error">{{ error }}</p>
          <div class="mt-6 flex justify-end gap-3">
            <button type="button" class="btn-outline" data-testid="owner-postal-address-cancel" @click="emit('close')">{{ t('owner.cancel') }}</button>
            <button type="submit" class="btn-primary" :disabled="saving || !address" data-testid="owner-postal-address-save">
              {{ t('country_forms.postal_address.save') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
/**
 * Adds or corrects the postal address of an existing owner (PATCH /owners/{id}). Used from the owner page
 * when the address is still pending.
 */
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import PostalAddressInput from '@/shared/components/PostalAddressInput.vue'
import { useOwnerStore } from '@/stores/owner'
import { useToast } from '@/composables/useToast'
import type { PostalAddress } from '@/utils/postalAddress'

const props = defineProps<{ open: boolean; ownerId: string; initial?: PostalAddress | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()

const { t } = useI18n()
const toast = useToast()
const ownerStore = useOwnerStore()
const address = ref<PostalAddress | null>(null)
const saving = ref(false)
const error = ref('')

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    address.value = props.initial ? { ...props.initial, fields: { ...props.initial.fields } } : null
    error.value = ''
  },
  { immediate: true },
)

async function save() {
  if (!address.value) return
  saving.value = true
  error.value = ''
  try {
    const updated = await ownerStore.updateOwner(props.ownerId, { postalAddress: address.value })
    if (!updated) {
      error.value = t('country_forms.postal_address.save_failed')
      return
    }
    toast.success(t('country_forms.postal_address.saved'))
    emit('saved')
    emit('close')
  } catch {
    error.value = t('country_forms.postal_address.save_failed')
  } finally {
    saving.value = false
  }
}
</script>
