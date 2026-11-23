<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  X,
  MapPin,
  Upload,
  Check,
  Eye,
  Trash2,
  FileText,
  Image as ImageIcon,
  Plus,
  Minus,
  Edit,
  CheckCircle,
  Home,
  CreditCard,
  BedDouble,
  Bath,
} from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogDescription,
} from '@/components/ui/dialog'
import RequiredField from '@/components/ui/RequiredField.vue'
import { Sheet } from '@/components/ui/sheet'
import type {
  PropertyCharacteristics,
  PropertyFeatures,
  PropertyUtilities,
  PropertyAddress,
  GPSLocation,
  Money,
  CreatePropertyInput,
  Property,
  UpdatePropertyInput,
  CreateUnitInput,
  Unit,
} from '@/types/property'

/** Unit in form: create payload plus optional id for existing units (edit mode) */
type UnitFormItem = CreateUnitInput & { id?: string }

type PropertyType =
  | 'residential'
  | 'apartment'
  | 'house'
  | 'commercial'
  | 'land'
  | 'office'
  | 'warehouse'
  | 'retail'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import { useAuthStore } from '@/stores/auth'
import type { Owner } from '@/types/owner'
import Button from '@/components/ui/Button.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'
import { useOnboardingTourStore } from '@/stores/onboardingTour'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t, i18next } = useTranslation()
const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { record403Permission } = useRolePermissions()

const currentStep = ref(1)
const totalSteps = 8

const owners = ref<Owner[]>([])
const selectedOwnerId = ref<string>('')
const isLoadingOwners = ref(false)

type PropertyStatusValue = 'available' | 'rented' | 'sold' | 'maintenance' | 'under_construction' | 'draft'

const formData = reactive({
  title: '',
  description: '',
  property_type: 'house' as PropertyType,
  property_status: 'available' as PropertyStatusValue,
  listing_type: 'rent', // kept for backward compat with the property API
  bedrooms: '1',
  bathrooms: '1',
  price: '',
  currency: 'XOF',
  furnishing: 'unfurnished' as 'fully_furnished' | 'semi_furnished' | 'unfurnished',

  features: {
    has_garden: false,
    has_pool: false,
    has_balcony: false,
    has_terrace: false,
    has_elevator: false,
    has_security: false,
    has_air_conditioning: false,
    has_central_heating: false,
    has_fireplace: false,
    has_storage: false,
    pet_friendly: false,
    accessible_design: false,
    additional_features: [] as string[],
  } as PropertyFeatures,

  utilities: {
    electricity: false,
    water: false,
    gas: false,
    internet: false,
    cable_tv: false,
    waste_collection: false,
  } as PropertyUtilities,

  address: {
    street: '',
    city: '',
    district: '',
    country: '',
  } as PropertyAddress,
  neighborhood: '',
  region: '',
  gps: {
    latitude: 0,
    longitude: 0,
  } as GPSLocation,

  characteristics: {
    total_area: 0,
    living_area: 0,
    land_area: 0,
    floors: 1,
    parking_spaces: 0,
    year_built: new Date().getFullYear(),
    condition: 'good' as 'excellent' | 'good' | 'fair' | 'poor' | 'needs_renovation',
    features: {} as PropertyFeatures,
    utilities: {} as PropertyUtilities,
  } as Partial<PropertyCharacteristics>,

  images: [] as File[],
  documents: [] as Array<{ file: File; type: string; title?: string }>,
  legal_info: {
    title_deed_number: '',
    title_deed_date: '',
    land_certificate: '',
    tax_id: '',
    zoning_type: '',
    building_permit: '',
    compliance_status: '',
    legal_restrictions: [] as string[],
  },
  owner_id: '',
  manager_id: '',
})

/** Units: optional. Backend auto-creates a default unit for single-unit properties. */
const units = ref<UnitFormItem[]>([])
const UNIT_TYPES = [
  { value: 'whole_property', label: 'Whole property (single unit)' },
  { value: 'apartment', label: 'Apartment' },
  { value: 'studio', label: 'Studio' },
  { value: 'office', label: 'Office' },
  { value: 'retail', label: 'Retail' },
  { value: 'warehouse', label: 'Warehouse' },
  { value: 'parking', label: 'Parking' },
  { value: 'storage', label: 'Storage' },
] as const

const unitTypesOptions = computed(() => UNIT_TYPES.map((o) => ({ 
  value: o.value, 
  label: t(`features.properties.units.types.${o.value}`, o.label) 
})))

const bulkAddButtonLabel = computed(() => {
  const count = Math.min(50, Math.max(2, Math.floor(bulkAddCount.value) || 0))
  return t('features.properties.createProperty.addNUnits', `Add ${count} units`, { count })
})

const previewUnitCountLabel = computed(() => {
  const count = units.value.length
  if (count === 0) return t('features.properties.createProperty.noUnitsAdded', 'No units added')
  if (count === 1) return t('features.properties.createProperty.oneUnit', '1 unit')
  return t('features.properties.createProperty.nUnits', `${count} units`, { count })
})

const previewUnitsSummary = computed(() =>
  units.value
    .map(
      (u) =>
        `${u.unit_number} (${t(`features.properties.units.types.${u.unit_type}`, u.unit_type)})`,
    )
    .join(', '),
)

const isSubmitting = ref(false)
const showError = ref(false)
const showSuccess = ref(false)
const errorMessage = ref('')
const showFullPreview = ref(false)
const isLoadingProperty = ref(false)
const isEditMode = computed(() => !!route.params.id)
const propertyId = computed(() => route.params.id as string)
const createdPropertyId = ref<string | null>(null)
const addLegalInfo = ref(false)

// Drag and drop state
const isDraggingImage = ref(false)
const isDraggingDocument = ref(false)

const validateStep = (step: number): boolean => {
  switch (step) {
    case 1: // Property Details (title, type, bedrooms, bathrooms)
      // NOTE: total_area is NOT required here — its input lives on step 3
      // (Amenities/Additional Properties). Issue #479 — previous code
      // required total_area on step 1, which made Next permanently
      // disabled since the user had no way to set it from step 1.
      //
      // Price is also NOT required: backend treats purchase_price as
      // optional (omitempty, no binding constraint), and rentals price
      // their engagements separately. Used only for sales valuation.
      return !!(
        formData.title &&
        formData.property_type &&
        formData.bedrooms &&
        formData.bathrooms
      )
    case 2: // Property Owner — required
      return !!selectedOwnerId.value
    case 3: // Amenities + total area (area input lives here — see #479)
      return (formData.characteristics?.total_area ?? 0) > 0
    case 4: // Location
      return !!(
        formData.address.street &&
        formData.address.city &&
        formData.address.country
      )
    case 5: // Images (optional, can proceed)
      return true
    case 6: // Documents & Legal Info (optional, can proceed)
      return true
    case 7: // Units (optional — backend auto-creates default unit for single-unit properties)
      return units.value.length === 0 || units.value.some((u) => (u.unit_number ?? '').toString().trim() && (u.unit_type ?? '').toString().trim())
    case 8: // Review (can proceed)
      return true
    default:
      return true
  }
}

const canProceedToNext = computed(() => {
  return validateStep(currentStep.value)
})

const nextStep = () => {
  if (canProceedToNext.value && currentStep.value < totalSteps) {
    currentStep.value++
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

const handleCancel = async () => {
  const confirmed = await customConfirm(
    t('common.confirmCancel', 'All progress will be lost.'),
    {
      title: t('common.buttons.cancel', 'Cancel'),
      type: 'warning',
      confirmText: t('common.buttons.leave', 'Leave'),
      cancelText: t('common.buttons.stay', 'Stay'),
    }
  )
  if (confirmed) {
    router.push('/properties')
  }
}

const previewImages = ref<string[]>([])
// Track how many previews come from existing server images (always at the start of the array)
const existingImageCount = ref(0)
// IDs of existing server images (parallel array to the first `existingImageCount` entries in previewImages)
const existingImageIds = ref<string[]>([])
// IDs of existing images the user removed — will be deleted on save
const removedImageIds = ref<string[]>([])

const handleImageUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    const newFiles = Array.from(target.files)
    addImages(newFiles)
    target.value = ''
  }
}

const addImages = (files: File[]) => {
  // Append new files to existing ones (instead of replacing)
  formData.images = [...formData.images, ...files]
  // Create preview URLs for new files and append to existing previews
  const newPreviews = files.map((file) => URL.createObjectURL(file))
  previewImages.value = [...previewImages.value, ...newPreviews]
}

// Dropzone handlers for images
const handleImageDrop = (event: DragEvent) => {
  event.preventDefault()
  isDraggingImage.value = false
  if (event.dataTransfer?.files && event.dataTransfer.files.length > 0) {
    const files = Array.from(event.dataTransfer.files).filter((file) =>
      file.type.startsWith('image/'),
    )
    if (files.length > 0) {
      addImages(files)
    }
  }
}

const handleImageDragOver = (event: DragEvent) => {
  event.preventDefault()
  isDraggingImage.value = true
}

const handleImageDragLeave = () => {
  isDraggingImage.value = false
}

const removeImage = (index: number) => {
  previewImages.value.splice(index, 1)
  if (index < existingImageCount.value) {
    // Removing an existing server image — track its ID for deletion on save
    const removedId = existingImageIds.value.splice(index, 1)[0]
    if (removedId) removedImageIds.value.push(removedId)
    existingImageCount.value--
  } else {
    // Removing a new upload — adjust formData.images
    const newIndex = index - existingImageCount.value
    const files = [...formData.images]
    files.splice(newIndex, 1)
    formData.images = files
  }
}

const handleDocumentUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    const newFiles = Array.from(target.files)
    addDocuments(newFiles)
    target.value = ''
  }
}

const ALLOWED_DOCUMENT_EXTENSIONS = ['.pdf', '.doc', '.docx', '.xls', '.xlsx', '.txt', '.csv']

const addDocuments = (files: File[]) => {
  const rejected: string[] = []
  files.forEach((file) => {
    const ext = '.' + file.name.split('.').pop()?.toLowerCase()
    if (!ALLOWED_DOCUMENT_EXTENSIONS.includes(ext)) {
      rejected.push(file.name)
      return
    }
    formData.documents.push({
      file,
      type: 'title_deed', // Default type, can be changed
      title: file.name,
    })
  })
  if (rejected.length > 0) {
    toast.error({
      key: 'toasts.property.documentTypeNotAllowed',
      fallback: `Unsupported file type: ${rejected.join(', ')}. Allowed: PDF, DOC, DOCX, XLS, XLSX, TXT, CSV.`,
    }, { timeout: 5000 })
  }
}

// Dropzone handlers for documents
const handleDocumentDrop = (event: DragEvent) => {
  event.preventDefault()
  isDraggingDocument.value = false
  if (event.dataTransfer?.files && event.dataTransfer.files.length > 0) {
    const files = Array.from(event.dataTransfer.files)
    addDocuments(files)
  }
}

