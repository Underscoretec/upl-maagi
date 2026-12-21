package events

import (
	"fmt"
	"time"
)

// RegisterAllEventTypes registers all existing event types with the event registry
// This ensures all events are discoverable and manageable at runtime
func RegisterAllEventTypes(registry *EventRegistry) error {
	// Property Events (7 events)
	propertyEvents := []EventTypeDefinition{
		{
			EventType:   "property.registered",
			Category:    "property",
			Version:     1,
			Description: "Emitted when a new property is registered in the system",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.updated",
			Category:    "property",
			Version:     1,
			Description: "Emitted when property details are modified",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.status-changed",
			Category:    "property",
			Version:     1,
			Description: "Emitted when property status changes",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.characteristics-updated",
			Category:    "property",
			Version:     1,
			Description: "Emitted when property characteristics are updated",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.document-uploaded",
			Category:    "property",
			Version:     1,
			Description: "Emitted when a document is uploaded for a property",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.image-added",
			Category:    "property",
			Version:     1,
			Description: "Emitted when an image is added to a property",
			StreamName:  "property-events",
		},
		{
			EventType:   "property.ownership-transferred",
			Category:    "property",
			Version:     1,
			Description: "Emitted when property ownership is transferred",
			StreamName:  "property-events",
		},
	}

	// Listing Events (5 events)
	listingEvents := []EventTypeDefinition{
		{
			EventType:   "listing.created",
			Category:    "listing",
			Version:     1,
			Description: "Emitted when a new property listing is created",
			StreamName:  "listing-events",
		},
		{
			EventType:   "listing.updated",
			Category:    "listing",
			Version:     1,
			Description: "Emitted when a listing is updated",
			StreamName:  "listing-events",
		},
		{
			EventType:   "listing.status-changed",
			Category:    "listing",
			Version:     1,
			Description: "Emitted when listing status changes",
			StreamName:  "listing-events",
		},
		{
			EventType:   "listing.expired",
			Category:    "listing",
			Version:     1,
			Description: "Emitted when a listing expires",
			StreamName:  "listing-events",
		},
		{
			EventType:   "listing.deleted",
			Category:    "listing",
			Version:     1,
			Description: "Emitted when a listing is deleted",
			StreamName:  "listing-events",
		},
	}

	// User Events (10 events)
	userEvents := []EventTypeDefinition{
		{
			EventType:   "user.registered",
			Category:    "user",
			Version:     1,
			Description: "Emitted when a new user registers",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.password-changed",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user changes password",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.profile-updated",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user profile is updated",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.activated",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user account is activated",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.deactivated",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user account is deactivated",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.suspended",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user account is suspended",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.logged-in",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user logs in",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.email-verified",
			Category:    "user",
			Version:     1,
			Description: "Emitted when user email is verified",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.role-added",
			Category:    "user",
			Version:     1,
			Description: "Emitted when a role is added to user",
			StreamName:  "user-events",
		},
		{
			EventType:   "user.role-removed",
			Category:    "user",
			Version:     1,
			Description: "Emitted when a role is removed from user",
			StreamName:  "user-events",
		},
	}

	// Auth Events (8 events)
	authEvents := []EventTypeDefinition{
		{
			EventType:   "role.created",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a new role is created",
			StreamName:  "auth-events",
		},
		{
			EventType:   "role.updated",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a role is updated",
			StreamName:  "auth-events",
		},
		{
			EventType:   "role.deleted",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a role is deleted",
			StreamName:  "auth-events",
		},
		{
			EventType:   "role.permission-added",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a permission is added to a role",
			StreamName:  "auth-events",
		},
		{
			EventType:   "role.permission-removed",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a permission is removed from a role",
			StreamName:  "auth-events",
		},
		{
			EventType:   "policy.created",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a new policy is created",
			StreamName:  "auth-events",
		},
		{
			EventType:   "policy.activated",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a policy is activated",
			StreamName:  "auth-events",
		},
		{
			EventType:   "policy.deactivated",
			Category:    "auth",
			Version:     1,
			Description: "Emitted when a policy is deactivated",
			StreamName:  "auth-events",
		},
	}

	// Financial Events (22 events)
	financialEvents := []EventTypeDefinition{
		{
			EventType:   "invoice.created",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a new invoice is created",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.updated",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when an invoice is updated",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.status-changed",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when invoice status changes",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.sent",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when an invoice is sent",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.paid",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when an invoice is paid",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.cancelled",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when an invoice is cancelled",
			StreamName:  "financial-events",
		},
		{
			EventType:   "invoice.overdue",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when an invoice becomes overdue",
			StreamName:  "financial-events",
		},
		{
			EventType:   "disbursement.paid",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payout is paid: the payee has the money (owners get a payout notice)",
			StreamName:  "financial-events",
		},
		{
			EventType:   "payment.initiated",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payment is initiated",
			StreamName:  "financial-events",
		},
		{
			EventType:   "payment.completed",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payment is completed",
			StreamName:  "financial-events",
		},
		{
			EventType:   "payment.failed",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payment fails",
			StreamName:  "financial-events",
		},
		{
			EventType:   "payment.refunded",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payment is refunded",
			StreamName:  "financial-events",
		},
		{
			EventType:   "payment.cancelled",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a payment is cancelled",
			StreamName:  "financial-events",
		},
		{
			EventType:   "transaction.created",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a new transaction is created",
			StreamName:  "financial-events",
		},
		{
			EventType:   "transaction.updated",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a transaction is updated",
			StreamName:  "financial-events",
		},
		{
			EventType:   "transaction.approved",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a transaction is approved",
			StreamName:  "financial-events",
		},
		{
			EventType:   "transaction.cancelled",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when a transaction is cancelled",
			StreamName:  "financial-events",
		},
		{
			EventType:   "commission.calculated",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when commission is calculated",
			StreamName:  "financial-events",
		},
		{
			EventType:   "commission.approved",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when commission is approved",
			StreamName:  "financial-events",
		},
		{
			EventType:   "commission.paid",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when commission is paid",
			StreamName:  "financial-events",
		},
		{
			EventType:   "commission.disputed",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when commission is disputed",
			StreamName:  "financial-events",
		},
		{
			EventType:   "revenue.recognized",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when revenue is recognized",
			StreamName:  "financial-events",
		},
		{
			EventType:   "revenue.adjusted",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when revenue is adjusted",
			StreamName:  "financial-events",
		},
		{
			EventType:   "revenue.projected",
			Category:    "financial",
			Version:     1,
			Description: "Emitted when revenue is projected",
			StreamName:  "financial-events",
		},
	}

	// Rental Events (24 events)
	rentalEvents := []EventTypeDefinition{
		{
			EventType:   "rental.prospect.created",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a new rental prospect is created",
			StreamName:  "rental-events",
			Retention: RetentionConfig{
				MaxAge:      48 * time.Hour,
				MaxMessages: 2000000,
				MaxBytes:    2 * 1024 * 1024 * 1024, // 2GB
			},
		},
		{
			EventType:   "rental.application.submitted",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a rental application is submitted",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.prospect.approved",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a rental prospect is approved",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.prospect.rejected",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a rental prospect is rejected",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.vetting.workflow_started",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when vetting workflow starts",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.vetting.workflow_completed",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when vetting workflow completes",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.renter.activated",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when renter is activated",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.bulk_import.progress",
			Category:    "rental",
			Version:     1,
			Description: "Emitted during bulk import progress",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.bulk_import.completed",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when bulk import completes",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.document.uploaded",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental document is uploaded",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.document.verified",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental document is verified",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.created",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a new lease is created",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.activated",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a lease is activated",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.signed",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a lease is signed",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.terminated",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a lease is terminated",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.renewed",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when a lease is renewed",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.payment.due",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental payment is due",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.payment.overdue",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental payment is overdue",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.payment.received",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental payment is received",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.tenant.move_in",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when tenant moves in",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.tenant.move_out",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when tenant moves out",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.property.status_changed",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when rental property status changes",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.maintenance.requested",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when maintenance is requested for rental",
			StreamName:  "rental-events",
		},
		{
			EventType:   "rental.lease.expiration_warning",
			Category:    "rental",
			Version:     1,
			Description: "Emitted when lease expiration approaches",
			StreamName:  "rental-events",
		},
	}

	// Tenant Events (11 events)
	tenantEvents := []EventTypeDefinition{
		{
			EventType:   "tenant.created",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when a new tenant is created",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.updated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant details are updated",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.activated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant is activated",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.deactivated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant is deactivated",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.suspended",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant is suspended",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.deleted",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant is deleted",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.billing-updated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant billing information is updated",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.subscription-changed",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant subscription changes",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.onboarding.started",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant onboarding starts",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.onboarding.completed",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant onboarding completes",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.configuration.updated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant configuration is updated",
			StreamName:  "tenant-events",
		},
		{
			EventType:   "tenant.settings.updated",
			Category:    "tenant",
			Version:     1,
			Description: "Emitted when tenant settings are updated",
			StreamName:  "tenant-events",
		},
	}

	// Import Events (4 events)
	importEvents := []EventTypeDefinition{
		{
			EventType:   "import.job.created",
			Category:    "import",
			Version:     1,
			Description: "Emitted when an import job is created",
			StreamName:  "import-events",
		},
		{
			EventType:   "import.job.status_changed",
			Category:    "import",
			Version:     1,
			Description: "Emitted when import job status changes",
			StreamName:  "import-events",
		},
		{
			EventType:   "import.job.completed",
			Category:    "import",
			Version:     1,
			Description: "Emitted when an import job completes",
			StreamName:  "import-events",
		},
		{
			EventType:   "import.record.processed",
			Category:    "import",
			Version:     1,
			Description: "Emitted when an import record is processed",
			StreamName:  "import-events",
		},
	}

	// KPI Events (5 events)
	kpiEvents := []EventTypeDefinition{
		{
			EventType:   "kpi.owner.count_changed",
			Category:    "kpi",
			Version:     1,
			Description: "Emitted when owner count changes",
			StreamName:  "kpi-events",
		},
		{
			EventType:   "kpi.property.count_changed",
			Category:    "kpi",
			Version:     1,
			Description: "Emitted when property count changes",
			StreamName:  "kpi-events",
		},
		{
			EventType:   "kpi.renter.count_changed",
			Category:    "kpi",
			Version:     1,
			Description: "Emitted when renter count changes",
			StreamName:  "kpi-events",
		},
		{
			EventType:   "kpi.maintenance.count_changed",
			Category:    "kpi",
			Version:     1,
			Description: "Emitted when maintenance count changes",
			StreamName:  "kpi-events",
		},
		{
			EventType:   "kpi.revenue.changed",
			Category:    "kpi",
			Version:     1,
			Description: "Emitted when revenue metrics change",
			StreamName:  "kpi-events",
		},
	}

	// Maintenance Events (17 events)
	maintenanceEvents := []EventTypeDefinition{
		{
			EventType:   "maintenance.request.created",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is created",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.updated",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is updated",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.approved",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is approved",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.rejected",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is rejected",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.assigned",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is assigned",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.completed",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is completed",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.request.cancelled",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a maintenance request is cancelled",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.created",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is created",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.updated",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is updated",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.assigned",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is assigned",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.scheduled",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is scheduled",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.started",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is started",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.completed",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is completed",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.work_order.cancelled",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a work order is cancelled",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.contractor.created",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a contractor is created",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.contractor.updated",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a contractor is updated",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.contractor.activated",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a contractor is activated",
			StreamName:  "maintenance-events",
		},
		{
			EventType:   "maintenance.contractor.deactivated",
			Category:    "maintenance",
			Version:     1,
			Description: "Emitted when a contractor is deactivated",
			StreamName:  "maintenance-events",
		},
	}

	// Messaging Events (6 events)
	messagingEvents := []EventTypeDefinition{
		{
			EventType:   "messaging.announcement.created",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when an announcement is created",
			StreamName:  "messaging-events",
		},
		{
			EventType:   "messaging.announcement.updated",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when an announcement is updated",
			StreamName:  "messaging-events",
		},
		{
			EventType:   "messaging.announcement.published",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when an announcement is published",
			StreamName:  "messaging-events",
		},
		{
			EventType:   "messaging.announcement.scheduled",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when an announcement is scheduled for future publishing",
			StreamName:  "messaging-events",
		},
		{
			EventType:   "messaging.announcement.cancelled",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when an announcement is cancelled",
			StreamName:  "messaging-events",
		},
		{
			EventType:   "messaging.message.sent",
			Category:    "messaging",
			Version:     1,
			Description: "Emitted when a message is sent in a conversation",
			StreamName:  "messaging-events",
		},
	}

	// Combine all events
	allEvents := append(propertyEvents, listingEvents...)
	allEvents = append(allEvents, userEvents...)
	allEvents = append(allEvents, authEvents...)
	allEvents = append(allEvents, financialEvents...)
	allEvents = append(allEvents, rentalEvents...)
	allEvents = append(allEvents, tenantEvents...)
	allEvents = append(allEvents, importEvents...)
	allEvents = append(allEvents, kpiEvents...)
	allEvents = append(allEvents, maintenanceEvents...)
	allEvents = append(allEvents, messagingEvents...)

	// Register each event type
	for _, eventDef := range allEvents {
		if err := registry.RegisterEventType(&eventDef); err != nil {
			return err
		}
	}

	return nil
}

// RegisterEventTypesAtStartup should be called during application bootstrap
// to register all event types with the NATSEventBus registry
func RegisterEventTypesAtStartup(eventBus *NATSEventBus) error {
	registry := eventBus.GetEventRegistry()
	if registry == nil {
		return fmt.Errorf("event registry not initialized")
	}
	return RegisterAllEventTypes(registry)
}
