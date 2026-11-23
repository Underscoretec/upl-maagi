<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { importApi } from '@/services/importApi'
import { useToast } from '@/composables/useToast'
import {
  Landmark,
  Users,
  Home,
  Upload,
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  Download,
  FileSpreadsheet,
  Loader2,
  UserPlus,
} from 'lucide-vue-next'

const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()
const toast = useToast()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

type ImportType = 'owners' | 'owners-and-properties' | 'owners-and-renters'

const selectedFile = ref<File | null>(null)
const importType = ref<ImportType>('owners-and-properties')
const isImporting = ref(false)
const importResult = ref<{ success: number; failed: number } | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)

const handleFileSelect = (event: Event) => {
  const input = event.target as HTMLInputElement
  if (input.files && input.files[0]) {
    selectedFile.value = input.files[0]
    importResult.value = null
  }
}

const triggerFileSelect = () => {
  fileInput.value?.click()
}

const downloadTemplate = async () => {
  try {
    const blob = await importApi.downloadTemplate(importType.value)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${importType.value}-template.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    toast.error({
      key: 'toasts.onboarding.templateDownloadFailed',
      fallback: 'Failed to download template.',
    })
  }
}

const handleImport = async () => {
  if (!selectedFile.value) return
  try {
    isImporting.value = true
    let result: { created?: number; owners_created?: number; properties_created?: number; renters_created?: number; errors?: Array<unknown>; total_rows?: number }

    if (importType.value === 'owners') {
      result = await importApi.bulkImportOwnersDirect(selectedFile.value)
    } else if (importType.value === 'owners-and-properties') {
      result = await importApi.bulkImportOwnersAndPropertiesDirect(selectedFile.value)
    } else {
      result = await importApi.bulkImportOwnersAndRentersDirect(selectedFile.value)
    }

    const totalCreated = result.created || result.owners_created || 0
    importResult.value = {
      success: totalCreated,
      failed: result.errors?.length || 0,
    }

    if (totalCreated > 0) {
      toast.success({
        key: 'toasts.onboarding.importSuccess',
        fallback: `${totalCreated} record(s) imported successfully.`,
      })
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Import failed.'
    toast.error({ key: 'toasts.onboarding.importFailed', fallback: msg }, { timeout: 5000 })
  } finally {
    isImporting.value = false
  }
}

const goBack = () => {
  router.push({ name: 'setup-wizard' })
}

const finishOnboarding = () => {
  localStorage.setItem(`onboarding_completed_${authStore.user?.tenantId}`, 'true')
  router.push({ name: 'home' })
}

const goToCreateOwner = () => {
  localStorage.setItem(`onboarding_completed_${authStore.user?.tenantId}`, 'true')
  router.push({ name: 'property-owners' })
}

const goToCreateProperty = () => {
  localStorage.setItem(`onboarding_completed_${authStore.user?.tenantId}`, 'true')
  router.push({ name: 'create-property' })
}

const goToCreateRenter = () => {
  localStorage.setItem(`onboarding_completed_${authStore.user?.tenantId}`, 'true')
  router.push({ name: 'renters' })
}
</script>

<template>
  <div class="min-h-[calc(100vh-64px)] bg-zinc-50">
    <div class="w-full max-w-3xl mx-auto">
      <!-- Step indicator -->
      <div class="flex items-center gap-2 mb-8">
        <div class="flex items-center gap-2 text-sm text-primary font-medium">
          <span class="w-6 h-6 rounded-full bg-primary text-white flex items-center justify-center text-xs font-bold">
            <CheckCircle2 class="w-3.5 h-3.5" />
          </span>
          {{ getLabel('onboarding.setup.stepLabel', 'Invite team') }}
        </div>
        <div class="h-px flex-1 bg-primary" />
        <div class="flex items-center gap-2 text-sm text-primary font-medium">
          <span class="w-6 h-6 rounded-full bg-primary text-white flex items-center justify-center text-xs font-bold">2</span>
          {{ getLabel('onboarding.team.stepLabel', 'Add data') }}
        </div>
      </div>

      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center gap-3 mb-2">
          <Landmark class="w-6 h-6 text-primary" />
          <h1 class="text-2xl font-bold text-zinc-900">
            {{ getLabel('onboarding.team.title', 'Add your data') }}
          </h1>
        </div>
        <p class="text-base text-zinc-500">
          {{ getLabel('onboarding.team.subtitle', 'Choose how you want to get started — add records manually or import from a spreadsheet.') }}
        </p>
      </div>

      <!-- Manual creation cards -->
      <div class="mb-8">
        <h2 class="text-sm font-semibold text-zinc-600 uppercase tracking-wider mb-4">
          {{ getLabel('onboarding.team.manualTitle', 'Create manually') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <button
            @click="goToCreateOwner"
            class="flex flex-col items-center gap-3 p-5 bg-white rounded-xl border border-zinc-200 hover:border-primary/30 hover:shadow-sm transition-all text-center"
          >
            <div class="w-10 h-10 rounded-lg bg-zinc-50 flex items-center justify-center">
              <UserPlus class="w-5 h-5 text-primary" />
            </div>
            <div>
              <p class="font-semibold text-sm text-zinc-900">
                {{ getLabel('onboarding.team.addOwners', 'Add owners') }}
              </p>
              <p class="text-xs text-zinc-500 mt-1">
                {{ getLabel('onboarding.team.addOwnersDesc', 'Property owners') }}
              </p>
            </div>
          </button>
          <button
            @click="goToCreateProperty"
            class="flex flex-col items-center gap-3 p-5 bg-white rounded-xl border border-zinc-200 hover:border-primary/30 hover:shadow-sm transition-all text-center"
          >
            <div class="w-10 h-10 rounded-lg bg-zinc-50 flex items-center justify-center">
              <Home class="w-5 h-5 text-primary" />
            </div>
            <div>
              <p class="font-semibold text-sm text-zinc-900">
                {{ getLabel('onboarding.team.addProperties', 'Add properties') }}
              </p>
              <p class="text-xs text-zinc-500 mt-1">
                {{ getLabel('onboarding.team.addPropertiesDesc', 'Managed properties') }}
              </p>
            </div>
          </button>
          <button
            @click="goToCreateRenter"
            class="flex flex-col items-center gap-3 p-5 bg-white rounded-xl border border-zinc-200 hover:border-primary/30 hover:shadow-sm transition-all text-center"
          >
            <div class="w-10 h-10 rounded-lg bg-zinc-50 flex items-center justify-center">
              <Users class="w-5 h-5 text-primary" />
            </div>
            <div>
              <p class="font-semibold text-sm text-zinc-900">
                {{ getLabel('onboarding.team.addRenters', 'Add renters') }}
              </p>
              <p class="text-xs text-zinc-500 mt-1">
                {{ getLabel('onboarding.team.addRentersDesc', 'Tenants') }}
              </p>
            </div>
          </button>
        </div>
      </div>

      <!-- Divider -->
      <div class="flex items-center gap-4 mb-8">
        <div class="h-px flex-1 bg-zinc-200" />
        <span class="text-sm font-medium text-zinc-400">{{ getLabel('common.or', 'or') }}</span>
        <div class="h-px flex-1 bg-zinc-200" />
      </div>

      <!-- Bulk import section -->
      <div class="bg-white rounded-xl border border-zinc-200 p-6 mb-8">
        <div class="flex items-center gap-3 mb-4">
          <Upload class="w-5 h-5 text-primary" />
          <h2 class="font-semibold text-zinc-900">
            {{ getLabel('onboarding.team.bulkImportTitle', 'Bulk import from spreadsheet') }}
          </h2>
        </div>

        <!-- Import type selector -->
        <div class="mb-4">
          <label class="text-sm font-medium text-zinc-600 mb-2 block">
            {{ getLabel('onboarding.team.importTypeLabel', 'What are you importing?') }}
          </label>
          <select
            v-model="importType"
            class="h-11 px-3 border border-zinc-200 rounded-lg bg-white text-sm text-zinc-900 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none w-full max-w-sm"
          >
            <option value="owners">
              {{ getLabel('onboarding.team.importOwners', 'Owners only') }}
            </option>
            <option value="owners-and-properties">
              {{ getLabel('onboarding.team.importOwnersProperties', 'Owners & properties') }}
            </option>
            <option value="owners-and-renters">
              {{ getLabel('onboarding.team.importOwnersRenters', 'Owners & renters') }}
            </option>
          </select>
        </div>

        <!-- Download template -->
        <button
          @click="downloadTemplate"
          class="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:text-primary mb-4"
        >
          <Download class="w-4 h-4" />
          {{ getLabel('onboarding.team.downloadTemplate', 'Download CSV template') }}
        </button>

        <!-- File upload -->
        <div
          @click="triggerFileSelect"
          class="border-2 border-dashed border-zinc-200 rounded-lg p-6 text-center cursor-pointer hover:border-primary/30 transition-colors"
        >
          <input
            ref="fileInput"
            type="file"
            accept=".csv,.xlsx,.xls"
            class="hidden"
            @change="handleFileSelect"
          />
          <FileSpreadsheet class="w-8 h-8 text-zinc-400 mx-auto mb-2" />
          <p v-if="!selectedFile" class="text-sm text-zinc-500">
            {{ getLabel('onboarding.team.dropFile', 'Click to select a CSV or Excel file') }}
          </p>
          <p v-else class="text-sm text-zinc-900 font-medium">
            {{ selectedFile.name }}
          </p>
        </div>

        <!-- Import button -->
        <button
          v-if="selectedFile && !importResult"
          @click="handleImport"
          :disabled="isImporting"
          class="mt-4 inline-flex items-center justify-center gap-2 h-11 px-6 rounded-lg bg-primary text-white font-semibold text-sm hover:bg-primary-700 disabled:bg-zinc-100 disabled:text-zinc-400 disabled:cursor-not-allowed transition-colors"
        >
          <Loader2 v-if="isImporting" class="w-4 h-4 animate-spin" />
          <Upload v-else class="w-4 h-4" />
          {{ isImporting
            ? getLabel('onboarding.team.importing', 'Importing...')
            : getLabel('onboarding.team.importNow', 'Import now')
          }}
        </button>

        <!-- Import results -->
        <div v-if="importResult" class="mt-4 p-3 bg-zinc-50 border border-primary/10 rounded-lg text-sm">
          <p v-if="importResult.success > 0" class="text-primary">
            <CheckCircle2 class="w-4 h-4 inline mr-1" />
            {{ importResult.success }} {{ getLabel('onboarding.team.recordsImported', 'record(s) imported successfully.') }}
          </p>
          <p v-if="importResult.failed > 0" class="text-amber-600 mt-1">
            {{ importResult.failed }} {{ getLabel('onboarding.team.recordsFailed', 'record(s) failed.') }}
          </p>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex items-center justify-between">
        <button
          @click="goBack"
          class="inline-flex items-center gap-2 h-11 px-5 rounded-lg border border-zinc-200 text-sm font-medium text-zinc-500 hover:text-zinc-900 hover:border-zinc-300 transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ getLabel('common.buttons.back', 'Back') }}
        </button>
        <button
          @click="finishOnboarding"
          class="inline-flex items-center justify-center gap-2 h-11 px-6 rounded-lg bg-primary text-white font-semibold text-sm hover:bg-primary-700 transition-colors"
        >
          {{ getLabel('onboarding.team.finish', 'Go to dashboard') }}
          <ArrowRight class="w-4 h-4" />
        </button>
      </div>
    </div>
  </div>
</template>
