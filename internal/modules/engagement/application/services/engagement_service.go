package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// CreateEngagementRequest is the request DTO for creating an engagement.
type CreateEngagementRequest struct {
	PropertyID       sharedDomain.ID `json:"property_id" binding:"required"`
	OwnerID          sharedDomain.ID `json:"owner_id" binding:"-"`
	EngagementType   string          `json:"engagement_type" binding:"required"`
	StartDate        *time.Time      `json:"start_date,omitempty"`
	EndDate          *time.Time      `json:"end_date,omitempty"`
	CommissionRate   *float64        `json:"commission_rate,omitempty"`
	CommissionType   string          `json:"commission_type,omitempty"`   // "percent" (default) | "fixed" | "tiered"
	CommissionAmount *float64        `json:"commission_amount,omitempty"` // fixed per-period amount
	// CommissionTiers and CommissionTierMode set a tiered commission.
	CommissionTiers    []engagementDomain.CommissionBand `json:"commission_tiers,omitempty"`
	CommissionTierMode string                            `json:"commission_tier_mode,omitempty"`
	Metadata           sharedDomain.JSONMap              `json:"metadata,omitempty"`
	Notes              string                            `json:"notes,omitempty"`
}

// UpdateEngagementRequest is the request DTO for updating an engagement.
type UpdateEngagementRequest struct {
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	// ClearEndDate makes the engagement open-ended (the request sent
	// "end_date": null). Set by the handler.
	ClearEndDate       bool                              `json:"-"`
	CommissionRate     *float64                          `json:"commission_rate,omitempty"`
	CommissionType     *string                           `json:"commission_type,omitempty"` // "percent" | "fixed" | "tiered"
	CommissionAmount   *float64                          `json:"commission_amount,omitempty"`
	CommissionTiers    []engagementDomain.CommissionBand `json:"commission_tiers,omitempty"`
	CommissionTierMode *string                           `json:"commission_tier_mode,omitempty"`
	// CommissionEffectiveFrom dates a commission change: earlier periods keep the
	// previous rate. Empty = from today (or from the start, for a first rate).
	CommissionEffectiveFrom *time.Time           `json:"commission_effective_from,omitempty"`
	Metadata                sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes                   *string              `json:"notes,omitempty"`
}

// EngagementCommission is the engagement's commission as the engagement page sets
// it: Type "percent" (Rate, %), "fixed" (Amount per period, major units) or
// "tiered" (Tiers in major units, TierMode).
type EngagementCommission struct {
	Type          string
	Rate          *float64
	Amount        *float64
	Tiers         []engagementDomain.CommissionBand
	TierMode      string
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
	ID                   sharedDomain.ID                   `json:"id"`
	Reference            string                            `json:"reference"`
	TenantID             sharedDomain.ID                   `json:"tenant_id"`
	PropertyID           sharedDomain.ID                   `json:"property_id"`
	OwnerID              sharedDomain.ID                   `json:"owner_id"`
	EngagementType       string                            `json:"engagement_type"`
	Status               string                            `json:"status"`
	StartDate            *time.Time                        `json:"start_date,omitempty"`
	EndDate              *time.Time                        `json:"end_date,omitempty"`
	CommissionRate       *float64                          `json:"commission_rate,omitempty"`
	CommissionType       string                            `json:"commission_type,omitempty"`
	CommissionAmount     *float64                          `json:"commission_amount,omitempty"`
	CommissionTiers      []engagementDomain.CommissionBand `json:"commission_tiers,omitempty"`
	CommissionTierMode   string                            `json:"commission_tier_mode,omitempty"`
	Metadata             sharedDomain.JSONMap              `json:"metadata,omitempty"`
	Notes                string                            `json:"notes,omitempty"`
	PropertyTitle        string                            `json:"property_title,omitempty"`
	PropertyNeighborhood string                            `json:"property_neighborhood,omitempty"`
	PropertyDistrict     string                            `json:"property_district,omitempty"`
	PropertyCity         string                            `json:"property_city,omitempty"`
	OwnerName            string                            `json:"owner_name,omitempty"`
	OwnerSalutation      string                            `json:"owner_salutation,omitempty"`
	CreatedAt            time.Time                         `json:"created_at"`
	UpdatedAt            time.Time                         `json:"updated_at"`
	CreatedBy            sharedDomain.ID                   `json:"created_by"`
	UpdatedBy            sharedDomain.ID                   `json:"updated_by"`
}

