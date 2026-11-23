<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, FileText, User, Calendar, Receipt, Calculator, Loader2, Info } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { invoiceApi } from '@/services/invoiceApi'
import { propertyApi } from '@/services/propertyApi'
import { renterApi } from '@/services/renterApi'
import { ownerApi } from '@/services/ownerApi'
import type { Property, Renter, Owner } from '@/types'
import type { CreateInvoiceInput, InvoiceLineItem, PaymentTerms } from '@/types/invoice'
import { getPaymentTerms, calculateFirstPayment, calculateRegularPayment } from '@/types/invoice'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import DatePicker from '@/components/ui/DatePicker.vue'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import Alert from '@/components/ui/alert/Alert.vue'

interface Props {
  isOpen: boolean
  defaultPropertyId?: string
  defaultRenterId?: string
}

interface Emits {
  (e: 'close'): void
  (e: 'success'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useTranslation()

const isSubmitting = ref(false)
const error = ref<string | null>(null)

const formData = ref({
  property_id: props.defaultPropertyId || '',
  renter_id: props.defaultRenterId || '',
  owner_id: '',
  invoice_date: new Date().toISOString().split('T')[0],
  due_date: '',
  is_first_payment: false,
  country_code: 'CI',
  template_id: undefined as string | undefined,
  monthly_rent: 0,
  notes: '',
})

const properties = ref<Property[]>([])
const renters = ref<Renter[]>([])
const selectedProperty = ref<Property | null>(null)
const selectedRenter = ref<Renter | null>(null)
const selectedOwner = ref<Owner | null>(null)
const paymentTerms = ref<PaymentTerms>(getPaymentTerms('CI'))
const calculatedAmount = ref(0)

// Computed property for DatePicker v-model compatibility
const invoiceDate = computed({
  get(): string {
    const date = formData.value.invoice_date
    return (date ?? new Date().toISOString().split('T')[0]) as string
  },
  set(value: string) {
    formData.value.invoice_date = value
  },
})

const countryOptions = [
  { code: 'CI', name: 'Côte d\'Ivoire' },
  { code: 'SN', name: 'Senegal' },
  { code: 'GH', name: 'Ghana' },
]

const isReady = computed(() => {
  return !!(
    formData.value.property_id &&
    formData.value.renter_id &&
    formData.value.owner_id &&
    formData.value.invoice_date &&
    formData.value.due_date &&
    formData.value.monthly_rent > 0
  )
})

const showCountryRules = computed(() => {
  return paymentTerms.value.advance_months > 0
})

const previewInfo = computed(() => {
  if (!selectedProperty.value || !formData.value.monthly_rent) return null

  const terms = paymentTerms.value

  if (formData.value.is_first_payment) {
    const calc = calculateFirstPayment(formData.value.monthly_rent, terms)
    return {
      type: 'First Payment',
      breakdown: [
        { label: `Advance (${terms.advance_months} months)`, amount: calc.advancePayment },
        { label: 'Current Month', amount: calc.currentMonth },
        { label: `Security Deposit (${terms.security_deposit_months} month)`, amount: calc.securityDeposit },
      ],
      total: calc.total,
    }
  }

  const calc = calculateRegularPayment(formData.value.monthly_rent, terms)
  return {
    type: 'Regular Monthly Payment',
    breakdown: [
      { label: `Rent (${terms.subsequent_months} month)`, amount: calc },
    ],
    total: calc,
  }
})

watch(
  () => formData.value.country_code,
  (countryCode) => {
    paymentTerms.value = getPaymentTerms(countryCode)
    formData.value.is_first_payment = false // Reset first payment flag
  },
)

watch(
  () => formData.value.property_id,
  async (propertyId) => {
    if (!propertyId) {
      selectedProperty.value = null
      return
    }

    try {
      const property = await propertyApi.getPropertyById(propertyId)
      selectedProperty.value = property
      formData.value.owner_id = property.owner_id
      // monthly_rent should be entered by user or fetched from lease, not from property

      // Load owner details
      if (property.owner_id) {
        try {
          const owner = await ownerApi.getOwnerById(property.owner_id)
          selectedOwner.value = owner
        } catch (err) {
          console.error('Failed to load owner:', err)
        }
      }
    } catch (err) {
      console.error('Failed to load property:', err)
      error.value = 'Failed to load property details'
    }
  },
)

watch(
  () => formData.value.renter_id,
  async (renterId) => {
    if (!renterId) {
      selectedRenter.value = null
      return
    }

    try {
      const renter = await renterApi.getRenterById(renterId)
      selectedRenter.value = renter
    } catch (err) {
      console.error('Failed to load renter:', err)
      error.value = 'Failed to load renter details'
    }
  },
)

watch(
  [() => formData.value.invoice_date, () => formData.value.is_first_payment, () => paymentTerms.value],
  () => {
    if (!formData.value.invoice_date) {
      formData.value.due_date = ''
      return
    }

    if (formData.value.invoice_date) {
      const invoiceDate = new Date(formData.value.invoice_date)
      const graceDays = paymentTerms.value.grace_period_days || 5
      invoiceDate.setDate(invoiceDate.getDate() + graceDays)
      formData.value.due_date = invoiceDate.toISOString().split('T')[0] || ''
    }
  },
)

onMounted(async () => {
  try {
    const [propertiesRes, rentersRes] = await Promise.all([
      propertyApi.getProperties({ page_size: 100 }),
      renterApi.getRenters({ page_size: 100 }),
    ])

    properties.value = propertiesRes.data.properties || []
    renters.value = rentersRes.data.renters || []
  } catch (err) {
    console.error('Failed to load data:', err)
    error.value = 'Failed to load properties and renters'
  }
})

const handleSubmit = async () => {
  error.value = null
  isSubmitting.value = true

  try {
    if (!selectedProperty.value || !selectedRenter.value || !selectedOwner.value) {
      throw new Error('Missing required information')
    }

    const terms = paymentTerms.value
    const lineItems: InvoiceLineItem[] = []

    if (formData.value.is_first_payment) {
      const calc = calculateFirstPayment(formData.value.monthly_rent, terms)

      lineItems.push({
        description: `Advance Rent - ${terms.advance_months} months`,
        quantity: terms.advance_months,
        unit_price: formData.value.monthly_rent,
        total: calc.advancePayment,
        line_type: 'rent',
        period_start: formData.value.invoice_date,
      })

      lineItems.push({
        description: 'Current Month Rent',
        quantity: 1,
        unit_price: formData.value.monthly_rent,
        total: calc.currentMonth,
        line_type: 'rent',
        period_start: formData.value.invoice_date,
      })

      lineItems.push({
        description: `Security Deposit - ${terms.security_deposit_months} month`,
        quantity: terms.security_deposit_months,
        unit_price: formData.value.monthly_rent,
        total: calc.securityDeposit,
        line_type: 'deposit',
      })
    } else {
      const calc = calculateRegularPayment(formData.value.monthly_rent, terms)

      lineItems.push({
        description: 'Monthly Rent',
        quantity: 1,
        unit_price: formData.value.monthly_rent,
        total: calc,
        line_type: 'rent',
        period_start: formData.value.invoice_date,
      })
    }

    const invoiceInput: CreateInvoiceInput = {
      property_id: formData.value.property_id,
      renter_id: formData.value.renter_id,
      owner_id: formData.value.owner_id,
      invoice_date: formData.value.invoice_date || '',
      due_date: formData.value.due_date || '',
      invoice_type: 'rent',
      is_first_payment: formData.value.is_first_payment,
      country_code: formData.value.country_code,
      payment_terms: terms,
      line_items: lineItems,
      notes: formData.value.notes,
    }

    await invoiceApi.createInvoice(invoiceInput)
    emit('success')
    emit('close')
  } catch (err: any) {
    console.error('Failed to create invoice:', err)
    error.value = err?.response?.data?.message || 'Failed to create invoice'
  } finally {
    isSubmitting.value = false
  }
}

const handleCountryChange = (value: unknown) => {
  formData.value.country_code = String(value)
}
</script>

<template>
  <Dialog :is-open="isOpen" @update:is-open="emit('close')">
    <DialogContent class="max-w-3xl max-h-[90vh] overflow-y-auto">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <FileText class="w-5 h-5" />
          {{ t('invoices.generateInvoice') }}
        </DialogTitle>
        <DialogDescription>
          Create a rental invoice based on country-specific payment rules
        </DialogDescription>
      </DialogHeader>

      <form v-if="isReady || !isSubmitting" @submit.prevent="handleSubmit" class="space-y-6">
        <!-- Property Selection -->
        <div class="space-y-2">
          <Label for="property">{{ t('invoices.form.selectProperty') }}</Label>
          <Select v-model="formData.property_id" required>
            <SelectTrigger id="property">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="property in properties"
                :key="property.id"
                :value="property.id"
              >
                {{ property.title }} ({{ property.property_code }})
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Renter Selection -->
        <div class="space-y-2">
          <Label for="renter">{{ t('invoices.form.selectRenter') }}</Label>
          <Select v-model="formData.renter_id" required>
            <SelectTrigger id="renter">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="renter in renters"
                :key="renter.id"
                :value="renter.id"
              >
                {{ renter.first_name }} {{ renter.last_name }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Country Selection -->
        <div class="space-y-2">
          <Label for="country">{{ t('invoices.form.countryCode') }}</Label>
          <Select :model-value="formData.country_code" @update:model-value="handleCountryChange" required>
            <SelectTrigger id="country">
              <SelectValue>
                {{ countryOptions.find(c => c.code === formData.country_code)?.name }}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="country in countryOptions"
                :key="country.code"
                :value="country.code"
              >
                {{ country.name }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Country Rules Display -->
        <Alert v-if="showCountryRules" variant="default">
          <Info class="w-4 h-4" />
          <div class="ml-2">
            <p class="font-medium">{{ paymentTerms.country_name }} Payment Rules:</p>
            <ul class="mt-1 text-sm space-y-1">
              <li>• First payment: {{ paymentTerms.advance_months }} months advance + current month + {{ paymentTerms.security_deposit_months }} month deposit</li>
              <li>• Subsequent payments: {{ paymentTerms.subsequent_months }} month regular rent</li>
              <li>• Grace period: {{ paymentTerms.grace_period_days }} days</li>
              <li v-if="paymentTerms.late_fee_percent">• Late fee: {{ paymentTerms.late_fee_percent }}%</li>
            </ul>
          </div>
        </Alert>

        <!-- Invoice Details -->
        <div class="grid grid-cols-2 gap-4">
          <div class="space-y-2">
            <Label for="invoice_date">{{ t('invoices.form.invoiceDate') }}</Label>
            <DatePicker
              id="invoice_date"
              v-model="invoiceDate"
              :placeholder="t('invoices.form.selectInvoiceDate', 'Select invoice date')"
              required
            />
          </div>

          <div class="space-y-2">
            <Label for="due_date">{{ t('invoices.form.dueDate') }}</Label>
            <DatePicker
              id="due_date"
              v-model="formData.due_date"
              :min="formData.invoice_date || undefined"
              :placeholder="t('invoices.form.selectDueDate', 'Select due date')"
              required
            />
          </div>
        </div>

        <!-- Monthly Rent -->
        <div class="space-y-2">
          <Label for="monthly_rent">Monthly Rent ({{ formData.country_code === 'CI' ? 'XOF' : 'XOF' }})</Label>
          <Input
            id="monthly_rent"
            v-model.number="formData.monthly_rent"
            type="number"
            min="0"
            step="0.01"
            required
          />
        </div>

        <!-- First Payment Toggle -->
        <div class="flex items-center space-x-2">
          <Checkbox
            id="is_first_payment"
            v-model:checked="formData.is_first_payment"
          />
          <Label for="is_first_payment" class="cursor-pointer">
            {{ t('invoices.form.isFirstPayment') }}
            <span class="text-sm text-zinc-500 ml-1">
              (Includes advance + security deposit)
            </span>
          </Label>
        </div>

        <!-- Preview Calculation -->
        <div v-if="previewInfo" class="border rounded-lg p-4 bg-zinc-50">
          <div class="flex items-center gap-2 mb-3">
            <Calculator class="w-4 h-4 text-primary" />
            <span class="font-medium text-primary-700">{{ previewInfo.type }} Preview</span>
          </div>
          <div class="space-y-2">
            <div
              v-for="(item, index) in previewInfo.breakdown"
              :key="index"
              class="flex justify-between text-sm"
            >
              <span>{{ item.label }}</span>
              <span class="font-medium">
                {{ formData.country_code === 'CI' ? 'XOF' : 'XOF' }} {{ item.amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }}
              </span>
            </div>
            <div class="border-t pt-2 flex justify-between font-bold text-lg">
              <span>Total</span>
              <span class="text-green-600">
                {{ formData.country_code === 'CI' ? 'XOF' : 'XOF' }} {{ previewInfo.total.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }}
              </span>
            </div>
          </div>
        </div>

        <!-- Notes -->
        <div class="space-y-2">
          <Label for="notes">{{ t('invoices.form.notes') }}</Label>
          <textarea
            id="notes"
            v-model="formData.notes"
            class="w-full min-h-[80px] rounded-md border border-zinc-300 px-3 py-2 text-sm"
            placeholder="Additional notes..."
          />
        </div>

        <!-- Error Message -->
        <Alert v-if="error" variant="destructive">
          <AlertCircle class="w-4 h-4" />
          <div class="ml-2">{{ error }}</div>
        </Alert>

        <!-- Actions -->
        <div class="flex justify-end gap-2 pt-4 border-t">
          <button
              type="button"
            class="bg-white border-2 border-zinc-300 text-zinc-900 hover:bg-zinc-50 hover:border-primary-500/50 shadow-sm active:scale-95"
            @click="emit('close')"
            :disabled="isSubmitting"
          >
            <Icon icon="mdi:close" class="w-4 h-4 mr-2" />
            Cancel
          </button>
          <button type="submit" :disabled="isSubmitting || !isReady" class="bg-primary text-white hover:bg-primary/90 shadow-sm active:scale-95">
            <Icon icon="mdi:file-document-outline" class="w-4 h-4 mr-2" />
            {{ t('invoices.form.generate') }}
          </button>
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>

