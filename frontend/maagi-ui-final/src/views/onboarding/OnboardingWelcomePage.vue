<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { getCurrentTenant, updateAgencyBasics } from '@/services/tenantApi'
import { documentBrandApi } from '@/services/documentBrandApi'
import teamInvitationApi from '@/services/teamInvitationApi'
import {
  Building2,
  Store,
  Landmark,
  Home,
  Wrench,
  Globe,
  Palette,
  MapPin,
  Users,
  CheckCircle2,
  ArrowRight,
  ArrowLeft,
  Upload,
  X,
  Plus,
  Trash2,
  Check,
  Sparkles,
  Mail,
  Phone,
  Link,
  FileText,
} from 'lucide-vue-next'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'

// ─── Router & Auth ───────────────────────────────────────────────────────────
const router = useRouter()
const authStore = useAuthStore()
const { t } = useTranslation()

// ─── Step state ──────────────────────────────────────────────────────────────
// Steps: 0 = Welcome  1 = Agency Type  2 = Identity  3 = Branding  4 = Contact  5 = Team  6 = Done
const TOTAL_STEPS = 6        // steps 1-6 (0 is the welcome splash, not counted)
const currentStep = ref(0)
const isSaving = ref(false)
const stepError = ref('')

// ─── Form Data ───────────────────────────────────────────────────────────────
const form = reactive({
  // step 1 — agency type
  agencyType: '' as string,
  // step 2 — identity
  agencyName: '',
  legalName: '',
  showLegalName: false,
  // step 3 — branding
  primaryColor: '#2563EB',
  secondaryColor: '#EFF6FF',
  logoBase64: '',
  logoFileName: '',
  logoPreviewUrl: '',
  // step 4 — contact
  phone: '',
  email: '',
  website: '',
  address: '',
  city: '',
  country: '',
  // step 5 — team
  invites: [{ email: '', role: 'agency_manager' }] as { email: string; role: string }[],
})

// ─── Agency type options ─────────────────────────────────────────────────────
const agencyTypes = computed(() => [
  { value: 'residential',   label: t('onboarding.wizard.agencyTypes.residential',   'Residential'),       icon: Home,      desc: t('onboarding.wizard.agencyTypes.residentialDesc',   'Apartments, houses, condos') },
  { value: 'commercial',    label: t('onboarding.wizard.agencyTypes.commercial',    'Commercial'),        icon: Building2, desc: t('onboarding.wizard.agencyTypes.commercialDesc',    'Offices, retail, industrial') },
  { value: 'mixed',         label: t('onboarding.wizard.agencyTypes.mixed',         'Mixed Portfolio'),   icon: Landmark,  desc: t('onboarding.wizard.agencyTypes.mixedDesc',         'Residential + commercial') },
  { value: 'short_term',    label: t('onboarding.wizard.agencyTypes.shortTerm',     'Short-term Rentals'),icon: Store,     desc: t('onboarding.wizard.agencyTypes.shortTermDesc',     'Vacation & serviced rentals') },
  { value: 'property_mgmt', label: t('onboarding.wizard.agencyTypes.propertyMgmt', 'Property Mgmt'),     icon: Wrench,    desc: t('onboarding.wizard.agencyTypes.propertyMgmtDesc',  'Third-party management') },
  { value: 'international',  label: t('onboarding.wizard.agencyTypes.international','International'),     icon: Globe,     desc: t('onboarding.wizard.agencyTypes.internationalDesc', 'Cross-border properties') },
])

// ─── Role options for invitations ────────────────────────────────────────────
const roleOptions = computed(() => [
  { value: 'agency_manager',   label: t('onboarding.wizard.team.roles.agency_manager',   'Agency Manager') },
  { value: 'property_manager', label: t('onboarding.wizard.team.roles.property_manager', 'Property Manager') },
  { value: 'finance_manager',  label: t('onboarding.wizard.team.roles.finance_manager',  'Finance Manager') },
])

