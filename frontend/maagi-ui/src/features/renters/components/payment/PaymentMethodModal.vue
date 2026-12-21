<template>
  <TransitionRoot 
    as="template" 
    :show="visible"
    enter="duration-300 ease-out"
    enter-from="opacity-0"
    enter-to="opacity-100"
    leave="duration-200 ease-in"
    leave-from="opacity-100"
    leave-to="opacity-0"
  >
    <Dialog as="div" class="relative z-50" @close="handleCancel">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-md transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="flex items-center justify-between mb-6">
                <div>
                  <DialogTitle as="h3" class="text-lg font-medium text-gray-900">
                    {{ method ? $t('renter.payment.methods.editMethod') : $t('renter.payment.methods.addMethod') }}
                  </DialogTitle>
                  <p class="mt-1 text-sm text-gray-500">
                    {{ $t('renter.payment.methods.methodFormDescription') }}
                  </p>
                </div>
                <button
                  @click="handleCancel"
                  class="rounded-md text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="space-y-6">
                <!-- Payment Method Type -->
                <div>
                  <label for="method-type" class="block text-sm font-medium text-gray-700 mb-2">
                    {{ $t('renter.payment.methods.methodType') }}
                  </label>
                  <select
                    id="method-type"
                    v-model="formData.method"
                    :disabled="!!method"
                    required
                    class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500 disabled:bg-gray-100"
                    :class="{ 'border-red-300': errors.method }"
                  >
                    <option value="">{{ $t('renter.payment.methods.selectType') }}</option>
                    <option value="card">{{ $t('renter.payment.methods.card') }}</option>
                    <option value="bank_transfer">{{ $t('renter.payment.methods.bankTransfer') }}</option>
                    <option value="orange_money">{{ $t('renter.payment.methods.orangeMoney') }}</option>
                    <option value="wave">{{ $t('renter.payment.methods.wave') }}</option>
                    <option value="mtn_momo">{{ $t('renter.payment.methods.mtnMomo') }}</option>
                  </select>
                  <p v-if="errors.method" class="mt-1 text-xs text-red-600">{{ errors.method }}</p>
                </div>

                <!-- Card Fields -->
                <template v-if="formData.method === 'card'">
                  <div>
                    <label for="card-number" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.cardNumber') }}
                    </label>
                    <input
                      id="card-number"
                      v-model="formData.card_number"
                      type="text"
                      maxlength="19"
                      pattern="[0-9\s]{13,19}"
                      required
                      @input="formatCardNumber"
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.card_number }"
                      placeholder="1234 5678 9012 3456"
                    />
                    <p v-if="errors.card_number" class="mt-1 text-xs text-red-600">{{ errors.card_number }}</p>
                  </div>

                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label for="expiry" class="block text-sm font-medium text-gray-700 mb-2">
                        {{ $t('renter.payment.methods.expiry') }}
                      </label>
                      <input
                        id="expiry"
                        v-model="formData.expiry"
                        type="text"
                        maxlength="5"
                        pattern="[0-9]{2}/[0-9]{2}"
                        required
                        @input="formatExpiry"
                        class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                        :class="{ 'border-red-300': errors.expiry }"
                        placeholder="MM/YY"
                      />
                      <p v-if="errors.expiry" class="mt-1 text-xs text-red-600">{{ errors.expiry }}</p>
                    </div>

                    <div>
                      <label for="cvv" class="block text-sm font-medium text-gray-700 mb-2">
                        {{ $t('renter.payment.methods.cvv') }}
                      </label>
                      <input
                        id="cvv"
                        v-model="formData.cvv"
                        type="text"
                        maxlength="4"
                        pattern="[0-9]{3,4}"
                        required
                        class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                        :class="{ 'border-red-300': errors.cvv }"
                        placeholder="123"
                      />
                      <p v-if="errors.cvv" class="mt-1 text-xs text-red-600">{{ errors.cvv }}</p>
                    </div>
                  </div>

                  <div>
                    <label for="card-name" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.cardholderName') }}
                    </label>
                    <input
                      id="card-name"
                      v-model="formData.cardholder_name"
                      type="text"
                      required
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.cardholder_name }"
                      placeholder="John Doe"
                    />
                    <p v-if="errors.cardholder_name" class="mt-1 text-xs text-red-600">{{ errors.cardholder_name }}</p>
                  </div>
                </template>

                <!-- Bank Transfer Fields -->
                <template v-else-if="formData.method === 'bank_transfer'">
                  <div>
                    <label for="account-name" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.accountName') }}
                    </label>
                    <input
                      id="account-name"
                      v-model="formData.account_name"
                      type="text"
                      required
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.account_name }"
                    />
                    <p v-if="errors.account_name" class="mt-1 text-xs text-red-600">{{ errors.account_name }}</p>
                  </div>

                  <div>
                    <label for="account-number" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.accountNumber') }}
                    </label>
                    <input
                      id="account-number"
                      v-model="formData.account_number"
                      type="text"
                      required
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.account_number }"
                    />
                    <p v-if="errors.account_number" class="mt-1 text-xs text-red-600">{{ errors.account_number }}</p>
                  </div>

                  <div>
                    <label for="routing-number" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.routingNumber') }}
                    </label>
                    <input
                      id="routing-number"
                      v-model="formData.routing_number"
                      type="text"
                      required
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.routing_number }"
                    />
                    <p v-if="errors.routing_number" class="mt-1 text-xs text-red-600">{{ errors.routing_number }}</p>
                  </div>
                </template>

                <!-- Mobile Money Fields -->
                <template v-else-if="['orange_money', 'wave', 'mtn_momo'].includes(formData.method)">
                  <div>
                    <label for="phone-number" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.phoneNumber') }}
                    </label>
                    <PhoneInput
                      id="phone-number"
                      v-model="formData.phone_number"
                      required
                      placeholder="+221 77 123 4567"
                      @update:valid="phoneValid = $event"
                    />
                    <p v-if="errors.phone_number" class="mt-1 text-xs text-red-600">{{ errors.phone_number }}</p>
                  </div>

                  <div>
                    <label for="account-holder" class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('renter.payment.methods.accountHolderName') }}
                    </label>
                    <input
                      id="account-holder"
                      v-model="formData.account_holder_name"
                      type="text"
                      required
                      class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      :class="{ 'border-red-300': errors.account_holder_name }"
                    />
                    <p v-if="errors.account_holder_name" class="mt-1 text-xs text-red-600">{{ errors.account_holder_name }}</p>
                  </div>
                </template>

                <!-- Nickname (All Methods) -->
                <div v-if="formData.method">
                  <label for="nickname" class="block text-sm font-medium text-gray-700 mb-2">
                    {{ $t('renter.payment.methods.nickname') }}
                  </label>
                  <input
                    id="nickname"
                    v-model="formData.nickname"
                    type="text"
                    maxlength="50"
                    class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                    :placeholder="$t('renter.payment.methods.nicknamePlaceholder')"
                  />
                  <p class="mt-1 text-xs text-gray-500">{{ $t('renter.payment.methods.nicknameHelp') }}</p>
                </div>

                <!-- Set as Default -->
                <div v-if="formData.method" class="flex items-center">
                  <input
                    id="set-default"
                    v-model="formData.set_as_default"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  />
                  <label for="set-default" class="ml-2 block text-sm text-gray-700">
                    {{ $t('renter.payment.methods.setAsDefault') }}
                  </label>
                </div>

                <!-- Security Notice -->
                <div class="bg-gray-50 border border-gray-200 rounded-lg p-3">
                  <div class="flex">
                    <ShieldCheckIcon class="h-5 w-5 text-gray-400 flex-shrink-0" />
                    <div class="ml-3">
                      <p class="text-xs text-gray-600">{{ $t('renter.payment.methods.securityInfo') }}</p>
                    </div>
                  </div>
                </div>

                <!-- Error Message -->
                <div v-if="submitError" class="rounded-md bg-red-50 p-3 border border-red-200">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
                    <div class="ml-3">
                      <h3 class="text-sm font-medium text-red-800">{{ $t('common.error') }}</h3>
                      <p class="mt-1 text-sm text-red-700">{{ submitError }}</p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="flex space-x-3 pt-6 border-t">
                  <button
                    type="button"
                    @click="handleCancel"
                    :disabled="submitting"
                    class="flex-1 px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                  >
                    {{ $t('common.cancel') }}
                  </button>
                  
                  <button
                    type="submit"
                    :disabled="!canSubmit || submitting"
                    class="flex-1 px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <div v-if="submitting" class="flex items-center justify-center">
                      <div class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></div>
                      {{ $t('common.processing') }}
                    </div>
                    <span v-else>{{ method ? $t('common.save') : $t('common.add') }}</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useI18n } from 'vue-i18n'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import type { PaymentMethodDetails } from '@/types/payments'