// EngagementListResponse is the response DTO for a list of engagements.
type EngagementListResponse struct {
	Engagements []EngagementResponse `json:"engagements"`
	Total       int64                `json:"total"`
	Offset      int                  `json:"offset"`
	Limit       int                  `json:"limit"`
}

// PropertyEngagementsResponse is a property with all its engagements.
type PropertyEngagementsResponse struct {
	PropertyID           sharedDomain.ID      `json:"property_id"`
	PropertyTitle        string               `json:"property_title"`
	PropertyNeighborhood string               `json:"property_neighborhood,omitempty"`
	PropertyDistrict     string               `json:"property_district,omitempty"`
	PropertyCity         string               `json:"property_city,omitempty"`
	OwnerID              sharedDomain.ID      `json:"owner_id"`
	OwnerName            string               `json:"owner_name,omitempty"`
	OwnerSalutation      string               `json:"owner_salutation,omitempty"`
	LeaseOverrides       int                  `json:"lease_overrides"`
	Engagements          []EngagementResponse `json:"engagements"`
}

// PropertyEngagementsListResponse is one page of the by-property view.
type PropertyEngagementsListResponse struct {
	Items []PropertyEngagementsResponse `json:"items"`
	// Total is the number of matching properties; MatchingEngagements the
	// engagements within them that match the filters.
	Total               int64 `json:"total"`
	MatchingEngagements int64 `json:"matching_engagements"`
	Page                int   `json:"page"`
	PageSize            int   `json:"page_size"`
}

// PropertyEngagementLister reads the by-property view. Implemented by the
// engagement repository.
type PropertyEngagementLister interface {
	ListByProperty(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.PropertyEngagements, engagementDomain.PropertyListTotals, error)
}

// EngagementStatisticsResponse is the response DTO for engagement statistics.
type EngagementStatisticsResponse struct {
	Total           int64                       `json:"total"`
	ByStatus        map[string]int64            `json:"by_status"`
	ByType          map[string]int64            `json:"by_type"`
	ByTypeAndStatus map[string]map[string]int64 `json:"by_type_and_status"`
	ExpiringSoon    int64                       `json:"expiring_soon"`
	// PropertiesWithoutActiveRental counts properties with engagements but no
	// active rental engagement.
	PropertiesWithoutActiveRental int64 `json:"properties_without_active_rental"`
	DraftsCount                   int64 `json:"drafts_count"`
}

// EngagementService provides application-level operations for engagements.
type EngagementService struct {
	repo           engagementDomain.EngagementRepository
	commissionSync EngagementCommissionSync
	scheduled      ScheduledEngagementReader // nil: no scheduling checks, no daily handover
	tx             persistence.TxManager     // nil: handover steps run without a shared transaction (tests)
	leases         EngagementLeaseTransfer   // nil: leases stay on the engagement they were signed under
	byProperty     PropertyEngagementLister  // nil: the by-property view is unavailable
	taxFees        TaxFeeReader              // nil: no yearly tax fee is charged
	taxFeePoster   TaxFeePoster
	ownerAccounts  OwnerLedgerAccountOpener // nil: the owner's ledger account is not opened here
	outbox         outbox.Writer            // nil: the engagement's events are not published (tests)
	now            func() time.Time
}

