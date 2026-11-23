<script setup lang="ts">
import { ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Loader2, AlertCircle, X } from 'lucide-vue-next'
import { prospectApi } from '@/services/prospectApi'
import type { Prospect } from '@/services/prospectApi'

interface Props {
  isOpen: boolean
  prospect: Prospect
}

interface Emits {
  (e: 'close'): void
  (e: 'success'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useTranslation()

const approvalReason = ref('')
const isProcessing = ref(false)
const processingError = ref<string | null>(null)

const handleApprove = async () => {
  isProcessing.value = true
  processingError.value = null
  try {
    await prospectApi.approveProspect(props.prospect.id, {
      reason: approvalReason.value?.trim() || 'Approved from prospect detail',
      auto_convert: false,
    })
    emit('success')
    emit('close')
  } catch (error: unknown) {
    const err = error as { message?: string; response?: { data?: { message?: string }; status?: number } }
    const message =
      err?.response?.data?.message ||
      err?.message ||
      (err?.response?.status === 400 ? 'Invalid request. Check prospect status and try again.' : 'Failed to approve prospect.')
    processingError.value = message
  } finally {
    isProcessing.value = false
  }
}

const handleClose = () => {
  if (!isProcessing.value) {
    processingError.value = null
    approvalReason.value = ''
    emit('close')
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    >
      <div class="bg-white dark:bg-card rounded-2xl shadow-xl w-full max-w-lg overflow-hidden flex flex-col">
        <!-- Header -->
        <div class="flex items-center justify-between p-6 border-b border-border">
          <div>
            <h2 class="text-xl font-semibold text-foreground">
              {{ t('prospects.approve.title', 'Approve Prospect') }}
            </h2>
            <p class="text-sm text-muted-foreground mt-1">
              {{ props.prospect.first_name }} {{ props.prospect.last_name }}
            </p>
          </div>
          <button
            @click="handleClose"
            :disabled="isProcessing"
            class="p-2 hover:bg-accent rounded-2xl transition-colors disabled:opacity-50"
          >
            <X class="w-5 h-5 text-muted-foreground" />
          </button>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-y-auto p-6">
          <!-- Loading -->
          <div v-if="isProcessing" class="flex flex-col items-center justify-center py-12">
            <Loader2 class="w-12 h-12 text-primary animate-spin mb-4" />
            <p class="text-foreground font-medium">{{ t('prospects.approve.processing', 'Approving prospect...') }}</p>
            <p class="text-sm text-muted-foreground mt-1">{{ t('prospects.approve.pleaseWait', 'Please wait.') }}</p>
          </div>

          <!-- Form -->
          <template v-else>
            <p class="text-sm text-muted-foreground mb-4">
              {{ t('prospects.approve.singleStepNote', 'This will update the prospect status to approved. After approval, create a renter profile from Renter Management and then create a lease.') }}
            </p>
            <label class="block text-sm font-medium text-foreground mb-2">
              {{ t('prospects.approve.reasonOptional', 'Reason (optional)') }}
            </label>
            <textarea
              v-model="approvalReason"
              rows="3"
              class="w-full px-3 py-2 border border-input bg-background rounded-md text-sm ring-offset-background focus:outline-none focus:ring-2 focus:ring-ring resize-none"
              :placeholder="t('prospects.approve.reasonPlaceholder', 'e.g. Approved after vetting')"
            />
            <div v-if="processingError" class="mt-4 p-4 rounded-2xl bg-destructive/10 text-destructive text-sm flex items-start gap-2">
              <AlertCircle class="w-5 h-5 shrink-0 mt-0.5" />
              <span>{{ processingError }}</span>
            </div>
          </template>
        </div>

        <!-- Footer -->
        <div class="p-6 border-t border-border flex items-center justify-end gap-3 bg-muted/10">
          <button
            type="button"
            class="px-4 py-2 text-sm font-medium text-muted-foreground hover:bg-accent rounded-2xl transition-colors disabled:opacity-50"
            :disabled="isProcessing"
            @click="handleClose"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            v-if="!isProcessing"
            type="button"
            class="px-4 py-2 text-sm font-medium text-white bg-primary rounded-2xl hover:bg-primary/90 transition-colors"
            @click="handleApprove"
          >
            {{ t('prospects.approve.confirm', 'Confirm Approval') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
