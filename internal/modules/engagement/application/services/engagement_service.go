package services

import (
	"context"
	"fmt"
	"log"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateEngagementRequest is the request DTO for creating an engagement.
type CreateEngagementRequest struct {
	PropertyID       sharedDomain.ID      `json:"property_id" binding:"required"`
	OwnerID          sharedDomain.ID      `json:"owner_id" binding:"-"`
	EngagementType   string               `json:"engagement_type" binding:"required"`
	StartDate        *time.Time           `json:"start_date,omitempty"`
	EndDate          *time.Time           `json:"end_date,omitempty"`
	CommissionRate   *float64             `json:"commission_rate,omitempty"`
	CommissionType   string               `json:"commission_type,omitempty"`   // "percent" (default) | "fixed"
	CommissionAmount *float64             `json:"commission_amount,omitempty"` // fixed per-period amount
	Metadata         sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes            string               `json:"notes,omitempty"`
}

// UpdateEngagementRequest is the request DTO for updating an engagement.
type UpdateEngagementRequest struct {
	StartDate        *time.Time           `json:"start_date,omitempty"`
	EndDate          *time.Time           `json:"end_date,omitempty"`
	CommissionRate   *float64             `json:"commission_rate,omitempty"`
	CommissionType   *string              `json:"commission_type,omitempty"` // "percent" | "fixed"
	CommissionAmount *float64             `json:"commission_amount,omitempty"`
	// CommissionEffectiveFrom dates a commission change: earlier periods keep the
	// previous rate. Empty = from today (or from the start, for a first rate).
	CommissionEffectiveFrom *time.Time           `json:"commission_effective_from,omitempty"`
	Metadata                sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes                   *string              `json:"notes,omitempty"`
}

// EngagementCommission is the engagement's commission as the engagement page sets
// it: Type "percent" (Rate, %) or "fixed" (Amount per period, major units).
type EngagementCommission struct {
	Type          string
	Rate          *float64
	Amount        *float64
	EffectiveFrom *time.Time
}

// EngagementCommissionSync writes the engagement's commission as the commission
// rule that payments and statements use, so the engagement page and the charged
// commission never diverge. Consumer-owned port; the adapter lives in bootstrap.
type EngagementCommissionSync interface {
	SetEngagementCommission(ctx context.Context, tenantID, engagementID sharedDomain.ID, c EngagementCommission) error
}

// EngagementResponse is the response DTO for a single engagement.
type EngagementResponse struct {
	ID                   sharedDomain.ID      `json:"id"`
	TenantID             sharedDomain.ID      `json:"tenant_id"`
	PropertyID           sharedDomain.ID      `json:"property_id"`
	OwnerID              sharedDomain.ID      `json:"owner_id"`
	EngagementType       string               `json:"engagement_type"`
	Status               string               `json:"status"`
	StartDate            *time.Time           `json:"start_date,omitempty"`
	EndDate              *time.Time           `json:"end_date,omitempty"`
	CommissionRate       *float64             `json:"commission_rate,omitempty"`
	CommissionType       string               `json:"commission_type,omitempty"`
	CommissionAmount     *float64             `json:"commission_amount,omitempty"`
	Metadata             sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes                string               `json:"notes,omitempty"`
	PropertyTitle        string               `json:"property_title,omitempty"`
	PropertyNeighborhood string               `json:"property_neighborhood,omitempty"`
	PropertyDistrict     string               `json:"property_district,omitempty"`
	PropertyCity         string               `json:"property_city,omitempty"`
	OwnerName            string               `json:"owner_name,omitempty"`
	CreatedAt            time.Time            `json:"created_at"`
	UpdatedAt            time.Time            `json:"updated_at"`
	CreatedBy            sharedDomain.ID      `json:"created_by"`
	UpdatedBy            sharedDomain.ID      `json:"updated_by"`
}

// EngagementListResponse is the response DTO for a list of engagements.
type EngagementListResponse struct {
	Engagements []EngagementResponse `json:"engagements"`
	Total       int64                `json:"total"`
	Offset      int                  `json:"offset"`
	Limit       int                  `json:"limit"`
}

// EngagementStatisticsResponse is the response DTO for engagement statistics.
type EngagementStatisticsResponse struct {
	Total           int64                       `json:"total"`
	ByStatus        map[string]int64            `json:"by_status"`
	ByType          map[string]int64            `json:"by_type"`
	ByTypeAndStatus map[string]map[string]int64 `json:"by_type_and_status"`
	ExpiringSoon    int64                       `json:"expiring_soon"`
	DraftsCount     int64                       `json:"drafts_count"`
}

// EngagementService provides application-level operations for engagements.
type EngagementService struct {
	repo           engagementDomain.EngagementRepository
	commissionSync EngagementCommissionSync
}

// NewEngagementService creates a new EngagementService.
// WithCommissionSync wires the commission-rule sync (nil-safe: without it the
// engagement's commission fields are stored but no rule is written).
func (s *EngagementService) WithCommissionSync(sync EngagementCommissionSync) *EngagementService {
	s.commissionSync = sync
	return s
}

func NewEngagementService(repo engagementDomain.EngagementRepository) *EngagementService {
	return &EngagementService{repo: repo}
}

// CreateEngagement creates a new engagement in draft status.
func (s *EngagementService) CreateEngagement(ctx context.Context, tenantID sharedDomain.ID, userID sharedDomain.ID, req CreateEngagementRequest) (*EngagementResponse, error) {
	engType, err := engagementDomain.ParseEngagementType(req.EngagementType)
	if err != nil {
		return nil, err
	}

	// Check for existing active engagement of same type on same property
	existing, err := s.repo.FindActiveByPropertyAndType(ctx, req.PropertyID, engType, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing engagements: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("an active %s engagement already exists for this property", engType)
	}

	// Auto-derive owner from property if not provided
	ownerID := req.OwnerID
	if ownerID.IsEmpty() {
		ownerID, err = s.repo.LookupPropertyOwner(ctx, req.PropertyID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to lookup property owner: %w", err)
		}
	}

	engagement, err := engagementDomain.NewEngagement(req.PropertyID, ownerID, engType, tenantID, userID)
	if err != nil {
		return nil, err
	}

	engagement.StartDate = req.StartDate
	engagement.EndDate = req.EndDate
	engagement.CommissionRate = req.CommissionRate
	engagement.CommissionType = req.CommissionType
	engagement.CommissionAmount = req.CommissionAmount
	engagement.Metadata = req.Metadata
	engagement.Notes = req.Notes

	if err := s.repo.Create(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to create engagement: %w", err)
	}

	// A commission given at creation becomes the engagement's rule. Best-effort:
	// failing the create here would leave the caller retrying into a duplicate
	// engagement; the rate can be set again from the engagement page.
	if s.commissionSync != nil && (req.CommissionRate != nil || req.CommissionAmount != nil) {
		if err := s.commissionSync.SetEngagementCommission(ctx, tenantID, engagement.ID, EngagementCommission{
			Type:   engagement.CommissionType,
			Rate:   engagement.CommissionRate,
			Amount: engagement.CommissionAmount,
		}); err != nil {
			log.Printf("[Engagement] Warning: commission rule for new engagement %s not written: %v", engagement.ID, err)
		}
	}

	return toResponse(engagement), nil
}

// ActivateEngagement transitions an engagement to active.
func (s *EngagementService) ActivateEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}

	// Check for another active engagement of same type before activating
	existing, err := s.repo.FindActiveByPropertyAndType(ctx, engagement.PropertyID, engagement.EngagementType, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing engagements: %w", err)
	}
	if existing != nil && existing.ID != engagement.ID {
		return nil, fmt.Errorf("an active %s engagement already exists for this property", engagement.EngagementType)
	}

	if err := engagement.Activate(userID); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// PauseEngagement transitions an engagement to paused.