// WithOutbox wires the outbox the engagement's domain events (engagement.created,
// .activated, .paused, .closed…) are written to, in the same transaction as the
// engagement, so the sales and financial handlers receive them. Returns the receiver.
func (s *EngagementService) WithOutbox(w outbox.Writer) *EngagementService {
	s.outbox = w
	return s
}

// create inserts an engagement and writes its events in one transaction.
func (s *EngagementService) create(ctx context.Context, e *engagementDomain.Engagement) error {
	return s.persist(ctx, e, func(ctx context.Context) error { return s.repo.Create(ctx, e) })
}

// update saves an engagement and writes its events in one transaction.
func (s *EngagementService) update(ctx context.Context, e *engagementDomain.Engagement) error {
	return s.persist(ctx, e, func(ctx context.Context) error { return s.repo.Update(ctx, e) })
}

// updateInTx saves an engagement and writes its events on the transaction the
// caller already holds (the handover).
func (s *EngagementService) updateInTx(ctx context.Context, e *engagementDomain.Engagement) error {
	return s.writeWithEvents(ctx, e, func(ctx context.Context) error { return s.repo.Update(ctx, e) })
}

func (s *EngagementService) persist(ctx context.Context, e *engagementDomain.Engagement, write func(context.Context) error) error {
	run := func(ctx context.Context) error { return s.writeWithEvents(ctx, e, write) }
	if s.tx != nil {
		return s.tx.WithinTenantTx(ctx, e.TenantID.String(), run)
	}
	return run(ctx)
}

func (s *EngagementService) writeWithEvents(ctx context.Context, e *engagementDomain.Engagement, write func(context.Context) error) error {
	if err := write(ctx); err != nil {
		return err
	}
	if s.outbox == nil {
		return nil
	}
	for _, ev := range e.GetEvents() {
		if err := s.outbox.SaveEventCtx(ctx, ev); err != nil {
			return fmt.Errorf("failed to save engagement event %s: %w", ev.GetEventType(), err)
		}
	}
	e.ClearEvents()
	return nil
}

// OwnerLedgerAccountOpener makes sure an owner has an open ledger account (the
// account that holds what the agency owes them). Called when one of the owner's
// engagements activates: without it a renter's payment skips the owner and agency
// ledger legs. Best effort: a failure does not undo the activation (the financial
// module logs it, and its startup pass opens missing accounts).
type OwnerLedgerAccountOpener interface {
	// EnsureOwnerAccount opens the owner's account when they have none; commissionRate
	// is the activated engagement's percentage rate (nil: the account default).
	EnsureOwnerAccount(ctx context.Context, tenantID, ownerID, by sharedDomain.ID, commissionRate *float64)
}

type skipOwnerAccountKey struct{}

// WithoutOwnerAccountOpening marks ctx so an activation does not open the owner's
// ledger account: for a caller that opens it itself with more detail (the hierarchy
// import sets the owner's name, contact details, commission rate and status).
func WithoutOwnerAccountOpening(ctx context.Context) context.Context {
	return context.WithValue(ctx, skipOwnerAccountKey{}, true)
}

// WithOwnerAccounts wires the owner ledger account opener. Returns the receiver.
func (s *EngagementService) WithOwnerAccounts(o OwnerLedgerAccountOpener) *EngagementService {
	s.ownerAccounts = o
	return s
}

// ScheduledEngagementReader reads scheduled engagements: the one waiting on a
// property, and those whose start date has come (across agencies).
type ScheduledEngagementReader interface {
	FindScheduledByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error)
	FindDueScheduled(ctx context.Context, asOf time.Time, limit int) ([]engagementDomain.DueEngagement, error)
}

// EngagementLeaseTransfer moves a property's current leases (draft, pending,
// active) from the engagement being replaced to the new one, so the new
// engagement's commission applies to them. Ended leases stay where they were.
// Consumer-owned port; the adapter lives in bootstrap.
type EngagementLeaseTransfer interface {
	TransferCurrentLeases(ctx context.Context, tenantID, fromEngagementID, toEngagementID sharedDomain.ID) (int, error)
}