const handleDocumentDragOver = (event: DragEvent) => {
  event.preventDefault()
  isDraggingDocument.value = true
}

const handleDocumentDragLeave = () => {
  isDraggingDocument.value = false
}

// Navigate to specific step for editing
const goToStep = (step: number) => {
  currentStep.value = step
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const removeDocument = (index: number) => {
  formData.documents.splice(index, 1)
}

const loadPropertyData = async () => {
  if (!isEditMode.value || !propertyId.value) return

  isLoadingProperty.value = true
  try {
    const property = await propertyApi.getPropertyById(propertyId.value)
    populateFormFromProperty(property)
    const existingUnits = await propertyApi.getUnitsByProperty(propertyId.value)
    units.value = existingUnits.map(unitToFormItem)
  } catch (error) {
    console.error('Failed to load property:', error)
    toast.error({
      key: 'toasts.property.loadFailed',
      fallback: 'Failed to load property data',
    })
    router.push('/properties')
  } finally {
    isLoadingProperty.value = false
  }
}

// Populate form with existing property data
const populateFormFromProperty = (property: Property) => {
  // Basic details
  formData.title = property.title || ''
  formData.description = property.description || ''
  formData.property_type = property.property_type as PropertyType
  formData.property_status = (property.property_status || 'available') as PropertyStatusValue
  formData.bedrooms = String(property.characteristics?.bedrooms || 1)
  formData.bathrooms = String(property.characteristics?.bathrooms || 1)
  formData.price = String(property.purchase_price?.amount || property.current_value?.amount || 0)
  formData.currency = property.purchase_price?.currency || property.current_value?.currency || 'XOF'
  formData.furnishing = property.characteristics?.furnishing || 'unfurnished'

  // Owner
  if (property.owner_id) {
    selectedOwnerId.value = property.owner_id
    formData.owner_id = property.owner_id
  }

  // Features
  if (property.characteristics?.features) {
    formData.features = {
      ...formData.features,
      ...property.characteristics.features,
    }
  }

  // Utilities
  if (property.characteristics?.utilities) {
    formData.utilities = {
      ...formData.utilities,
      ...property.characteristics.utilities,
    }
  }

  // Location
  if (property.address) {
    formData.address = {
      street: property.address.street || '',
      city: property.address.city || '',
      district: property.address.district || '',
      country: property.address.country || '',
    }
  }
  formData.neighborhood = property.neighborhood || ''
  formData.region = property.region || ''
  if (property.gps) {
    formData.gps = {
      latitude: property.gps.latitude || 0,
      longitude: property.gps.longitude || 0,
    }
  }

  // Characteristics
  if (property.characteristics) {
    formData.characteristics = {
      total_area: property.characteristics.total_area || 0,
      living_area: property.characteristics.living_area || 0,
      land_area: property.characteristics.land_area || 0,
      floors: property.characteristics.floors || 1,
      parking_spaces: property.characteristics.parking_spaces || 0,
      condition: property.characteristics.condition || 'good',
      features: property.characteristics.features || formData.features,
      utilities: property.characteristics.utilities || formData.utilities,
    }
  }

  // Load existing images as previews
  if (property.images && property.images.length > 0) {
    const validImages = property.images.filter(
      (img) => buildAuthenticatedFileUrl(img.image_url || img.thumbnail_url),
    )
    previewImages.value = validImages.map(
      (img) => buildAuthenticatedFileUrl(img.image_url || img.thumbnail_url)!,
    )
    existingImageIds.value = validImages.map((img) => img.id)
    existingImageCount.value = validImages.length
    removedImageIds.value = []
  }

  // Legal info
  if (property.legal_info) {
    const legalInfo = property.legal_info as Record<string, unknown>
    formData.legal_info = {
      title_deed_number: (legalInfo.title_deed_number as string) || '',
      title_deed_date: legalInfo.title_deed_date
        ? (new Date(legalInfo.title_deed_date as string).toISOString().split('T')[0] as string)
        : '',
      land_certificate: (legalInfo.land_certificate as string) || '',
      tax_id: (legalInfo.tax_id as string) || '',
      zoning_type: (legalInfo.zoning_type as string) || '',
      building_permit: (legalInfo.building_permit as string) || '',
      compliance_status: (legalInfo.compliance_status as string) || '',
      legal_restrictions: (legalInfo.legal_restrictions as string[]) || [],
    }
  }
}

function unitToFormItem(unit: Unit): UnitFormItem {
  return {
    id: unit.id,
    unit_number: unit.unit_number,
    unit_type: unit.unit_type || 'whole_property',
    floor_number: unit.floor_number,
    total_area: unit.total_area,
    bedrooms: unit.bedrooms ?? 0,
    bathrooms: unit.bathrooms ?? 0,
    description: unit.description,
    market_rent: unit.market_rent,
  }
}

// Event-driven property creation/update handler
const handleComplete = async () => {
  // Emit start event
  isSubmitting.value = true

  // Event-driven async operations
  try {
    // Prepare data
    formData.manager_id = authStore.user?.id || ''
    if (selectedOwnerId.value) {
      formData.owner_id = selectedOwnerId.value
    }

    // Validate required owner
    if (!formData.owner_id) {
      toast.error(t('features.properties.createProperty.ownerRequired', 'Please select a property owner before saving.'))
      isSubmitting.value = false
      return
    }

    // Build characteristics object for API
    // Note: CreatePropertyInput omits 'year_built', so we don't include it
    // Clean numeric strings to remove any formatting characters (commas, dashes, spaces)
    const cleanNumericString = (value: string | number): number => {
      if (typeof value === 'number') return value
      const cleaned = String(value || '0').replace(/[,\s-]/g, '')
      return parseInt(cleaned, 10) || 0
    }

    const characteristics: Omit<PropertyCharacteristics, 'year_built'> = {
      total_area: formData.characteristics.total_area || 0,
      living_area: formData.characteristics.living_area || 0,
      land_area: formData.characteristics.land_area || 0,
      bedrooms: cleanNumericString(formData.bedrooms),
      bathrooms: cleanNumericString(formData.bathrooms),
      floors: formData.characteristics.floors || 1,
      parking_spaces: formData.characteristics.parking_spaces || 0,
      // year_built is omitted per CreatePropertyInput type
      condition: formData.characteristics.condition || 'good',
      furnishing: formData.furnishing,
      features: formData.features,
      utilities: formData.utilities,
    }

    // Build purchase price + current value only when the user entered a value.
    // Backend treats both as optional (`omitempty`, no required-binding); we
    // omit them entirely when blank so we don't send a 0-priced placeholder.
    const cleanedPrice = String(formData.price || '').replace(/[,\s-]/g, '')
    const parsedPrice = parseInt(cleanedPrice, 10)
    const price: Money | undefined =
      Number.isFinite(parsedPrice) && parsedPrice > 0
        ? { amount: parsedPrice, currency: formData.currency }
        : undefined

    let property: Property | null = null

    if (isEditMode.value && propertyId.value) {
      // Prepare legal info with proper date format
      const legalInfo: Record<string, unknown> = {}
      const hasLegalInfo = Object.values(formData.legal_info).some((value) => {
        if (Array.isArray(value)) return value.length > 0
        return value !== '' && value !== null && value !== undefined
      })

      if (hasLegalInfo) {
        if (formData.legal_info.title_deed_number) {
          legalInfo.title_deed_number = formData.legal_info.title_deed_number
        }
        if (formData.legal_info.title_deed_date) {
          // Convert date to ISO 8601 format with time
          const date = new Date(formData.legal_info.title_deed_date)
          legalInfo.title_deed_date = date.toISOString()
        }
        if (formData.legal_info.land_certificate) {
          legalInfo.land_certificate = formData.legal_info.land_certificate
        }
        if (formData.legal_info.tax_id) {
          legalInfo.tax_id = formData.legal_info.tax_id
        }
        if (formData.legal_info.zoning_type) {
          legalInfo.zoning_type = formData.legal_info.zoning_type
        }
        if (formData.legal_info.building_permit) {
          legalInfo.building_permit = formData.legal_info.building_permit
        }
        if (formData.legal_info.compliance_status) {
          legalInfo.compliance_status = formData.legal_info.compliance_status
        }
        if (formData.legal_info.legal_restrictions.length > 0) {
          legalInfo.legal_restrictions = formData.legal_info.legal_restrictions
        }
      }

      // Update existing property
      const updatePayload: UpdatePropertyInput = {
        title: formData.title,
        description: formData.description,
        property_type: formData.property_type,
        address: formData.address,
        neighborhood: formData.neighborhood,
        city: formData.address.city,
        region: formData.region,
        country: formData.address.country,
        gps: formData.gps,
        characteristics,
        owner_id: formData.owner_id,
        ...(formData.manager_id && { manager_id: formData.manager_id }),
        ...(price && { purchase_price: price, current_value: price }),
        ...(hasLegalInfo && { legal_info: legalInfo }),
      }

      property = await propertyApi.updateProperty(propertyId.value, updatePayload)
    } else {
      // Create new property
      const payload = {
        title: formData.title,
        description: formData.description,
        property_type: formData.property_type,
        property_status: formData.property_status === 'draft' ? 'available' : formData.property_status,
        address: formData.address,
        neighborhood: formData.neighborhood,
        city: formData.address.city,
        region: formData.region,
        country: formData.address.country,
        gps: formData.gps,
        characteristics,
        owner_id: formData.owner_id,
        ...(formData.manager_id && { manager_id: formData.manager_id }),
        ...(price && { purchase_price: price, current_value: price }),
      } as CreatePropertyInput

      property = await propertyApi.createProperty(payload)
      createdPropertyId.value = property.id
    }

    // Units: in edit mode update existing and create new; in create mode bulk create all
    const validUnits = units.value.filter((u) => (u.unit_number ?? '').toString().trim() && (u.unit_type ?? '').toString().trim())
    if (property?.id && validUnits.length > 0) {
      try {
        const toPayload = (u: UnitFormItem) => ({
          unit_number: (u.unit_number ?? '').toString().trim(),
          unit_type: (u.unit_type ?? 'whole_property').toString(),
          floor_number: u.floor_number,
          total_area: u.total_area,
          bedrooms: u.bedrooms ?? 0,
          bathrooms: u.bathrooms ?? 0,
          furnishing: u.furnishing,
          description: u.description,
          market_rent: u.market_rent,
        })
        if (isEditMode.value) {
          const existing = validUnits.filter((u): u is UnitFormItem & { id: string } => !!u.id)
          const newUnits = validUnits.filter((u) => !u.id)
          for (const u of existing) {
            await propertyApi.updateUnit(u.id, toPayload(u))
          }
          if (newUnits.length > 0) {
            const result = await propertyApi.createBulkUnits(property.id, { units: newUnits.map(toPayload) })
            if (result.failed?.length) {
              toast.error({
                key: 'toasts.property.unitsPartiallyCreated',
                fallback: `${result.failed.length} unit(s) failed. Created ${result.created?.length ?? 0}.`,
              }, { timeout: 5000 })
            } else if (result.created?.length) {
              toast.success({
                key: 'toasts.property.unitsCreated',
                fallback: `${result.created.length} unit(s) added.`,
              }, { timeout: 3000 })
            }
          }
        } else {
          const payload = { units: validUnits.map(toPayload) }
          const result = await propertyApi.createBulkUnits(property.id, payload)
          if (result.failed?.length) {
            toast.error({
              key: 'toasts.property.unitsPartiallyCreated',
              fallback: `${result.failed.length} unit(s) failed. Created ${result.created?.length ?? 0}.`,
            }, { timeout: 5000 })
          } else if (result.created?.length) {
            toast.success({
              key: 'toasts.property.unitsCreated',
              fallback: `${result.created.length} unit(s) added.`,
            }, { timeout: 3000 })
          }
        }
      } catch (error) {
        console.error('Failed to create/update units:', error)
        toast.error({
          key: 'toasts.property.unitsCreateFailed',
          fallback: 'Property saved but units could not be updated. You can manage units on the property detail page.',
        }, { timeout: 5000 })
      }
    }

    // TODO: Delete removed existing images once backend supports DELETE /properties/:id/images/:imageId
    // removedImageIds are tracked in the form but deletion requires backend endpoint (see GitHub issue)

    // Upload images after property is created
    if (property?.id && formData.images && formData.images.length > 0) {
      try {
        await propertyApi.uploadPropertyImages(property.id, formData.images, true)
        toast.success({
          key: 'toasts.property.imagesUploaded',
          fallback: `Successfully uploaded ${formData.images.length} image(s)`,
        }, { timeout: 3000 })
      } catch (error) {
        console.error(' Failed to upload images:', error)
        // Don't fail the entire operation if image upload fails
        // Property is already created, images can be uploaded later
        toast.error({
          key: 'toasts.property.imagesUploadFailed',
          fallback: 'Property created but failed to upload images. You can upload them later.',
        }, { timeout: 5000 })
      }
    }

    // Update legal info after property is created/updated (if provided)
    if (property?.id) {
      const hasLegalInfo = Object.values(formData.legal_info).some((value) => {
        if (Array.isArray(value)) return value.length > 0
        return value !== '' && value !== null && value !== undefined
      })

      if (hasLegalInfo) {
        try {
          // Prepare legal info with proper date format
          const legalInfo: Record<string, unknown> = {}
          if (formData.legal_info.title_deed_number) {
            legalInfo.title_deed_number = formData.legal_info.title_deed_number
          }
          if (formData.legal_info.title_deed_date) {
            // Convert date to ISO 8601 format with time
            const date = new Date(formData.legal_info.title_deed_date)
            legalInfo.title_deed_date = date.toISOString()
          }
          if (formData.legal_info.land_certificate) {
            legalInfo.land_certificate = formData.legal_info.land_certificate
          }
          if (formData.legal_info.tax_id) {
            legalInfo.tax_id = formData.legal_info.tax_id
          }
          if (formData.legal_info.zoning_type) {
            legalInfo.zoning_type = formData.legal_info.zoning_type
          }
          if (formData.legal_info.building_permit) {
            legalInfo.building_permit = formData.legal_info.building_permit
          }
          if (formData.legal_info.compliance_status) {
            legalInfo.compliance_status = formData.legal_info.compliance_status
          }
          if (formData.legal_info.legal_restrictions.length > 0) {
            legalInfo.legal_restrictions = formData.legal_info.legal_restrictions
          }

          // Only update legal info separately if we're in create mode
          // In edit mode, legal info is already included in the main update payload
          if (!isEditMode.value) {
            await propertyApi.updateProperty(property.id, { legal_info: legalInfo })
          }
        } catch (error) {
          console.error(' Failed to update legal info:', error)
          // Don't fail the entire operation if legal info update fails
        }
      }

      // Upload documents after property is created
      if (formData.documents && formData.documents.length > 0) {
        try {
          const uploadPromises = formData.documents.map((doc) =>
            propertyApi.uploadPropertyDocument(property.id, doc.file, doc.type, doc.title),
          )
          await Promise.all(uploadPromises)
          toast.success({
            key: 'toasts.property.documentsUploaded',
            fallback: `Successfully uploaded ${formData.documents.length} document(s)`,
          }, { timeout: 3000 })
        } catch (error) {
          console.error(' Failed to upload documents:', error)
          // Don't fail the entire operation if document upload fails
          // Property is already created, documents can be uploaded later
          toast.error({
            key: 'toasts.property.documentsUploadFailed',
            fallback: 'Property created but failed to upload documents. You can upload them later.',
          }, { timeout: 5000 })
        }
      }

      // Apply property status after create (PATCH /properties/:id/status) – backend create defaults to available
      if (!isEditMode.value && property?.id) {
        const hasDocuments = formData.documents && formData.documents.length > 0
        const hasCompleteLegalInfo = hasLegalInfo &&
          formData.legal_info.title_deed_number &&
          formData.legal_info.compliance_status
        const effectiveStatus = (!hasDocuments || !hasCompleteLegalInfo)
          ? 'draft'
          : formData.property_status === 'draft'
            ? 'draft'
            : formData.property_status
        try {
          await propertyApi.changePropertyStatus(
            property.id,
            effectiveStatus,
            effectiveStatus === 'draft' ? 'Missing documents or legal information' : 'Set from create flow',
          )
        } catch (error) {
          console.error('Failed to set property status:', error)
        }
      }
    }
    if (isEditMode.value && property?.id) {
      try {
        await propertyApi.changePropertyStatus(
          propertyId.value,
          formData.property_status,
          'Updated from edit',
        )
      } catch (error) {
        console.error('Failed to update property status:', error)
      }
    }


    // Engagements are created separately on the property detail page —
    // property creation no longer auto-creates one.

    // Mark onboarding tour step complete
    useOnboardingTourStore().markStepComplete('create-property')

    // Show success screen instead of redirecting immediately
    showSuccess.value = true
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string } } }
    if (err?.response?.status === 403) {
      record403Permission('properties:write')
      errorMessage.value = t('common.noPermissionForAction', 'You don\'t have permission to perform this action.')
    } else {
      console.error('Failed to create property:', error)
      const errorDetails =
        error instanceof Error ? error.message : 'Failed to create property. Please try again.'
      errorMessage.value = err?.response?.data?.message ?? errorDetails
    }
    showError.value = true
  } finally {
    // Always reset loading state
    isSubmitting.value = false
  }
}