func (s *EngagementService) PauseEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := engagement.Pause(userID); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// CloseEngagement transitions an engagement to closed.
func (s *EngagementService) CloseEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := engagement.Close(userID); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// GetEngagement returns a single engagement by ID.
func (s *EngagementService) GetEngagement(ctx context.Context, tenantID, engagementID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	return toResponse(engagement), nil
}

// GetByPropertyAndType returns an engagement by property and type.
func (s *EngagementService) GetByPropertyAndType(ctx context.Context, tenantID, propertyID sharedDomain.ID, engType string) (*EngagementResponse, error) {
	et, err := engagementDomain.ParseEngagementType(engType)
	if err != nil {
		return nil, err
	}
	engagement, err := s.repo.FindByPropertyAndType(ctx, propertyID, et, tenantID)
	if err != nil {
		return nil, err
	}
	if engagement == nil {
		return nil, fmt.Errorf("engagement not found")
	}
	return toResponse(engagement), nil
}

// GetStatistics returns aggregated engagement statistics.
func (s *EngagementService) GetStatistics(ctx context.Context, tenantID sharedDomain.ID) (*EngagementStatisticsResponse, error) {
	stats, err := s.repo.GetStatistics(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get engagement statistics: %w", err)
	}

	byStatus := make(map[string]int64, len(stats.ByStatus))
	for k, v := range stats.ByStatus {
		byStatus[k.String()] = v
	}

	byType := make(map[string]int64, len(stats.ByType))
	for k, v := range stats.ByType {
		byType[k.String()] = v
	}

	byTypeAndStatus := make(map[string]map[string]int64, len(stats.ByTypeAndStatus))
	for tk, sv := range stats.ByTypeAndStatus {
		inner := make(map[string]int64, len(sv))
		for sk, count := range sv {
			inner[sk.String()] = count
		}
		byTypeAndStatus[tk.String()] = inner
	}

	return &EngagementStatisticsResponse{
		Total:           stats.Total,
		ByStatus:        byStatus,
		ByType:          byType,
		ByTypeAndStatus: byTypeAndStatus,
		ExpiringSoon:    stats.ExpiringSoon,
		DraftsCount:     stats.DraftsCount,
	}, nil
}

