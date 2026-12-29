<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-end justify-center px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <div class="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75" @click="$emit('close')"></div>

      <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
        <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
          <div class="sm:flex sm:items-start">
            <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 sm:mx-0 sm:h-10 sm:w-10">
              <UsersIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left flex-1">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                Add New Property Owner
              </h3>
              <div class="mt-2">
                <p class="text-sm text-gray-500">
                  Create a new property owner that can be assigned to properties.
                </p>
              </div>
              
              <!-- Owner Form -->
              <form @submit.prevent="handleSubmit" class="mt-4 space-y-4">
                <!-- Owner Type -->
                <div>
                  <label class="label">{{ t('party_categories.label') }} *</label>
                  <PartyCategorySelect v-model="form.ownerType" role="owner" required />
                </div>

                <LegalFormSelect
                  v-if="isOrganizationCategory(form.ownerType)"
                  id="ownerLegalForm"
                  v-model="form.legalForm"
                  data-testid="owner-legal-form"
                />

                <!-- Names -->
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="label">{{ isOrganizationCategory(form.ownerType) ? 'Company Name' : 'First Name' }} *</label>
                    <input 
                      v-model="form.firstName" 
                      type="text" 
                      class="input" 
                      :placeholder="isOrganizationCategory(form.ownerType) ? 'Company Name' : 'First Name'"
                      required 
                    />
                  </div>
                  <div v-if="!isOrganizationCategory(form.ownerType)">
                    <label class="label">Last Name *</label>
                    <input v-model="form.lastName" type="text" class="input" placeholder="Last Name" required />
                  </div>
                </div>

                <!-- Contact -->
                <div>
                  <label class="label">Email *</label>
                  <input v-model="form.email" type="email" class="input" placeholder="email@example.com" required />
                </div>
                
                <div>
                  <label for="owner-phone" class="label" data-testid="owner-phone-label">
                    {{ phoneLabel }} <span v-if="phoneRequired">*</span>
                  </label>
                  <PhoneInput
                    id="owner-phone"
                    v-model="form.phoneNumber"
                    :default-dial-code="defaultDialCode"
                    :required="phoneRequired"
                    hint-id="owner-phone-hint"
                    @update:valid="phoneValid = $event"
                  />
                  <p
                    v-if="phoneHint"
                    id="owner-phone-hint"
                    class="mt-1 text-xs text-gray-500 italic"
                    data-testid="owner-phone-hint"
                  >
                    {{ phoneHint }}
                  </p>
                </div>

                <!-- Address -->
                <div>
                  <label class="label">Address</label>
                  <textarea v-model="form.address" class="input" rows="2" placeholder="Street address"></textarea>
                </div>
              </form>
            </div>
          </div>
        </div>
        
        <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
          <button
            @click="handleSubmit"
            :disabled="!isFormValid || isCreating"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-primary-600 text-base font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="!isCreating">Create Owner</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Creating...
            </span>
          </button>
          <button
            @click="$emit('close')"
            :disabled="isCreating"
            class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { UsersIcon } from '@heroicons/vue/24/outline'
import { customizationsApi, type UISchema } from '@/services/customizationsApi'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import PartyCategorySelect from '@/shared/components/PartyCategorySelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import { isOrganizationCategory } from '@/utils/partyCategory'

interface Emits {
  close: []
  'owner-created': [owner: any]
}

const emit = defineEmits<Emits>()

const { t } = useI18n()

const form = ref({
  ownerType: 'individual',
  legalForm: '',
  firstName: '',
  lastName: '',
  email: '',
  phoneNumber: '',
  address: ''
})

// ─── Country-adaptive phone field (item #4) ──────────────────────────────────
//
// Fetches the tenant's `phone` UI schema on mount. When the pack contributes,
// the field's label + hint come from the pack's label_key + hint_key
// (localized via country_forms.json). When it doesn't, we fall back to the
// legacy hardcoded label + placeholder. Failure to load = fallback (best-
// effort, non-blocking).
const phoneSchema = ref<UISchema | null>(null)
const defaultDialCode = ref('')

onMounted(async () => {
  // Kick off both requests in parallel — the schema drives label/hint,
  // the dial code seeds the PhoneInput's country picker default. Either
  // one failing is non-fatal: the PhoneInput still renders and defaults
  // to International, and the legacy label falls back.
  const [schemaResult, dialCodeResult] = await Promise.allSettled([
    customizationsApi.getUISchema('phone'),
    customizationsApi.getDefaultDialCode(),
  ])
  if (schemaResult.status === 'fulfilled') {
    phoneSchema.value = schemaResult.value
  }
  if (dialCodeResult.status === 'fulfilled') {
    defaultDialCode.value = dialCodeResult.value
  }
})

function tOr(key: string | undefined, fallback: string): string {
  if (!key) return fallback
  const v = t(key)
  return v === key ? fallback : v
}

const phoneField = computed(() => {
  const s = phoneSchema.value
  if (!s || s.empty || s.fields.length === 0) return null
  return s.fields.find(f => f.key === 'phone') ?? null
})

const phoneLabel = computed(() => {
  const f = phoneField.value
  if (!f) return 'Phone Number' // legacy hardcoded
  return tOr(f.labelKey, 'Phone Number')
})

const phoneHint = computed(() => {
  const f = phoneField.value
  if (!f?.hintKey) return null
  const v = tOr(f.hintKey, '')
  return v || null
})

const phoneRequired = computed(() => {
  const f = phoneField.value
  // Legacy behaviour was required; preserve unless the pack explicitly opts out.
  if (!f) return true
  return f.required
})

const phonePlaceholder = computed(() => {
  // Placeholder stays hardcoded in the legacy branch; when the pack
  // contributes a schema we drop it in favour of the pack's hint (below
  // the input) — country-picker widget in the next PR will replace this
  // with the pack's dial code + local example.
  return phoneField.value ? '' : '+1 555-0123'
})

const isCreating = ref(false)

// The save button sits outside the <form>, so the phone's validity is tracked here.
const phoneValid = ref(true)

const isFormValid = computed(() => {
  return phoneValid.value && form.value.ownerType !== '' &&
         form.value.firstName.trim() !== '' &&
         (isOrganizationCategory(form.value.ownerType) || form.value.lastName.trim() !== '') &&
         form.value.email.trim() !== '' &&
         form.value.phoneNumber.trim() !== ''
})

async function handleSubmit() {
  if (!isFormValid.value) return
  
  isCreating.value = true
  
  try {
    // Simulate API call - in real app, this would call the owner store
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    const newOwner = {
      id: Date.now().toString(), // Generate temporary ID
      firstName: form.value.firstName,
      lastName: form.value.lastName || '',
      email: form.value.email,
      phoneNumber: form.value.phoneNumber,
      address: form.value.address,
      ownerType: form.value.ownerType,
      legalForm: isOrganizationCategory(form.value.ownerType) ? form.value.legalForm : ''
    }
    
    emit('owner-created', newOwner)
  } catch (error) {
    console.error('Failed to create owner:', error)
  } finally {
    isCreating.value = false
  }
}
</script>