// TaxFeeReader lists fixed-fee tax engagements whose yearly fee is due and not
// yet charged, across agencies.
type TaxFeeReader interface {
	FindDueTaxFees(ctx context.Context, asOf time.Time, limit int) ([]engagementDomain.DueEngagement, error)
}

// TaxFeeCharge is one yearly tax management fee to charge the owner.
type TaxFeeCharge struct {
	EngagementID sharedDomain.ID
	Reference    string
	OwnerID      sharedDomain.ID
	PropertyID   sharedDomain.ID
	Fee          engagementDomain.TaxFee
}

// TaxFeePoster charges the fee to the owner's balance as agency revenue
// (financial agency_fee transaction), once per engagement and year.
// Consumer-owned port; the adapter lives in bootstrap.
type TaxFeePoster interface {
	PostTaxFee(ctx context.Context, tenantID sharedDomain.ID, charge TaxFeeCharge) error
}

// WithPropertyListing wires the by-property view.
func (s *EngagementService) WithPropertyListing(l PropertyEngagementLister) *EngagementService {
	s.byProperty = l
	return s
}

// ListPropertiesWithEngagements returns one page of properties with an
// engagement matching filters, each with all its engagements (page is 1-based;
// page size at most 100).
func (s *EngagementService) ListPropertiesWithEngagements(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, page, pageSize int) (*PropertyEngagementsListResponse, error) {
	if s.byProperty == nil {
		return nil, fmt.Errorf("the by-property view is not wired")
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}
	groups, totals, err := s.byProperty.ListByProperty(ctx, tenantID, filters, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list engagements by property: %w", err)
	}
	items := make([]PropertyEngagementsResponse, 0, len(groups))
	for _, g := range groups {
		engs := make([]EngagementResponse, 0, len(g.Engagements))
		for _, e := range g.Engagements {
			engs = append(engs, *toResponse(e))
		}
		items = append(items, PropertyEngagementsResponse{
			PropertyID: g.PropertyID, PropertyTitle: g.PropertyTitle, PropertyNeighborhood: g.PropertyNeighborhood,
			PropertyDistrict: g.PropertyDistrict, PropertyCity: g.PropertyCity,
			OwnerID: g.OwnerID, OwnerName: g.OwnerName, OwnerSalutation: g.OwnerSalutation, LeaseOverrides: g.LeaseOverrides, Engagements: engs,
		})
	}
	return &PropertyEngagementsListResponse{Items: items, Total: totals.Properties, MatchingEngagements: totals.Engagements, Page: page, PageSize: pageSize}, nil
}

// WithTaxFees wires the yearly tax management fee.
func (s *EngagementService) WithTaxFees(reader TaxFeeReader, poster TaxFeePoster) *EngagementService {
	s.taxFees, s.taxFeePoster = reader, poster
	return s
}

// ChargeDueTaxFees charges the yearly fee of every fixed-fee tax engagement due
// one for asOf's year and not yet charged: from 1 January, or from the start
// date for an engagement starting during the year, prorated to the part of the
// year it covers. One failing doesn't stop the others. Returns how many fees
// were charged.
func (s *EngagementService) ChargeDueTaxFees(ctx context.Context, asOf time.Time, limit int) (int, error) {
	if s.taxFees == nil || s.taxFeePoster == nil {
		return 0, nil
	}
	due, err := s.taxFees.FindDueTaxFees(ctx, asOf, limit)
	if err != nil {
		return 0, fmt.Errorf("failed to list due tax fees: %w", err)
	}
	var charged int
	var errs []error
	for _, d := range due {
		e, err := s.repo.FindByID(ctx, d.ID, d.TenantID)
		if err != nil {
			errs = append(errs, fmt.Errorf("engagement %s: %w", d.ID, err))
			continue
		}
		fee, ok := e.TaxFeeFor(asOf.UTC().Year())
		if !ok {
			continue
		}
		if err := s.taxFeePoster.PostTaxFee(ctx, d.TenantID, TaxFeeCharge{
			EngagementID: e.ID, Reference: e.Reference, OwnerID: e.OwnerID, PropertyID: e.PropertyID, Fee: fee,
		}); err != nil {
			errs = append(errs, fmt.Errorf("engagement %s: %w", d.ID, err))
			continue
		}
		charged++
	}
	return charged, errors.Join(errs...)
}