interface Props {
  visible: boolean
  method?: PaymentMethodDetails | null
}

interface Emits {
  (event: 'save', methodData: any): void
  (event: 'cancel'): void
}

const props = withDefaults(defineProps<Props>(), {
  method: null
})

const emit = defineEmits<Emits>()
const { t } = useI18n()

// Form data
const formData = ref<any>({
  method: '',
  nickname: '',
  set_as_default: false,
  // Card fields
  card_number: '',
  expiry: '',
  cvv: '',
  cardholder_name: '',
  // Bank fields
  account_name: '',
  account_number: '',
  routing_number: '',
  // Mobile money fields
  phone_number: '',
  account_holder_name: ''
})

// Form state
const errors = ref<Record<string, string>>({})
const submitting = ref(false)
const phoneValid = ref(true)
const submitError = ref<string | null>(null)

// Computed properties
const canSubmit = computed(() => {
  return formData.value.method && Object.keys(errors.value).length === 0
})

// Methods
const formatCardNumber = (): void => {
  const value = formData.value.card_number.replace(/\s/g, '')
  let formattedValue = ''
  
  for (let i = 0; i < value.length && i < 16; i++) {
    if (i > 0 && i % 4 === 0) {
      formattedValue += ' '
    }
    formattedValue += value[i]
  }
  
  formData.value.card_number = formattedValue
}

