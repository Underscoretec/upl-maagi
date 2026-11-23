<script setup lang="ts">
import { computed } from 'vue'
import { RouterView } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { getGlobalConfirm } from '@/composables/useConfirm'
import ConfirmationDialog from '@/components/ui/ConfirmationDialog.vue'
import { Toaster } from '@/components/ui/sonner'

const { t } = useTranslation()
const confirm = getGlobalConfirm()

const dialogTitle = computed(() => {
  return confirm.options.value.title || t('common.confirmAction', 'Confirm Action')
})
</script>

<template>
  <RouterView />
  <Toaster />
  <ConfirmationDialog
    :is-open="confirm.isOpen.value"
    :title="dialogTitle"
    :message="confirm.options.value.message"
    :type="confirm.options.value.type"
    :confirm-text="confirm.options.value.confirmText || t('common.buttons.confirm', 'Confirm')"
    :cancel-text="confirm.options.value.cancelText || t('common.buttons.cancel', 'Cancel')"
    @confirm="confirm.handleConfirm"
    @cancel="confirm.handleCancel"
    @update:is-open="(val) => (confirm.isOpen.value = val)"
  />
</template>