// WithHandover wires scheduled activation and the handover between engagements.
func (s *EngagementService) WithHandover(scheduled ScheduledEngagementReader, tx persistence.TxManager, leases EngagementLeaseTransfer) *EngagementService {
	s.scheduled, s.tx, s.leases = scheduled, tx, leases
	return s
}

// NewEngagementService creates a new EngagementService.
// WithCommissionSync wires the commission-rule sync (nil-safe: without it the
// engagement's commission fields are stored but no rule is written).
func (s *EngagementService) WithCommissionSync(sync EngagementCommissionSync) *EngagementService {
	s.commissionSync = sync
	return s
}

func NewEngagementService(repo engagementDomain.EngagementRepository) *EngagementService {
	return &EngagementService{repo: repo, now: time.Now}
}

// CreateEngagement creates a new engagement in draft status.
func (s *EngagementService) CreateEngagement(ctx context.Context, tenantID sharedDomain.ID, userID sharedDomain.ID, req CreateEngagementRequest) (*EngagementResponse, error) {
	engType, err := engagementDomain.ParseEngagementType(req.EngagementType)
	if err != nil {
		return nil, err
	}

	// A draft may be prepared while another engagement of the service is active:
	// it replaces that one when it is activated or reaches its scheduled start.

	// Auto-derive owner from property if not provided
	ownerID := req.OwnerID
	if ownerID.IsEmpty() {
		ownerID, err = s.repo.LookupPropertyOwner(ctx, req.PropertyID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to lookup property owner: %w", err)
		}
	}

	if err := engagementDomain.ValidateCommission(req.CommissionType, req.CommissionRate, req.CommissionAmount, req.CommissionTiers, req.CommissionTierMode); err != nil {
		return nil, err
	}
	if err := validateDateRange(req.StartDate, req.EndDate); err != nil {
		return nil, err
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
	engagement.CommissionTiers = req.CommissionTiers
	engagement.CommissionTierMode = req.CommissionTierMode
	engagement.Metadata = req.Metadata
	engagement.Notes = req.Notes

	// The engagement, its events and its commission rule are written together:
	// if the rule can't be saved the create fails and nothing is kept (one
	// transaction when a TxManager is wired).
	create := func(ctx context.Context) error {
		if err := s.writeWithEvents(ctx, engagement, func(ctx context.Context) error { return s.repo.Create(ctx, engagement) }); err != nil {
			return fmt.Errorf("failed to create engagement: %w", err)
		}
		if s.commissionSync != nil && (req.CommissionRate != nil || req.CommissionAmount != nil || len(req.CommissionTiers) > 0) {
			if err := s.commissionSync.SetEngagementCommission(ctx, tenantID, engagement.ID, commissionOf(engagement, nil)); err != nil {
				return fmt.Errorf("failed to set engagement commission: %w", err)
			}
		}
		return nil
	}
	if s.tx != nil {
		err = s.tx.WithinTenantTx(ctx, tenantID.String(), create)
	} else {
		err = create(ctx)
	}
	if err != nil {
		return nil, err
	}

	return toResponse(engagement), nil
}

// ActivateEngagement starts an engagement. One whose start date is still to come
// is scheduled instead, and the daily handover activates it on that date. If
// another engagement of the service is active on the property, activation is
// refused (ENGAGEMENT_ALREADY_ACTIVE); ActivateEngagementReplacingActive hands
// over from it instead.
func (s *EngagementService) ActivateEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	return s.activate(ctx, tenantID, engagementID, userID, false)
}

