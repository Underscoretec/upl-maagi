package services

import (
	"time"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateAgreementRequest represents the request to create a management agreement
type CreateAgreementRequest struct {
	OwnerID                      sharedDomain.ID                  `json:"owner_id" validate:"required"`
	AgencyID                     sharedDomain.ID                  `json:"agency_id" validate:"required"`
	AgreementNumber              string                     `json:"agreement_number" validate:"required"`
	AgreementType                domain.AgreementType       `json:"agreement_type" validate:"required"`
	PropertyScope                domain.PropertyScope       `json:"property_scope" validate:"required"`
	PropertyIDs                  []sharedDomain.ID                `json:"property_ids,omitempty"`
	StartDate                    time.Time                  `json:"start_date" validate:"required"`
	EndDate                      *time.Time                 `json:"end_date,omitempty"`
	DurationMonths               *int                       `json:"duration_months,omitempty"`
	AutoRenewal                  bool                       `json:"auto_renewal"`
	RenewalNoticeDays            int                        `json:"renewal_notice_days"`
	ManagementFeeType            domain.ManagementFeeType   `json:"management_fee_type" validate:"required"`
	ManagementFeePercentage      *float64                   `json:"management_fee_percentage,omitempty"`
	ManagementFeeFixedAmount     *float64                   `json:"management_fee_fixed_amount,omitempty"`
	ManagementFeeCurrency        string                     `json:"management_fee_currency"`
	LettingCommissionPercentage  *float64                   `json:"letting_commission_percentage,omitempty"`
	RenewalCommissionPercentage  *float64                   `json:"renewal_commission_percentage,omitempty"`
	SaleCommissionPercentage     *float64                   `json:"sale_commission_percentage,omitempty"`
	ServicesIncluded             map[string]interface{}     `json:"services_included,omitempty"`
	ServiceExclusions            map[string]interface{}     `json:"service_exclusions,omitempty"`
	PaymentFrequency             domain.PaymentFrequency    `json:"payment_frequency"`
	PaymentDueDays               int                        `json:"payment_due_days"`
	LatePaymentFee               *float64                   `json:"late_payment_fee,omitempty"`
	TerminationNoticeDays        int                        `json:"termination_notice_days"`
	EarlyTerminationFee          *float64                   `json:"early_termination_fee,omitempty"`
	TerminationConditions        string                     `json:"termination_conditions,omitempty"`
	GoverningLaw                 string                     `json:"governing_law"`
	DisputeResolution            string                     `json:"dispute_resolution"`
	RegulatoryCompliance         map[string]interface{}     `json:"regulatory_compliance,omitempty"`
	TemplateID                   *sharedDomain.ID                 `json:"template_id,omitempty"`
	Notes                        string                     `json:"notes,omitempty"`
	SpecialTerms                 string                     `json:"special_terms,omitempty"`
	Metadata                     map[string]interface{}     `json:"metadata,omitempty"`
}

// UpdateAgreementRequest represents the request to update a management agreement
type UpdateAgreementRequest struct {
	PropertyIDs                  []sharedDomain.ID                `json:"property_ids,omitempty"`
	EndDate                      *time.Time                 `json:"end_date,omitempty"`
	DurationMonths               *int                       `json:"duration_months,omitempty"`
	AutoRenewal                  *bool                      `json:"auto_renewal,omitempty"`
	RenewalNoticeDays            *int                       `json:"renewal_notice_days,omitempty"`
	ManagementFeeType            *domain.ManagementFeeType  `json:"management_fee_type,omitempty"`
	ManagementFeePercentage      *float64                   `json:"management_fee_percentage,omitempty"`
	ManagementFeeFixedAmount     *float64                   `json:"management_fee_fixed_amount,omitempty"`
	ManagementFeeCurrency        *string                    `json:"management_fee_currency,omitempty"`
	LettingCommissionPercentage  *float64                   `json:"letting_commission_percentage,omitempty"`
	RenewalCommissionPercentage  *float64                   `json:"renewal_commission_percentage,omitempty"`
	SaleCommissionPercentage     *float64                   `json:"sale_commission_percentage,omitempty"`
	ServicesIncluded             map[string]interface{}     `json:"services_included,omitempty"`
	ServiceExclusions            map[string]interface{}     `json:"service_exclusions,omitempty"`
	PaymentFrequency             *domain.PaymentFrequency   `json:"payment_frequency,omitempty"`
	PaymentDueDays               *int                       `json:"payment_due_days,omitempty"`
	LatePaymentFee               *float64                   `json:"late_payment_fee,omitempty"`
	TerminationNoticeDays        *int                       `json:"termination_notice_days,omitempty"`
	EarlyTerminationFee          *float64                   `json:"early_termination_fee,omitempty"`
	TerminationConditions        *string                    `json:"termination_conditions,omitempty"`
	Notes                        *string                    `json:"notes,omitempty"`
	SpecialTerms                 *string                    `json:"special_terms,omitempty"`
	Metadata                     map[string]interface{}     `json:"metadata,omitempty"`
}

// SignAgreementRequest represents the request to sign an agreement
type SignAgreementRequest struct {
	SignatureURL string `json:"signature_url" validate:"required"`
}

// TerminateAgreementRequest represents the request to terminate an agreement
type TerminateAgreementRequest struct {
	Reason string `json:"reason" validate:"required"`
}

// CreateAmendmentRequest represents the request to create an agreement amendment
type CreateAmendmentRequest struct {
	AgreementID     sharedDomain.ID                `json:"agreement_id" validate:"required"`
	AmendmentType   string                   `json:"amendment_type" validate:"required"`
	Title           string                   `json:"title" validate:"required"`
	Description     string                   `json:"description" validate:"required"`
	Changes         map[string]interface{}   `json:"changes" validate:"required"`
	EffectiveDate   time.Time                `json:"effective_date" validate:"required"`
	NoticeGivenDate *time.Time               `json:"notice_given_date,omitempty"`
}

// CreateTemplateRequest represents the request to create an agreement template
type CreateTemplateRequest struct {
	Name            string                   `json:"name" validate:"required"`
	Description     string                   `json:"description,omitempty"`
	TemplateType    domain.AgreementType     `json:"template_type" validate:"required"`
	Version         string                   `json:"version"`
	TemplateContent string                   `json:"template_content" validate:"required"`
	Variables       map[string]interface{}   `json:"variables,omitempty"`
	DefaultTerms    map[string]interface{}   `json:"default_terms,omitempty"`
	IsDefault       bool                     `json:"is_default"`
	RequiredFields  []string                 `json:"required_fields,omitempty"`
}

// AgreementResponse represents the response for agreement operations
type AgreementResponse struct {
	ID                           sharedDomain.ID                  `json:"id"`
	TenantID                     sharedDomain.ID                  `json:"tenant_id"`
	OwnerID                      sharedDomain.ID                  `json:"owner_id"`
	AgencyID                     sharedDomain.ID                  `json:"agency_id"`
	AgreementNumber              string                     `json:"agreement_number"`
	AgreementType                domain.AgreementType       `json:"agreement_type"`
	PropertyScope                domain.PropertyScope       `json:"property_scope"`
	PropertyIDs                  []sharedDomain.ID                `json:"property_ids"`
	StartDate                    time.Time                  `json:"start_date"`
	EndDate                      *time.Time                 `json:"end_date,omitempty"`
	DurationMonths               *int                       `json:"duration_months,omitempty"`
	AutoRenewal                  bool                       `json:"auto_renewal"`
	RenewalNoticeDays            int                        `json:"renewal_notice_days"`
	ManagementFeeType            domain.ManagementFeeType   `json:"management_fee_type"`
	ManagementFeePercentage      *float64                   `json:"management_fee_percentage,omitempty"`
	ManagementFeeFixedAmount     *float64                   `json:"management_fee_fixed_amount,omitempty"`
	ManagementFeeCurrency        string                     `json:"management_fee_currency"`
	LettingCommissionPercentage  *float64                   `json:"letting_commission_percentage,omitempty"`
	RenewalCommissionPercentage  *float64                   `json:"renewal_commission_percentage,omitempty"`
	SaleCommissionPercentage     *float64                   `json:"sale_commission_percentage,omitempty"`
	ServicesIncluded             map[string]interface{}     `json:"services_included"`
	ServiceExclusions            map[string]interface{}     `json:"service_exclusions"`
	PaymentFrequency             domain.PaymentFrequency    `json:"payment_frequency"`
	PaymentDueDays               int                        `json:"payment_due_days"`
	LatePaymentFee               *float64                   `json:"late_payment_fee,omitempty"`
	TerminationNoticeDays        int                        `json:"termination_notice_days"`
	EarlyTerminationFee          *float64                   `json:"early_termination_fee,omitempty"`
	TerminationConditions        string                     `json:"termination_conditions,omitempty"`
	GoverningLaw                 string                     `json:"governing_law"`
	DisputeResolution            string                     `json:"dispute_resolution"`
	RegulatoryCompliance         map[string]interface{}     `json:"regulatory_compliance"`
	Status                       domain.AgreementStatus     `json:"status"`
	SignedByOwnerAt              *time.Time                 `json:"signed_by_owner_at,omitempty"`
	SignedByAgencyAt             *time.Time                 `json:"signed_by_agency_at,omitempty"`
	EffectiveDate                *time.Time                 `json:"effective_date,omitempty"`
	TemplateID                   *sharedDomain.ID                 `json:"template_id,omitempty"`
	DocumentURL                  string                     `json:"document_url,omitempty"`
	OwnerSignatureURL            string                     `json:"owner_signature_url,omitempty"`
	AgencySignatureURL           string                     `json:"agency_signature_url,omitempty"`
	WitnessSignatures            map[string]interface{}     `json:"witness_signatures"`
	ParentAgreementID            *sharedDomain.ID                 `json:"parent_agreement_id,omitempty"`
	SupersedesAgreementID        *sharedDomain.ID                 `json:"supersedes_agreement_id,omitempty"`
	Notes                        string                     `json:"notes,omitempty"`
	SpecialTerms                 string                     `json:"special_terms,omitempty"`
	Metadata                     map[string]interface{}     `json:"metadata"`
	Version                      int                        `json:"version"`
	CreatedAt                    time.Time                  `json:"created_at"`
	UpdatedAt                    time.Time                  `json:"updated_at"`
	CreatedBy                    sharedDomain.ID                  `json:"created_by"`
	UpdatedBy                    sharedDomain.ID                  `json:"updated_by"`
	
	// Calculated fields
	IsActive                     bool                       `json:"is_active"`
	IsExpired                    bool                       `json:"is_expired"`
	IsFullySigned                bool                       `json:"is_fully_signed"`
	DaysUntilExpiry              *int                       `json:"days_until_expiry,omitempty"`
	RequiresRenewal              bool                       `json:"requires_renewal"`
	
	// Related entities
	Owner                        *OwnerResponse             `json:"owner,omitempty"`
	Amendments                   []AmendmentResponse        `json:"amendments,omitempty"`
	Template                     *TemplateResponse          `json:"template,omitempty"`
	Metrics                      []MetricsResponse          `json:"metrics,omitempty"`
}

// AgreementsResponse represents the response for listing agreements
type AgreementsResponse struct {
	Agreements  []AgreementResponse `json:"agreements"`
	Total       int64               `json:"total"`
	Page        int                 `json:"page"`
	Limit       int                 `json:"limit"`
	TotalPages  int                 `json:"total_pages"`
	HasNext     bool                `json:"has_next"`
	HasPrevious bool                `json:"has_previous"`
}

// AmendmentResponse represents the response for agreement amendments
type AmendmentResponse struct {
	ID                    sharedDomain.ID                `json:"id"`
	AgreementID           sharedDomain.ID                `json:"agreement_id"`
	AmendmentNumber       int                      `json:"amendment_number"`
	AmendmentType         string                   `json:"amendment_type"`
	Title                 string                   `json:"title"`
	Description           string                   `json:"description"`
	Changes               map[string]interface{}   `json:"changes"`
	EffectiveDate         time.Time                `json:"effective_date"`
	NoticeGivenDate       *time.Time               `json:"notice_given_date,omitempty"`
	Status                string                   `json:"status"`
	ApprovedByOwner       bool                     `json:"approved_by_owner"`
	ApprovedByAgency      bool                     `json:"approved_by_agency"`
	OwnerSignatureURL     string                   `json:"owner_signature_url,omitempty"`
	AgencySignatureURL    string                   `json:"agency_signature_url,omitempty"`
	DocumentURL           string                   `json:"document_url,omitempty"`
	CreatedAt             time.Time                `json:"created_at"`
	UpdatedAt             time.Time                `json:"updated_at"`
	CreatedBy             sharedDomain.ID                `json:"created_by"`
}

// TemplateResponse represents the response for agreement templates
type TemplateResponse struct {
	ID              sharedDomain.ID                `json:"id"`
	TenantID        sharedDomain.ID                `json:"tenant_id"`
	Name            string                   `json:"name"`
	Description     string                   `json:"description,omitempty"`
	TemplateType    domain.AgreementType     `json:"template_type"`
	Version         string                   `json:"version"`
	TemplateContent string                   `json:"template_content"`
	Variables       map[string]interface{}   `json:"variables"`
	DefaultTerms    map[string]interface{}   `json:"default_terms"`
	IsActive        bool                     `json:"is_active"`
	IsDefault       bool                     `json:"is_default"`
	RequiredFields  []string                 `json:"required_fields"`
	LastLegalReview *time.Time               `json:"last_legal_review,omitempty"`
	ReviewedBy      string                   `json:"reviewed_by,omitempty"`
	ComplianceNotes string                   `json:"compliance_notes,omitempty"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
	CreatedBy       sharedDomain.ID                `json:"created_by"`
}

// MetricsResponse represents the response for agreement metrics
type MetricsResponse struct {
	ID                         sharedDomain.ID                `json:"id"`
	AgreementID                sharedDomain.ID                `json:"agreement_id"`
	PeriodStart                time.Time                `json:"period_start"`
	PeriodEnd                  time.Time                `json:"period_end"`
	MetricType                 string                   `json:"metric_type"`
	TotalRevenue               float64                  `json:"total_revenue"`
	ManagementFeesEarned       float64                  `json:"management_fees_earned"`
	CommissionEarned           float64                  `json:"commission_earned"`
	ExpensesIncurred           float64                  `json:"expenses_incurred"`
	NetIncome                  float64                  `json:"net_income"`
	PropertiesManaged          int                      `json:"properties_managed"`
	TenantsManaged             int                      `json:"tenants_managed"`
	MaintenanceRequests        int                      `json:"maintenance_requests"`
	VacancyDays                int                      `json:"vacancy_days"`
	OccupancyRate              float64                  `json:"occupancy_rate"`
	OwnerSatisfactionScore     *int                     `json:"owner_satisfaction_score,omitempty"`
	ResponseTimeHours          *float64                 `json:"response_time_hours,omitempty"`
	IssueResolutionTimeHours   *float64                 `json:"issue_resolution_time_hours,omitempty"`
	MetricsData                map[string]interface{}   `json:"metrics_data"`
	CalculatedAt               time.Time                `json:"calculated_at"`
	CalculatedBy               *sharedDomain.ID               `json:"calculated_by,omitempty"`
}

// Notification response types
type NotificationResponse struct {
	ID               sharedDomain.ID `json:"id"`
	AgreementID      sharedDomain.ID `json:"agreement_id"`
	NotificationType string    `json:"notification_type"`
	Title            string    `json:"title"`
	Message          string    `json:"message"`
	RecipientType    string    `json:"recipient_type"`
	ScheduledFor     time.Time `json:"scheduled_for"`
	SentAt           *time.Time `json:"sent_at,omitempty"`
	Status           string    `json:"status"`
	DaysBeforeEvent  int       `json:"days_before_event"`
	RelatedDate      *time.Time `json:"related_date,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// List request and filter types
type ListAgreementsRequest struct {
	AgreementType    string     `json:"agreement_type,omitempty"`
	Status           string     `json:"status,omitempty"`
	OwnerID          *sharedDomain.ID `json:"owner_id,omitempty"`
	PropertyID       *sharedDomain.ID `json:"property_id,omitempty"`
	StartDateFrom    *time.Time `json:"start_date_from,omitempty"`
	StartDateTo      *time.Time `json:"start_date_to,omitempty"`
	EndDateFrom      *time.Time `json:"end_date_from,omitempty"`
	EndDateTo        *time.Time `json:"end_date_to,omitempty"`
	SignedOnly       *bool      `json:"signed_only,omitempty"`
	ExpiringInDays   *int       `json:"expiring_in_days,omitempty"`
	Search           string     `json:"search,omitempty"`
	SortBy           string     `json:"sort_by,omitempty"`
	SortOrder        string     `json:"sort_order,omitempty"`
	Page             int        `json:"page"`
	Limit            int        `json:"limit"`
}

// Conversion functions
func (r *CreateAgreementRequest) ToDomain(tenantID, createdBy sharedDomain.ID) *domain.ManagementAgreement {
	agreement := domain.NewManagementAgreement(
		tenantID,
		r.OwnerID,
		r.AgencyID,
		createdBy,
		r.AgreementNumber,
		r.AgreementType,
		r.StartDate,
	)

	// Set additional fields
	agreement.PropertyScope = r.PropertyScope
	agreement.PropertyIDs = r.PropertyIDs
	agreement.EndDate = r.EndDate
	agreement.DurationMonths = r.DurationMonths
	agreement.AutoRenewal = r.AutoRenewal
	
	if r.RenewalNoticeDays > 0 {
		agreement.RenewalNoticeDays = r.RenewalNoticeDays
	}
	
	agreement.ManagementFeeType = r.ManagementFeeType
	agreement.ManagementFeePercentage = r.ManagementFeePercentage
	agreement.ManagementFeeFixedAmount = r.ManagementFeeFixedAmount
	
	if r.ManagementFeeCurrency != "" {
		agreement.ManagementFeeCurrency = r.ManagementFeeCurrency
	}
	
	agreement.LettingCommissionPercentage = r.LettingCommissionPercentage
	agreement.RenewalCommissionPercentage = r.RenewalCommissionPercentage
	agreement.SaleCommissionPercentage = r.SaleCommissionPercentage
	
	if r.ServicesIncluded != nil {
		agreement.ServicesIncluded = sharedDomain.JSONMap(r.ServicesIncluded)
	}
	if r.ServiceExclusions != nil {
		agreement.ServiceExclusions = sharedDomain.JSONMap(r.ServiceExclusions)
	}
	
	agreement.PaymentFrequency = r.PaymentFrequency
	if r.PaymentDueDays > 0 {
		agreement.PaymentDueDays = r.PaymentDueDays
	}
	
	agreement.LatePaymentFee = r.LatePaymentFee
	if r.TerminationNoticeDays > 0 {
		agreement.TerminationNoticeDays = r.TerminationNoticeDays
	}
	
	agreement.EarlyTerminationFee = r.EarlyTerminationFee
	agreement.TerminationConditions = r.TerminationConditions
	
	if r.GoverningLaw != "" {
		agreement.GoverningLaw = r.GoverningLaw
	}
	if r.DisputeResolution != "" {
		agreement.DisputeResolution = r.DisputeResolution
	}
	
	if r.RegulatoryCompliance != nil {
		agreement.RegulatoryCompliance = sharedDomain.JSONMap(r.RegulatoryCompliance)
	}
	
	agreement.TemplateID = r.TemplateID
	agreement.Notes = r.Notes
	agreement.SpecialTerms = r.SpecialTerms
	
	if r.Metadata != nil {
		agreement.Metadata = sharedDomain.JSONMap(r.Metadata)
	}
	
	return agreement
}

func AgreementToResponse(agreement *domain.ManagementAgreement) *AgreementResponse {
	response := &AgreementResponse{
		ID:                           agreement.ID,
		TenantID:                     agreement.TenantID,
		OwnerID:                      agreement.OwnerID,
		AgencyID:                     agreement.AgencyID,
		AgreementNumber:              agreement.AgreementNumber,
		AgreementType:                agreement.AgreementType,
		PropertyScope:                agreement.PropertyScope,
		PropertyIDs:                  agreement.PropertyIDs,
		StartDate:                    agreement.StartDate,
		EndDate:                      agreement.EndDate,
		DurationMonths:               agreement.DurationMonths,
		AutoRenewal:                  agreement.AutoRenewal,
		RenewalNoticeDays:            agreement.RenewalNoticeDays,
		ManagementFeeType:            agreement.ManagementFeeType,
		ManagementFeePercentage:      agreement.ManagementFeePercentage,
		ManagementFeeFixedAmount:     agreement.ManagementFeeFixedAmount,
		ManagementFeeCurrency:        agreement.ManagementFeeCurrency,
		LettingCommissionPercentage:  agreement.LettingCommissionPercentage,
		RenewalCommissionPercentage:  agreement.RenewalCommissionPercentage,
		SaleCommissionPercentage:     agreement.SaleCommissionPercentage,
		ServicesIncluded:             map[string]interface{}(agreement.ServicesIncluded),
		ServiceExclusions:            map[string]interface{}(agreement.ServiceExclusions),
		PaymentFrequency:             agreement.PaymentFrequency,
		PaymentDueDays:               agreement.PaymentDueDays,
		LatePaymentFee:               agreement.LatePaymentFee,
		TerminationNoticeDays:        agreement.TerminationNoticeDays,
		EarlyTerminationFee:          agreement.EarlyTerminationFee,
		TerminationConditions:        agreement.TerminationConditions,
		GoverningLaw:                 agreement.GoverningLaw,
		DisputeResolution:            agreement.DisputeResolution,
		RegulatoryCompliance:         map[string]interface{}(agreement.RegulatoryCompliance),
		Status:                       agreement.Status,
		SignedByOwnerAt:              agreement.SignedByOwnerAt,
		SignedByAgencyAt:             agreement.SignedByAgencyAt,
		EffectiveDate:                agreement.EffectiveDate,
		TemplateID:                   agreement.TemplateID,
		DocumentURL:                  agreement.DocumentURL,
		OwnerSignatureURL:            agreement.OwnerSignatureURL,
		AgencySignatureURL:           agreement.AgencySignatureURL,
		WitnessSignatures:            map[string]interface{}(agreement.WitnessSignatures),
		ParentAgreementID:            agreement.ParentAgreementID,
		SupersedesAgreementID:        agreement.SupersedesAgreementID,
		Notes:                        agreement.Notes,
		SpecialTerms:                 agreement.SpecialTerms,
		Metadata:                     map[string]interface{}(agreement.Metadata),
		Version:                      agreement.Version,
		CreatedAt:                    agreement.CreatedAt,
		UpdatedAt:                    agreement.UpdatedAt,
		CreatedBy:                    agreement.CreatedBy,
		UpdatedBy:                    agreement.UpdatedBy,
		
		// Calculated fields
		IsActive:        agreement.IsActive(),
		IsExpired:       agreement.IsExpired(),
		IsFullySigned:   agreement.IsFullySigned(),
		DaysUntilExpiry: agreement.GetDaysUntilExpiry(),
		RequiresRenewal: agreement.RequiresRenewal(),
	}
	
	// Add related entities if loaded
	if agreement.Owner != nil {
		response.Owner = OwnerToResponse(agreement.Owner)
	}
	
	return response
}