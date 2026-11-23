package services

import (
	"context"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// RentalIntegrationService handles integration between maintenance and rental modules
type RentalIntegrationService struct {
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository
	workOrderRepo         maintenanceDomain.WorkOrderRepository
	rentalServiceAdapter  RentalServiceAdapter
	propertyService       PropertyServiceAdapter
	eventPublisher        domain.EventPublisher
}

// RentalServiceAdapter defines the interface for rental service integration
type RentalServiceAdapter interface {
	GetLease(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseInfo, error)
	GetActiveLeaseForProperty(ctx context.Context, propertyID, tenantID domain.ID) (*LeaseInfo, error)
	GetLeasesByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*LeaseInfo, error)
	NotifyTenantMaintenance(ctx context.Context, leaseID domain.ID, notification *MaintenanceNotification) error
	NotifyLandlordMaintenance(ctx context.Context, leaseID domain.ID, notification *MaintenanceNotification) error
	UpdateLeaseMaintenanceHistory(ctx context.Context, leaseID domain.ID, entry *LeaseMaintenanceEntry) error
	GetTenantProfile(ctx context.Context, tenantUserID, tenantID domain.ID) (*TenantProfile, error)
}

// LeaseInfo represents essential lease information for maintenance
type LeaseInfo struct {
	ID              domain.ID      `json:"id"`
	PropertyID      domain.ID      `json:"property_id"`
	TenantUserID    domain.ID      `json:"tenant_user_id"`
	LandlordID      domain.ID      `json:"landlord_id"`
	MonthlyRent     domain.Money   `json:"monthly_rent"`
	SecurityDeposit domain.Money   `json:"security_deposit"`
	StartDate       time.Time      `json:"start_date"`
	EndDate         time.Time      `json:"end_date"`
	Status          LeaseStatus    `json:"status"`
	LeaseTerms      LeaseTerms     `json:"lease_terms"`
	ContactInfo     ContactInfo    `json:"contact_info"`
}

// LeaseStatus represents the status of a lease
type LeaseStatus string

const (
	LeaseStatusDraft     LeaseStatus = "draft"
	LeaseStatusActive    LeaseStatus = "active"
	LeaseStatusExpired   LeaseStatus = "expired"
	LeaseStatusTerminated LeaseStatus = "terminated"
	LeaseStatusRenewed   LeaseStatus = "renewed"
)

// LeaseTerms represents lease terms relevant to maintenance
type LeaseTerms struct {
	MaintenanceResponsibility MaintenanceResponsibility `json:"maintenance_responsibility"`
	EmergencyContactRequired  bool                      `json:"emergency_contact_required"`
	AccessPermissions        AccessPermissions         `json:"access_permissions"`
	MaintenanceBudget        *domain.Money             `json:"maintenance_budget,omitempty"`
	PreapprovalRequired      bool                      `json:"preapproval_required"`
	TenantMaintenanceRights  []string                  `json:"tenant_maintenance_rights"`
}

// MaintenanceResponsibility defines who is responsible for different types of maintenance
type MaintenanceResponsibility struct {
	Landlord []maintenanceDomain.MaintenanceCategory `json:"landlord"`
	Tenant   []maintenanceDomain.MaintenanceCategory `json:"tenant"`
	Shared   []maintenanceDomain.MaintenanceCategory `json:"shared"`
}

// AccessPermissions defines access permissions for maintenance
type AccessPermissions struct {
	EmergencyAccess        bool `json:"emergency_access"`
	ScheduledAccess        bool `json:"scheduled_access"`
	AdvanceNoticeRequired  int  `json:"advance_notice_hours"`
	AccessTimeRestrictions *TimeRestrictions `json:"access_time_restrictions,omitempty"`
}

// TimeRestrictions defines time restrictions for property access
type TimeRestrictions struct {
	StartTime string   `json:"start_time"` // e.g., "08:00"
	EndTime   string   `json:"end_time"`   // e.g., "18:00"
	Weekdays  []string `json:"weekdays"`   // e.g., ["monday", "tuesday", ...]
}

// ContactInfo represents contact information for lease parties
type ContactInfo struct {
	TenantEmail    string `json:"tenant_email"`
	TenantPhone    string `json:"tenant_phone"`
	LandlordEmail  string `json:"landlord_email"`
	LandlordPhone  string `json:"landlord_phone"`
	EmergencyContact *EmergencyContact `json:"emergency_contact,omitempty"`
}

// EmergencyContact represents emergency contact information
type EmergencyContact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Relationship string `json:"relationship"`
}