// ActivateEngagementReplacingActive activates the engagement and, if another of
// the service is active on the property, ends that one the day before this one
// starts and moves the property's current leases over.
func (s *EngagementService) ActivateEngagementReplacingActive(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	return s.activate(ctx, tenantID, engagementID, userID, true)
}

func (s *EngagementService) activate(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID, replaceActive bool) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	today := s.now()

	if engagement.StartsAfter(today) {
		if s.scheduled != nil {
			waiting, err := s.scheduled.FindScheduledByPropertyAndType(ctx, engagement.PropertyID, engagement.EngagementType, tenantID)
			if err != nil {
				return nil, fmt.Errorf("failed to check scheduled engagements: %w", err)
			}
			if waiting != nil && waiting.ID != engagement.ID {
				return nil, sharedDomain.NewDomainError("ENGAGEMENT_ALREADY_SCHEDULED",
					fmt.Sprintf("another %s engagement is already scheduled for this property", engagement.EngagementType))
			}
		}
		if err := engagement.Schedule(userID); err != nil {
			return nil, err
		}
		if err := s.update(ctx, engagement); err != nil {
			return nil, fmt.Errorf("failed to update engagement: %w", err)
		}
		return toResponse(engagement), nil
	}

	existing, err := s.repo.FindActiveByPropertyAndType(ctx, engagement.PropertyID, engagement.EngagementType, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing engagements: %w", err)
	}
	if existing != nil && existing.ID == engagement.ID {
		existing = nil
	}
	if existing != nil && !replaceActive {
		return nil, sharedDomain.NewDomainError("ENGAGEMENT_ALREADY_ACTIVE", fmt.Sprintf("an active %s engagement already exists for this property", engagement.EngagementType))
	}
	if err := s.handover(ctx, tenantID, engagement, existing, userID, today); err != nil {
		return nil, err
	}
	return toResponse(engagement), nil
}

// handover activates incoming and, when outgoing is set, closes it first: its
// end date becomes the day before incoming starts (or before day), and for a
// rental engagement the property's current leases move to incoming. One
// transaction when a TxManager is wired.
func (s *EngagementService) handover(ctx context.Context, tenantID sharedDomain.ID, incoming, outgoing *engagementDomain.Engagement, userID sharedDomain.ID, day time.Time) error {
	run := func(ctx context.Context) error {
		if outgoing != nil {
			start := day
			if incoming.StartDate != nil {
				start = *incoming.StartDate
			}
			y, m, d := start.UTC().Date()
			end := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
			// Never before the replaced engagement's own start.
			if outgoing.StartDate != nil && end.Before(utcDay(*outgoing.StartDate)) {
				end = utcDay(*outgoing.StartDate)
			}
			if outgoing.EndDate == nil || outgoing.EndDate.After(end) {
				outgoing.EndDate = &end
			}
			if err := outgoing.Close(userID); err != nil {
				return err
			}
			if err := s.updateInTx(ctx, outgoing); err != nil {
				return fmt.Errorf("failed to close the replaced engagement: %w", err)
			}
			if s.leases != nil && incoming.EngagementType == engagementDomain.EngagementTypeRental {
				if _, err := s.leases.TransferCurrentLeases(ctx, tenantID, outgoing.ID, incoming.ID); err != nil {
					return fmt.Errorf("failed to move leases to the new engagement: %w", err)
				}
			}
		}
		if err := incoming.Activate(userID); err != nil {
			return err
		}
		if err := s.updateInTx(ctx, incoming); err != nil {
			return fmt.Errorf("failed to update engagement: %w", err)
		}
		return nil
	}
	var err error
	if s.tx != nil {
		err = s.tx.WithinTenantTx(ctx, tenantID.String(), run)
	} else {
		err = run(ctx)
	}
	if skip, _ := ctx.Value(skipOwnerAccountKey{}).(bool); err == nil && s.ownerAccounts != nil && !skip {
		// After the commit: the owner's ledger account opens in its own transaction.
		var rate *float64
		if incoming.CommissionRate != nil && (incoming.CommissionType == "" || incoming.CommissionType == "percent") {
			rate = incoming.CommissionRate
		}
		s.ownerAccounts.EnsureOwnerAccount(ctx, tenantID, incoming.OwnerID, userID, rate)
	}
	return err
}

