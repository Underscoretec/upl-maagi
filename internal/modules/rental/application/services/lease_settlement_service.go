package services

// lease_settlement_service.go — the move-out final settlement ("solde de tout
// compte") workspace. Agency-initiated: auto-pulls the security deposit + the
// renter's outstanding balance (composing the existing SettlementService math),
// then persists an editable Ressources/Dépenses ledger whose signed net can be a
// refund to the renter OR a balance the renter owes. See
// docs/proposals/agency/move-out-inspection-and-settlement.md §4.

import (
	"context"
	"errors"
	"strings"
	"time"

	"maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

var (
	// ErrSettlementNotFound is returned when no settlement exists to finalize.
	ErrSettlementNotFound = errors.New("settlement not found")
	// ErrSettlementFinalized is returned when editing a finalized settlement.
	ErrSettlementFinalized = errors.New("settlement already finalized")
	// ErrNoMoveOut is returned when a lease has no move-out to settle.
	ErrNoMoveOut = errors.New("no move-out for this lease")
	// ErrChargeStoreUnavailable is returned when no charge-schedule store is wired.
	ErrChargeStoreUnavailable = errors.New("charge schedule editing unavailable")
)

// settlementLeaseReader is the narrow lease read the service needs (deposit +
// renter/property). Satisfied by *LeaseService's repo via an adapter, or the repo.
type settlementLeaseReader interface {
	GetByIDWithTenant(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.Lease, error)
}

// depositCalculator composes the existing settlement math (deposit + outstanding).
// Satisfied by *SettlementService. Optional + best-effort: a lease that isn't
// terminated yet yields no auto lines (the agency fills them manually).
type depositCalculator interface {
	CalculateSettlement(ctx context.Context, leaseID, tenantID, calculatedBy sharedDomain.ID, exitInventoryDate *time.Time) (*domain.SettlementCalculation, error)
}

// repairCreator spins up a maintenance work order for a restoration line ("create
// repairs"). Satisfied by an adapter over the maintenance service at the composition
// root. Optional — without it the create-repair endpoint reports unavailable.
type repairCreator interface {
	CreateRepair(ctx context.Context, tenantID, propertyID, requestorID sharedDomain.ID, title, description string) (sharedDomain.ID, error)
}

// chargeScheduleResolverPort resolves the standard-charge schedule (barème) for a
// tenant. Satisfied by the tenant module's ChargeScheduleResolver (adapted at the
// composition root). Optional — without it the schedule is empty.
type chargeScheduleResolverPort interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
}

// chargeScheduleStore reads/writes the tenant's L2 charge-schedule override.
// Satisfied by the tenant repository. Optional — the editor reports unavailable
// without it.
type chargeScheduleStore interface {
	GetChargeScheduleOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
	UpdateChargeSchedule(ctx context.Context, tenantID sharedDomain.ID, sched customizations.ChargeSchedule) error
}

// LeaseSettlementService runs the solde-de-tout-compte workspace.
type LeaseSettlementService struct {
	repo        domain.LeaseSettlementRepository
	moveRepo    domain.MoveEventRepository
	leases      settlementLeaseReader
	calc        depositCalculator
	charges     chargeScheduleResolverPort
	chargeStore chargeScheduleStore
	repairs     repairCreator
	publisher   eventPublisher
	logger      sharedDomain.Logger
	newID       func() sharedDomain.ID
	now         func() time.Time
}

// NewLeaseSettlementService builds the service.
func NewLeaseSettlementService(repo domain.LeaseSettlementRepository, moveRepo domain.MoveEventRepository, leases settlementLeaseReader) *LeaseSettlementService {
	return &LeaseSettlementService{repo: repo, moveRepo: moveRepo, leases: leases, newID: sharedDomain.NewID, now: time.Now}
}

// WithDepositCalculator wires the (best-effort) deposit/outstanding math.
func (s *LeaseSettlementService) WithDepositCalculator(c depositCalculator) *LeaseSettlementService {
	s.calc = c
	return s
}

