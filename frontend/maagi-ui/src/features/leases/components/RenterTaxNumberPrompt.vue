<template>
  <div v-if="visible" class="text-sm" data-testid="renter-tax-number-prompt">
    <p v-if="taxNumber" class="text-gray-700" data-testid="renter-tax-number-known">
      {{ field.label.value }} : <span class="font-mono">{{ taxNumber }}</span>
    </p>
    <form v-else class="flex flex-wrap items-end gap-3" @submit.prevent="save">
      <div class="min-w-[14rem]">
        <TaxNumberInput :id="inputId" v-model="draft" testid="renter-tax-number" />
      </div>
      <button
        type="submit"
        class="btn-primary text-sm"
        :disabled="saving || !draft.trim() || !field.isValid(draft)"
        data-testid="renter-tax-number-save"
      >
        {{ t('tax_number.save') }}
      </button>
    </form>
    <p v-if="errorMessage" class="mt-2 text-sm text-red-600" role="alert">{{ errorMessage }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import TaxNumberInput from '@/shared/components/TaxNumberInput.vue'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'
import { renterService } from '@/services/renterService'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { normalizePartyCategory } from '@/utils/partyCategory'
import { useToast } from '@/composables/useToast'

const props = withDefaults(defineProps<{ renterId: string | null | undefined; inputId?: string }>(), {
  inputId: 'withholding-renter-tax-number',
})
const emit = defineEmits<{ (e: 'saved', taxNumber: string): void; (e: 'known', hasTaxNumber: boolean): void }>()

const { t } = useI18n()
const toast = useToast()
const field = useTaxNumberField()

const taxNumber = ref('')
const renterType = ref('')
const loaded = ref(false)
const draft = ref('')
const saving = ref(false)
const errorMessage = ref('')

// A private individual never carries a tax number.
const visible = computed(() => !!props.renterId && loaded.value && normalizePartyCategory(renterType.value) !== 'individual')

watch(
  () => props.renterId,
  async (id) => {
    loaded.value = false
    taxNumber.value = ''
    draft.value = ''
    errorMessage.value = ''
    if (!id) return
    try {
      const r = await renterService.getRenter(id)
      taxNumber.value = r.tax_number || ''
      renterType.value = r.renter_type || ''
      loaded.value = true
      // 'known' tells whether the renter's tax number stops nothing: recorded, or not asked of a
      // private individual (who never withholds).
      emit('known', !!taxNumber.value || normalizePartyCategory(renterType.value) === 'individual')
    } catch {
      loaded.value = false
    }
  },
  { immediate: true },
)

async function save() {
  if (!props.renterId) return
  saving.value = true
  errorMessage.value = ''
  try {
    const value = normalizeTaxNumber(draft.value)
    await renterService.setTaxNumber(props.renterId, value)
    taxNumber.value = value
    toast.success(t('tax_number.saved'))
    emit('saved', value)
    emit('known', true)
  } catch (err) {
    errorMessage.value = apiErrorMessage(err, t, 'tax_number.saveFailed')
  } finally {
    saving.value = false
  }
}
</script>