// ListEngagements returns a paginated list of engagements.
func (s *EngagementService) ListEngagements(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) (*EngagementListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	engagements, total, err := s.repo.List(ctx, tenantID, filters, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list engagements: %w", err)
	}

	items := make([]EngagementResponse, len(engagements))
	for i, e := range engagements {
		items[i] = *toResponse(e)
	}

	return &EngagementListResponse{
		Engagements: items,
		Total:       total,
		Offset:      offset,
		Limit:       limit,
	}, nil
}

// ListByProperty returns all engagements for a given property.
func (s *EngagementService) ListByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]EngagementResponse, error) {
	engagements, err := s.repo.FindByPropertyID(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list engagements by property: %w", err)
	}

	items := make([]EngagementResponse, len(engagements))
	for i, e := range engagements {
		items[i] = *toResponse(e)
	}
	return items, nil
}

// ListByOwner returns all engagements for a given owner.
func (s *EngagementService) ListByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]EngagementResponse, error) {
	engagements, err := s.repo.FindByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list engagements by owner: %w", err)
	}

	items := make([]EngagementResponse, len(engagements))
	for i, e := range engagements {
		items[i] = *toResponse(e)
	}
	return items, nil
}

// UpdateEngagement updates mutable fields on an engagement.
func (s *EngagementService) UpdateEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID, req UpdateEngagementRequest) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}

	if req.StartDate != nil {
		engagement.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		engagement.EndDate = req.EndDate
	}
	if req.CommissionRate != nil {
		engagement.CommissionRate = req.CommissionRate
	}
	if req.CommissionType != nil {
		engagement.CommissionType = *req.CommissionType
	}
	if req.CommissionAmount != nil {
		engagement.CommissionAmount = req.CommissionAmount
	}
	if req.Metadata != nil {
		engagement.Metadata = req.Metadata
	}
	if req.Notes != nil {
		engagement.Notes = *req.Notes
	}

	// Write the rule first: if it fails, the engagement isn't changed either, so
	// the page never shows a rate that isn't charged.
	commissionChanged := req.CommissionRate != nil || req.CommissionType != nil || req.CommissionAmount != nil
	if commissionChanged && s.commissionSync != nil {
		if err := s.commissionSync.SetEngagementCommission(ctx, tenantID, engagementID, EngagementCommission{
			Type:          engagement.CommissionType,
			Rate:          engagement.CommissionRate,
			Amount:        engagement.CommissionAmount,
			EffectiveFrom: req.CommissionEffectiveFrom,
		}); err != nil {
			return nil, fmt.Errorf("failed to set engagement commission: %w", err)
		}
	}

	engagement.UpdatedBy = userID
	engagement.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

func toResponse(e *engagementDomain.Engagement) *EngagementResponse {
	return &EngagementResponse{
		ID:                   e.ID,
		TenantID:             e.TenantID,
		PropertyID:           e.PropertyID,
		OwnerID:              e.OwnerID,
		EngagementType:       e.EngagementType.String(),
		Status:               e.Status.String(),
		StartDate:            e.StartDate,
		EndDate:              e.EndDate,
		CommissionRate:       e.CommissionRate,
		CommissionType:       e.CommissionType,
		CommissionAmount:     e.CommissionAmount,
		Metadata:             e.Metadata,
		Notes:                e.Notes,
		PropertyTitle:        e.PropertyTitle,
		PropertyNeighborhood: e.PropertyNeighborhood,
		PropertyDistrict:     e.PropertyDistrict,
		PropertyCity:         e.PropertyCity,
		OwnerName:            e.OwnerName,
		CreatedAt:            e.CreatedAt,
		UpdatedAt:            e.UpdatedAt,
		CreatedBy:            e.CreatedBy,
		UpdatedBy:            e.UpdatedBy,
	}
}
