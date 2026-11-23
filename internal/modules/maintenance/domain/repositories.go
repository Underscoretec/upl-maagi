package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// MaintenanceRequestRepository defines the interface for maintenance request data operations
type MaintenanceRequestRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, request *MaintenanceRequest) error
	GetByID(ctx context.Context, id domain.ID) (*MaintenanceRequest, error)
	Update(ctx context.Context, request *MaintenanceRequest) error
	Delete(ctx context.Context, id domain.ID) error
	
	// Tenant-aware queries (CRITICAL for multi-tenancy)
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*MaintenanceRequest, error)
	
	// Find requests by various criteria
	FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByRequestor(ctx context.Context, requestorID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByStatus(ctx context.Context, status MaintenanceRequestStatus, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByCategory(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByPriority(ctx context.Context, priority MaintenancePriority, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByAssignee(ctx context.Context, assignedTo domain.ID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Special status queries
	FindPendingRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindEmergencyRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindOverdueRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindRequiringApproval(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Date-based queries
	FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindRequestedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Warranty-related queries
	FindWarrantyClaims(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByOriginalWorkOrder(ctx context.Context, workOrderID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Recurring request queries
	FindRecurringRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByParentRequest(ctx context.Context, parentRequestID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Satisfaction and feedback
	FindRequestsNeedingFeedback(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByRatingRange(ctx context.Context, minRating, maxRating int, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Pagination support
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*MaintenanceRequest, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	CountByStatus(ctx context.Context, status MaintenanceRequestStatus, tenantID domain.ID) (int64, error)
	CountByCategory(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) (int64, error)
	
	// Search and filtering
	Search(ctx context.Context, criteria MaintenanceRequestSearchCriteria) ([]*MaintenanceRequest, error)
	SearchCount(ctx context.Context, criteria MaintenanceRequestSearchCriteria) (int64, error)
}

// WorkOrderRepository defines the interface for work order data operations
type WorkOrderRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, workOrder *WorkOrder) error
	GetByID(ctx context.Context, id domain.ID) (*WorkOrder, error)
	Update(ctx context.Context, workOrder *WorkOrder) error
	Delete(ctx context.Context, id domain.ID) error
	
	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*WorkOrder, error)
	
	// Find by maintenance request
	GetByMaintenanceRequest(ctx context.Context, requestID, tenantID domain.ID) (*WorkOrder, error)
	
	// Find work orders by various criteria
	FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*WorkOrder, error)
	FindByContractor(ctx context.Context, contractorID, tenantID domain.ID) ([]*WorkOrder, error)
	FindByStatus(ctx context.Context, status WorkOrderStatus, tenantID domain.ID) ([]*WorkOrder, error)
	FindByType(ctx context.Context, workOrderType WorkOrderType, tenantID domain.ID) ([]*WorkOrder, error)
	FindByCategory(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) ([]*WorkOrder, error)
	FindByPriority(ctx context.Context, priority MaintenancePriority, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Status-specific queries
	FindPendingWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindAssignedWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindInProgressWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindOverdueWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindOnHoldWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Scheduling queries
	FindScheduledForDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*WorkOrder, error)
	FindByScheduledDate(ctx context.Context, date time.Time, tenantID domain.ID) ([]*WorkOrder, error)
	FindUnscheduledWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Date-based queries
	FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Recurring work order queries
	FindRecurringWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindByParentWorkOrder(ctx context.Context, parentWorkOrderID, tenantID domain.ID) ([]*WorkOrder, error)
	FindDueForRecurrence(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Quality and completion queries
	FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*WorkOrder, error)
	FindRequiringQualityReview(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindByQualityRating(ctx context.Context, minRating, maxRating int, tenantID domain.ID) ([]*WorkOrder, error)
	FindRequiringFollowUp(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Budget and cost queries
	FindRequiringBudgetApproval(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindBudgetApproved(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindByCostRange(ctx context.Context, minCost, maxCost int64, currency string, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Warranty queries
	FindWarrantyWork(ctx context.Context, tenantID domain.ID) ([]*WorkOrder, error)
	FindExpiringWarranties(ctx context.Context, withinDays int, tenantID domain.ID) ([]*WorkOrder, error)
	
	// Sequence generation
	GetNextSequenceNumber(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) (int, error)
	
	// Pagination support
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*WorkOrder, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	CountByStatus(ctx context.Context, status WorkOrderStatus, tenantID domain.ID) (int64, error)
	CountByContractor(ctx context.Context, contractorID, tenantID domain.ID) (int64, error)
	
	// Search and filtering
	Search(ctx context.Context, criteria WorkOrderSearchCriteria) ([]*WorkOrder, error)
}

// ContractorRepository defines the interface for contractor data operations
type ContractorRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, contractor *Contractor) error
	GetByID(ctx context.Context, id domain.ID) (*Contractor, error)
	Update(ctx context.Context, contractor *Contractor) error
	Delete(ctx context.Context, id domain.ID) error
	
	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*Contractor, error)
	
	// Find contractors by various criteria
	FindByStatus(ctx context.Context, status ContractorStatus, tenantID domain.ID) ([]*Contractor, error)
	FindBySpecialty(ctx context.Context, specialty MaintenanceCategory, tenantID domain.ID) ([]*Contractor, error)
	FindByServiceArea(ctx context.Context, serviceArea string, tenantID domain.ID) ([]*Contractor, error)
	FindByBusinessType(ctx context.Context, businessType BusinessType, tenantID domain.ID) ([]*Contractor, error)
	
	// Availability queries
	FindActive(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	FindAvailable(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	FindAvailableForEmergency(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	FindAvailableOnDate(ctx context.Context, date time.Time, tenantID domain.ID) ([]*Contractor, error)
	FindAvailableForCategory(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) ([]*Contractor, error)
	
	// Performance and rating queries
	FindByRatingRange(ctx context.Context, minRating, maxRating float64, tenantID domain.ID) ([]*Contractor, error)
	FindTopRated(ctx context.Context, limit int, tenantID domain.ID) ([]*Contractor, error)
	FindPreferredVendors(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	
	// Insurance and certification queries
	FindWithExpiringInsurance(ctx context.Context, withinDays int, tenantID domain.ID) ([]*Contractor, error)
	FindWithExpiredInsurance(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	FindWithExpiringCertifications(ctx context.Context, withinDays int, tenantID domain.ID) ([]*Contractor, error)
	FindWithExpiredCertifications(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	
	// Contact and lookup queries
	GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*Contractor, error)
	GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*Contractor, error)
	GetByLicenseNumber(ctx context.Context, licenseNumber string, tenantID domain.ID) (*Contractor, error)
	
	// Performance tracking
	FindContractorsNeedingPerformanceReview(ctx context.Context, tenantID domain.ID) ([]*Contractor, error)
	FindInactiveContractors(ctx context.Context, inactiveSinceDays int, tenantID domain.ID) ([]*Contractor, error)
	
	// Pagination support
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*Contractor, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	CountByStatus(ctx context.Context, status ContractorStatus, tenantID domain.ID) (int64, error)
	CountBySpecialty(ctx context.Context, specialty MaintenanceCategory, tenantID domain.ID) (int64, error)
	
	// Search and filtering
	Search(ctx context.Context, criteria ContractorSearchCriteria) ([]*Contractor, error)
}

// Search criteria structures

// MaintenanceRequestSearchCriteria defines search parameters for maintenance requests
type MaintenanceRequestSearchCriteria struct {
	TenantID        domain.ID                 `json:"tenant_id"`
	PropertyID      *domain.ID                `json:"property_id,omitempty"`
	UnitID          *domain.ID                `json:"unit_id,omitempty"`
	RequestorID     *domain.ID                `json:"requestor_id,omitempty"`
	RequestorType   *RequestorType            `json:"requestor_type,omitempty"`
	Status          *MaintenanceRequestStatus `json:"status,omitempty"`
	Statuses        []MaintenanceRequestStatus `json:"statuses,omitempty"` // Multiple statuses filter
	Category        *MaintenanceCategory      `json:"category,omitempty"`
	Priority        *MaintenancePriority      `json:"priority,omitempty"`
	AssignedTo      *domain.ID                `json:"assigned_to,omitempty"`
	
	// Date filters
	RequestedAfter  *time.Time `json:"requested_after,omitempty"`
	RequestedBefore *time.Time `json:"requested_before,omitempty"`
	CompletedAfter  *time.Time `json:"completed_after,omitempty"`
	CompletedBefore *time.Time `json:"completed_before,omitempty"`
	
	// Cost filters
	MinEstimatedCost *int64  `json:"min_estimated_cost,omitempty"`
	MaxEstimatedCost *int64  `json:"max_estimated_cost,omitempty"`
	MinActualCost    *int64  `json:"min_actual_cost,omitempty"`
	MaxActualCost    *int64  `json:"max_actual_cost,omitempty"`
	Currency         string  `json:"currency,omitempty"`
	
	// Special filters
	EmergencyOnly        bool  `json:"emergency_only"`
	OverdueOnly          bool  `json:"overdue_only"`
	RequiringApproval    bool  `json:"requiring_approval"`
	IsRecurring          *bool `json:"is_recurring,omitempty"`
	IsWarrantyClaim      *bool `json:"is_warranty_claim,omitempty"`
	NeedingFeedback      bool  `json:"needing_feedback"`
	
	// Rating filters
	MinSatisfactionRating *int `json:"min_satisfaction_rating,omitempty"`
	MaxSatisfactionRating *int `json:"max_satisfaction_rating,omitempty"`
	
	// Search text
	SearchText *string `json:"search_text,omitempty"`

	// Visibility scope (renter portal). When either slice is non-nil the result
	// is restricted to rows whose requestor_id is in ScopeRequestorIDs OR whose
	// unit_id is in ScopeUnitIDs (an empty non-nil scope matches nothing).
	ScopeRequestorIDs []domain.ID `json:"scope_requestor_ids,omitempty"`
	ScopeUnitIDs      []domain.ID `json:"scope_unit_ids,omitempty"`
	
	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	
	// Sorting
	SortBy    string `json:"sort_by"`    // "requested_at", "priority", "status", "completion_date"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// WorkOrderSearchCriteria defines search parameters for work orders
type WorkOrderSearchCriteria struct {
	TenantID              domain.ID           `json:"tenant_id"`
	MaintenanceRequestID  *domain.ID          `json:"maintenance_request_id,omitempty"`
	PropertyID            *domain.ID          `json:"property_id,omitempty"`
	ContractorID          *domain.ID          `json:"contractor_id,omitempty"`
	Status                *WorkOrderStatus    `json:"status,omitempty"`
	Type                  *WorkOrderType      `json:"type,omitempty"`
	Category              *MaintenanceCategory `json:"category,omitempty"`
	Priority              *MaintenancePriority `json:"priority,omitempty"`
	
	// Scheduling filters
	ScheduledStartAfter   *time.Time `json:"scheduled_start_after,omitempty"`
	ScheduledStartBefore  *time.Time `json:"scheduled_start_before,omitempty"`
	ScheduledEndAfter     *time.Time `json:"scheduled_end_after,omitempty"`
	ScheduledEndBefore    *time.Time `json:"scheduled_end_before,omitempty"`
	
	// Completion filters
	CompletedAfter        *time.Time `json:"completed_after,omitempty"`
	CompletedBefore       *time.Time `json:"completed_before,omitempty"`
	
	// Cost filters
	MinEstimatedCost      *int64  `json:"min_estimated_cost,omitempty"`
	MaxEstimatedCost      *int64  `json:"max_estimated_cost,omitempty"`
	MinActualCost         *int64  `json:"min_actual_cost,omitempty"`
	MaxActualCost         *int64  `json:"max_actual_cost,omitempty"`
	Currency              string  `json:"currency,omitempty"`
	
	// Special filters
	OverdueOnly           bool  `json:"overdue_only"`
	UnscheduledOnly       bool  `json:"unscheduled_only"`
	RequiringApproval     bool  `json:"requiring_approval"`
	BudgetApproved        *bool `json:"budget_approved,omitempty"`
	IsRecurring           *bool `json:"is_recurring,omitempty"`
	RequiringFollowUp     bool  `json:"requiring_follow_up"`
	RequiringQualityReview bool `json:"requiring_quality_review"`
	
	// Quality filters
	MinQualityRating      *int `json:"min_quality_rating,omitempty"`
	MaxQualityRating      *int `json:"max_quality_rating,omitempty"`
	
	// Warranty filters
	WithWarranty          *bool `json:"with_warranty,omitempty"`
	WarrantyExpiring      *int  `json:"warranty_expiring_days,omitempty"`
	
	// Search text
	SearchText            *string `json:"search_text,omitempty"`
	
	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	
	// Sorting
	SortBy    string `json:"sort_by"`    // "created_at", "scheduled_start_date", "priority", "status"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// ContractorSearchCriteria defines search parameters for contractors
type ContractorSearchCriteria struct {
	TenantID        domain.ID           `json:"tenant_id"`
	Status          *ContractorStatus   `json:"status,omitempty"`
	BusinessType    *BusinessType       `json:"business_type,omitempty"`
	Specialties     []MaintenanceCategory `json:"specialties,omitempty"`
	ServiceArea     *string             `json:"service_area,omitempty"`
	
	// Availability filters
	AvailableOnly        bool       `json:"available_only"`
	EmergencyAvailable   *bool      `json:"emergency_available,omitempty"`
	AvailableOnDate      *time.Time `json:"available_on_date,omitempty"`
	MaxCurrentWorkload   *int       `json:"max_current_workload,omitempty"`
	
	// Performance filters
	MinRating            *float64 `json:"min_rating,omitempty"`
	MaxRating            *float64 `json:"max_rating,omitempty"`
	MinTotalReviews      *int     `json:"min_total_reviews,omitempty"`
	PreferredVendorsOnly bool     `json:"preferred_vendors_only"`
	
	// Insurance and certification filters
	RequireInsurance           bool `json:"require_insurance"`
	RequireLiabilityInsurance  bool `json:"require_liability_insurance"`
	RequireWorkersComp         bool `json:"require_workers_comp"`
	InsuranceExpiringDays      *int `json:"insurance_expiring_days,omitempty"`
	CertificationExpiringDays  *int `json:"certification_expiring_days,omitempty"`
	
	// Financial filters
	MinHourlyRate        *int64  `json:"min_hourly_rate,omitempty"`
	MaxHourlyRate        *int64  `json:"max_hourly_rate,omitempty"`
	Currency             string  `json:"currency,omitempty"`
	AcceptsCreditCards   *bool   `json:"accepts_credit_cards,omitempty"`
	PaymentMethod        *PreferredPaymentMethod `json:"payment_method,omitempty"`
	
	// Contact filters
	Email                *string `json:"email,omitempty"`
	Phone                *string `json:"phone,omitempty"`
	
	// Performance tracking
	LastJobAfter         *time.Time `json:"last_job_after,omitempty"`
	LastJobBefore        *time.Time `json:"last_job_before,omitempty"`
	MinJobsCompleted     *int       `json:"min_jobs_completed,omitempty"`
	MinOnTimeCompletion  *float64   `json:"min_on_time_completion,omitempty"`
	MaxResponseTime      *float64   `json:"max_response_time,omitempty"`
	
	// Search text (searches across company name, contact name, email)
	SearchText           *string `json:"search_text,omitempty"`
	
	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	
	// Sorting
	SortBy    string `json:"sort_by"`    // "company_name", "rating", "total_jobs_completed", "created_at"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// Statistical and reporting interfaces

// MaintenanceRequestStatistics provides maintenance request statistics
type MaintenanceRequestStatistics struct {
	TotalRequests           int64                                    `json:"total_requests"`
	PendingRequests         int64                                    `json:"pending_requests"`
	CompletedRequests       int64                                    `json:"completed_requests"`
	OverdueRequests         int64                                    `json:"overdue_requests"`
	EmergencyRequests       int64                                    `json:"emergency_requests"`
	RequestsByStatus        map[MaintenanceRequestStatus]int64       `json:"requests_by_status"`
	RequestsByCategory      map[MaintenanceCategory]int64            `json:"requests_by_category"`
	RequestsByPriority      map[MaintenancePriority]int64            `json:"requests_by_priority"`
	AverageResolutionTime   float64                                  `json:"average_resolution_time_hours"`
	AverageResponseTime     float64                                  `json:"average_response_time_hours"`
	AverageSatisfactionRating float64                                `json:"average_satisfaction_rating"`
	TotalCost               domain.Money                             `json:"total_cost"`
	AverageCost             domain.Money                             `json:"average_cost"`
}

// WorkOrderStatistics provides work order statistics
type WorkOrderStatistics struct {
	TotalWorkOrders         int64                           `json:"total_work_orders"`
	PendingWorkOrders       int64                           `json:"pending_work_orders"`
	InProgressWorkOrders    int64                           `json:"in_progress_work_orders"`
	CompletedWorkOrders     int64                           `json:"completed_work_orders"`
	OverdueWorkOrders       int64                           `json:"overdue_work_orders"`
	OnHoldWorkOrders        int64                           `json:"on_hold_work_orders"`
	WorkOrdersByStatus      map[WorkOrderStatus]int64       `json:"work_orders_by_status"`
	WorkOrdersByType        map[WorkOrderType]int64         `json:"work_orders_by_type"`
	WorkOrdersByCategory    map[MaintenanceCategory]int64   `json:"work_orders_by_category"`
	AverageCompletionTime   float64                         `json:"average_completion_time_hours"`
	OnTimeCompletionRate    float64                         `json:"on_time_completion_rate"`
	AverageQualityRating    float64                         `json:"average_quality_rating"`
	TotalCost               domain.Money                    `json:"total_cost"`
	AverageCost             domain.Money                    `json:"average_cost"`
	BudgetVariance          float64                         `json:"budget_variance_percentage"`
}

// ContractorStatistics provides contractor statistics
type ContractorStatistics struct {
	TotalContractors        int64                           `json:"total_contractors"`
	ActiveContractors       int64                           `json:"active_contractors"`
	AvailableContractors    int64                           `json:"available_contractors"`
	ContractorsByStatus     map[ContractorStatus]int64      `json:"contractors_by_status"`
	ContractorsBySpecialty  map[MaintenanceCategory]int64   `json:"contractors_by_specialty"`
	AverageRating           float64                         `json:"average_rating"`
	AverageResponseTime     float64                         `json:"average_response_time_hours"`
	PreferredVendorCount    int64                           `json:"preferred_vendor_count"`
	ContractorsWithInsurance int64                          `json:"contractors_with_insurance"`
	ExpiringInsuranceCount  int64                           `json:"expiring_insurance_count"`
	ExpiringCertifications  int64                           `json:"expiring_certifications_count"`
}

// MaintenanceStatisticsRepository provides aggregate statistics
type MaintenanceStatisticsRepository interface {
	GetRequestStatistics(ctx context.Context, tenantID domain.ID, dateRange *DateRange) (*MaintenanceRequestStatistics, error)
	GetWorkOrderStatistics(ctx context.Context, tenantID domain.ID, dateRange *DateRange) (*WorkOrderStatistics, error)
	GetContractorStatistics(ctx context.Context, tenantID domain.ID) (*ContractorStatistics, error)
	
	// Trend analysis
	GetRequestsTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
	GetCompletionTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
	GetCostTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
	GetSatisfactionTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
	
	// Category analysis
	GetCategoryPerformance(ctx context.Context, tenantID domain.ID, dateRange *DateRange) ([]CategoryPerformance, error)
	GetContractorPerformance(ctx context.Context, tenantID domain.ID, dateRange *DateRange) ([]ContractorPerformance, error)
	
	// Predictive analytics
	GetMaintenanceForecast(ctx context.Context, tenantID domain.ID, forecastDays int) (*MaintenanceForecast, error)
}

// Helper types for statistics
type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type TrendDataPoint struct {
	Date   time.Time `json:"date"`
	Value  float64   `json:"value"`
	Count  int64     `json:"count"`
	Label  string    `json:"label"`
}

type CategoryPerformance struct {
	Category                MaintenanceCategory `json:"category"`
	TotalRequests           int64               `json:"total_requests"`
	CompletedRequests       int64               `json:"completed_requests"`
	AverageResolutionTime   float64             `json:"average_resolution_time_hours"`
	AverageCost             domain.Money        `json:"average_cost"`
	AverageSatisfactionRating float64           `json:"average_satisfaction_rating"`
	CompletionRate          float64             `json:"completion_rate"`
}

type ContractorPerformance struct {
	ContractorID            domain.ID    `json:"contractor_id"`
	ContractorName          string       `json:"contractor_name"`
	TotalWorkOrders         int64        `json:"total_work_orders"`
	CompletedWorkOrders     int64        `json:"completed_work_orders"`
	AverageCompletionTime   float64      `json:"average_completion_time_hours"`
	OnTimeCompletionRate    float64      `json:"on_time_completion_rate"`
	AverageQualityRating    float64      `json:"average_quality_rating"`
	TotalCost               domain.Money `json:"total_cost"`
	AverageCost             domain.Money `json:"average_cost"`
	ResponseTime            float64      `json:"average_response_time_hours"`
}

type MaintenanceForecast struct {
	PredictedRequests       int64        `json:"predicted_requests"`
	PredictedEmergencies    int64        `json:"predicted_emergencies"`
	PredictedCost           domain.Money `json:"predicted_cost"`
	HighRiskCategories      []MaintenanceCategory `json:"high_risk_categories"`
	RecommendedPreventive   []PreventiveRecommendation `json:"recommended_preventive"`
	SeasonalTrends          []SeasonalTrend `json:"seasonal_trends"`
}

type PreventiveRecommendation struct {
	Category        MaintenanceCategory `json:"category"`
	PropertyID      domain.ID           `json:"property_id"`
	RecommendedDate time.Time           `json:"recommended_date"`
	Reason          string              `json:"reason"`
	EstimatedCost   domain.Money        `json:"estimated_cost"`
	Priority        MaintenancePriority `json:"priority"`
}

type SeasonalTrend struct {
	Month           int                 `json:"month"`
	Category        MaintenanceCategory `json:"category"`
	AverageRequests float64             `json:"average_requests"`
	Trend           string              `json:"trend"` // "increasing", "decreasing", "stable"
}