// WithChargeScheduleResolver wires the (optional) barème resolver.
func (s *LeaseSettlementService) WithChargeScheduleResolver(r chargeScheduleResolverPort) *LeaseSettlementService {
	s.charges = r
	return s
}

// ChargeSchedule returns the resolved standard-charge schedule (barème) for the
// tenant — the picker the settlement UI uses to pre-fill restoration amounts.
// Empty when no resolver is wired or the tenant has no schedule.
func (s *LeaseSettlementService) ChargeSchedule(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error) {
	if s.charges == nil {
		return customizations.ChargeSchedule{}, nil
	}
	sched, err := s.charges.Resolve(ctx, tenantID)
	if err != nil {
		return customizations.ChargeSchedule{}, err
	}
	if sched == nil {
		return customizations.ChargeSchedule{}, nil
	}
	return sched, nil
}

// WithChargeScheduleStore wires the (optional) L2 charge-schedule editor store.
func (s *LeaseSettlementService) WithChargeScheduleStore(store chargeScheduleStore) *LeaseSettlementService {
	s.chargeStore = store
	return s
}

// ChargeScheduleEditorResponse is the barème editor payload: the resolved
// (effective) schedule and the tenant's raw L2 override.
type ChargeScheduleEditorResponse struct {
	Effective customizations.ChargeSchedule `json:"effective"`
	Override  customizations.ChargeSchedule `json:"override"`
}

// GetChargeScheduleEditor returns the effective + raw-override schedules.
func (s *LeaseSettlementService) GetChargeScheduleEditor(ctx context.Context, tenantID sharedDomain.ID) (ChargeScheduleEditorResponse, error) {
	if s.chargeStore == nil {
		return ChargeScheduleEditorResponse{}, ErrChargeStoreUnavailable
	}
	override, err := s.chargeStore.GetChargeScheduleOverride(ctx, tenantID)
	if err != nil {
		return ChargeScheduleEditorResponse{}, err
	}
	effective, err := s.ChargeSchedule(ctx, tenantID)
	if err != nil {
		return ChargeScheduleEditorResponse{}, err
	}
	if override == nil {
		override = customizations.ChargeSchedule{}
	}
	return ChargeScheduleEditorResponse{Effective: effective, Override: override}, nil
}

// SaveChargeScheduleOverride persists the tenant's L2 charge-schedule (sanitized).
func (s *LeaseSettlementService) SaveChargeScheduleOverride(ctx context.Context, tenantID sharedDomain.ID, sched customizations.ChargeSchedule) error {
	if s.chargeStore == nil {
		return ErrChargeStoreUnavailable
	}
	clean := make(customizations.ChargeSchedule, 0, len(sched))
	for _, it := range sched {
		code := strings.TrimSpace(it.Code)
		if code == "" {
			continue
		}
		clean = append(clean, customizations.ChargeScheduleItem{Code: code, Label: strings.TrimSpace(it.Label), DefaultAmount: it.DefaultAmount})
	}
	return s.chargeStore.UpdateChargeSchedule(ctx, tenantID, clean)
}

// ResetChargeScheduleOverride clears the tenant's L2 charge-schedule.
func (s *LeaseSettlementService) ResetChargeScheduleOverride(ctx context.Context, tenantID sharedDomain.ID) error {
	if s.chargeStore == nil {
		return ErrChargeStoreUnavailable
	}
	return s.chargeStore.UpdateChargeSchedule(ctx, tenantID, customizations.ChargeSchedule{})
}

// WithRepairCreator wires the (optional) maintenance work-order creator.
func (s *LeaseSettlementService) WithRepairCreator(r repairCreator) *LeaseSettlementService {
	s.repairs = r
	return s
}

// WithEventPublisher wires the (optional) finalize-event publisher.
func (s *LeaseSettlementService) WithEventPublisher(p eventPublisher) *LeaseSettlementService {
	s.publisher = p
	return s
}

