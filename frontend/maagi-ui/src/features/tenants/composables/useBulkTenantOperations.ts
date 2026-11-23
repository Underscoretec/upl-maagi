import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTenantApiService } from '../services/tenantApiService'

interface BulkOperation {
  id: string
  name: string
  description: string
  icon: string
  action: string
  requiresConfirmation: boolean
  destructive?: boolean
}

interface BulkOperationResult {
  success: number
  failed: number
  total: number
  errors: string[]
}

export function useBulkTenantOperations() {
  const { t } = useI18n()
  const tenantApi = useTenantApiService()

  // State
  const selectedTenants = ref<string[]>([])
  const processing = ref(false)
  const operationProgress = ref(0)
  const currentOperation = ref<string | null>(null)

  // Available bulk operations
  const bulkOperations = computed<BulkOperation[]>(() => [
    {
      id: 'suspend',
      name: t('tenant.bulkOperations.suspend.title'),
      description: t('tenant.bulkOperations.suspend.description'),
      icon: 'PauseIcon',
      action: 'suspend',
      requiresConfirmation: true,
      destructive: true
    },
    {
      id: 'activate',
      name: t('tenant.bulkOperations.activate.title'),
      description: t('tenant.bulkOperations.activate.description'),
      icon: 'PlayIcon',
      action: 'activate',
      requiresConfirmation: false
    },
    {
      id: 'updateSubscription',
      name: t('tenant.bulkOperations.updateSubscription.title'),
      description: t('tenant.bulkOperations.updateSubscription.description'),
      icon: 'CreditCardIcon',
      action: 'update_subscription',
      requiresConfirmation: true
    },
    {
      id: 'exportData',
      name: t('tenant.bulkOperations.exportData.title'),
      description: t('tenant.bulkOperations.exportData.description'),
      icon: 'ArrowDownTrayIcon',
      action: 'export_data',
      requiresConfirmation: false
    },
    {
      id: 'sendNotification',
      name: t('tenant.bulkOperations.sendNotification.title'),
      description: t('tenant.bulkOperations.sendNotification.description'),
      icon: 'BellIcon',
      action: 'send_notification',
      requiresConfirmation: false
    },
    {
      id: 'resetPassword',
      name: t('tenant.bulkOperations.resetPassword.title'),
      description: t('tenant.bulkOperations.resetPassword.description'),
      icon: 'KeyIcon',
      action: 'reset_admin_password',
      requiresConfirmation: true,
      destructive: true
    }
  ])

  // Computed properties
  const hasSelection = computed(() => selectedTenants.value.length > 0)
  const selectionCount = computed(() => selectedTenants.value.length)
  const availableOperations = computed(() =>
    bulkOperations.value.filter(op => {
      // Filter operations based on tenant states or permissions
      return true // For now, show all operations
    })
  )

  // Methods
  const selectTenant = (tenantId: string) => {
    if (!selectedTenants.value.includes(tenantId)) {
      selectedTenants.value.push(tenantId)
    }
  }

  const deselectTenant = (tenantId: string) => {
    const index = selectedTenants.value.indexOf(tenantId)
    if (index > -1) {
      selectedTenants.value.splice(index, 1)
    }
  }

  const toggleTenantSelection = (tenantId: string) => {
    if (selectedTenants.value.includes(tenantId)) {
      deselectTenant(tenantId)
    } else {
      selectTenant(tenantId)
    }
  }

  const selectAllTenants = (tenantIds: string[]) => {
    selectedTenants.value = [...tenantIds]
  }

  const clearSelection = () => {
    selectedTenants.value = []
  }

  const isTenantSelected = (tenantId: string) => {
    return selectedTenants.value.includes(tenantId)
  }

  // Execute bulk operation
  const executeBulkOperation = async (
    operation: BulkOperation,
    tenantIds: string[] = selectedTenants.value,
    options: Record<string, any> = {}
  ): Promise<BulkOperationResult> => {
    if (tenantIds.length === 0) {
      throw new Error(t('tenant.bulkOperations.errors.noSelection'))
    }

    processing.value = true
    operationProgress.value = 0
    currentOperation.value = operation.name

    const result: BulkOperationResult = {
      success: 0,
      failed: 0,
      total: tenantIds.length,
      errors: []
    }

    try {
      // Process tenants in batches for better performance
      const batchSize = 5
      const batches = []
      for (let i = 0; i < tenantIds.length; i += batchSize) {
        batches.push(tenantIds.slice(i, i + batchSize))
      }

      for (let batchIndex = 0; batchIndex < batches.length; batchIndex++) {
        const batch = batches[batchIndex]

        await Promise.allSettled(
          batch.map(async (tenantId) => {
            try {
              await executeSingleOperation(operation.action, tenantId, options)
              result.success++
            } catch (error) {
              result.failed++
              result.errors.push(`${tenantId}: ${error.message}`)
              console.error(`Bulk operation failed for tenant ${tenantId}:`, error)
            }

            // Update progress
            operationProgress.value = Math.round(((result.success + result.failed) / result.total) * 100)
          })
        )
      }

      return result
    } finally {
      processing.value = false
      operationProgress.value = 100
      currentOperation.value = null

      // Clear selection after successful bulk operation
      if (result.failed === 0) {
        clearSelection()
      }
    }
  }

  // Execute single operation for a tenant
  const executeSingleOperation = async (action: string, tenantId: string, options: Record<string, any> = {}) => {
    switch (action) {
      case 'suspend':
        return await tenantApi.suspendTenant(tenantId, options.reason)

      case 'activate':
        return await tenantApi.activateTenant(tenantId)

      case 'update_subscription':
        return await tenantApi.updateTenantSubscription(tenantId, options.subscriptionData)

      case 'export_data':
        return await tenantApi.exportTenantData(tenantId, options.format || 'json')

      case 'send_notification':
        return await tenantApi.sendTenantNotification(tenantId, options.notificationData)

      case 'reset_admin_password':
        return await tenantApi.resetTenantAdminPassword(tenantId)

      default:
        throw new Error(`Unknown operation: ${action}`)
    }
  }

  // Quick operations for common tasks
  const suspendSelectedTenants = (reason: string) => {
    const operation = bulkOperations.value.find(op => op.action === 'suspend')
    if (operation) {
      return executeBulkOperation(operation, selectedTenants.value, { reason })
    }
  }

  const activateSelectedTenants = () => {
    const operation = bulkOperations.value.find(op => op.action === 'activate')
    if (operation) {
      return executeBulkOperation(operation, selectedTenants.value)
    }
  }

  const exportSelectedTenants = (format: 'json' | 'csv' | 'xlsx' = 'json') => {
    const operation = bulkOperations.value.find(op => op.action === 'export_data')
    if (operation) {
      return executeBulkOperation(operation, selectedTenants.value, { format })
    }
  }

  const notifySelectedTenants = (notificationData: any) => {
    const operation = bulkOperations.value.find(op => op.action === 'send_notification')
    if (operation) {
      return executeBulkOperation(operation, selectedTenants.value, { notificationData })
    }
  }

  return {
    // State
    selectedTenants,
    processing,
    operationProgress,
    currentOperation,

    // Computed
    bulkOperations,
    hasSelection,
    selectionCount,
    availableOperations,

    // Selection methods
    selectTenant,
    deselectTenant,
    toggleTenantSelection,
    selectAllTenants,
    clearSelection,
    isTenantSelected,

    // Operation methods
    executeBulkOperation,
    executeSingleOperation,

    // Quick operations
    suspendSelectedTenants,
    activateSelectedTenants,
    exportSelectedTenants,
    notifySelectedTenants
  }
}