const formatExpiry = (): void => {
  let value = formData.value.expiry.replace(/\D/g, '')
  
  if (value.length >= 2) {
    value = value.slice(0, 2) + '/' + value.slice(2, 4)
  }
  
  formData.value.expiry = value
}

const validateForm = (): boolean => {
  const newErrors: Record<string, string> = {}
  
  if (!formData.value.method) {
    newErrors.method = t('renter.payment.methods.errors.methodRequired')
  }
  
  if (formData.value.method === 'card') {
    if (!formData.value.card_number || formData.value.card_number.replace(/\s/g, '').length < 13) {
      newErrors.card_number = t('renter.payment.methods.errors.invalidCardNumber')
    }
    
    if (!formData.value.expiry || !formData.value.expiry.match(/^(0[1-9]|1[0-2])\/\d{2}$/)) {
      newErrors.expiry = t('renter.payment.methods.errors.invalidExpiry')
    }
    
    if (!formData.value.cvv || formData.value.cvv.length < 3) {
      newErrors.cvv = t('renter.payment.methods.errors.invalidCvv')
    }
    
    if (!formData.value.cardholder_name) {
      newErrors.cardholder_name = t('renter.payment.methods.errors.nameRequired')
    }
  } else if (formData.value.method === 'bank_transfer') {
    if (!formData.value.account_name) {
      newErrors.account_name = t('renter.payment.methods.errors.accountNameRequired')
    }
    
    if (!formData.value.account_number) {
      newErrors.account_number = t('renter.payment.methods.errors.accountNumberRequired')
    }
    
    if (!formData.value.routing_number) {
      newErrors.routing_number = t('renter.payment.methods.errors.routingNumberRequired')
    }
  } else if (['orange_money', 'wave', 'mtn_momo'].includes(formData.value.method)) {
    if (!formData.value.phone_number) {
      newErrors.phone_number = t('renter.payment.methods.errors.phoneRequired')
    } else if (!phoneValid.value) {
      // PhoneInput shows its own message; the empty entry only blocks the save.
      newErrors.phone_number = ''
    }
    
    if (!formData.value.account_holder_name) {
      newErrors.account_holder_name = t('renter.payment.methods.errors.holderNameRequired')
    }
  }
  
  errors.value = newErrors
  return Object.keys(newErrors).length === 0
}