// ErrRepairsUnavailable is returned when no repair creator is wired.
var ErrRepairsUnavailable = errors.New("repair creation unavailable")

// CreateRepairForLine spins up a maintenance work order for a settlement line and
// links it back (line.WorkOrderID). Idempotent — a line that already has a work
// order is returned unchanged.
func (s *LeaseSettlementService) CreateRepairForLine(ctx context.Context, tenantID, moveEventID, lineID, actorID sharedDomain.ID) (LeaseSettlementResponse, error) {
	if s.repairs == nil {
		return LeaseSettlementResponse{}, ErrRepairsUnavailable
	}
	moveOut, err := s.loadMoveEvent(ctx, tenantID, moveEventID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	sett, err := s.repo.FindByMoveEvent(ctx, tenantID, moveOut.ID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	if sett == nil {
		return LeaseSettlementResponse{}, ErrSettlementNotFound
	}
	idx := -1
	for i := range sett.Lines {
		if sett.Lines[i].ID.String() == lineID.String() {
			idx = i
			break
		}
	}
	if idx < 0 {
		return LeaseSettlementResponse{}, moveInvalid("settlement line not found")
	}
	if sett.Lines[idx].WorkOrderID != nil {
		return s.respond(ctx, sett, true), nil // already has a repair
	}
	title := sett.Lines[idx].Label
	if title == "" {
		title = "Move-out restoration"
	}
	woID, err := s.repairs.CreateRepair(ctx, tenantID, sett.PropertyID, actorID, title, "Move-out restoration work (from settlement).")
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	now := s.now().UTC()
	sett.Lines[idx].WorkOrderID = &woID
	sett.UpdatedBy = actorID
	sett.UpdatedAt = now
	if err := s.repo.Upsert(ctx, sett); err != nil {
		return LeaseSettlementResponse{}, err
	}
	return s.respond(ctx, sett, true), nil
}

// WithLogger wires a logger.
func (s *LeaseSettlementService) WithLogger(l sharedDomain.Logger) *LeaseSettlementService {
	s.logger = l
	return s
}

// ── DTOs ─────────────────────────────────────────────────────────────────────

type SettlementLineDTO struct {
	ID             string             `json:"id,omitempty"`
	Section        string             `json:"section"`
	Label          string             `json:"label"`
	Amount         sharedDomain.Money `json:"amount"`
	Source         string             `json:"source,omitempty"`
	BaremeRef      string             `json:"bareme_ref,omitempty"`
	EvidenceFileID *string            `json:"evidence_file_id,omitempty"`
	WorkOrderID    *string            `json:"work_order_id,omitempty"`
}

type SaveSettlementRequest struct {
	RefundDeadline    *string             `json:"refund_deadline,omitempty"`
	ExitInspectionRef string              `json:"exit_inspection_ref,omitempty"`
	Notes             string              `json:"notes,omitempty"`
	Lines             []SettlementLineDTO `json:"lines"`
}

type LeaseSettlementResponse struct {
	ID              string             `json:"id"`
	LeaseID         string             `json:"lease_id"`
	MoveEventID     *string            `json:"move_event_id,omitempty"`
	RenterID        string             `json:"renter_id"`
	PropertyID      string             `json:"property_id"`
	SecurityDeposit sharedDomain.Money `json:"security_deposit"`
	// DepositCustody says who holds the deposit (held_by_agency | held_by_owner |
	// previously_satisfied | no_deposit_required), from the lease.
	DepositCustody    string              `json:"deposit_custody,omitempty"`
	Lines             []SettlementLineDTO `json:"lines"`
	ResourcesTotal    sharedDomain.Money  `json:"resources_total"`
	ExpensesTotal     sharedDomain.Money  `json:"expenses_total"`
	Solde             sharedDomain.Money  `json:"solde"`
	Direction         string              `json:"direction"`
	Status            string              `json:"status"`
	RefundDeadline    *string             `json:"refund_deadline,omitempty"`
	ExitInspectionRef string              `json:"exit_inspection_ref,omitempty"`
	Notes             string              `json:"notes,omitempty"`
	Persisted         bool                `json:"persisted"`
}

// ── Methods ──────────────────────────────────────────────────────────────────

// GetOrDraft returns the move-out's persisted settlement, or a fresh draft (deposit
// + best-effort auto-pulled outstanding) when none exists yet.
func (s *LeaseSettlementService) GetOrDraft(ctx context.Context, tenantID, moveEventID, actorID sharedDomain.ID) (LeaseSettlementResponse, error) {
	moveOut, err := s.loadMoveEvent(ctx, tenantID, moveEventID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	existing, err := s.repo.FindByMoveEvent(ctx, tenantID, moveOut.ID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	if existing != nil {
		return s.respond(ctx, existing, true), nil
	}
	draft, err := s.buildDraft(ctx, tenantID, moveOut.LeaseID, moveOut, actorID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	return s.respond(ctx, draft, false), nil
}

// Save persists the settlement (creating it on first save), replacing its lines.
func (s *LeaseSettlementService) Save(ctx context.Context, tenantID, moveEventID, actorID sharedDomain.ID, req SaveSettlementRequest) (LeaseSettlementResponse, error) {
	moveOut, err := s.loadMoveEvent(ctx, tenantID, moveEventID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	sett, err := s.repo.FindByMoveEvent(ctx, tenantID, moveOut.ID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	now := s.now().UTC()
	if sett == nil {
		sett, err = s.buildDraft(ctx, tenantID, moveOut.LeaseID, moveOut, actorID)
		if err != nil {
			return LeaseSettlementResponse{}, err
		}
	}
	if sett.IsTerminal() {
		return LeaseSettlementResponse{}, ErrSettlementFinalized
	}

	deadline, err := parseOptTime(req.RefundDeadline)
	if err != nil {
		return LeaseSettlementResponse{}, moveInvalid("refund_deadline must be RFC3339 or YYYY-MM-DD")
	}
	sett.RefundDeadline = deadline
	sett.ExitInspectionRef = req.ExitInspectionRef
	sett.Notes = req.Notes
	sett.Lines = s.linesFromDTO(tenantID, sett.ID, actorID, now, req.Lines)
	sett.NormalizeLines()
	sett.UpdatedBy = actorID
	sett.UpdatedAt = now

	if err := s.repo.Upsert(ctx, sett); err != nil {
		return LeaseSettlementResponse{}, err
	}
	return s.respond(ctx, sett, true), nil
}

// Finalize locks the settlement and emits the settlement event (signed net).
func (s *LeaseSettlementService) Finalize(ctx context.Context, tenantID, moveEventID, actorID sharedDomain.ID) (LeaseSettlementResponse, error) {
	moveOut, err := s.loadMoveEvent(ctx, tenantID, moveEventID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	sett, err := s.repo.FindByMoveEvent(ctx, tenantID, moveOut.ID)
	if err != nil {
		return LeaseSettlementResponse{}, err
	}
	if sett == nil {
		return LeaseSettlementResponse{}, ErrSettlementNotFound
	}
	if sett.IsTerminal() {
		return s.respond(ctx, sett, true), nil // idempotent
	}
	now := s.now().UTC()
	sett.Status = domain.SettlementStatusFinalized
	sett.FinalizedAt = &now
	sett.UpdatedBy = actorID
	sett.UpdatedAt = now
	if err := s.repo.Upsert(ctx, sett); err != nil {
		return LeaseSettlementResponse{}, err
	}
	s.publishFinalized(ctx, sett, actorID)
	return s.respond(ctx, sett, true), nil
}

// ── internals ────────────────────────────────────────────────────────────────

// loadMoveEvent loads the move-out handover the settlement is keyed to.
func (s *LeaseSettlementService) loadMoveEvent(ctx context.Context, tenantID, moveEventID sharedDomain.ID) (*domain.MoveEvent, error) {
	if moveEventID.IsEmpty() {
		return nil, ErrNoMoveOut
	}
	m, err := s.moveRepo.FindByID(ctx, moveEventID, tenantID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrNoMoveOut
	}
	return m, nil
}

// buildDraft composes deposit + best-effort outstanding into an unsaved settlement.
func (s *LeaseSettlementService) buildDraft(ctx context.Context, tenantID, leaseID sharedDomain.ID, moveOut *domain.MoveEvent, actorID sharedDomain.ID) (*domain.LeaseSettlement, error) {
	now := s.now().UTC()
	draft := &domain.LeaseSettlement{
		LeaseID:     leaseID,
		MoveEventID: &moveOut.ID,
		Status:      domain.SettlementStatusDraft,
	}
	draft.ID = s.newID()
	draft.TenantID = tenantID
	draft.CreatedBy = actorID
	draft.UpdatedBy = actorID
	draft.CreatedAt = now
	draft.UpdatedAt = now

	if lease, err := s.leases.GetByIDWithTenant(ctx, leaseID, tenantID); err == nil && lease != nil {
		draft.SecurityDeposit = lease.SecurityDeposit
		if lease.RenterID != nil {
			draft.RenterID = *lease.RenterID
		}
		draft.PropertyID = lease.PropertyID
	}

	// Best-effort auto-pull of outstanding rent/fees from the settlement math.
	if s.calc != nil {
		if calc, err := s.calc.CalculateSettlement(ctx, leaseID, tenantID, actorID, nil); err == nil && calc != nil {
			for _, d := range calc.Deductions {
				draft.Lines = append(draft.Lines, domain.SettlementLine{
					BaseEntity:   newLineBase(s.newID(), tenantID, actorID, now),
					SettlementID: draft.ID,
					Section:      sectionForDeduction(d.Type),
					Label:        d.Description,
					Amount:       d.Amount,
					Source:       domain.SettlementLineSourceAuto,
				})
			}
		} else if err != nil && s.logger != nil {
			s.logger.Info("settlement draft: outstanding auto-pull skipped",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
				sharedDomain.Field{Key: "reason", Value: err.Error()},
			)
		}
	}
	return draft, nil
}

func (s *LeaseSettlementService) linesFromDTO(tenantID, settID, actorID sharedDomain.ID, now time.Time, dtos []SettlementLineDTO) []domain.SettlementLine {
	out := make([]domain.SettlementLine, 0, len(dtos))
	for _, d := range dtos {
		line := domain.SettlementLine{
			BaseEntity:   newLineBase(s.newID(), tenantID, actorID, now),
			SettlementID: settID,
			Section:      domain.SettlementSection(d.Section),
			Label:        d.Label,
			Amount:       d.Amount,
			Source:       domain.SettlementLineSource(d.Source),
			BaremeRef:    d.BaremeRef,
		}
		line.EvidenceFileID, _ = parseOptIDStr(d.EvidenceFileID)
		line.WorkOrderID, _ = parseOptIDStr(d.WorkOrderID)
		out = append(out, line)
	}
	return out
}

func (s *LeaseSettlementService) publishFinalized(ctx context.Context, sett *domain.LeaseSettlement, actorID sharedDomain.ID) {
	if s.publisher == nil {
		return
	}
	now := s.now().UTC()
	deductions := make([]domain.SettlementDeduction, 0, len(sett.Lines))
	for _, l := range sett.Lines {
		deductions = append(deductions, domain.SettlementDeduction{
			Type: deductionForSection(l.Section), Description: l.Label, Amount: l.Amount,
		})
	}
	event := domain.LeaseSettlementCalculatedEvent{
		LeaseID:             sett.LeaseID,
		RenterID:            sett.RenterID,
		PropertyID:          sett.PropertyID,
		TenantID:            sett.TenantID,
		SecurityDepositHeld: sett.SecurityDeposit,
		Deductions:          deductions,
		DeductionsTotal:     sett.ExpensesTotal(),
		NetBalance:          sett.Solde(),
		CalculatedBy:        actorID,
		CalculatedAt:        now,
	}
	if err := s.publisher.PublishEvent(ctx, event); err != nil && s.logger != nil {
		s.logger.Warn("settlement finalize: event publish failed",
			sharedDomain.Field{Key: "lease_id", Value: sett.LeaseID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}

func newLineBase(id, tenantID, actorID sharedDomain.ID, now time.Time) sharedDomain.BaseEntity {
	b := sharedDomain.BaseEntity{}
	b.ID = id
	b.TenantID = tenantID
	b.CreatedBy = actorID
	b.UpdatedBy = actorID
	b.CreatedAt = now
	b.UpdatedAt = now
	return b
}

func deductionForSection(sec domain.SettlementSection) domain.DeductionType {
	switch sec {
	case domain.SettlementSectionUnpaidRent:
		return domain.DeductionTypeUnpaidRent
	case domain.SettlementSectionCharges:
		return domain.DeductionTypeLateFees
	case domain.SettlementSectionUtilityBills:
		return domain.DeductionTypeUtilityBill
	case domain.SettlementSectionRestoration:
		return domain.DeductionTypeRepairCost
	default:
		return domain.DeductionTypeOther
	}
}

func sectionForDeduction(t domain.DeductionType) domain.SettlementSection {
	switch t {
	case domain.DeductionTypeUnpaidRent:
		return domain.SettlementSectionUnpaidRent
	case domain.DeductionTypeLateFees, domain.DeductionTypeLeaseBreakFee:
		return domain.SettlementSectionCharges
	case domain.DeductionTypeUtilityBill:
		return domain.SettlementSectionUtilityBills
	case domain.DeductionTypeRepairCost, domain.DeductionTypeCleaningFee, domain.DeductionTypeKeyReplacement:
		return domain.SettlementSectionRestoration
	default:
		return domain.SettlementSectionOther
	}
}

// respond builds the settlement response with the lease's deposit holder.
func (s *LeaseSettlementService) respond(ctx context.Context, sett *domain.LeaseSettlement, persisted bool) LeaseSettlementResponse {
	resp := toSettlementResponse(sett, persisted)
	if lease, err := s.leases.GetByIDWithTenant(ctx, sett.LeaseID, sett.TenantID); err == nil && lease != nil {
		resp.DepositCustody = string(lease.DepositCustody)
	}
	return resp
}

func toSettlementResponse(s *domain.LeaseSettlement, persisted bool) LeaseSettlementResponse {
	lines := make([]SettlementLineDTO, 0, len(s.Lines))
	for _, l := range s.Lines {
		lines = append(lines, SettlementLineDTO{
			ID: l.ID.String(), Section: string(l.Section), Label: l.Label, Amount: l.Amount,
			Source: string(l.Source), BaremeRef: l.BaremeRef,
			EvidenceFileID: optIDString(l.EvidenceFileID), WorkOrderID: optIDString(l.WorkOrderID),
		})
	}
	resp := LeaseSettlementResponse{
		ID: s.ID.String(), LeaseID: s.LeaseID.String(), MoveEventID: optIDString(s.MoveEventID),
		RenterID: s.RenterID.String(), PropertyID: s.PropertyID.String(),
		SecurityDeposit: s.SecurityDeposit, Lines: lines,
		ResourcesTotal: s.ResourcesTotal(), ExpensesTotal: s.ExpensesTotal(), Solde: s.Solde(),
		Direction: string(s.Direction()), Status: string(s.Status),
		RefundDeadline: fmtOptTime(s.RefundDeadline), ExitInspectionRef: s.ExitInspectionRef, Notes: s.Notes,
		Persisted: persisted,
	}
	return resp
}
