/**
 * Event Bus System
 *
 * Global event bus for event-driven architecture using mitt
 * Provides type-safe event handling across the application
 */

import mitt from 'mitt'
import type { Emitter } from 'mitt'
import type { Owner } from '@/types/owner'
import type { Renter } from '@/types/renter'
import type { RentalInvoice } from '@/types/invoice'
import type { MaintenanceRequest } from '@/services/maintenanceApi'
import type { Property } from '@/types/property'

/**
 * Define application event types
 */
export interface ApplicationEvents extends Record<string | symbol, unknown> {
  // Property Events
  'property:created': { propertyId: string; property: Property }
  'property:updated': { propertyId: string; property: Property }
  'property:deleted': { propertyId: string }

  // Prospect Events
  'prospect:created': { prospectId: string; prospect: unknown }
  'prospect:updated': { prospectId: string; prospect: unknown }
  'prospect:approved': { prospectId: string }
  'prospect:rejected': { prospectId: string }
  'prospect:application:submitted': { prospectId: string }
  'prospect:converted:renter': { prospectId: string; renterId: string }
  'prospect:lease:created': { prospectId: string; leaseId: string }
  'prospect:payment:received': { prospectId: string; paymentId: string }
  'property:status-changed': { propertyId: string; status: string }

  // Owner Events
  'owner:created': { ownerId: string; owner: Owner }
  'owner:updated': { ownerId: string; owner: Owner }
  'owner:deleted': { ownerId: string }
  'owner:verified': { ownerId: string }

  // Renter Events
  'renter:created': { renterId: string; renter: Renter }
  'renter:updated': { renterId: string; renter: Renter }
  'renter:deleted': { renterId: string }

  // Invoice Events
  'invoice:created': { invoiceId: string; invoice: RentalInvoice }
  'invoice:updated': { invoiceId: string; invoice: RentalInvoice }
  'invoice:paid': { invoiceId: string; amount: number }
  'invoice:sent': { invoiceId: string }

  // Financial Events
  'payment:received': { paymentId: string; amount: number; currency: string }
  'payment:failed': { paymentId: string; reason: string }
  'statement:generated': { statementId: string; ownerId: string }

  // Maintenance Events
  'maintenance:created': { requestId: string; request: MaintenanceRequest }
  'maintenance:updated': { requestId: string; request: MaintenanceRequest }
  'maintenance:completed': { requestId: string }

  // Notification Events
  'notification:show': {
    type: 'success' | 'error' | 'warning' | 'info'
    message: string
    duration?: number
  }
  'notification:hide': { id?: string }

  // UI Events
  'ui:modal:open': { modalId: string; data?: unknown }
  'ui:modal:close': { modalId: string }
  'ui:sidebar:toggle': Record<string, never>
  'ui:loading:start': { id: string; message?: string }
  'ui:loading:stop': { id: string }

  // Schedule Events
  'schedule:created': { schedule: unknown }
  'schedule:updated': { schedule: unknown }
  'schedule:deleted': { scheduleId: string }
  'schedule:paused': { schedule: unknown }
  'schedule:resumed': { schedule: unknown }
  'calendar:event:created': { event: unknown }

  // Data Refresh Events
  'data:refresh:properties': Record<string, never>
  'data:refresh:owners': Record<string, never>
  'data:refresh:renters': Record<string, never>
  'data:refresh:prospects': Record<string, never>
  'data:refresh:invoices': Record<string, never>
  'data:refresh:schedules': Record<string, never>
  'data:refresh:all': Record<string, never>

  // Error Events
  'error:api': { error: Error; context?: string }
  'error:network': { error: Error }
  'error:validation': { field: string; message: string }

  // WebSocket Events (for real-time updates)
  'ws:connected': Record<string, never>
  'ws:disconnected': Record<string, never>
  'ws:message': { type: string; data: unknown }
}

/**
 * Unsubscribe function type
 */
export type UnsubscribeFunction = () => void

/**
 * Event Bus Service
 *
 * Provides type-safe event handling with additional utilities
 */
export class EventBusService {
  private emitter: Emitter<ApplicationEvents>

  constructor(emitter: Emitter<ApplicationEvents>) {
    this.emitter = emitter
  }

  /**
   * Subscribe to an event
   * @param event Event name
   * @param handler Event handler function
   * @returns Unsubscribe function
   */
  on<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): UnsubscribeFunction {
    this.emitter.on(event, handler)
    return () => this.off(event, handler)
  }

  /**
   * Subscribe to an event once
   * @param event Event name
   * @param handler Event handler function
   * @returns Unsubscribe function
   */
  once<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): UnsubscribeFunction {
    const wrappedHandler = (payload: ApplicationEvents[T]) => {
      handler(payload)
      this.off(event, wrappedHandler)
    }
    this.emitter.on(event, wrappedHandler)
    return () => this.off(event, wrappedHandler)
  }

  /**
   * Unsubscribe from an event
   * @param event Event name
   * @param handler Event handler function
   */
  off<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): void {
    this.emitter.off(event, handler)
  }

  /**
   * Emit an event
   * @param event Event name
   * @param payload Event payload
   */
  emit<T extends keyof ApplicationEvents>(event: T, payload: ApplicationEvents[T]): void {
    this.emitter.emit(event, payload)
  }

  /**
   * Clear all listeners for a specific event
   * @param event Event name (optional, clears all if not provided)
   */
  clear(event?: keyof ApplicationEvents): void {
    if (event) {
      this.emitter.all.delete(event)
    } else {
      this.emitter.all.clear()
    }
  }

  /**
   * Get all registered events
   */
  getAllEvents(): (keyof ApplicationEvents)[] {
    return Array.from(this.emitter.all.keys()) as (keyof ApplicationEvents)[]
  }

  /**
   * Get listeners count for an event
   */
  getListenersCount(event: keyof ApplicationEvents): number {
    return this.emitter.all.get(event)?.length || 0
  }
}

// Create and export singleton instance
const emitterInstance = mitt<ApplicationEvents>()
export const eventBus = new EventBusService(emitterInstance)

// Also export the raw emitter for advanced use cases
export const emitter = emitterInstance

// Export default for convenience
export default eventBus