const handleSubmit = async (): Promise<void> => {
  if (!validateForm()) return
  
  submitting.value = true
  submitError.value = null
  
  try {
    // Prepare method data based on type
    const methodData: any = {
      method: formData.value.method,
      name: formData.value.nickname || undefined,
      is_default: formData.value.set_as_default
    }
    
    if (formData.value.method === 'card') {
      const [expiry_month, expiry_year] = formData.value.expiry.split('/')
      methodData.card_data = {
        number: formData.value.card_number.replace(/\s/g, ''),
        expiry_month: parseInt(expiry_month),
        expiry_year: 2000 + parseInt(expiry_year),
        cvv: formData.value.cvv,
        cardholder_name: formData.value.cardholder_name
      }
    } else if (formData.value.method === 'bank_transfer') {
      methodData.bank_data = {
        account_name: formData.value.account_name,
        account_number: formData.value.account_number,
        routing_number: formData.value.routing_number
      }
    } else if (['orange_money', 'wave', 'mtn_momo'].includes(formData.value.method)) {
      methodData.mobile_money_data = {
        phone_number: formData.value.phone_number,
        account_holder_name: formData.value.account_holder_name
      }
    }
    
    emit('save', methodData)
  } catch (error) {
    submitError.value = error instanceof Error ? error.message : 'Failed to save payment method'
  } finally {
    submitting.value = false
  }
}

const handleCancel = (): void => {
  if (!submitting.value) {
    emit('cancel')
  }
}

// Initialize form with existing method data
onMounted(() => {
  if (props.method) {
    formData.value.method = props.method.method
    formData.value.nickname = props.method.name || ''
    
    // Populate fields based on method type
    if (props.method.method === 'card') {
      formData.value.card_number = `**** **** **** ${props.method.last_four || ''}`
      formData.value.expiry = `${props.method.expiry_month}/${String(props.method.expiry_year).slice(-2)}`
    }
    // Add other method types as needed
  }
})

// Reset form when modal closes
watch(() => props.visible, (isVisible) => {
  if (!isVisible) {
    // Reset form after modal animation completes
    setTimeout(() => {
      formData.value = {
        method: '',
        nickname: '',
        set_as_default: false,
        card_number: '',
        expiry: '',
        cvv: '',
        cardholder_name: '',
        account_name: '',
        account_number: '',
        routing_number: '',
        phone_number: '',
        account_holder_name: ''
      }
      errors.value = {}
      submitError.value = null
    }, 300)
  }
})
</script>

<style scoped>
/* Loading spinner animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Form input focus styles */
.focus\:ring-blue-500:focus {
  --tw-ring-color: rgb(59 130 246);
}

.focus\:border-blue-500:focus {
  --tw-border-opacity: 1;
  border-color: rgb(59 130 246);
}

/* Error input styles */
.border-red-300 {
  --tw-border-opacity: 1;
  border-color: rgb(252 165 165);
}

/* Button disabled styles */
.disabled\:opacity-50:disabled {
  opacity: 0.5;
}

.disabled\:cursor-not-allowed:disabled {
  cursor: not-allowed;
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .max-w-md {
    max-width: calc(100vw - 2rem);
  }
  
  .p-6 {
    padding: 1rem;
  }
}
</style>