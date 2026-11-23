<script setup lang="ts">
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { FileText, Download, X, Loader2 } from 'lucide-vue-next'
import { toast } from '@/utils/toast'

interface Props {
  isOpen: boolean
  prospectId: string
  reportType: 'visit' | 'interview' | 'pre_delivery'
  reportData?: {
    visitDate?: string
    interviewDate?: string
    interested?: boolean
    reasons?: string
    comments?: string
  }
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  success: [data: { reportUrl: string; reportId: string }]
}>()

const { t } = useTranslation()

const isGenerating = ref(false)
const generatedReport = ref<{ url: string; id: string } | null>(null)

const reportTitle = computed(() => {
  switch (props.reportType) {
    case 'visit':
      return t('prospects.reports.visitReport', 'Visit Report')
    case 'interview':
      return t('prospects.reports.interviewReport', 'Interview Report')
    case 'pre_delivery':
      return t('prospects.reports.preDeliveryReport', 'Pre-Delivery Report')
    default:
      return t('prospects.reports.report', 'Report')
  }
})

const handleGenerate = async () => {
  isGenerating.value = true
  try {
    // TODO: Call API to generate report
    // const response = await prospectApi.generateReport(props.prospectId, {
    //   type: props.reportType,
    //   data: props.reportData,
    // })

    // Mock for now
    await new Promise(resolve => setTimeout(resolve, 2000))
    generatedReport.value = {
      url: '#', // response.report_url
      id: 'mock-report-id', // response.report_id
    }

    toast.success({
      key: 'toasts.prospect.reportGenerated',
      fallback: 'Report generated successfully',
    }, { timeout: 3000 })

    emit('success', {
      reportUrl: generatedReport.value.url,
      reportId: generatedReport.value.id,
    })
  } catch (error) {
    console.error('Failed to generate report:', error)
    toast.error({
      key: 'toasts.prospect.reportGenerationFailed',
      fallback: 'Failed to generate report',
    }, { timeout: 5000 })
  } finally {
    isGenerating.value = false
  }
}

const handleDownload = () => {
  if (generatedReport.value?.url) {
    window.open(generatedReport.value.url, '_blank')
  }
}

const handleClose = () => {
  generatedReport.value = null
  emit('close')
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm"
    @click.self="handleClose"
  >
    <div class="bg-card border border-border rounded-2xl shadow-xl w-full max-w-md mx-4">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-border">
        <div class="flex items-center gap-3">
          <FileText class="w-5 h-5 text-primary" />
          <h2 class="text-xl font-semibold text-foreground">{{ reportTitle }}</h2>
        </div>
        <button
          @click="handleClose"
          class="p-1 rounded-md hover:bg-accent transition-colors"
        >
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <!-- Content -->
      <div class="p-6 space-y-4">
        <p class="text-sm text-muted-foreground">
          {{ t('prospects.reports.generateDescription', 'Generate a PDF report to share with the property owner') }}
        </p>

        <div v-if="!generatedReport" class="space-y-4">
          <div class="bg-muted/50 rounded-2xl p-4 border border-border">
            <p class="text-sm font-medium text-foreground mb-2">
              {{ t('prospects.reports.reportIncludes', 'Report will include:') }}
            </p>
            <ul class="text-sm text-muted-foreground space-y-1 list-disc list-inside">
              <li>{{ t('prospects.reports.prospectInfo', 'Prospect information') }}</li>
              <li>{{ t('prospects.reports.activityDetails', 'Activity details and outcomes') }}</li>
              <li>{{ t('prospects.reports.recommendations', 'Recommendations and next steps') }}</li>
            </ul>
          </div>

          <button
            @click="handleGenerate"
            :disabled="isGenerating"
            class="w-full px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium flex items-center justify-center gap-2"
          >
            <Loader2 v-if="isGenerating" class="w-4 h-4 animate-spin" />
            <FileText v-else class="w-4 h-4" />
            <span v-if="isGenerating">
              {{ t('prospects.reports.generating', 'Generating...') }}
            </span>
            <span v-else>
              {{ t('prospects.reports.generate', 'Generate Report') }}
            </span>
          </button>
        </div>

        <div v-else class="space-y-4">
          <div class="bg-primary-50 dark:bg-primary-700/20 rounded-2xl p-4 border border-primary-200 dark:border-primary-800">
            <p class="text-sm font-medium text-primary-700 dark:text-primary-300 mb-2">
              {{ t('prospects.reports.generatedSuccessfully', 'Report generated successfully!') }}
            </p>
            <p class="text-xs text-primary dark:text-primary-400">
              {{ t('prospects.reports.sharedWithOwner', 'Report has been shared with the property owner') }}
            </p>
          </div>

          <button
            @click="handleDownload"
            class="w-full px-4 py-2 rounded-md border border-primary/40 bg-background text-foreground hover:bg-primary/10 hover:border-primary/60 transition-colors text-sm font-medium flex items-center justify-center gap-2"
          >
            <Download class="w-4 h-4" />
            {{ t('prospects.reports.download', 'Download Report') }}
          </button>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex justify-end gap-3 p-6 border-t border-border">
        <button
          @click="handleClose"
          class="px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium"
        >
          {{ t('common.buttons.close', 'Close') }}
        </button>
      </div>
    </div>
  </div>
</template>