// Event handlers for modals

const closeErrorModal = () => {
  showError.value = false
}

const closeSuccessModal = () => {
  showSuccess.value = false
  router.push('/properties')
}

const stepLabels = computed(() => [
  t('features.properties.createProperty.steps.propertyDetails'),
  t('features.properties.createProperty.steps.propertyOwner', 'Property Owner'),
  t('features.properties.createProperty.steps.amenities'),
  t('features.properties.createProperty.steps.location'),
  t('features.properties.createProperty.steps.images'),
  t('features.properties.createProperty.steps.documents', 'Documents & Legal Info'),
  t('features.properties.createProperty.steps.units', 'Units'),
  t('features.properties.createProperty.steps.review'),
])

const addUnit = () => {
  units.value.push({
    unit_number: String(units.value.length + 1),
    unit_type: 'whole_property',
    bedrooms: 0,
    bathrooms: 0,
  })
}

const removeUnit = (index: number) => {
  units.value.splice(index, 1)
}

const BEDROOM_MAX = 9
const BATHROOM_MAX = 8

const stepBedrooms = (unit: UnitFormItem, delta: number) => {
  const current = unit.bedrooms ?? 0
  unit.bedrooms = Math.max(0, Math.min(BEDROOM_MAX, current + delta))
}

const stepBathrooms = (unit: UnitFormItem, delta: number) => {
  const current = unit.bathrooms ?? 0
  unit.bathrooms = Math.max(0, Math.min(BATHROOM_MAX, current + delta))
}

const showBulkAddModal = ref(false)
const bulkAddCount = ref(5)
const bulkAddType = ref('apartment')

const openBulkAddModal = () => {
  bulkAddCount.value = 5
  bulkAddType.value = 'apartment'
  showBulkAddModal.value = true
}

const closeBulkAddModal = () => {
  showBulkAddModal.value = false
}

const bulkAddUnits = () => {
  const count = Math.min(50, Math.max(2, Math.floor(bulkAddCount.value)))
  const start = units.value.length + 1
  for (let i = 0; i < count; i++) {
    units.value.push({
      unit_number: String(start + i),
      unit_type: bulkAddType.value,
      bedrooms: 0,
      bathrooms: 0,
    })
  }
  closeBulkAddModal()
  toast.success({
    key: 'toasts.property.unitsBulkAdded',
    fallback: `${count} unit(s) added.`,
  }, { timeout: 3000 })
}

// Fetch owners for selection
const fetchOwners = async () => {
  isLoadingOwners.value = true
  try {
    const response = await ownerApi.getOwners({ page_size: 100 })
    owners.value = response.owners || []
  } catch (error) {
    console.error('Failed to fetch owners:', error)
  } finally {
    isLoadingOwners.value = false
  }
}

// Load property data if in edit mode
onMounted(async () => {
  await fetchOwners()

  // If owner_id is in query params, set it as selected
  const ownerIdFromQuery = route.query.owner_id as string
  if (ownerIdFromQuery && owners.value.find((o) => o.id === ownerIdFromQuery)) {
    selectedOwnerId.value = ownerIdFromQuery
  }

  // Load property data if in edit mode
  if (isEditMode.value) {
    await loadPropertyData()
  }
})
</script>