// ─── Step meta ───────────────────────────────────────────────────────────────
interface StepMeta { heading: string; sub: string }
const stepMeta = computed((): Record<number, StepMeta> => ({
  0: { heading: t('onboarding.wizard.headings.welcome',    'Welcome to MAAGI'),                        sub: t('onboarding.wizard.subtitles.welcome',    "Your all-in-one real estate management platform. Let's get you set up in a few easy steps.") },
  1: { heading: t('onboarding.wizard.headings.agencyType', 'What type of agency are you?'),            sub: t('onboarding.wizard.subtitles.agencyType', 'This helps us tailor features and workflows to your specific needs.') },
  2: { heading: t('onboarding.wizard.headings.identity',   'Tell us about your agency'),               sub: t('onboarding.wizard.subtitles.identity',   'Your agency name and legal identity as it should appear on documents.') },
  3: { heading: t('onboarding.wizard.headings.branding',   'Make it yours'),                           sub: t('onboarding.wizard.subtitles.branding',   'Choose brand colors and upload your logo. You can change these anytime in Settings.') },
  4: { heading: t('onboarding.wizard.headings.contact',    'How should clients reach you?'),           sub: t('onboarding.wizard.subtitles.contact',    'Contact details shown on invoices, leases, and receipts sent to tenants and owners.') },
  5: { heading: t('onboarding.wizard.headings.team',       'Invite your team'),                        sub: t('onboarding.wizard.subtitles.team',       'Add colleagues so they can start managing properties with you. You can skip and do this later.') },
  6: { heading: t('onboarding.wizard.headings.complete',   "You're all set! 🎉"),                     sub: t('onboarding.wizard.subtitles.complete',   "Your agency is ready. Let's take you to your dashboard.") },
}))

// Numbered steps (1–6), used for the progress bar (step 0 = welcome splash)
const progressSteps = computed(() => [
  t('onboarding.wizard.steps.agencyType', 'Agency Type'),
  t('onboarding.wizard.steps.identity',   'Identity'),
  t('onboarding.wizard.steps.branding',   'Branding'),
  t('onboarding.wizard.steps.contact',    'Contact'),
  t('onboarding.wizard.steps.team',       'Team'),
  t('onboarding.wizard.steps.complete',   'Complete'),
])

// ─── Right-panel illustration content per step ───────────────────────────────
// Step 0 shows no bullet list (features are already on the left); other steps have contextual points
const panelContent = computed(() => {
  switch (currentStep.value) {
    case 0: return { title: '', points: [] }
    case 1: return { title: 'Tailored for your workflow', points: ['Role-specific dashboards', 'Smart document templates', 'Automated rent collection', 'Portfolio analytics'] }
    case 2: return { title: 'Your brand, front and center', points: ['Custom document headers', 'White-label tenant portal', 'Professional PDF exports', 'Agency identity on every doc'] }
    case 3: return { title: 'Professional documents instantly', points: ['Brand-matched PDF invoices', 'Logo on all tenant comms', 'Color-consistent templates', 'Impress owners & tenants'] }
    case 4: return { title: 'Keep everyone in the loop', points: ['Auto-populate document footers', 'One-click tenant notifications', 'Contact shown on all PDFs', 'Consistent communication'] }
    case 5: return { title: 'Stronger together', points: ['Role-based access control', 'Activity audit trails', 'Team performance reports', 'Collaborative task management'] }
    case 6: return { title: 'Ready to grow', points: ['Dashboard loaded with insights', 'Start adding properties now', 'Invite more teammates later', 'Settings available anytime'] }
    default: return { title: '', points: [] }
  }
})

// ─── Validation ───────────────────────────────────────────────────────────────
function validateStep(): boolean {
  stepError.value = ''
  if (currentStep.value === 1 && !form.agencyType) {
    stepError.value = t('onboarding.wizard.errors.agencyTypeRequired', 'Please select your agency type to continue.')
    return false
  }
  if (currentStep.value === 2 && !form.agencyName.trim()) {
    stepError.value = t('onboarding.wizard.errors.agencyNameRequired', 'Agency name is required.')
    return false
  }
  if (currentStep.value === 4 && !form.phone.trim() && !form.email.trim()) {
    stepError.value = t('onboarding.wizard.errors.contactRequired', 'Please provide at least a phone number or email.')
    return false
  }
  if (currentStep.value === 5 && !form.invites.some((i) => i.email.trim())) {
    stepError.value = t('onboarding.wizard.errors.teamRequired', 'Add at least one team member email, or skip this step.')
    return false
  }
  return true
}

