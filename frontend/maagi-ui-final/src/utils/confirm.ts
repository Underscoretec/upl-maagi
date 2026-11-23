/**
 * Utility function to replace native confirm() calls
 * Uses the global confirmation dialog component
 */

import { confirmAction } from '@/composables/useConfirm'
import type { ConfirmationType } from '@/components/ui/ConfirmationDialog.vue'

/**
 * Custom confirm function that replaces window.confirm()
 * 
 * @param message - The confirmation message to display
 * @param options - Optional configuration (title, type, button text)
 * @returns Promise<boolean> - true if confirmed, false if cancelled
 * 
 * @example
 * // Simple confirmation
 * const confirmed = await customConfirm('Are you sure you want to delete this item?')
 * if (confirmed) {
 *   // Proceed with deletion
 * }
 * 
 * @example
 * // With custom title and type
 * const confirmed = await customConfirm(
 *   'This action cannot be undone.',
 *   { 
 *     title: 'Delete Item',
 *     type: 'danger',
 *     confirmText: 'Delete',
 *     cancelText: 'Cancel'
 *   }
 * )
 */
export async function customConfirm(
  message: string,
  options?: {
    title?: string
    type?: ConfirmationType
    confirmText?: string
    cancelText?: string
  }
): Promise<boolean> {
  // Options are already translated in useConfirm composable
  return confirmAction(message, options)
}

/**
 * Convenience function for dangerous actions (deletions, etc.)
 */
export async function confirmDanger(
  message: string,
  title?: string
): Promise<boolean> {
  return confirmAction(message, {
    title: title || 'Confirm Action',
    type: 'danger',
    confirmText: 'Delete',
    cancelText: 'Cancel',
  })
}

/**
 * Convenience function for warning actions
 */
export async function confirmWarning(
  message: string,
  title?: string
): Promise<boolean> {
  return confirmAction(message, {
    title: title || 'Warning',
    type: 'warning',
    confirmText: 'Continue',
    cancelText: 'Cancel',
  })
}

/**
 * Convenience function for informational confirmations
 */
export async function confirmInfo(
  message: string,
  title?: string
): Promise<boolean> {
  return confirmAction(message, {
    title: title || 'Confirm',
    type: 'info',
    confirmText: 'OK',
    cancelText: 'Cancel',
  })
}