// UnscheduleEngagement cancels a scheduled start: the engagement goes back to draft.
func (s *EngagementService) UnscheduleEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := engagement.Unschedule(userID); err != nil {
		return nil, err
	}
	if err := s.update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// RunDueHandovers activates the scheduled engagements whose start date is on or
// before asOf, each replacing the engagement of the service active on its
// property. Each handover is its own transaction; one failing doesn't stop the
// others. Returns how many were activated.
func (s *EngagementService) RunDueHandovers(ctx context.Context, asOf time.Time, limit int) (int, error) {
	if s.scheduled == nil {
		return 0, nil
	}
	due, err := s.scheduled.FindDueScheduled(ctx, asOf, limit)
	if err != nil {
		return 0, fmt.Errorf("failed to list due engagements: %w", err)
	}
	var done int
	var errs []error
	for _, d := range due {
		incoming, err := s.repo.FindByID(ctx, d.ID, d.TenantID)
		if err != nil {
			errs = append(errs, fmt.Errorf("engagement %s: %w", d.ID, err))
			continue
		}
		if incoming.Status != engagementDomain.EngagementStatusScheduled {
			continue
		}
		outgoing, err := s.repo.FindActiveByPropertyAndType(ctx, incoming.PropertyID, incoming.EngagementType, d.TenantID)
		if err != nil {
			errs = append(errs, fmt.Errorf("engagement %s: %w", d.ID, err))
			continue
		}
		if err := s.handover(ctx, d.TenantID, incoming, outgoing, sharedDomain.MustParseID(sharedDomain.SystemUserID), asOf); err != nil {
			errs = append(errs, fmt.Errorf("engagement %s: %w", d.ID, err))
			continue
		}
		done++
	}
	return done, errors.Join(errs...)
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
	if err := s.update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// CloseEngagementOn closes an engagement and sets its end date: endDate, or
// today when nil (see Engagement.CloseOn).
func (s *EngagementService) CloseEngagementOn(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID, endDate *time.Time) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := engagement.CloseOn(userID, endDate, s.now()); err != nil {
		return nil, err
	}
	if err := s.update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

// CloseEngagement transitions an engagement to closed, leaving its end date
// untouched (used by the legacy import for terminated properties).
func (s *EngagementService) CloseEngagement(ctx context.Context, tenantID, engagementID, userID sharedDomain.ID) (*EngagementResponse, error) {
	engagement, err := s.repo.FindByID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := engagement.Close(userID); err != nil {
		return nil, err
	}
	if err := s.update(ctx, engagement); err != nil {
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
		return nil, sharedDomain.NewNotFoundError("Engagement", "")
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
		Total:                         stats.Total,
		ByStatus:                      byStatus,
		ByType:                        byType,
		ByTypeAndStatus:               byTypeAndStatus,
		ExpiringSoon:                  stats.ExpiringSoon,
		PropertiesWithoutActiveRental: stats.PropertiesWithoutActiveRental,
		DraftsCount:                   stats.DraftsCount,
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
		// A live engagement keeps its start: moving it into the future would leave
		// an active engagement that has not started.
		live := engagement.Status == engagementDomain.EngagementStatusActive || engagement.Status == engagementDomain.EngagementStatusPaused
		if live && (engagement.StartDate == nil || !sameDay(*engagement.StartDate, *req.StartDate)) {
			return nil, sharedDomain.NewDomainError("ENGAGEMENT_START_DATE_LOCKED",
				fmt.Sprintf("the start date of an %s engagement cannot be changed", engagement.Status))
		}
		engagement.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		engagement.EndDate = req.EndDate
	}
	if req.ClearEndDate {
		engagement.EndDate = nil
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
	if req.CommissionTiers != nil {
		engagement.CommissionTiers = req.CommissionTiers
	}
	if req.CommissionTierMode != nil {
		engagement.CommissionTierMode = *req.CommissionTierMode
	}
	if err := engagementDomain.ValidateCommission(engagement.CommissionType, engagement.CommissionRate,
		engagement.CommissionAmount, engagement.CommissionTiers, engagement.CommissionTierMode); err != nil {
		return nil, err
	}
	if err := validateDateRange(engagement.StartDate, engagement.EndDate); err != nil {
		return nil, err
	}
	if req.Metadata != nil {
		engagement.Metadata = req.Metadata
	}
	if req.Notes != nil {
		engagement.Notes = *req.Notes
	}

	// Write the rule first: if it fails, the engagement isn't changed either, so
	// the page never shows a rate that isn't charged.
	commissionChanged := req.CommissionRate != nil || req.CommissionType != nil || req.CommissionAmount != nil ||
		req.CommissionTiers != nil || req.CommissionTierMode != nil
	if commissionChanged && s.commissionSync != nil {
		if err := s.commissionSync.SetEngagementCommission(ctx, tenantID, engagementID, commissionOf(engagement, req.CommissionEffectiveFrom)); err != nil {
			return nil, fmt.Errorf("failed to set engagement commission: %w", err)
		}
	}

	engagement.UpdatedBy = userID
	engagement.UpdatedAt = time.Now().UTC()

	if err := s.update(ctx, engagement); err != nil {
		return nil, fmt.Errorf("failed to update engagement: %w", err)
	}
	return toResponse(engagement), nil
}

func utcDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func sameDay(a, b time.Time) bool { return utcDay(a).Equal(utcDay(b)) }

// validateDateRange refuses an end date before the start date (calendar days).
func validateDateRange(start, end *time.Time) error {
	if start != nil && end != nil && utcDay(*end).Before(utcDay(*start)) {
		return sharedDomain.NewDomainError("ENGAGEMENT_END_BEFORE_START", "the end date cannot be before the start date")
	}
	return nil
}

// commissionOf is the engagement's commission as the rule sync takes it.
func commissionOf(e *engagementDomain.Engagement, effectiveFrom *time.Time) EngagementCommission {
	return EngagementCommission{
		Type:          e.CommissionType,
		Rate:          e.CommissionRate,
		Amount:        e.CommissionAmount,
		Tiers:         e.CommissionTiers,
		TierMode:      e.CommissionTierMode,
		EffectiveFrom: effectiveFrom,
	}
}

func toResponse(e *engagementDomain.Engagement) *EngagementResponse {
	return &EngagementResponse{
		ID:                   e.ID,
		Reference:            e.Reference,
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
		CommissionTiers:      e.CommissionTiers,
		CommissionTierMode:   e.CommissionTierMode,
		Metadata:             e.Metadata,
		Notes:                e.Notes,
		PropertyTitle:        e.PropertyTitle,
		PropertyNeighborhood: e.PropertyNeighborhood,
		PropertyDistrict:     e.PropertyDistrict,
		PropertyCity:         e.PropertyCity,
		OwnerName:            e.OwnerName,
		OwnerSalutation:      e.OwnerSalutation,
		CreatedAt:            e.CreatedAt,
		UpdatedAt:            e.UpdatedAt,
		CreatedBy:            e.CreatedBy,
		UpdatedBy:            e.UpdatedBy,
	}
}