// ─── Navigation ───────────────────────────────────────────────────────────────
function goBack() {
  if (currentStep.value > 0) currentStep.value--
  stepError.value = ''
}

async function goNext() {
  if (!validateStep()) return
  if (currentStep.value < 6) {
    await trySaveStep()
    currentStep.value++
    stepError.value = ''
  }
}

// ─── Best-effort API saves ────────────────────────────────────────────────────
async function trySaveStep() {
  try {
    isSaving.value = true
    if (currentStep.value === 2) {
      // Save agency identity
      if (form.agencyName.trim()) {
        await updateAgencyBasics({
          agency_name: form.agencyName.trim(),
          legal_name: form.showLegalName ? form.legalName.trim() || undefined : undefined,
          agency_type: form.agencyType || undefined,
        }).catch(() => null)
      }
    }
    if (currentStep.value === 3) {
      // Save branding colors (+ logo if base64 set)
      const brandPayload: Record<string, unknown> = {
        primary_color: form.primaryColor,
        secondary_color: form.secondaryColor,
      }
      if (form.logoBase64) brandPayload.logo_base64 = form.logoBase64
      await documentBrandApi.updateDocumentBrandSettings(brandPayload as never).catch(() => null)
    }
    if (currentStep.value === 4) {
      // Save contact info
      if (form.phone || form.email || form.website || form.address) {
        await updateAgencyBasics({
          agency_name: form.agencyName.trim() || 'Agency',
          phone: form.phone.trim() || undefined,
          email: form.email.trim() || undefined,
          website: form.website.trim() || undefined,
        }).catch(() => null)
      }
    }
    if (currentStep.value === 5) {
      // Send team invitations (best-effort) via bulk endpoint
      const validInvites = form.invites.filter((i) => i.email.trim())
      if (validInvites.length > 0) {
        await teamInvitationApi
          .createBulkInvitations(
            validInvites.map((inv) => ({ email: inv.email.trim(), role: inv.role })),
          )
          .catch(() => null)
      }
    }
  } catch {
    // Never block progression on API errors
  } finally {
    isSaving.value = false
  }
}

// ─── Complete onboarding ──────────────────────────────────────────────────────
function finishOnboarding() {
  const tenantId = authStore.user?.tenantId || ''
  if (tenantId) {
    localStorage.setItem(`onboarding_completed_${tenantId}`, 'true')
    // Signal the tour FAB to auto-open when the dashboard loads
    localStorage.setItem(`onboarding_tour_autoopen_${tenantId}`, 'true')
  }
  router.replace({ name: 'home' })
}

// ─── Logo upload ──────────────────────────────────────────────────────────────
const logoInputRef = ref<HTMLInputElement | null>(null)

function triggerLogoUpload() {
  logoInputRef.value?.click()
}

function onLogoSelected(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  form.logoFileName = file.name
  form.logoPreviewUrl = URL.createObjectURL(file)
  const reader = new FileReader()
  reader.onload = (ev) => {
    const result = ev.target?.result as string
    form.logoBase64 = result.split(',')[1] ?? result
  }
  reader.readAsDataURL(file)
}

function removeLogo() {
  form.logoBase64 = ''
  form.logoFileName = ''
  form.logoPreviewUrl = ''
  if (logoInputRef.value) logoInputRef.value.value = ''
}

// ─── Team invites ─────────────────────────────────────────────────────────────
function addInvite() {
  form.invites.push({ email: '', role: 'agency_manager' })
}

function removeInvite(idx: number) {
  form.invites.splice(idx, 1)
  if (form.invites.length === 0) addInvite()
}

// ─── Pre-fill from tenant data ────────────────────────────────────────────────
onMounted(async () => {
  try {
    const tenant = await getCurrentTenant().catch(() => null)
    if (tenant?.name) form.agencyName = tenant.name
    if (tenant?.company_info?.phone) form.phone = tenant.company_info.phone
    if (tenant?.company_info?.email) form.email = tenant.company_info.email
    if (tenant?.company_info?.website) form.website = tenant.company_info.website
  } catch {
    // ignore
  }
})