<template>
  <div class="bg-white">
    <!-- Full Preview Drawer (Sheet) -->
    <Sheet :open="showFullPreview" @update:open="showFullPreview = $event" direction="right">
      <div class="flex flex-col h-full">
        <!-- Header -->
        <div class="flex items-center justify-between p-6 border-b">
          <h2 class="text-2xl font-bold">
            {{ t('features.properties.createProperty.fullPreview') }}
          </h2>
          <button
            @click="showFullPreview = false"
            class="p-2 hover:bg-zinc-100 rounded-lg transition-colors"
          >
            <X class="w-6 h-6" />
          </button>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-y-auto p-6 space-y-6">
          <!-- Property Title -->
          <h3 class="text-3xl font-bold text-zinc-900">{{ formData.title || 'N/A' }}</h3>

          <!-- Property Info Badge -->
          <div class="flex items-center gap-4 text-sm text-zinc-600">
            <div class="flex items-center gap-1">
              <Icon icon="mdi:home-variant-outline" :size="16" />
              <span>{{ formData.property_type ? t(`features.properties.propertyType.${formData.property_type}`, formData.property_type) : t('common.notAvailable', 'N/A') }}</span>
            </div>
            <span>·</span>
            <span>{{ formData.bedrooms }} {{ t('features.dashboard.bedrooms') }}</span>
            <span>·</span>
            <span>{{ formData.bathrooms }} {{ t('features.dashboard.bathrooms') }}</span>
          </div>

          <!-- Listing Type -->
          <div class="flex items-center gap-4">
            <span class="px-3 py-1 bg-zinc-100 rounded-full text-sm font-medium text-zinc-900">
              {{ t(`features.properties.propertyType.${formData.property_type}`, formData.property_type) }}
            </span>
          </div>

          <!-- Divider -->
          <div class="border-t border-zinc-200"></div>

          <!-- Images Section -->
          <div>
            <h4 class="text-lg font-semibold mb-4">{{ t('features.properties.createProperty.preview.images', 'Images') }}</h4>
            <div v-if="previewImages.length > 0" class="grid grid-cols-2 gap-4">
              <div v-for="(preview, index) in previewImages" :key="index" class="relative">
                <div class="aspect-video bg-zinc-100 rounded-lg overflow-hidden">
                  <img
                    :src="preview"
                    :alt="`Image ${index + 1}`"
                    class="w-full h-full object-cover"
                  />
                </div>
                <div
                  v-if="index === 0"
                  class="absolute top-2 left-2 bg-zinc-900/30 text-white px-2 py-1 text-xs rounded"
                >
                  {{ t('features.properties.createProperty.preview.cover', 'Cover') }}
                </div>
              </div>
            </div>
            <p v-else class="text-zinc-500">{{ t('features.properties.createProperty.preview.noImages', 'No images uploaded yet') }}</p>
          </div>

          <!-- Divider -->
          <div class="border-t border-zinc-200"></div>

          <!-- Description -->
          <div>
            <h4 class="text-lg font-semibold mb-2">
              {{ t('features.properties.createProperty.description') }}
            </h4>
            <p class="text-zinc-600">
              {{ formData.description || t('common.placeholders.describeProperty') }}
            </p>
          </div>

          <!-- Divider -->
          <div class="border-t border-zinc-200"></div>

          <!-- Property Details -->
          <div class="grid grid-cols-2 gap-6">
            <div>
              <h4 class="text-lg font-semibold mb-2">
                {{ t('features.properties.createProperty.steps.propertyDetails') }}
              </h4>
              <div class="space-y-2 text-sm">
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.totalArea') }}:</span
                  >
                  <span class="font-medium">{{ formData.characteristics.total_area || 0 }} m²</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.livingArea') }}:</span
                  >
                  <span class="font-medium"
                    >{{ formData.characteristics.living_area || 0 }} m²</span
                  >
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.landArea') }}:</span
                  >
                  <span class="font-medium">{{ formData.characteristics.land_area || 0 }} m²</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.parkingSpaces') }}:</span
                  >
                  <span class="font-medium">{{
                    formData.characteristics.parking_spaces || 0
                  }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.yearBuilt') }}:</span
                  >
                  <span class="font-medium">{{
                    formData.characteristics.year_built || 'N/A'
                  }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.condition') }}:</span
                  >
                  <span class="font-medium capitalize">{{
                    formData.characteristics.condition || 'N/A'
                  }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600"
                    >{{ t('features.properties.createProperty.furnishing') }}:</span
                  >
                  <span class="font-medium">{{
                    formData.furnishing
                      ? formData.furnishing
                          .replace('_', ' ')
                          .split(' ')
                          .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
                          .join(' ')
                      : 'N/A'
                  }}</span>
                </div>
              </div>
            </div>

            <div>
              <h4 class="text-lg font-semibold mb-2">
                {{ t('features.properties.createProperty.utilities') }}
              </h4>
              <div class="space-y-2 text-sm">
                <div v-if="formData.utilities.electricity" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{ t('features.properties.createProperty.utilitiesElectricity') }}</span>
                </div>
                <div v-if="formData.utilities.water" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{ t('features.properties.createProperty.utilitiesWater') }}</span>
                </div>
                <div v-if="formData.utilities.gas" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{ t('features.properties.createProperty.utilitiesGas') }}</span>
                </div>
                <div v-if="formData.utilities.internet" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{ t('features.properties.createProperty.utilitiesInternet') }}</span>
                </div>
                <div v-if="formData.utilities.cable_tv" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{ t('features.properties.createProperty.utilitiesCableTv') }}</span>
                </div>
                <div v-if="formData.utilities.waste_collection" class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-green-600" />
                  <span>{{
                    t('features.properties.createProperty.utilitiesWasteCollection')
                  }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Divider -->
          <div class="border-t border-zinc-200"></div>

          <!-- Amenities / Features -->
          <div>
            <h4 class="text-lg font-semibold mb-4">
              {{ t('features.properties.createProperty.features') }}
            </h4>
            <div class="grid grid-cols-3 gap-4">
              <div
                v-if="formData.features.has_garden"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:flower-outline" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.garden')
                }}</span>
              </div>
              <div
                v-if="formData.features.has_pool"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:pool" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.swimmingPool')
                }}</span>
              </div>
              <div
                v-if="formData.features.has_security"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:shield-lock-outline" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.security')
                }}</span>
              </div>
              <div
                v-if="formData.features.has_air_conditioning"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:air-conditioner" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.airConditioning')
                }}</span>
              </div>
              <div
                v-if="formData.features.has_elevator"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:elevator-passenger" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.elevator')
                }}</span>
              </div>
              <div
                v-if="formData.features.pet_friendly"
                class="flex flex-col items-center p-4 border rounded-lg"
              >
                <Icon icon="mdi:pool" :size="32" class="text-zinc-600 mb-2" />
                <span class="text-sm">{{
                  t('features.properties.createProperty.facilities.petFriendly')
                }}</span>
              </div>
            </div>
          </div>

          <!-- Divider -->
          <div class="border-t border-zinc-200"></div>

          <!-- Location -->
          <div>
            <h4 class="text-lg font-semibold mb-2">{{ t('features.properties.createProperty.preview.location', 'Location') }}</h4>
            <div class="space-y-1 text-sm">
              <div class="flex items-start gap-2">
                <MapPin class="w-5 h-5 text-zinc-400 mt-0.5" />
                <div>
                  <p class="font-medium text-zinc-900">{{ formData.address.street || 'N/A' }}</p>
                  <p class="text-zinc-600">
                    {{ formData.neighborhood || 'N/A' }}, {{ formData.address.city || 'N/A' }}
                  </p>
                  <p class="text-zinc-600">
                    {{ formData.region || 'N/A' }}, {{ formData.address.country || 'N/A' }}
                  </p>
                </div>
              </div>
            </div>
            <p class="text-xs text-zinc-500 mt-3 bg-zinc-50 p-3 rounded">
              {{ t('features.properties.createProperty.preview.privacyHint', "We'll only share your address with clients who look up your listing as outlined in") }}
              <a href="#" class="text-primary underline">{{ t('features.properties.createProperty.preview.privacyPolicy', 'privacy policy') }}</a>.
            </p>
          </div>
        </div>
      </div>
    </Sheet>

    <!-- Error Modal -->
    <Transition name="modal">
      <div
        v-if="showError"
        class="fixed inset-0 bg-white/50 backdrop-blur-sm flex items-center justify-center z-50"
        @click.self="closeErrorModal"
      >
        <Transition name="bounce">
          <div
            v-if="showError"
            class="bg-white rounded-xl p-10 max-w-lg mx-4 text-center shadow-lg border border-zinc-200"
          >
            <!-- Error Icon -->
            <div class="relative w-20 h-20 mx-auto mb-6">
              <div
                class="w-full h-full bg-red-600 rounded-full flex items-center justify-center shadow-lg"
              >
                <svg
                  class="w-10 h-10 text-white"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                  stroke-width="2"
                >
                  <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </div>
              <!-- Decorative elements -->
              <div class="absolute -top-1 -right-1 w-3 h-3 bg-red-200 rounded-full"></div>
              <div class="absolute top-0 right-0 w-4 h-4 bg-red-100 rounded-full"></div>
              <div class="absolute -bottom-1 -left-1 w-2 h-2 bg-red-200 rounded-full"></div>
            </div>

            <!-- Error Message -->
            <h3 class="text-3xl font-bold text-zinc-900 mb-4">{{ t('features.properties.createProperty.errorTitle', 'Oops, something went wrong') }}</h3>
            <p class="text-zinc-600 mb-8 text-lg leading-relaxed">
              {{
                errorMessage ||
                t('features.properties.createProperty.errorDescription', 'We encountered an issue while creating your property listing. Please try again.')
              }}
            </p>

            <!-- Action Buttons -->
            <div class="flex gap-4">
              <button
                @click="closeErrorModal"
                class="flex-1 px-6 py-3 bg-zinc-100 text-zinc-900 font-medium rounded-lg hover:bg-zinc-200 transition-all"
              >
                {{ t('common.buttons.cancel') }}
              </button>
              <button
                @click="closeErrorModal"
                class="flex-1 px-6 py-3 bg-zinc-900 text-white font-medium rounded-lg hover:bg-zinc-800 transition-all"
              >
                {{ t('common.buttons.tryAgain', 'Try Again') }}
              </button>
            </div>
          </div>
        </Transition>
      </div>
    </Transition>

    <!-- Header -->
    <div
      data-tour="create-property"
      class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4"
    >
      <PageHeader
        :title="t('features.properties.createProperty.title')"
        :breadcrumbs="[{ label: t('properties.title', 'Properties'), path: '/properties' }, { label: t('features.properties.createProperty.title') }]"
      >
        <template #actions>
          <button
            @click="handleCancel"
            class="px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 rounded-lg hover:bg-zinc-200 transition-colors"
          >
            {{ t('common.buttons.cancel') }}
          </button>
        </template>
      </PageHeader>
    </div>

    <!-- Steps Container -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <!-- Current Step Content -->
      <Transition name="slide-fade" mode="out-in">
        <div :key="currentStep">
          <!-- Step 1: Property Details -->
          <div v-if="currentStep === 1" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('features.properties.createProperty.steps.propertyDetails') }}
            </h2>

            <!--
              Engagement type intentionally NOT collected here.
              A property is a physical asset; engagements (rental / sales /
              tax) are separate entities and are created after the property
              via the engagement flow on the property detail page. Mirrors
              the original maagi-ui design.
            -->

            <!-- Property Status -->
            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('features.properties.detail.status', 'Status') }}
              </label>
              <select
                v-model="formData.property_status"
                class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
              >
                <option value="available">{{ t('features.properties.status.available', 'Available') }}</option>
                <option value="rented">{{ t('features.properties.status.rented', 'Rented') }}</option>
                <option value="maintenance">{{ t('features.properties.status.maintenance', 'Maintenance') }}</option>
                <option value="under_construction">{{ t('features.properties.status.underConstruction', 'Under construction') }}</option>
                <option value="sold">{{ t('features.properties.status.sold', 'Sold') }}</option>
                <option value="draft">{{ t('features.properties.status.draft', 'Draft') }}</option>
              </select>
            </div>

            <!-- Property Details Form -->
            <div class="space-y-6">
              <!-- Title -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.propertyName') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.title"
                  type="text"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  :placeholder="t('common.placeholders.describeProperty')"
                />
              </div>

              <!-- Property Type -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.propertyType') }}
                  <RequiredField :required="true" />
                </label>
                <select
                  v-model="formData.property_type"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                >
                  <option value="apartment">
                    {{ t('features.properties.propertyType.apartment') }}
                  </option>
                  <option value="house">{{ t('features.properties.propertyType.house') }}</option>
                  <option value="commercial">
                    {{ t('features.properties.propertyType.commercial') }}
                  </option>
                  <option value="land">{{ t('features.properties.propertyType.land') }}</option>
                  <option value="office">{{ t('features.properties.propertyType.office') }}</option>
                  <option value="warehouse">
                    {{ t('features.properties.propertyType.warehouse') }}
                  </option>
                  <option value="retail">{{ t('features.properties.propertyType.retail') }}</option>
                  <option value="building">{{ t('features.properties.propertyType.building') }}</option>
                </select>
              </div>

              <!-- Bedrooms & Bathrooms -->
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('features.properties.createProperty.bedrooms') }}
                    <RequiredField :required="true" />
                  </label>
                  <input
                    v-model="formData.bedrooms"
                    type="number"
                    min="0"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('features.properties.createProperty.bathrooms') }}
                    <RequiredField :required="true" />
                  </label>
                  <input
                    v-model="formData.bathrooms"
                    type="number"
                    min="0"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  />
                </div>
              </div>


              <!-- Furnishing Status -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.furnishing') }}
                </label>
                <select
                  v-model="formData.furnishing"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                >
                  <option value="fully_furnished">
                    {{ t('features.properties.createProperty.furnishingOptions.fullyFurnished') }}
                  </option>
                  <option value="semi_furnished">
                    {{ t('features.properties.createProperty.furnishingOptions.semiFurnished') }}
                  </option>
                  <option value="unfurnished">
                    {{ t('features.properties.createProperty.furnishingOptions.unfurnished') }}
                  </option>
                </select>
              </div>

              <!-- Description -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.description') }}
                </label>
                <textarea
                  v-model="formData.description"
                  rows="4"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  :placeholder="t('common.placeholders.describeProperty')"
                ></textarea>
              </div>
            </div>
          </div>

          <!-- Step 2: Property Owner -->
          <div v-else-if="currentStep === 2" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('features.properties.createProperty.steps.propertyOwner', 'Property Owner') }}
            </h2>
            <p class="text-sm text-zinc-500 -mt-4">
              {{ t('features.properties.createProperty.ownerStepDesc', 'Every property must be assigned to an owner. Pick from your existing owners or create a new one first.') }}
            </p>

            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('features.properties.createProperty.propertyOwner', 'Property Owner') }}
                <RequiredField :required="true" />
              </label>
              <template v-if="!isLoadingOwners && owners.length === 0">
                <div class="rounded-lg border-2 border-dashed border-amber-300 bg-amber-50 p-4 text-center">
                  <p class="text-sm font-medium text-amber-800 mb-2">
                    {{ t('features.properties.createProperty.noOwnersYet', 'No owners found') }}
                  </p>
                  <p class="text-xs text-amber-600 mb-3">
                    {{ t('features.properties.createProperty.noOwnersHint', 'You need to create a property owner before adding a property.') }}
                  </p>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 px-4 py-2 bg-zinc-900 text-white text-sm font-medium rounded-lg hover:bg-zinc-800 transition-colors"
                    @click="$router.push({ name: 'property-owners' })"
                  >
                    {{ t('features.properties.createProperty.createOwnerFirst', 'Create an Owner') }}
                  </button>
                </div>
              </template>
              <template v-else>
                <SearchableSelect
                  v-model="selectedOwnerId"
                  :options="owners.map((o) => ({
                    value: o.id,
                    label: (['company', 'trust', 'partnership'].includes(o.owner_type) && o.company_name
                      ? o.company_name
                      : `${o.first_name || ''} ${o.last_name || ''}`.trim()) +
                      (o.owner_code ? ` (${o.owner_code})` : '') +
                      (o.email ? ` — ${o.email}` : ''),
                  }))"
                  :placeholder="t('features.properties.createProperty.selectOwner', 'Select an owner')"
                  :loading="isLoadingOwners"
                />
                <p class="text-xs text-zinc-500 mt-2">
                  {{ t('features.properties.createProperty.ownerAssignHint', 'Every property must have an assigned owner') }}
                </p>
              </template>
            </div>
          </div>

          <!-- Step 3: Amenities -->
          <div v-else-if="currentStep === 3" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('features.properties.createProperty.steps.amenities') }}
            </h2>

            <!-- Features -->
            <div>
              <h3 class="text-lg font-semibold text-zinc-900 mb-4">
                {{ t('features.properties.createProperty.features') }}
              </h3>
              <div class="grid grid-cols-2 gap-4">
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_garden
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_garden" class="hidden" />
                  <Icon icon="mdi:flower-outline" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.garden')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_pool
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_pool" class="hidden" />
                  <Icon icon="mdi:pool" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.swimmingPool')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_balcony
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_balcony" class="hidden" />
                  <Icon icon="mdi:balcony" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.balcony')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_terrace
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_terrace" class="hidden" />
                  <Icon icon="mdi:terrace" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.terrace')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_elevator
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_elevator" class="hidden" />
                  <Icon icon="mdi:elevator-passenger" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.elevator')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_security
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_security" class="hidden" />
                  <Icon icon="mdi:shield-lock-outline" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.security')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_air_conditioning
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input
                    type="checkbox"
                    v-model="formData.features.has_air_conditioning"
                    class="hidden"
                  />
                  <Icon icon="mdi:air-conditioner" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.airConditioning')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.has_storage
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.has_storage" class="hidden" />
                  <Icon icon="mdi:package-variant" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.storage')
                  }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="
                    formData.features.pet_friendly
                      ? 'border-zinc-900 bg-zinc-50'
                      : 'border-zinc-300 hover:bg-zinc-50'
                  "
                >
                  <input type="checkbox" v-model="formData.features.pet_friendly" class="hidden" />
                  <Icon icon="mdi:paw" :size="24" class="text-zinc-600" />
                  <span class="text-sm">{{
                    t('features.properties.createProperty.facilities.petFriendly')
                  }}</span>
                </label>
              </div>
            </div>

            <!-- Additional Properties -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.totalArea', 'Total Area (m²)') }}
                  <span class="text-red-500" aria-hidden="true">*</span>
                </label>
                <input
                  v-model.number="formData.characteristics.total_area"
                  type="number"
                  min="1"
                  step="1"
                  required
                  :placeholder="t('features.properties.createProperty.totalAreaPlaceholder', 'e.g. 120')"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                />
                <p
                  v-if="(formData.characteristics?.total_area ?? 0) <= 0"
                  class="text-xs text-amber-600 mt-1"
                >
                  {{ t('features.properties.createProperty.totalAreaRequired', 'Total area is required and must be greater than 0.') }}
                </p>
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">{{ t('features.properties.createProperty.livingArea', 'Living Area (m²)') }}</label>
                <input
                  v-model.number="formData.characteristics.living_area"
                  type="number"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">{{ t('features.properties.createProperty.parkingSpaces', 'Parking Spaces') }}</label>
                <input
                  v-model.number="formData.characteristics.parking_spaces"
                  type="number"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">{{ t('features.properties.createProperty.floors', 'Floors') }}</label>
                <input
                  v-model.number="formData.characteristics.floors"
                  type="number"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                />
              </div>
            </div>
          </div>

          <!-- Step 4: Location -->
          <div v-else-if="currentStep === 4" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('features.properties.createProperty.steps.location') }}
            </h2>

            <div class="space-y-6">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('features.properties.createProperty.location.streetAddress') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.address.street"
                  type="text"
                  class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  :placeholder="t('features.properties.createProperty.location.enterStreetAddress')"
                />
              </div>

              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('features.properties.createProperty.location.city') }}
                    <RequiredField :required="true" />
                  </label>
                  <input
                    v-model="formData.address.city"
                    type="text"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                    :placeholder="t('features.properties.createProperty.location.enterCity')"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">{{
                    t('features.properties.createProperty.location.neighborhood')
                  }}</label>
                  <input
                    v-model="formData.neighborhood"
                    type="text"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                    :placeholder="
                      t('features.properties.createProperty.location.enterNeighborhood')
                    "
                  />
                </div>
              </div>

              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">{{
                    t('features.properties.createProperty.location.district')
                  }}</label>
                  <input
                    v-model="formData.address.district"
                    type="text"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">{{
                    t('features.properties.createProperty.location.region')
                  }}</label>
                  <input
                    v-model="formData.region"
                    type="text"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  />
                </div>
              </div>

              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('features.properties.createProperty.location.country') }}
                    <RequiredField :required="true" />
                  </label>
                  <select
                    v-model="formData.address.country"
                    class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                  >
                    <option value="">{{ t('common.select', 'Select') }}</option>
                    <option value="Benin">{{ t('common.countries.benin', 'Benin') }}</option>
                    <option value="Burkina Faso">{{ t('common.countries.burkina_faso', 'Burkina Faso') }}</option>
                    <option value="Cameroon">{{ t('common.countries.cameroon', 'Cameroon') }}</option>
                    <option value="Canada">{{ t('common.countries.canada', 'Canada') }}</option>
                    <option value="Chad">{{ t('common.countries.chad', 'Chad') }}</option>
                    <option value="Congo">{{ t('common.countries.congo', 'Congo') }}</option>
                    <option value="Côte d'Ivoire">{{ t('common.countries.cote_d_ivoire', "Côte d'Ivoire") }}</option>
                    <option value="DR Congo">{{ t('common.countries.dr_congo', 'DR Congo') }}</option>
                    <option value="Egypt">{{ t('common.countries.egypt', 'Egypt') }}</option>
                    <option value="Ethiopia">{{ t('common.countries.ethiopia', 'Ethiopia') }}</option>
                    <option value="France">{{ t('common.countries.france', 'France') }}</option>
                    <option value="Gabon">{{ t('common.countries.gabon', 'Gabon') }}</option>
                    <option value="Ghana">{{ t('common.countries.ghana', 'Ghana') }}</option>
                    <option value="Guinea">{{ t('common.countries.guinea', 'Guinea') }}</option>
                    <option value="Kenya">{{ t('common.countries.kenya', 'Kenya') }}</option>
                    <option value="Mali">{{ t('common.countries.mali', 'Mali') }}</option>
                    <option value="Morocco">{{ t('common.countries.morocco', 'Morocco') }}</option>
                    <option value="Niger">{{ t('common.countries.niger', 'Niger') }}</option>
                    <option value="Nigeria">{{ t('common.countries.nigeria', 'Nigeria') }}</option>
                    <option value="Rwanda">{{ t('common.countries.rwanda', 'Rwanda') }}</option>
                    <option value="Senegal">{{ t('common.countries.senegal', 'Senegal') }}</option>
                    <option value="South Africa">{{ t('common.countries.south_africa', 'South Africa') }}</option>
                    <option value="Tanzania">{{ t('common.countries.tanzania', 'Tanzania') }}</option>
                    <option value="Togo">{{ t('common.countries.togo', 'Togo') }}</option>
                    <option value="Tunisia">{{ t('common.countries.tunisia', 'Tunisia') }}</option>
                    <option value="Uganda">{{ t('common.countries.uganda', 'Uganda') }}</option>
                    <option value="United Kingdom">{{ t('common.countries.united_kingdom', 'United Kingdom') }}</option>
                    <option value="United States">{{ t('common.countries.united_states', 'United States') }}</option>
                  </select>
                </div>
              </div>

              <!-- GPS Coordinates (optional) -->
              <div class="border-2 border-dashed border-zinc-300 rounded-lg p-6 text-center">
                <MapPin class="w-12 h-12 text-zinc-400 mx-auto mb-3" />
                <p class="text-sm text-zinc-600 mb-2">
                  {{ t('features.properties.createProperty.location.gpsCoordinates') }}
                </p>
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-zinc-700 mb-2">{{
                      t('features.properties.createProperty.location.latitude')
                    }}</label>
                    <input
                      v-model.number="formData.gps.latitude"
                      type="number"
                      step="0.000001"
                      class="w-full px-4 py-2 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                    />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-zinc-700 mb-2">{{
                      t('features.properties.createProperty.location.longitude')
                    }}</label>
                    <input
                      v-model.number="formData.gps.longitude"
                      type="number"
                      step="0.000001"
                      class="w-full px-4 py-2 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 5: Images - Enhanced Dropzone -->
          <div v-else-if="currentStep === 5" class="space-y-8">
            <div>
              <h2 class="text-2xl font-semibold text-zinc-900 mb-2">
                {{ t('features.properties.createProperty.steps.images') }}
              </h2>
              <p class="text-sm text-zinc-500">
                {{ t('features.properties.createProperty.imagesDescription', 'Upload high-quality images of your property. The first image will be used as the cover photo.') }}
              </p>
            </div>

            <!-- Enhanced Dropzone -->
            <div
              :class="[
                'border-2 rounded-xl p-12 text-center transition-all',
                isDraggingImage
                  ? 'border-primary bg-zinc-50 border-solid'
                  : 'border-dashed border-zinc-200 bg-zinc-50 hover:border-primary hover:bg-zinc-50/30',
              ]"
              @drop="handleImageDrop"
              @dragover="handleImageDragOver"
              @dragleave="handleImageDragLeave"
            >
              <div
                class="mx-auto w-16 h-16 rounded-full bg-zinc-50 flex items-center justify-center mb-4"
              >
                <ImageIcon class="w-8 h-8 text-primary" />
              </div>
              <p class="text-lg font-semibold text-zinc-900 mb-2">
                {{ t('features.properties.createProperty.uploadImages') }}
              </p>
              <p class="text-sm text-zinc-500 mb-4">
                {{ t('features.properties.createProperty.dragDrop', 'Drag and drop images here, or') }}
              </p>
              <input
                type="file"
                multiple
                accept="image/*"
                @change="handleImageUpload"
                class="hidden"
                id="image-upload"
              />
              <label
                for="image-upload"
                class="inline-flex items-center gap-2 px-6 py-3 bg-primary text-white rounded-lg cursor-pointer hover:bg-primary-700 transition-colors font-medium text-sm"
              >
                <Upload class="w-4 h-4" />
                {{ t('features.properties.createProperty.chooseFiles', 'Choose Files') }}
              </label>
              <p v-if="previewImages.length > 0" class="text-sm text-green-600 font-medium mt-4">
                {{ previewImages.length }}
                {{ t('features.properties.createProperty.imagesSelected', 'image(s) selected') }}
              </p>
            </div>

            <!-- Image Previews Grid -->
            <div v-if="previewImages.length > 0" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4">
              <div
                v-for="(preview, index) in previewImages"
                :key="index"
                class="relative group aspect-square"
              >
                <div class="w-full h-full bg-zinc-50 rounded-xl overflow-hidden border border-zinc-200">
                  <img
                    :src="preview"
                    :alt="`Image ${index + 1}`"
                    class="w-full h-full object-cover"
                  />
                  <div
                    v-if="index === 0"
                    class="absolute top-2 left-2 bg-primary text-white px-2 py-1 text-xs font-semibold rounded"
                  >
                    {{ t('features.properties.createProperty.coverPhoto', 'Cover') }}
                  </div>
                  <button
                    @click="removeImage(index)"
                    class="absolute top-2 right-2 bg-[#EF4444] text-white p-1.5 rounded-lg opacity-0 group-hover:opacity-100 transition-opacity hover:bg-[#DC2626]"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 6: Documents & Legal Info -->
          <div v-else-if="currentStep === 6" class="space-y-6">
            <div>
              <h2 class="text-2xl font-semibold text-zinc-900 mb-2">
                {{ t('features.properties.createProperty.steps.documents', 'Documents & Legal Information') }}
              </h2>
              <p class="text-sm text-zinc-500">
                {{ t('features.properties.createProperty.documentsDescription', 'Upload property documents and provide legal information (optional)') }}
              </p>
            </div>

            <!-- Documents Upload Section - Enhanced Dropzone -->
            <div class="space-y-4">
              <h3 class="text-lg font-semibold text-zinc-900">
                {{ t('features.properties.createProperty.documents', 'Documents') }}
              </h3>
              <div
                :class="[
                  'border-2 rounded-xl p-8 text-center transition-all',
                  isDraggingDocument
                    ? 'border-primary bg-zinc-50 border-solid'
                    : 'border-dashed border-zinc-200 bg-zinc-50 hover:border-primary hover:bg-zinc-50/30',
                ]"
                @drop="handleDocumentDrop"
                @dragover="handleDocumentDragOver"
                @dragleave="handleDocumentDragLeave"
              >
                <div
                  class="mx-auto w-12 h-12 rounded-full bg-zinc-50 flex items-center justify-center mb-4"
                >
                  <FileText class="w-6 h-6 text-primary" />
                </div>
                <p class="text-sm text-zinc-500 mb-4">
                  {{ t('features.properties.createProperty.uploadDocuments', 'Upload property documents (title deed, survey plan, etc.)') }}
                </p>
                <input
                  type="file"
                  multiple
                  accept=".pdf,.doc,.docx,.xls,.xlsx,.txt,.csv"
                  @change="handleDocumentUpload"
                  class="hidden"
                  id="document-upload"
                />
                <label
                  for="document-upload"
                  class="inline-flex items-center gap-2 px-6 py-3 bg-primary text-white rounded-lg cursor-pointer hover:bg-primary-700 transition-colors font-medium text-sm"
                >
                  <Upload class="w-4 h-4" />
                  {{ t('features.properties.createProperty.chooseDocuments', 'Choose Documents') }}
                </label>
              </div>

              <!-- Document List with Success States -->
              <div v-if="formData.documents.length > 0" class="space-y-3">
                <div
                  v-for="(doc, index) in formData.documents"
                  :key="index"
                  class="flex items-center justify-between p-4 bg-green-50 border border-green-100 rounded-lg"
                >
                  <div class="flex items-center gap-3">
                    <CheckCircle class="w-5 h-5 text-green-600 shrink-0" />
                    <div>
                      <p class="text-sm font-semibold text-zinc-900">{{ doc.title || doc.file.name }}</p>
                      <p class="text-xs text-zinc-500">{{ doc.type }}</p>
                    </div>
                  </div>
                  <button
                    @click="removeDocument(index)"
                    class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>
            </div>

            <!-- Legal Information Section - Conditional Reveal -->
            <div class="space-y-4">
              <!-- Card Link Toggle -->
              <div
                v-if="!addLegalInfo"
                @click="addLegalInfo = true"
                class="p-6 border-2 border-dashed border-zinc-200 rounded-xl cursor-pointer hover:border-primary hover:bg-zinc-50/30 transition-all group"
              >
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-4">
                    <div class="p-3 bg-zinc-50 rounded-lg group-hover:bg-primary/10 transition-colors">
                      <CreditCard class="w-6 h-6 text-primary" />
                    </div>
                    <div>
                      <h3 class="text-base font-semibold text-zinc-900 mb-1">
                        {{ t('features.properties.createProperty.legalInfo', 'Legal Information') }}
                      </h3>
                      <p class="text-sm text-zinc-500">
                        {{ t('features.properties.createProperty.legalInfoHelper', 'Title deed, tax ID, compliance status, etc.') }}
                      </p>
                    </div>
                  </div>
                  <Plus class="w-5 h-5 text-zinc-500 group-hover:text-primary transition-colors" />
                </div>
              </div>

              <!-- Skip for Now Button -->
              <div v-if="!addLegalInfo">
                <button
                  @click="nextStep()"
                  class="text-sm text-zinc-500 hover:text-primary underline"
                >
                  {{ t('common.skipForNow', 'Skip for now') }}
                </button>
              </div>

              <!-- Legal Info Form - Smooth Slide Down -->
              <Transition name="slide-down">
                <div v-if="addLegalInfo" class="space-y-4">
                  <div class="flex items-center justify-between mb-4">
                    <h3 class="text-lg font-semibold text-zinc-900">
                      {{ t('features.properties.createProperty.legalInfo', 'Legal Information') }}
                    </h3>
                    <button
                      @click="addLegalInfo = false"
                      class="p-2 text-zinc-500 hover:text-zinc-900 hover:bg-zinc-50 rounded-lg transition-colors"
                    >
                      <X class="w-5 h-5" />
                    </button>
                  </div>
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4 max-w-[800px]">
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.titleDeedNumber', 'Title Deed Number') }}
                      </label>
                      <input
                        v-model="formData.legal_info.title_deed_number"
                        type="text"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.titleDeedDate', 'Title Deed Date') }}
                      </label>
                      <DatePicker
                        v-model="formData.legal_info.title_deed_date"
                        :placeholder="t('features.properties.createProperty.selectTitleDeedDate', 'Select title deed date')"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.landCertificate', 'Land Certificate') }}
                      </label>
                      <input
                        v-model="formData.legal_info.land_certificate"
                        type="text"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.taxId', 'Tax ID') }}
                      </label>
                      <input
                        v-model="formData.legal_info.tax_id"
                        type="text"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.zoningType', 'Zoning Type') }}
                      </label>
                      <input
                        v-model="formData.legal_info.zoning_type"
                        type="text"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.buildingPermit', 'Building Permit') }}
                      </label>
                      <input
                        v-model="formData.legal_info.building_permit"
                        type="text"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-zinc-600 mb-2">
                        {{ t('features.properties.createProperty.complianceStatus', 'Compliance Status') }}
                      </label>
                      <select
                        v-model="formData.legal_info.compliance_status"
                        class="w-full max-w-[400px] px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                      >
                        <option value="">{{ t('common.select', 'Select...') }}</option>
                        <option value="compliant">{{ t('features.properties.createProperty.compliant', 'Compliant') }}</option>
                        <option value="non_compliant">{{ t('features.properties.createProperty.nonCompliant', 'Non-Compliant') }}</option>
                        <option value="pending">{{ t('features.properties.createProperty.pending', 'Pending') }}</option>
                      </select>
                    </div>
                  </div>
                </div>
              </Transition>
            </div>
          </div>

          <!-- Step 7: Units (optional - add rentable units for lease assignment) -->
          <div v-else-if="currentStep === 7" class="space-y-6">
            <div class="text-center mb-8">
              <h2 class="text-2xl font-bold text-zinc-900 mb-2">
                {{ t('features.properties.createProperty.steps.units', 'Units') }}
              </h2>
              <p class="text-sm text-zinc-500 max-w-2xl mx-auto">
                {{ t('features.properties.createProperty.unitsDescription', 'A default unit is created automatically for single-unit properties. Add units here only for multi-unit properties like buildings or complexes.') }}
              </p>
            </div>

            <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-visible">
              <div class="px-6 py-4 border-b border-slate-100 bg-zinc-50/50 rounded-t-xl">
                <h3 class="text-base font-semibold text-zinc-900">{{ t('features.properties.createProperty.unitsList', 'Units') }}</h3>
              </div>

              <template v-if="units.length === 0">
                <div class="p-8 text-center">
                  <p class="text-sm text-zinc-500 mb-6">
                    {{ t('features.properties.createProperty.noUnitsYet', 'No additional units. A default unit will be created automatically. Add units here only for multi-unit properties.') }}
                  </p>
                  <div class="flex flex-wrap items-center justify-center gap-3">
                    <Button type="button" variant="default" size="sm" @click="addUnit">
                      <Plus class="w-4 h-4 mr-1.5" />
                      {{ t('features.properties.createProperty.addUnit', 'Add unit') }}
                    </Button>
                    <button
                      type="button"
                      class="text-sm text-primary hover:text-primary underline font-medium"
                      @click="openBulkAddModal"
                    >
                      {{ t('features.properties.createProperty.bulkAddUnits', 'Bulk add units') }}
                    </button>
                  </div>
                </div>
              </template>

              <template v-else>
                <!-- Header row: Unit # | Type | Specs | Action -->
                <div
                  class="grid items-center gap-4 px-6 py-3 border-b border-slate-100 text-xs font-medium text-zinc-500 uppercase tracking-wide"
                  style="grid-template-columns: 1fr 1.2fr 100px 100px 44px;"
                >
                  <span>{{ t('features.properties.createProperty.unitNumber', 'Unit number') }}</span>
                  <span>{{ t('features.properties.createProperty.unitType', 'Type') }}</span>
                  <span class="flex items-center gap-1">
                    <BedDouble class="w-3.5 h-3.5 opacity-70" />
                    {{ t('common.bedrooms') }}
                  </span>
                  <span class="flex items-center gap-1">
                    <Bath class="w-3.5 h-3.5 opacity-70" />
                    {{ t('common.bathroom') }}
                  </span>
                  <span class="sr-only">{{ t('common.buttons.remove', 'Remove') }}</span>
                </div>

                <div
                  v-for="(unit, index) in units"
                  :key="index"
                  class="grid items-center gap-4 px-6 py-3 border-b border-slate-100 last:border-b-0 bg-white hover:bg-zinc-50/30 transition-colors"
                  style="grid-template-columns: 1fr 1.2fr 100px 100px 44px;"
                >
                  <input
                    v-model="unit.unit_number"
                    type="text"
                    class="w-full h-10 px-4 py-2.5 border border-zinc-200 rounded-lg text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                    :placeholder="t('features.properties.createProperty.unitNumberPlaceholder', 'e.g. 1, A101')"
                  />
                  <SearchableSelect
                    v-model="unit.unit_type"
                    :options="unitTypesOptions"
                    :placeholder="t('features.properties.createProperty.unitTypePlaceholder', 'Select type')"
                    :search-placeholder="t('common.search', 'Search...')"
                    class="h-10"
                  />
                  <div class="flex items-center gap-0.5">
                    <button
                      type="button"
                      class="flex h-10 w-9 items-center justify-center rounded-l-lg border border-zinc-200 bg-zinc-50 text-zinc-500 hover:bg-zinc-200 hover:text-zinc-900 transition-colors disabled:opacity-50"
                      :disabled="(unit.bedrooms ?? 0) <= 0"
                      :aria-label="t('common.buttons.decrease', 'Decrease')"
                      @click="stepBedrooms(unit, -1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span
                      class="flex h-10 min-w-9 items-center justify-center border-y border-zinc-200 bg-white px-2 text-sm font-medium tabular-nums text-zinc-900"
                    >
                      {{ unit.bedrooms ?? 0 }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-9 items-center justify-center rounded-r-lg border border-zinc-200 bg-zinc-50 text-zinc-500 hover:bg-zinc-200 hover:text-zinc-900 transition-colors disabled:opacity-50"
                      :disabled="(unit.bedrooms ?? 0) >= BEDROOM_MAX"
                      :aria-label="t('common.buttons.increase', 'Increase')"
                      @click="stepBedrooms(unit, 1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                  </div>
                  <div class="flex items-center gap-0.5">
                    <button
                      type="button"
                      class="flex h-10 w-9 items-center justify-center rounded-l-lg border border-zinc-200 bg-zinc-50 text-zinc-500 hover:bg-zinc-200 hover:text-zinc-900 transition-colors disabled:opacity-50"
                      :disabled="(unit.bathrooms ?? 0) <= 0"
                      :aria-label="t('common.buttons.decrease', 'Decrease')"
                      @click="stepBathrooms(unit, -1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span
                      class="flex h-10 min-w-9 items-center justify-center border-y border-zinc-200 bg-white px-2 text-sm font-medium tabular-nums text-zinc-900"
                    >
                      {{ unit.bathrooms ?? 0 }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-9 items-center justify-center rounded-r-lg border border-zinc-200 bg-zinc-50 text-zinc-500 hover:bg-zinc-200 hover:text-zinc-900 transition-colors disabled:opacity-50"
                      :disabled="(unit.bathrooms ?? 0) >= BATHROOM_MAX"
                      :aria-label="t('common.buttons.increase', 'Increase')"
                      @click="stepBathrooms(unit, 1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                  </div>
                  <div class="flex items-center justify-center">
                    <button
                      type="button"
                      class="flex h-10 w-10 items-center justify-center rounded-lg text-red-600 hover:bg-red-50 transition-colors"
                      :aria-label="t('common.buttons.remove', 'Remove')"
                      @click="removeUnit(index)"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </div>

                <div class="flex flex-wrap items-center gap-3 px-6 py-4 border-t border-slate-100 bg-zinc-50/30">
                  <Button type="button" variant="ghost" size="sm" @click="addUnit">
                    <Plus class="w-4 h-4 mr-1.5" />
                    {{ t('features.properties.createProperty.addAnotherUnit', 'Add another unit') }}
                  </Button>
                  <button
                    type="button"
                    class="text-sm text-primary hover:text-primary underline font-medium"
                    @click="openBulkAddModal"
                  >
                    {{ t('features.properties.createProperty.bulkAddUnits', 'Bulk add units') }}
                  </button>
                </div>
              </template>
            </div>
          </div>

          <!-- Step 8: Review - Enhanced with Edit Links -->
          <div v-else-if="currentStep === 8" class="space-y-6">
            <div class="text-center mb-8">
              <div
                class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-zinc-50 mb-4"
              >
                <CheckCircle class="w-8 h-8 text-primary" />
              </div>
              <h2 class="text-2xl font-bold text-zinc-900 mb-2">
                {{ t('features.properties.createProperty.steps.review') }}
              </h2>
              <p class="text-sm text-zinc-500 max-w-2xl mx-auto">
                {{ t('features.properties.createProperty.reviewDetails', 'Please review the information before submitting') }}
              </p>
            </div>

            <!-- Property Details Section -->
            <div class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <Home class="w-5 h-5 text-primary" />
                  {{ t('features.properties.createProperty.review.propertyDetails', 'Property Details') }}
                </h3>
                <button
                  @click="goToStep(1)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6 space-y-3">
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{ t('features.properties.createProperty.title', 'Title') }}</span>
                  <span class="text-sm font-bold text-zinc-900 text-right">{{ formData.title || 'N/A' }}</span>
                </div>
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{ t('features.properties.createProperty.propertyType', 'Type') }}</span>
                  <span class="text-sm font-bold text-zinc-900">
                    {{ formData.property_type
                      ? t(`features.properties.propertyType.${formData.property_type}`, formData.property_type)
                      : '—' }}
                  </span>
                </div>
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{ t('common.bedrooms') }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{ formData.bedrooms || '—' }}</span>
                </div>
                <div class="flex items-start justify-between py-2">
                  <span class="text-sm text-zinc-500">{{ t('common.bathroom') }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{ formData.bathrooms || '—' }}</span>
                </div>
              </div>
            </div>

            <!-- Property Owner Section -->
            <div class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <Icon icon="tabler:user" :size="20" class="text-primary" />
                  {{ t('features.properties.createProperty.steps.propertyOwner', 'Property Owner') }}
                </h3>
                <button
                  @click="goToStep(2)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6">
                <p class="text-sm font-bold text-zinc-900">
                  <template v-if="selectedOwnerId">
                    <span v-for="o in owners.filter((o) => o.id === selectedOwnerId)" :key="o.id">
                      {{
                        ['company', 'trust', 'partnership'].includes(o.owner_type) && o.company_name
                          ? o.company_name
                          : `${o.first_name || ''} ${o.last_name || ''}`.trim()
                      }}
                      <span v-if="o.email" class="text-zinc-500 font-normal"> — {{ o.email }}</span>
                    </span>
                  </template>
                  <span v-else class="text-amber-600 font-normal">
                    {{ t('features.properties.createProperty.ownerRequired', 'Please select a property owner before saving.') }}
                  </span>
                </p>
              </div>
            </div>

            <!-- Location Section -->
            <div class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <MapPin class="w-5 h-5 text-primary" />
                  {{ t('features.properties.createProperty.review.location', 'Location') }}
                </h3>
                <button
                  @click="goToStep(4)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6">
                <div class="space-y-1 text-sm text-zinc-900 leading-relaxed">
                  <p class="font-bold">{{ formData.address.street || 'N/A' }}</p>
                  <p>
                    {{ formData.neighborhood || '' }}
                    <span v-if="formData.neighborhood && formData.address.city">, </span>
                    {{ formData.address.city || 'N/A' }}
                  </p>
                  <p class="text-zinc-500">
                    {{ formData.region || '' }}
                    <span v-if="formData.region && formData.address.country">, </span>
                    {{ formData.address.country || 'N/A' }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Images & Documents Section -->
            <div class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <ImageIcon class="w-5 h-5 text-primary" />
                  {{ t('features.properties.createProperty.review.media', 'Images & Documents') }}
                </h3>
                <button
                  @click="goToStep(5)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6 space-y-4">
                <div>
                  <p class="text-xs font-semibold text-zinc-500 uppercase tracking-wide mb-2">
                    {{ t('common.images') }}:
                  </p>
                  <p class="text-sm font-bold text-zinc-900">
                    {{ previewImages.length }} {{ previewImages.length === 1 ? 'image' : 'images' }}
                  </p>
                  <div v-if="previewImages.length > 0" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3 mt-3">
                    <div v-for="(preview, index) in previewImages" :key="index" class="relative aspect-[4/3] rounded-lg overflow-hidden border border-zinc-200">
                      <img
                        :src="preview"
                        :alt="`Image ${index + 1}`"
                        class="w-full h-full object-cover"
                      />
                    </div>
                  </div>
                </div>
                <div v-if="formData.documents.length > 0">
                  <p class="text-xs font-semibold text-zinc-500 uppercase tracking-wide mb-2">
                    {{ t('features.properties.createProperty.documents', 'Documents') }}:
                  </p>
                  <p class="text-sm font-bold text-zinc-900">
                    {{ formData.documents.length }} {{ formData.documents.length === 1 ? 'document' : 'documents' }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Units Section -->
            <div class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <Home class="w-5 h-5 text-primary" />
                  {{ t('features.properties.createProperty.steps.units', 'Units') }}
                </h3>
                <button
                  @click="goToStep(7)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6">
                <p class="text-sm font-bold text-zinc-900">
                  {{ previewUnitCountLabel }}
                </p>
                <p v-if="units.length > 0" class="text-xs text-zinc-500 mt-1">
                  {{ previewUnitsSummary }}
                </p>
              </div>
            </div>

            <!-- Legal Information Section (if added) -->
            <div
              v-if="addLegalInfo && (formData.legal_info.title_deed_number || formData.legal_info.tax_id)"
              class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden"
            >
              <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                  <CreditCard class="w-5 h-5 text-primary" />
                  {{ t('features.properties.createProperty.legalInfo', 'Legal Information') }}
                </h3>
                <button
                  @click="goToStep(6)"
                  class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
                >
                  <Edit class="w-3.5 h-3.5" />
                  {{ t('common.edit', 'Edit') }}
                </button>
              </div>
              <div class="p-6 space-y-3">
                <div
                  v-if="formData.legal_info.title_deed_number"
                  class="flex items-start justify-between py-2 border-b border-zinc-100"
                >
                  <span class="text-sm text-zinc-500">{{ t('features.properties.createProperty.titleDeedNumber', 'Title Deed Number') }}</span>
                  <span class="text-sm font-bold text-zinc-900 font-mono">{{ formData.legal_info.title_deed_number }}</span>
                </div>
                <div
                  v-if="formData.legal_info.tax_id"
                  class="flex items-start justify-between py-2 border-b border-zinc-100"
                >
                  <span class="text-sm text-zinc-500">{{ t('features.properties.createProperty.taxId', 'Tax ID') }}</span>
                  <span class="text-sm font-bold text-zinc-900 font-mono">{{ formData.legal_info.tax_id }}</span>
                </div>
                <div
                  v-if="formData.legal_info.compliance_status"
                  class="flex items-start justify-between py-2"
                >
                  <span class="text-sm text-zinc-500">{{ t('features.properties.createProperty.complianceStatus', 'Compliance Status') }}</span>
                  <span class="text-sm font-bold text-zinc-900 capitalize">{{ formData.legal_info.compliance_status }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Bulk Add Units modal (outside v-else-if chain) -->
          <Dialog :open="showBulkAddModal" @update:open="(open) => { if (!open) closeBulkAddModal() }">
            <DialogContent class="max-w-md">
              <DialogHeader>
                <DialogTitle>{{ t('features.properties.createProperty.bulkAddUnits', 'Bulk add units') }}</DialogTitle>
                <DialogDescription>
                  {{ t('features.properties.createProperty.bulkAddDescription', 'Add many identical units at once (e.g. 20 studios). They will be numbered sequentially.') }}
                </DialogDescription>
              </DialogHeader>
              <div class="space-y-4 py-2">
                <div>
                  <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('features.properties.createProperty.howManyUnits', 'How many units?') }}</label>
                  <input
                    v-model.number="bulkAddCount"
                    type="number"
                    min="2"
                    max="50"
                    class="w-full h-10 px-4 py-2.5 border border-zinc-200 rounded-lg text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('features.properties.createProperty.sameTypeForAll', 'Same type for all?') }}</label>
                  <SearchableSelect
                    v-model="bulkAddType"
                    :options="unitTypesOptions"
                    :placeholder="t('features.properties.createProperty.unitTypePlaceholder', 'Select type')"
                    :search-placeholder="t('common.search', 'Search...')"
                  />
                </div>
              </div>
              <DialogFooter class="gap-2 sm:gap-0">
                <Button type="button" variant="outline" @click="closeBulkAddModal">
                  {{ t('common.buttons.cancel', 'Cancel') }}
                </Button>
                <Button type="button" variant="default" @click="bulkAddUnits">
                  {{ bulkAddButtonLabel }}
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        </div>
      </Transition>
    </div>

    <FormFixedFooter
      :left-label="t('common.buttons.back')"
      :show-left="currentStep > 1"
      :right-label="
        isSubmitting
          ? 'Submitting...'
          : currentStep === totalSteps
            ? t('features.properties.createProperty.complete')
            : t('common.buttons.next')
      "
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || (!canProceedToNext && currentStep !== totalSteps)"
      :progress="{ totalSteps, currentStep, stepLabels }"
      padding="wide"
      @left-click="previousStep"
      @right-click="currentStep === totalSteps ? handleComplete() : nextStep()"
    />

    <!-- Success Modal - With Next Best Actions -->
    <Transition name="bounce">
      <div
        v-if="showSuccess"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-2xl shadow-2xl p-8 max-w-md w-full text-center relative overflow-hidden border border-zinc-100"
        >
          <div
            class="absolute inset-x-0 top-0 h-32 bg-gradient-to-br from-zinc-50 to-green-100 -z-10"
          ></div>
          <div
            class="w-24 h-24 rounded-full bg-[#10B981] flex items-center justify-center mx-auto -mt-12 shadow-lg relative"
          >
            <CheckCircle class="w-12 h-12 text-white" stroke-width="2.5" />
          </div>
          <h3 class="text-2xl font-bold text-zinc-900 mt-6 mb-2">
            {{ t('features.properties.createProperty.success.title', 'Property Created Successfully!') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-8">
            {{ formData.title }} {{ t('features.properties.createProperty.success.subtext', 'has been added to your portfolio. What would you like to do next?') }}
          </p>

          <!-- Next Best Actions -->
          <div class="space-y-3 mb-6">
            <!-- Primary Action: View Property -->
            <button
              v-if="createdPropertyId"
              @click="router.push(`/properties/${createdPropertyId}`)"
              class="w-full flex items-center justify-center gap-2 px-6 py-3 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors font-medium text-sm"
            >
              <Eye class="w-4 h-4" />
              {{ t('features.properties.createProperty.success.viewProperty', 'View Property') }}
            </button>

            <!-- Secondary Action: Add Another -->
            <button
              @click="router.push('/properties/create')"
              class="w-full flex items-center justify-center gap-2 px-6 py-3 border-2 border-zinc-200 text-primary rounded-lg hover:bg-zinc-50 transition-colors font-medium text-sm"
            >
              <Plus class="w-4 h-4" />
              {{ t('features.properties.createProperty.success.addAnother', 'Add Another Property') }}
            </button>

            <!-- Tertiary Action: Go to Properties -->
            <button
              @click="closeSuccessModal"
              class="w-full text-sm text-zinc-500 hover:text-primary underline py-2"
            >
              {{ t('features.properties.createProperty.success.goToProperties', 'Go to Properties List') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Error Modal -->
    <Transition name="bounce">
      <div
        v-if="showError"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-2xl shadow-2xl p-8 max-w-md w-full text-center relative overflow-hidden border border-zinc-100"
        >
          <div
            class="absolute inset-x-0 top-0 h-32 bg-gradient-to-br from-red-100 to-red-50 -z-10"
          ></div>
          <div
            class="w-24 h-24 rounded-full bg-[#EF4444] flex items-center justify-center mx-auto -mt-12 shadow-lg relative"
          >
            <X class="w-12 h-12 text-white" stroke-width="2.5" />
          </div>
          <h3 class="text-2xl font-bold text-zinc-900 mt-6 mb-3">Error</h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ errorMessage }}
          </p>
          <button
            @click="closeErrorModal"
            class="w-full px-6 py-3 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors font-medium text-sm"
          >
            {{ t('common.buttons.close') }}
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: all 0.3s ease;
}

.slide-fade-enter-from {
  opacity: 0;
  transform: translateX(20px);
}

.slide-fade-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* Modal transition */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.3s ease;
}

.bounce-enter-active {
  animation: bounce-in 0.5s;
}
.bounce-leave-active {
  animation: bounce-in 0.5s reverse;
}
@keyframes bounce-in {
  0% {
    transform: scale(0.8);
    opacity: 0;
  }
  50% {
    transform: scale(1.05);
    opacity: 1;
  }
  100% {
    transform: scale(1);
  }
}

.slide-down-enter-active {
  transition: all 0.3s ease-out;
}
.slide-down-leave-active {
  transition: all 0.3s ease-in;
}
.slide-down-enter-from {
  opacity: 0;
  transform: translateY(-10px);
  max-height: 0;
}
.slide-down-leave-to {
  opacity: 0;
  transform: translateY(-10px);
  max-height: 0;
}
.slide-down-enter-to,
.slide-down-leave-from {
  opacity: 1;
  transform: translateY(0);
  max-height: 2000px;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

/* Bounce transition for content */
.bounce-enter-active {
  animation: bounce-in 0.6s ease-out;
}

.bounce-leave-active {
  animation: bounce-out 0.3s ease-in;
}

@keyframes bounce-in {
  0% {
    transform: scale(0);
    opacity: 0;
  }
  50% {
    transform: scale(1.1);
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

@keyframes bounce-out {
  0% {
    transform: scale(1);
    opacity: 1;
  }
  100% {
    transform: scale(0.9);
    opacity: 0;
  }
}

/* Fade in animation for text */
@keyframes fade-in {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.animate-fade-in {
  animation: fade-in 0.5s ease-out 0.3s both;
}
</style>