// TenantProfile represents tenant profile information
type TenantProfile struct {
	ID           domain.ID `json:"id"`
	UserID       domain.ID `json:"user_id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PreferredContact string `json:"preferred_contact"`
	MaintenancePreferences TenantMaintenancePreferences `json:"maintenance_preferences"`
}

// TenantMaintenancePreferences represents tenant preferences for maintenance
type TenantMaintenancePreferences struct {
	PreferredContactMethod   string    `json:"preferred_contact_method"`
	PreferredTimeSlots      []string  `json:"preferred_time_slots"`
	SpecialInstructions     string    `json:"special_instructions"`
	HasPets                 bool      `json:"has_pets"`
	HasChildren             bool      `json:"has_children"`
	AccessibilityNeeds      []string  `json:"accessibility_needs"`
	NotificationPreferences NotificationPreferences `json:"notification_preferences"`
}

// NotificationPreferences represents notification preferences
type NotificationPreferences struct {
	Email     bool `json:"email"`
	SMS       bool `json:"sms"`
	Phone     bool `json:"phone"`
	InApp     bool `json:"in_app"`
	WhatsApp  bool `json:"whatsapp"`
}

// MaintenanceNotification represents a maintenance notification
type MaintenanceNotification struct {
	Type                NotificationType                     `json:"type"`
	MaintenanceRequestID *domain.ID                          `json:"maintenance_request_id,omitempty"`
	WorkOrderID         *domain.ID                          `json:"work_order_id,omitempty"`
	Title               string                              `json:"title"`
	Message             string                              `json:"message"`
	Priority            maintenanceDomain.MaintenancePriority `json:"priority"`
	ScheduledDate       *time.Time                          `json:"scheduled_date,omitempty"`
	EstimatedDuration   *time.Duration                      `json:"estimated_duration,omitempty"`
	ContactInfo         *ContactInfo                        `json:"contact_info,omitempty"`
	RequiresResponse    bool                                `json:"requires_response"`
	ResponseDeadline    *time.Time                          `json:"response_deadline,omitempty"`
}

// NotificationType represents different types of maintenance notifications
type NotificationType string

const (
	NotificationTypeRequestCreated    NotificationType = "request_created"
	NotificationTypeWorkOrderScheduled NotificationType = "work_order_scheduled"
	NotificationTypeContractorAssigned NotificationType = "contractor_assigned"
	NotificationTypeWorkStarted       NotificationType = "work_started"
	NotificationTypeWorkCompleted     NotificationType = "work_completed"
	NotificationTypeAccessRequired    NotificationType = "access_required"
	NotificationTypeEmergencyMaintenance NotificationType = "emergency_maintenance"
	NotificationTypeMaintenanceReminder NotificationType = "maintenance_reminder"
)

// LeaseMaintenanceEntry represents a maintenance entry in the lease history
type LeaseMaintenanceEntry struct {
	MaintenanceRequestID *domain.ID                          `json:"maintenance_request_id,omitempty"`
	WorkOrderID         *domain.ID                          `json:"work_order_id,omitempty"`
	Type                string                              `json:"type"`
	Category            maintenanceDomain.MaintenanceCategory `json:"category"`
	Description         string                              `json:"description"`
	Cost                *domain.Money                       `json:"cost,omitempty"`
	ResponsibleParty    ResponsibleParty                    `json:"responsible_party"`
	CompletedDate       *time.Time                          `json:"completed_date,omitempty"`
	ContractorInfo      *ContractorInfo                     `json:"contractor_info,omitempty"`
}

// ResponsibleParty represents who was responsible for the maintenance
type ResponsibleParty string

const (
	ResponsiblePartyLandlord ResponsibleParty = "landlord"
	ResponsiblePartyTenant   ResponsibleParty = "tenant"
	ResponsiblePartyShared   ResponsibleParty = "shared"
)

// ContractorInfo represents contractor information for maintenance history
type ContractorInfo struct {
	ID          domain.ID `json:"id"`
	CompanyName string    `json:"company_name"`
	ContactInfo string    `json:"contact_info"`
}

// TenantMaintenanceReport represents a maintenance report for tenant
type TenantMaintenanceReport struct {
	TenantUserID            domain.ID                        `json:"tenant_user_id"`
	TenantName              string                           `json:"tenant_name"`
	ActiveLeases            []*TenantLeaseMaintenanceInfo    `json:"active_leases"`
	MaintenanceHistory      []TenantMaintenanceHistoryEntry  `json:"maintenance_history"`
	MaintenanceStatistics   TenantMaintenanceStatistics      `json:"maintenance_statistics"`
	ResponsibilityBreakdown ResponsibilityBreakdown          `json:"responsibility_breakdown"`
	Recommendations         []TenantMaintenanceRecommendation `json:"recommendations"`
}

// TenantLeaseMaintenanceInfo represents maintenance info for a tenant's lease
type TenantLeaseMaintenanceInfo struct {
	LeaseID                 domain.ID    `json:"lease_id"`
	PropertyID              domain.ID    `json:"property_id"`
	PropertyTitle           string       `json:"property_title"`
	PendingRequestsCount    int          `json:"pending_requests_count"`
	MonthlyMaintenanceCost  domain.Money `json:"monthly_maintenance_cost"`
	LastMaintenanceDate     *time.Time   `json:"last_maintenance_date,omitempty"`
	MaintenanceScore        float64      `json:"maintenance_score"`
	TenantResponsibilities  []string     `json:"tenant_responsibilities"`
}

// TenantMaintenanceHistoryEntry represents a maintenance history entry for tenant
type TenantMaintenanceHistoryEntry struct {
	ID               domain.ID                             `json:"id"`
	PropertyTitle    string                                `json:"property_title"`
	Category         maintenanceDomain.MaintenanceCategory `json:"category"`
	Description      string                                `json:"description"`
	RequestDate      time.Time                             `json:"request_date"`
	CompletionDate   *time.Time                            `json:"completion_date,omitempty"`
	Cost             *domain.Money                         `json:"cost,omitempty"`
	ResponsibleParty ResponsibleParty                      `json:"responsible_party"`
	Status           string                                `json:"status"`
	SatisfactionRating *int                               `json:"satisfaction_rating,omitempty"`
}

// TenantMaintenanceStatistics represents maintenance statistics for tenant
type TenantMaintenanceStatistics struct {
	TotalRequests          int          `json:"total_requests"`
	CompletedRequests      int          `json:"completed_requests"`
	AverageResolutionDays  float64      `json:"average_resolution_days"`
	TotalMaintenanceCost   domain.Money `json:"total_maintenance_cost"`
	TenantPaidCost         domain.Money `json:"tenant_paid_cost"`
	LandlordPaidCost       domain.Money `json:"landlord_paid_cost"`
	AverageSatisfactionRating float64   `json:"average_satisfaction_rating"`
	MostCommonIssues       []CategoryStatistic `json:"most_common_issues"`
}

// CategoryStatistic represents statistics for a maintenance category
type CategoryStatistic struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
	AverageCost domain.Money `json:"average_cost"`
}

// ResponsibilityBreakdown represents breakdown of maintenance responsibilities
type ResponsibilityBreakdown struct {
	LandlordResponsible int          `json:"landlord_responsible"`
	TenantResponsible   int          `json:"tenant_responsible"`
	SharedResponsible   int          `json:"shared_responsible"`
	TotalCostByParty    map[string]domain.Money `json:"total_cost_by_party"`
}

// TenantMaintenanceRecommendation represents a maintenance recommendation for tenant
type TenantMaintenanceRecommendation struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	ActionRequired bool `json:"action_required"`
}

// NewRentalIntegrationService creates a new rental integration service
func NewRentalIntegrationService(
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	rentalServiceAdapter RentalServiceAdapter,
	propertyService PropertyServiceAdapter,
	eventPublisher domain.EventPublisher,
) *RentalIntegrationService {
	return &RentalIntegrationService{
		maintenanceRequestRepo: maintenanceRequestRepo,
		workOrderRepo:         workOrderRepo,
		rentalServiceAdapter:  rentalServiceAdapter,
		propertyService:       propertyService,
		eventPublisher:        eventPublisher,
	}
}

// CreateMaintenanceRequestFromTenant creates a maintenance request from a tenant
func (s *RentalIntegrationService) CreateMaintenanceRequestFromTenant(
	ctx context.Context,
	request *CreateMaintenanceRequestFromTenantRequest,
	tenantUserID, tenantID domain.ID,
) (*maintenanceDomain.MaintenanceRequest, error) {
	// Get active lease for the tenant and property
	lease, err := s.rentalServiceAdapter.GetActiveLeaseForProperty(ctx, request.PropertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active lease: %w", err)
	}

	if lease.TenantUserID != tenantUserID {
		return nil, fmt.Errorf("tenant does not have active lease for this property")
	}

	// Check maintenance responsibility
	responsible := s.determineMaintenanceResponsibility(request.Category, lease.LeaseTerms.MaintenanceResponsibility)
	
	// Get tenant profile for contact information
	tenantProfile, err := s.rentalServiceAdapter.GetTenantProfile(ctx, tenantUserID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant profile: %w", err)
	}

	// Create contact info
	contactInfo := maintenanceDomain.RequestorContactInfo{
		Name:  tenantProfile.FullName,
		Email: tenantProfile.Email,
		Phone: tenantProfile.Phone,
		PreferredContact: maintenanceDomain.ContactMethodEmail,
	}

	// Create maintenance request
	maintenanceRequest, err := maintenanceDomain.NewMaintenanceRequest(
		request.PropertyID,
		tenantUserID,
		maintenanceDomain.RequestorTypeTenant,
		contactInfo,
		request.Category,
		request.Priority,
		request.Title,
		request.Description,
		false, // Default to no approval required for tenant requests
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create maintenance request: %w", err)
	}

	// Set additional information
	maintenanceRequest.Location = request.Location
	maintenanceRequest.AccessInstructions = request.AccessInstructions
	// Note: LeaseID and ResponsibleParty are stored as part of the description or custom metadata

	// Set priority based on tenant preference and lease terms
	if request.IsUrgent && lease.LeaseTerms.EmergencyContactRequired {
		maintenanceRequest.Priority = maintenanceDomain.MaintenancePriorityHigh
	}

	// Save to repository
	if err := s.maintenanceRequestRepo.Create(ctx, maintenanceRequest); err != nil {
		return nil, fmt.Errorf("failed to save maintenance request: %w", err)
	}

	// Send notifications based on responsibility
	s.sendMaintenanceNotifications(ctx, maintenanceRequest, lease, responsible)

	// Update lease maintenance history
	s.updateLeaseMaintenanceHistory(ctx, lease.ID, maintenanceRequest)

	return maintenanceRequest, nil
}

// CreateMaintenanceRequestFromTenantRequest represents request from tenant
type CreateMaintenanceRequestFromTenantRequest struct {
	PropertyID         domain.ID                             `json:"property_id" binding:"required"`
	Title              string                                `json:"title" binding:"required"`
	Description        string                                `json:"description" binding:"required"`
	Category           maintenanceDomain.MaintenanceCategory `json:"category" binding:"required"`
	Priority           maintenanceDomain.MaintenancePriority `json:"priority"`
	Location           string                                `json:"location"`
	AccessInstructions string                                `json:"access_instructions"`
	ImageURLs          []string                              `json:"image_urls"`
	IsUrgent           bool                                  `json:"is_urgent"`
	PreferredSchedule  *PreferredSchedule                    `json:"preferred_schedule,omitempty"`
}

// PreferredSchedule represents tenant's preferred schedule for maintenance
type PreferredSchedule struct {
	PreferredDates    []time.Time `json:"preferred_dates"`
	AvoidDates        []time.Time `json:"avoid_dates"`
	PreferredTimeSlots []string   `json:"preferred_time_slots"`
	SpecialRequests   string      `json:"special_requests"`
}

// GetTenantMaintenanceReport generates a maintenance report for a tenant
func (s *RentalIntegrationService) GetTenantMaintenanceReport(
	ctx context.Context,
	tenantUserID, tenantID domain.ID,
) (*TenantMaintenanceReport, error) {
	// Get tenant's leases
	leases, err := s.rentalServiceAdapter.GetLeasesByTenant(ctx, tenantUserID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant leases: %w", err)
	}

	// Get tenant profile
	tenantProfile, err := s.rentalServiceAdapter.GetTenantProfile(ctx, tenantUserID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant profile: %w", err)
	}

	report := &TenantMaintenanceReport{
		TenantUserID: tenantUserID,
		TenantName:   tenantProfile.FullName,
		ActiveLeases: make([]*TenantLeaseMaintenanceInfo, 0),
		MaintenanceHistory: make([]TenantMaintenanceHistoryEntry, 0),
	}

	// Process each lease
	for _, lease := range leases {
		if lease.Status == LeaseStatusActive {
			leaseInfo := s.processTenantLeaseMaintenanceInfo(ctx, lease, tenantID)
			report.ActiveLeases = append(report.ActiveLeases, leaseInfo)
		}

		// Get maintenance history for this lease
		history := s.getTenantMaintenanceHistory(ctx, lease, tenantID)
		report.MaintenanceHistory = append(report.MaintenanceHistory, history...)
	}

	// Calculate statistics
	report.MaintenanceStatistics = s.calculateTenantMaintenanceStatistics(report.MaintenanceHistory)

	// Calculate responsibility breakdown
	report.ResponsibilityBreakdown = s.calculateResponsibilityBreakdown(report.MaintenanceHistory)

	// Generate recommendations
	report.Recommendations = s.generateTenantMaintenanceRecommendations(report)

	return report, nil
}

// NotifyMaintenanceUpdate notifies relevant parties about maintenance updates
func (s *RentalIntegrationService) NotifyMaintenanceUpdate(
	ctx context.Context,
	maintenanceRequest *maintenanceDomain.MaintenanceRequest,
	updateType NotificationType,
	additionalInfo map[string]interface{},
) error {
	// Note: In the updated domain model, lease information would need to be retrieved differently
	// For now, we'll skip the lease validation
	// TODO: Implement lease lookup based on property and requestor information
	
	// Temporary placeholder - this would need proper implementation
	var lease *LeaseInfo

	// Create notification
	notification := &MaintenanceNotification{
		Type:                updateType,
		MaintenanceRequestID: &maintenanceRequest.ID,
		Title:               s.getNotificationTitle(updateType, maintenanceRequest),
		Message:             s.getNotificationMessage(updateType, maintenanceRequest, additionalInfo),
		Priority:            maintenanceRequest.Priority,
		RequiresResponse:    s.requiresResponse(updateType),
	}

	// Set additional info based on type
	if updateType == NotificationTypeWorkOrderScheduled {
		if scheduledDate, ok := additionalInfo["scheduled_date"]; ok {
			if date, ok := scheduledDate.(time.Time); ok {
				notification.ScheduledDate = &date
			}
		}
		if duration, ok := additionalInfo["estimated_duration"]; ok {
			if d, ok := duration.(time.Duration); ok {
				notification.EstimatedDuration = &d
			}
		}
	}

	// Send notification to tenant
	if err := s.rentalServiceAdapter.NotifyTenantMaintenance(ctx, lease.ID, notification); err != nil {
		return fmt.Errorf("failed to notify tenant: %w", err)
	}

	// Send notification to landlord for certain types
	if s.shouldNotifyLandlord(updateType, maintenanceRequest) {
		if err := s.rentalServiceAdapter.NotifyLandlordMaintenance(ctx, lease.ID, notification); err != nil {
			return fmt.Errorf("failed to notify landlord: %w", err)
		}
	}

	return nil
}

// ValidateMaintenanceAccess validates if maintenance access is allowed
func (s *RentalIntegrationService) ValidateMaintenanceAccess(
	ctx context.Context,
	propertyID, tenantID domain.ID,
	requestedAccessTime time.Time,
	isEmergency bool,
) (*AccessValidationResult, error) {
	lease, err := s.rentalServiceAdapter.GetActiveLeaseForProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active lease: %w", err)
	}

	result := &AccessValidationResult{
		IsAllowed: false,
		Reason:    "",
		RequiredNoticeHours: lease.LeaseTerms.AccessPermissions.AdvanceNoticeRequired,
	}

	// Emergency access
	if isEmergency && lease.LeaseTerms.AccessPermissions.EmergencyAccess {
		result.IsAllowed = true
		result.Reason = "Emergency access granted"
		return result, nil
	}

	// Check scheduled access
	if lease.LeaseTerms.AccessPermissions.ScheduledAccess {
		// Check advance notice
		noticeGiven := requestedAccessTime.Sub(time.Now()).Hours()
		if noticeGiven >= float64(lease.LeaseTerms.AccessPermissions.AdvanceNoticeRequired) {
			// Check time restrictions
			if s.isWithinAccessHours(requestedAccessTime, lease.LeaseTerms.AccessPermissions.AccessTimeRestrictions) {
				result.IsAllowed = true
				result.Reason = "Scheduled access approved"
			} else {
				result.Reason = "Requested time is outside allowed access hours"
			}
		} else {
			result.Reason = fmt.Sprintf("Insufficient advance notice. Required: %d hours", 
				lease.LeaseTerms.AccessPermissions.AdvanceNoticeRequired)
		}
	} else {
		result.Reason = "Scheduled access not permitted by lease terms"
	}

	return result, nil
}

// AccessValidationResult represents the result of access validation
type AccessValidationResult struct {
	IsAllowed           bool   `json:"is_allowed"`
	Reason              string `json:"reason"`
	RequiredNoticeHours int    `json:"required_notice_hours"`
	AlternativeSlots    []time.Time `json:"alternative_slots,omitempty"`
}

// Helper methods

// determineMaintenanceResponsibility determines who is responsible for maintenance
func (s *RentalIntegrationService) determineMaintenanceResponsibility(
	category maintenanceDomain.MaintenanceCategory,
	responsibility MaintenanceResponsibility,
) ResponsibleParty {
	// Check landlord responsibilities
	for _, cat := range responsibility.Landlord {
		if cat == category {
			return ResponsiblePartyLandlord
		}
	}

	// Check tenant responsibilities
	for _, cat := range responsibility.Tenant {
		if cat == category {
			return ResponsiblePartyTenant
		}
	}

	// Check shared responsibilities
	for _, cat := range responsibility.Shared {
		if cat == category {
			return ResponsiblePartyShared
		}
	}

	// Default to landlord responsibility
	return ResponsiblePartyLandlord
}

// sendMaintenanceNotifications sends notifications to relevant parties
func (s *RentalIntegrationService) sendMaintenanceNotifications(
	ctx context.Context,
	request *maintenanceDomain.MaintenanceRequest,
	lease *LeaseInfo,
	responsible ResponsibleParty,
) {
	notification := &MaintenanceNotification{
		Type:                NotificationTypeRequestCreated,
		MaintenanceRequestID: &request.ID,
		Title:               "New Maintenance Request",
		Message:             fmt.Sprintf("A new maintenance request has been created: %s", request.Title),
		Priority:            request.Priority,
		RequiresResponse:    responsible == ResponsiblePartyLandlord,
	}

	// Always notify tenant
	s.rentalServiceAdapter.NotifyTenantMaintenance(ctx, lease.ID, notification)

	// Notify landlord if they are responsible
	if responsible == ResponsiblePartyLandlord || responsible == ResponsiblePartyShared {
		s.rentalServiceAdapter.NotifyLandlordMaintenance(ctx, lease.ID, notification)
	}
}

// updateLeaseMaintenanceHistory updates the maintenance history for a lease
func (s *RentalIntegrationService) updateLeaseMaintenanceHistory(
	ctx context.Context,
	leaseID domain.ID,
	request *maintenanceDomain.MaintenanceRequest,
) {
	entry := &LeaseMaintenanceEntry{
		MaintenanceRequestID: &request.ID,
		Type:                "request",
		Category:            request.Category,
		Description:         request.Description,
		ResponsibleParty:    ResponsiblePartyTenant, // Default to tenant for now
	}

	s.rentalServiceAdapter.UpdateLeaseMaintenanceHistory(ctx, leaseID, entry)
}

// processTenantLeaseMaintenanceInfo processes maintenance info for a tenant's lease
func (s *RentalIntegrationService) processTenantLeaseMaintenanceInfo(
	ctx context.Context,
	lease *LeaseInfo,
	tenantID domain.ID,
) *TenantLeaseMaintenanceInfo {
	// Get property info
	property, _ := s.propertyService.GetProperty(ctx, lease.PropertyID, tenantID)
	propertyTitle := "Unknown Property"
	if property != nil {
		propertyTitle = property.Title
	}

	// Get maintenance requests for this property
	requests, _ := s.maintenanceRequestRepo.FindByProperty(ctx, lease.PropertyID, tenantID)
	
	// Count pending requests
	pendingCount := 0
	for _, req := range requests {
		if req.Status == maintenanceDomain.MaintenanceRequestStatusSubmitted {
			pendingCount++
		}
	}

	// Get work orders for cost calculation
	workOrders, _ := s.workOrderRepo.FindByProperty(ctx, lease.PropertyID, tenantID)
	
	return &TenantLeaseMaintenanceInfo{
		LeaseID:              lease.ID,
		PropertyID:           lease.PropertyID,
		PropertyTitle:        propertyTitle,
		PendingRequestsCount: pendingCount,
		MonthlyMaintenanceCost: s.calculateMonthlyMaintenanceCost(workOrders),
		LastMaintenanceDate:  s.getLastMaintenanceDate(workOrders),
		MaintenanceScore:     85.0, // Simplified score
		TenantResponsibilities: s.getTenantResponsibilities(lease.LeaseTerms.MaintenanceResponsibility),
	}
}

// getTenantMaintenanceHistory gets maintenance history for a tenant
func (s *RentalIntegrationService) getTenantMaintenanceHistory(
	ctx context.Context,
	lease *LeaseInfo,
	tenantID domain.ID,
) []TenantMaintenanceHistoryEntry {
	history := make([]TenantMaintenanceHistoryEntry, 0)

	// Get property title
	property, _ := s.propertyService.GetProperty(ctx, lease.PropertyID, tenantID)
	propertyTitle := "Unknown Property"
	if property != nil {
		propertyTitle = property.Title
	}

	// Get maintenance requests
	requests, _ := s.maintenanceRequestRepo.FindByProperty(ctx, lease.PropertyID, tenantID)
	for _, req := range requests {
		entry := TenantMaintenanceHistoryEntry{
			ID:            req.ID,
			PropertyTitle: propertyTitle,
			Category:      req.Category,
			Description:   req.Description,
			RequestDate:   req.CreatedAt,
			ResponsibleParty: ResponsiblePartyTenant, // Default to tenant
			Status:        string(req.Status),
		}

		if req.CompletedAt != nil {
			entry.CompletionDate = req.CompletedAt
		}

		if req.SatisfactionRating != nil {
			entry.SatisfactionRating = req.SatisfactionRating
		}

		history = append(history, entry)
	}

	return history
}

// calculateTenantMaintenanceStatistics calculates maintenance statistics for tenant
func (s *RentalIntegrationService) calculateTenantMaintenanceStatistics(
	history []TenantMaintenanceHistoryEntry,
) TenantMaintenanceStatistics {
	stats := TenantMaintenanceStatistics{
		TotalRequests: len(history),
		TotalMaintenanceCost: domain.Money{Amount: 0, Currency: "XOF"},
		TenantPaidCost: domain.Money{Amount: 0, Currency: "XOF"},
		LandlordPaidCost: domain.Money{Amount: 0, Currency: "XOF"},
		MostCommonIssues: make([]CategoryStatistic, 0),
	}

	if len(history) == 0 {
		return stats
	}

	completedCount := 0
	totalResolutionDays := 0.0
	totalRating := 0.0
	ratingCount := 0
	categoryCount := make(map[string]int)

	for _, entry := range history {
		if entry.CompletionDate != nil {
			completedCount++
			resolutionDays := entry.CompletionDate.Sub(entry.RequestDate).Hours() / 24
			totalResolutionDays += resolutionDays
		}

		if entry.SatisfactionRating != nil {
			totalRating += float64(*entry.SatisfactionRating)
			ratingCount++
		}

		categoryCount[string(entry.Category)]++

		if entry.Cost != nil {
			stats.TotalMaintenanceCost.Amount += entry.Cost.Amount
			
			switch entry.ResponsibleParty {
			case ResponsiblePartyTenant:
				stats.TenantPaidCost.Amount += entry.Cost.Amount
			case ResponsiblePartyLandlord:
				stats.LandlordPaidCost.Amount += entry.Cost.Amount
			case ResponsiblePartyShared:
				stats.TenantPaidCost.Amount += entry.Cost.Amount / 2
				stats.LandlordPaidCost.Amount += entry.Cost.Amount / 2
			}
		}
	}

	stats.CompletedRequests = completedCount
	if completedCount > 0 {
		stats.AverageResolutionDays = totalResolutionDays / float64(completedCount)
	}
	if ratingCount > 0 {
		stats.AverageSatisfactionRating = totalRating / float64(ratingCount)
	}

	return stats
}

// calculateResponsibilityBreakdown calculates responsibility breakdown
func (s *RentalIntegrationService) calculateResponsibilityBreakdown(
	history []TenantMaintenanceHistoryEntry,
) ResponsibilityBreakdown {
	breakdown := ResponsibilityBreakdown{
		TotalCostByParty: make(map[string]domain.Money),
	}

	for _, entry := range history {
		switch entry.ResponsibleParty {
		case ResponsiblePartyLandlord:
			breakdown.LandlordResponsible++
		case ResponsiblePartyTenant:
			breakdown.TenantResponsible++
		case ResponsiblePartyShared:
			breakdown.SharedResponsible++
		}
	}

	return breakdown
}

// generateTenantMaintenanceRecommendations generates recommendations for tenant
func (s *RentalIntegrationService) generateTenantMaintenanceRecommendations(
	report *TenantMaintenanceReport,
) []TenantMaintenanceRecommendation {
	recommendations := make([]TenantMaintenanceRecommendation, 0)

	// Check if tenant has many pending requests
	totalPending := 0
	for _, lease := range report.ActiveLeases {
		totalPending += lease.PendingRequestsCount
	}

	if totalPending > 5 {
		recommendations = append(recommendations, TenantMaintenanceRecommendation{
			Type:        "attention_required",
			Title:       "Multiple Pending Requests",
			Description: "You have several maintenance requests pending. Follow up with your landlord if needed.",
			Priority:    "medium",
			ActionRequired: true,
		})
	}

	// Check for preventive maintenance
	if report.MaintenanceStatistics.TotalRequests > 10 {
		recommendations = append(recommendations, TenantMaintenanceRecommendation{
			Type:        "preventive",
			Title:       "Consider Preventive Maintenance",
			Description: "Regular maintenance checks could help prevent recurring issues.",
			Priority:    "low",
			ActionRequired: false,
		})
	}

	return recommendations
}

// Notification helper methods

func (s *RentalIntegrationService) getNotificationTitle(
	notificationType NotificationType,
	request *maintenanceDomain.MaintenanceRequest,
) string {
	switch notificationType {
	case NotificationTypeRequestCreated:
		return "New Maintenance Request Created"
	case NotificationTypeWorkOrderScheduled:
		return "Maintenance Work Scheduled"
	case NotificationTypeContractorAssigned:
		return "Contractor Assigned"
	case NotificationTypeWorkStarted:
		return "Maintenance Work Started"
	case NotificationTypeWorkCompleted:
		return "Maintenance Work Completed"
	case NotificationTypeAccessRequired:
		return "Property Access Required"
	case NotificationTypeEmergencyMaintenance:
		return "Emergency Maintenance Required"
	default:
		return "Maintenance Update"
	}
}

func (s *RentalIntegrationService) getNotificationMessage(
	notificationType NotificationType,
	request *maintenanceDomain.MaintenanceRequest,
	additionalInfo map[string]interface{},
) string {
	switch notificationType {
	case NotificationTypeRequestCreated:
		return fmt.Sprintf("Maintenance request '%s' has been created and is being processed.", request.Title)
	case NotificationTypeWorkOrderScheduled:
		return fmt.Sprintf("Work for '%s' has been scheduled. Please ensure property access is available.", request.Title)
	case NotificationTypeWorkCompleted:
		return fmt.Sprintf("Maintenance work for '%s' has been completed. Please inspect and provide feedback.", request.Title)
	default:
		return fmt.Sprintf("Update for maintenance request: %s", request.Title)
	}
}

func (s *RentalIntegrationService) requiresResponse(notificationType NotificationType) bool {
	return notificationType == NotificationTypeAccessRequired ||
		   notificationType == NotificationTypeWorkOrderScheduled ||
		   notificationType == NotificationTypeEmergencyMaintenance
}

func (s *RentalIntegrationService) shouldNotifyLandlord(
	notificationType NotificationType,
	request *maintenanceDomain.MaintenanceRequest,
) bool {
	// Notify landlord for certain types and high priority requests
	return notificationType == NotificationTypeRequestCreated ||
		   notificationType == NotificationTypeEmergencyMaintenance ||
		   request.Priority == maintenanceDomain.MaintenancePriorityEmergency ||
		   request.Priority == maintenanceDomain.MaintenancePriorityHigh
}

func (s *RentalIntegrationService) isWithinAccessHours(
	requestedTime time.Time,
	restrictions *TimeRestrictions,
) bool {
	if restrictions == nil {
		return true
	}

	// Check weekday restrictions
	weekday := requestedTime.Weekday().String()
	weekdayAllowed := false
	for _, allowedDay := range restrictions.Weekdays {
		if allowedDay == weekday {
			weekdayAllowed = true
			break
		}
	}

	if !weekdayAllowed {
		return false
	}

	// Check time restrictions
	requestedTimeStr := requestedTime.Format("15:04")
	return requestedTimeStr >= restrictions.StartTime && requestedTimeStr <= restrictions.EndTime
}

func (s *RentalIntegrationService) getTenantResponsibilities(
	responsibility MaintenanceResponsibility,
) []string {
	responsibilities := make([]string, len(responsibility.Tenant))
	for i, cat := range responsibility.Tenant {
		responsibilities[i] = string(cat)
	}
	return responsibilities
}

// calculateMonthlyMaintenanceCost and getLastMaintenanceDate can be shared utility methods
func (s *RentalIntegrationService) calculateMonthlyMaintenanceCost(workOrders []*maintenanceDomain.WorkOrder) domain.Money {
	// Implementation similar to PropertyIntegrationService
	if len(workOrders) == 0 {
		return domain.Money{Amount: 0, Currency: "XOF"}
	}

	totalCost := int64(0)
	currency := "XOF"
	validOrders := 0

	for _, wo := range workOrders {
		if wo.ActualCost != nil && wo.ActualCost.Amount > 0 {
			totalCost += wo.ActualCost.Amount
			currency = wo.ActualCost.Currency
			validOrders++
		} else if wo.EstimatedCost.Amount > 0 {
			totalCost += wo.EstimatedCost.Amount
			currency = wo.EstimatedCost.Currency
			validOrders++
		}
	}

	if validOrders == 0 {
		return domain.Money{Amount: 0, Currency: currency}
	}

	// Calculate monthly average
	monthsSpan := s.calculateMonthsSpan(workOrders)
	if monthsSpan == 0 {
		monthsSpan = 1
	}

	monthlyAverage := totalCost / int64(monthsSpan)
	return domain.Money{Amount: monthlyAverage, Currency: currency}
}

func (s *RentalIntegrationService) getLastMaintenanceDate(workOrders []*maintenanceDomain.WorkOrder) *time.Time {
	var latest *time.Time
	for _, wo := range workOrders {
		if wo.ActualEndDate != nil {
			if latest == nil || wo.ActualEndDate.After(*latest) {
				latest = wo.ActualEndDate
			}
		}
	}
	return latest
}

func (s *RentalIntegrationService) calculateMonthsSpan(workOrders []*maintenanceDomain.WorkOrder) int {
	if len(workOrders) == 0 {
		return 1
	}

	var earliest, latest time.Time
	for i, wo := range workOrders {
		if i == 0 {
			earliest = wo.CreatedAt
			latest = wo.CreatedAt
		} else {
			if wo.CreatedAt.Before(earliest) {
				earliest = wo.CreatedAt
			}
			if wo.CreatedAt.After(latest) {
				latest = wo.CreatedAt
			}
		}
	}

	months := int(latest.Sub(earliest).Hours() / (24 * 30))
	if months == 0 {
		return 1
	}
	return months
}