// ─── Computed helpers ─────────────────────────────────────────────────────────
const canContinue = computed(() => {
  if (currentStep.value === 1) return !!form.agencyType
  if (currentStep.value === 2) return !!form.agencyName.trim()
  if (currentStep.value === 4) return !!(form.phone.trim() || form.email.trim())
  if (currentStep.value === 5) return form.invites.some((i) => i.email.trim())
  return true
})

const progressPercent = computed(() => {
  if (currentStep.value === 0) return 0
  return Math.round(((currentStep.value) / TOTAL_STEPS) * 100)
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-[#fafafa] p-6">

    <!-- ════════════════════════════════════════════════
         MAIN — form content
    ═════════════════════════════════════════════════ -->
    <main v-if="currentStep > 0" class="w-full max-w-2xl flex flex-col py-16 sm:py-20">

      <!-- Top: Logo + Progress dots -->
      <div class="mb-12 flex items-center gap-5">
        <MaagiLogo size="md" variant="full" />
        <div v-if="currentStep < 6" class="flex gap-1.5">
          <div
            v-for="idx in (TOTAL_STEPS - 1)"
            :key="idx"
            class="h-2 rounded-full transition-all duration-300"
            :class="idx <= currentStep ? 'w-6 bg-primary' : 'w-2 bg-zinc-200'"
          />
        </div>
      </div>

      <!-- Middle: Step content -->
      <section class="max-w-lg flex-1 flex flex-col">

        <!-- Step heading -->
        <div class="mb-8">
          <h1 class="text-3xl sm:text-[2.25rem] font-semibold text-zinc-900 leading-tight tracking-tight">
            {{ stepMeta[currentStep]?.heading ?? '' }}
          </h1>
          <p class="mt-3 text-zinc-500 text-base leading-relaxed">
            {{ stepMeta[currentStep]?.sub ?? '' }}
          </p>
        </div>

        <!-- ── STEP 1 : Agency type (radio-card style) ── -->
        <div v-if="currentStep === 1" class="flex-1 space-y-3">
          <button
            v-for="type in agencyTypes"
            :key="type.value"
            @click="form.agencyType = type.value"
            class="w-full flex items-start gap-4 p-5 rounded-xl border text-left transition-all duration-200"
            :class="form.agencyType === type.value
              ? 'border-primary bg-primary/[0.03] shadow-[0_0_0_1px_theme(colors.primary)]'
              : 'border-zinc-200 bg-white hover:border-zinc-300'"
          >
            <!-- Radio dot -->
            <div
              class="mt-0.5 w-5 h-5 rounded-full border-2 flex items-center justify-center flex-shrink-0 transition-colors"
              :class="form.agencyType === type.value ? 'border-primary' : 'border-zinc-300'"
            >
              <div
                v-if="form.agencyType === type.value"
                class="w-2.5 h-2.5 rounded-full bg-primary"
              />
            </div>
            <div>
              <p class="font-semibold text-sm text-zinc-900">{{ type.label }}</p>
              <p class="text-sm text-zinc-500 mt-0.5">{{ type.desc }}</p>
            </div>
          </button>
        </div>

        <!-- ── STEP 2 : Identity ── -->
        <div v-else-if="currentStep === 2" class="flex-1 space-y-5">
          <div>
            <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.identity.agencyNameLabel', 'Agency Name') }} <span class="text-rose-500">*</span></label>
            <input
              v-model="form.agencyName"
              type="text"
              :placeholder="t('onboarding.wizard.identity.agencyNamePlaceholder', 'e.g. Horizon Realty Group')"
              class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition"
            />
          </div>
          <div class="flex items-center gap-2 pt-1">
            <button
              @click="form.showLegalName = !form.showLegalName"
              class="flex items-center gap-2 text-xs text-zinc-500 hover:text-zinc-800 transition-colors"
            >
              <div class="w-4 h-4 rounded border border-zinc-300 flex items-center justify-center" :class="form.showLegalName ? 'bg-zinc-900 border-zinc-900' : ''">
                <Check v-if="form.showLegalName" class="w-2.5 h-2.5 text-white" :stroke-width="3" />
              </div>
              {{ t('onboarding.wizard.identity.legalNameToggle', 'Different legal / registered name') }}
            </button>
          </div>
          <div v-if="form.showLegalName">
            <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.identity.legalNameLabel', 'Legal / Registered Name') }}</label>
            <input
              v-model="form.legalName"
              type="text"
              :placeholder="t('onboarding.wizard.identity.legalNamePlaceholder', 'e.g. Horizon Realty Group SARL')"
              class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition"
            />
            <p class="mt-1.5 text-[11px] text-zinc-400">{{ t('onboarding.wizard.identity.legalNameHint', 'Appears on contracts and official documents.') }}</p>
          </div>
        </div>

        <!-- ── STEP 3 : Branding ── -->
        <div v-else-if="currentStep === 3" class="flex-1 space-y-6">
          <div>
            <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-3">{{ t('onboarding.wizard.branding.logoLabel', 'Logo') }}</label>
            <div v-if="form.logoPreviewUrl" class="flex items-center gap-4 p-4 rounded-xl border border-zinc-200 bg-white">
              <img :src="form.logoPreviewUrl" alt="Logo preview" class="h-12 w-auto object-contain rounded" />
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-zinc-700 truncate">{{ form.logoFileName }}</p>
                <p class="text-xs text-zinc-400">{{ t('onboarding.wizard.branding.removeLabel', 'Click remove to replace') }}</p>
              </div>
              <button @click="removeLogo" class="p-1.5 rounded-lg hover:bg-zinc-100 transition-colors text-zinc-400 hover:text-zinc-700">
                <X class="w-4 h-4" />
              </button>
            </div>
            <button
              v-else
              @click="triggerLogoUpload"
              class="w-full flex flex-col items-center justify-center gap-2 py-10 rounded-xl border-2 border-dashed border-zinc-200 hover:border-zinc-400 hover:bg-white transition-all text-zinc-400 hover:text-zinc-600 group"
            >
              <div class="w-12 h-12 rounded-xl bg-zinc-100 group-hover:bg-zinc-200 flex items-center justify-center transition-colors">
                <Upload class="w-5 h-5" />
              </div>
              <div class="text-center">
                <p class="text-sm font-semibold">{{ t('onboarding.wizard.branding.uploadLabel', 'Upload your logo') }}</p>
                <p class="text-xs mt-0.5">{{ t('onboarding.wizard.branding.uploadHint', 'PNG, JPG, SVG up to 5 MB') }}</p>
              </div>
            </button>
            <input ref="logoInputRef" type="file" accept="image/*" class="hidden" @change="onLogoSelected" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.branding.primaryColorLabel', 'Primary Color') }}</label>
              <div class="flex items-center gap-3 h-12 px-3 rounded-lg border border-zinc-200 bg-white">
                <div class="relative w-8 h-8 rounded-lg overflow-hidden border border-zinc-200 cursor-pointer flex-shrink-0">
                  <div class="w-full h-full" :style="{ background: form.primaryColor }" />
                  <input v-model="form.primaryColor" type="color" class="absolute inset-0 opacity-0 cursor-pointer w-full h-full" />
                </div>
                <input v-model="form.primaryColor" type="text" class="flex-1 text-sm font-mono text-zinc-700 bg-transparent border-none outline-none" placeholder="#2563EB" />
              </div>
            </div>
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.branding.accentColorLabel', 'Accent Color') }}</label>
              <div class="flex items-center gap-3 h-12 px-3 rounded-lg border border-zinc-200 bg-white">
                <div class="relative w-8 h-8 rounded-lg overflow-hidden border border-zinc-200 cursor-pointer flex-shrink-0">
                  <div class="w-full h-full" :style="{ background: form.secondaryColor }" />
                  <input v-model="form.secondaryColor" type="color" class="absolute inset-0 opacity-0 cursor-pointer w-full h-full" />
                </div>
                <input v-model="form.secondaryColor" type="text" class="flex-1 text-sm font-mono text-zinc-700 bg-transparent border-none outline-none" placeholder="#EFF6FF" />
              </div>
            </div>
          </div>
        </div>

        <!-- ── STEP 4 : Contact ── -->
        <div v-else-if="currentStep === 4" class="flex-1 space-y-4">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.phoneLabel', 'Phone') }}</label>
              <input v-model="form.phone" type="tel" :placeholder="t('onboarding.wizard.contact.phonePlaceholder', '+221 77 000 00 00')"
                class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.emailLabel', 'Email') }}</label>
              <input v-model="form.email" type="email" :placeholder="t('onboarding.wizard.contact.emailPlaceholder', 'hello@youragency.com')"
                class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.websiteLabel', 'Website') }}</label>
            <input v-model="form.website" type="url" :placeholder="t('onboarding.wizard.contact.websitePlaceholder', 'https://youragency.com')"
              class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.addressLabel', 'Office Address') }}</label>
            <input v-model="form.address" type="text" :placeholder="t('onboarding.wizard.contact.addressPlaceholder', '123 Rue Principale')"
              class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.cityLabel', 'City') }}</label>
              <input v-model="form.city" type="text" :placeholder="t('onboarding.wizard.contact.cityPlaceholder', 'Dakar')"
                class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-zinc-600 uppercase tracking-wider mb-2">{{ t('onboarding.wizard.contact.countryLabel', 'Country') }}</label>
              <input v-model="form.country" type="text" :placeholder="t('onboarding.wizard.contact.countryPlaceholder', 'Senegal')"
                class="w-full h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition" />
            </div>
          </div>
        </div>

        <!-- ── STEP 5 : Team ── -->
        <div v-else-if="currentStep === 5" class="flex-1 space-y-3">
          <div
            v-for="(invite, idx) in form.invites"
            :key="idx"
            class="flex items-center gap-2"
          >
            <input
              v-model="invite.email"
              type="email"
              :placeholder="t('onboarding.wizard.team.emailPlaceholder', 'colleague@agency.com')"
              class="flex-1 h-12 px-4 rounded-lg border border-zinc-200 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition"
            />
            <select
              v-model="invite.role"
              class="h-12 px-3 rounded-lg border border-zinc-200 text-sm text-zinc-700 bg-white focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition"
            >
              <option v-for="r in roleOptions" :key="r.value" :value="r.value">{{ r.label }}</option>
            </select>
            <button @click="removeInvite(idx)" class="p-2.5 rounded-lg hover:bg-zinc-100 text-zinc-400 hover:text-zinc-700 transition-colors">
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
          <button @click="addInvite" class="flex items-center gap-2 text-sm font-medium text-zinc-500 hover:text-zinc-800 transition-colors px-1 pt-1">
            <Plus class="w-4 h-4" />
            {{ t('onboarding.wizard.team.addAnother', 'Add another') }}
          </button>
        </div>

        <!-- ── STEP 6 : Complete ── -->
        <div v-else-if="currentStep === 6" class="flex-1 space-y-3">
          <div
            v-for="item in [
              { icon: Building2, label: t('onboarding.wizard.complete.item1', 'Agency profile configured') },
              { icon: Palette,   label: t('onboarding.wizard.complete.item2', 'Brand colors & logo saved') },
              { icon: MapPin,    label: t('onboarding.wizard.complete.item3', 'Contact details set') },
              { icon: Users,     label: t('onboarding.wizard.complete.item4', 'Team invitations sent') },
            ]"
            :key="item.label"
            class="flex items-center gap-3 p-4 rounded-xl border border-zinc-200 bg-white"
          >
            <div class="w-8 h-8 rounded-full bg-emerald-50 flex items-center justify-center flex-shrink-0">
              <CheckCircle2 class="w-4 h-4 text-emerald-500" />
            </div>
            <span class="text-sm font-semibold text-zinc-700">{{ item.label }}</span>
          </div>
        </div>

        <!-- ── Error message ── -->
        <p v-if="stepError" class="mt-4 text-sm text-rose-600 font-medium">{{ stepError }}</p>

        <!-- Bottom: CTA + footer -->
        <div class="mt-12">
          <div class="flex items-center gap-4">
            <button
              v-if="currentStep > 1 && currentStep <= 5"
              @click="goBack"
              class="px-6 py-3.5 text-sm font-medium text-zinc-400 hover:text-zinc-700 transition-colors"
            >
              {{ t('onboarding.wizard.buttons.back', 'Back') }}
            </button>

            <button
              v-if="currentStep === 0"
              @click="currentStep = 1"
              class="w-full bg-zinc-900 text-white py-3.5 rounded-lg font-medium hover:bg-zinc-800 transition-all active:scale-[0.98]"
            >
              {{ t('onboarding.wizard.buttons.getStarted', 'Get started') }}
            </button>
            <button
              v-else-if="currentStep >= 1 && currentStep <= 5"
              @click="goNext"
              :disabled="!canContinue || isSaving"
              class="w-full py-3.5 rounded-lg font-medium transition-all active:scale-[0.98]"
              :class="canContinue && !isSaving
                ? 'bg-zinc-900 text-white hover:bg-zinc-800'
                : 'bg-zinc-100 text-zinc-400 cursor-not-allowed'"
            >
              <span v-if="isSaving" class="flex items-center justify-center gap-2">
                <svg class="animate-spin h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
                </svg>
                {{ t('onboarding.wizard.buttons.saving', 'Saving...') }}
              </span>
              <span v-else>{{ currentStep === 5 ? t('onboarding.wizard.buttons.finish', 'Finish setup') : t('onboarding.wizard.buttons.continue', 'Continue') }}</span>
            </button>
            <button
              v-else-if="currentStep === 6"
              @click="finishOnboarding"
              class="w-full bg-zinc-900 text-white py-3.5 rounded-lg font-medium hover:bg-zinc-800 transition-all active:scale-[0.98]"
            >
              {{ t('onboarding.wizard.buttons.goToDashboard', 'Go to my dashboard') }}
            </button>
          </div>

          <!-- Skip link for optional steps -->
          <button
            v-if="currentStep >= 3 && currentStep <= 5"
            @click="currentStep++"
            class="mt-3 w-full text-center text-xs font-medium text-zinc-400 hover:text-zinc-600 transition-colors"
          >
            {{ t('onboarding.wizard.buttons.skip', 'Skip for now') }}
          </button>

          <p v-if="currentStep > 0 && currentStep < 6" class="mt-6 text-center text-xs text-zinc-400">
            {{ t('onboarding.wizard.setup', 'Step') }} {{ currentStep }} {{ t('onboarding.wizard.of', 'of') }} {{ TOTAL_STEPS - 1 }}:
            {{ progressSteps[currentStep - 1] }}
          </p>
        </div>
      </section>
    </main>

    <!-- ════════════════════════════════════════════════
         STEP 0 — Welcome hero card (centered)
    ═════════════════════════════════════════════════ -->
    <div
      v-if="currentStep === 0"
      class="w-full max-w-xl px-6 text-center"
    >
      <!-- Logo -->
      <div class="flex justify-center mb-8">
        <MaagiLogo size="lg" variant="icon" />
      </div>

      <h1 class="text-3xl sm:text-4xl font-bold text-zinc-900 tracking-tight mb-4">
        {{ stepMeta[0]?.heading ?? '' }}
      </h1>
      <p class="text-zinc-500 text-lg mb-10 max-w-md mx-auto leading-relaxed">
        {{ stepMeta[0]?.sub ?? '' }}
      </p>

      <!-- Feature grid -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-10 text-left">
        <div
          v-for="fKey in ['feature1', 'feature2', 'feature3', 'feature4'] as const"
          :key="fKey"
          class="flex items-center gap-3 p-4 rounded-2xl bg-zinc-50/50 border border-zinc-100"
        >
          <div class="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center flex-shrink-0">
            <Check class="w-4 h-4 text-primary" :stroke-width="3" />
          </div>
          <span class="text-sm font-medium text-zinc-700">{{ t(`onboarding.wizard.welcome.${fKey}`, fKey) }}</span>
        </div>
      </div>

      <!-- CTA -->
      <button
        @click="currentStep = 1"
        class="w-full bg-zinc-900 text-white py-4 rounded-2xl font-bold text-base hover:bg-zinc-800 shadow-xl shadow-zinc-200/50 transition-colors"
      >
        {{ t('onboarding.wizard.buttons.getStarted', 'Get started') }}
      </button>
    </div>

  </div>
</template>
