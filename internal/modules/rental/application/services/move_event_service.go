package services

// MoveEventService backs the Move-ins/Move-outs operations workspace — scheduling
// and running lease handovers (move_in | move_out) and capturing their artifacts
// (condition report / etat des lieux, meter readings, key custody).
//
//	GET    /api/v1/move-events                      — List (queue)
//	POST   /api/v1/move-events                      — Create (schedule)
//	GET    /api/v1/move-events/:id                  — Detail (+ artifacts)
//	PATCH  /api/v1/move-events/:id                  — Update (edit | start | complete_inspection | complete | cancel)
//	PUT    /api/v1/move-events/:id/condition-report — Save condition report + items
//	POST   /api/v1/move-events/:id/meter-readings   — Record a meter reading
//	POST   /api/v1/move-events/:id/keys             — Record a key handover/return
//
// Lease-activation (move-in) and deposit-settlement (move-out) wiring lands in a
// follow-up increment; this service owns the handover lifecycle + artifacts.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

var (
	// ErrMoveEventNotFound is returned when a move-event id does not resolve in the tenant.
	ErrMoveEventNotFound = errors.New("move event not found")
	// ErrMoveValidation wraps client-fixable errors (bad input, illegal transition).
	ErrMoveValidation = errors.New("move event validation error")
)

func moveInvalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrMoveValidation}, args...)...)
}
func moveAsValidation(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrMoveValidation, err.Error())
}

// leaseGateway is the narrow lease port used on completion: activation (move-in)
// and a read to enrich the published handover event with property/renter context.
// Satisfied by *LeaseService (same package). Best-effort — a lease that isn't
// activatable returns an error completion swallows.
type leaseGateway interface {
	ActivateLease(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) (*LeaseResponse, error)
	GetLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*LeaseResponse, error)
}

// eventPublisher publishes a handover domain event (satisfied by
// *events.EventPublisherService). Optional + nil-safe — publishing is best-effort.
type eventPublisher interface {
	PublishEvent(ctx context.Context, event sharedDomain.DomainEvent) error
}

// inspectionTemplateResolver resolves the configurable inspection template for a
// tenant through the customizations ladder (L0 platform → L1 country pack → L2
// tenant). Satisfied by the tenant module's resolver, adapted at the composition
// root. Optional + nil-safe — without it the service serves the L0 default.
type inspectionTemplateResolver interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID, furnished bool) (customizations.MoveInspectionTemplate, error)
}

// inspectionTemplateStore reads and writes the tenant's L2 inspection-template
// override (TenantSettings.move_inspection_template). Satisfied by the tenant
// repository, adapted at the composition root. Optional + nil-safe — without it
// the editor endpoints report the override as unavailable (read-only resolution
// still works via the resolver). Writes are versioned by the tenant repo.
type inspectionTemplateStore interface {
	GetMoveInspectionTemplateOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.MoveInspectionTemplate, error)
	UpdateMoveInspectionTemplate(ctx context.Context, tenantID sharedDomain.ID, tpl customizations.MoveInspectionTemplate) error
}

// MoveEventService runs the handover workspace.
type MoveEventService struct {
	repo          domain.MoveEventRepository
	lease         leaseGateway
	publisher     eventPublisher
	templateRslv  inspectionTemplateResolver
	templateStore inspectionTemplateStore
	logger        sharedDomain.Logger
	newID         func() sharedDomain.ID
	now           func() time.Time
}

// NewMoveEventService builds the service.
func NewMoveEventService(repo domain.MoveEventRepository) *MoveEventService {
	return &MoveEventService{repo: repo, newID: sharedDomain.NewID, now: time.Now}
}

// WithLeaseActivator wires the optional lease gateway (activation hook + lease read
// for event enrichment). Nil gateway (or nil logger) is safe — completion skips the hook.
func (s *MoveEventService) WithLeaseActivator(a leaseGateway, logger sharedDomain.Logger) *MoveEventService {
	s.lease = a
	s.logger = logger
	return s
}

// WithEventPublisher wires the optional handover-event publisher. Nil is safe.
func (s *MoveEventService) WithEventPublisher(p eventPublisher) *MoveEventService {
	s.publisher = p
	return s
}

// WithInspectionTemplateResolver wires the optional customizations-backed template
// resolver. Nil (or a resolver error at call time) is safe — the service falls
// back to the L0 platform default.
func (s *MoveEventService) WithInspectionTemplateResolver(r inspectionTemplateResolver) *MoveEventService {
	s.templateRslv = r
	return s
}

// WithInspectionTemplateStore wires the optional L2-override read/write store
// backing the tenant self-service editor. Nil is safe — the editor endpoints
// then report the override surface as unavailable.
func (s *MoveEventService) WithInspectionTemplateStore(store inspectionTemplateStore) *MoveEventService {
	s.templateStore = store
	return s
}

// ErrInspectionTemplateStoreUnavailable is returned by the override read/write
// methods when no L2 store is wired.
var ErrInspectionTemplateStoreUnavailable = errors.New("inspection template store unavailable")

// ── DTOs ─────────────────────────────────────────────────────────────────────

type CreateMoveEventRequest struct {
	LeaseID     string  `json:"lease_id"`
	Direction   string  `json:"direction"` // move_in | move_out
	ScheduledAt *string `json:"scheduled_at,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	Notes       string  `json:"notes,omitempty"`
}

type UpdateMoveEventRequest struct {
	Action      string  `json:"action,omitempty"` // start | complete_inspection | complete | cancel | ""
	ScheduledAt *string `json:"scheduled_at,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	Notes       *string `json:"notes,omitempty"`
}

type MoveEventResponse struct {
	ID          string  `json:"id"`
	LeaseID     string  `json:"lease_id"`
	Direction   string  `json:"direction"`
	Status      string  `json:"status"`
	ScheduledAt *string `json:"scheduled_at,omitempty"`
	StartedAt   *string `json:"started_at,omitempty"`
	CompletedAt *string `json:"completed_at,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	Notes       string  `json:"notes"`
	// Display-only (populated on the list/queue via a join).
	RenterName       string `json:"renter_name,omitempty"`
	RenterSalutation string `json:"renter_salutation,omitempty"`
	PropertyTitle    string `json:"property_title,omitempty"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

type ListMoveEventsResponse struct {
	Items    []MoveEventResponse `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

type ConditionItemDTO struct {
	ID           string   `json:"id,omitempty"`
	Area         string   `json:"area"`
	Item         string   `json:"item"`
	Condition    string   `json:"condition"`
	Notes        string   `json:"notes"`
	PhotoFileIDs []string `json:"photo_file_ids,omitempty"`
}

type SaveConditionReportRequest struct {
	Kind       string             `json:"kind"` // entry | exit
	SignedBy   *string            `json:"signed_by,omitempty"`
	Sign       bool               `json:"sign,omitempty"` // true → sign as the current actor
	Acceptance map[string]any     `json:"acceptance,omitempty"`
	Items      []ConditionItemDTO `json:"items"`
}

type ConditionReportResponse struct {
	ID          string                       `json:"id"`
	MoveEventID string                       `json:"move_event_id"`
	Kind        string                       `json:"kind"`
	SignedBy    *string                      `json:"signed_by,omitempty"`
	SignedAt    *string                      `json:"signed_at,omitempty"`
	Acceptance  map[string]any               `json:"acceptance,omitempty"`
	Items       []ConditionItemDTO           `json:"items"`
	Signatures  []ConditionSignatureResponse `json:"signatures"`
}

// SignConditionReportRequest records one party's signature on a report.
type SignConditionReportRequest struct {
	Kind            string  `json:"kind"`                        // entry | exit
	Role            string  `json:"role"`                        // renter | agency
	Method          string  `json:"method,omitempty"`            // typed (default) | drawn | uploaded_pdf | esign
	SignatoryName   string  `json:"signatory_name,omitempty"`    // required for typed
	SignatureFileID *string `json:"signature_file_id,omitempty"` // drawn image / uploaded signed PDF
}

type ConditionSignatureResponse struct {
	ID              string  `json:"id"`
	Role            string  `json:"role"`
	Method          string  `json:"method"`
	SignatoryName   string  `json:"signatory_name"`
	SignedBy        *string `json:"signed_by,omitempty"`
	SignatureFileID *string `json:"signature_file_id,omitempty"`
	SignedAt        *string `json:"signed_at,omitempty"`
}

type MeterReadingRequest struct {
	Utility     string  `json:"utility"`
	Value       float64 `json:"value"`
	Unit        string  `json:"unit,omitempty"`
	ReadAt      *string `json:"read_at,omitempty"`
	PhotoFileID *string `json:"photo_file_id,omitempty"`
}

type MeterReadingResponse struct {
	ID      string  `json:"id"`
	Utility string  `json:"utility"`
	Value   float64 `json:"value"`
	Unit    string  `json:"unit"`
	ReadAt  *string `json:"read_at,omitempty"`
	PhotoID *string `json:"photo_file_id,omitempty"`
}

type KeyCustodyRequest struct {
	Label      string  `json:"label"`
	Count      int     `json:"count"`
	HolderID   *string `json:"holder_id,omitempty"`
	Action     string  `json:"action"` // handed_over | returned
	OccurredAt *string `json:"occurred_at,omitempty"`
}

type KeyCustodyResponse struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	Count      int     `json:"count"`
	HolderID   *string `json:"holder_id,omitempty"`
	Action     string  `json:"action"`
	OccurredAt *string `json:"occurred_at,omitempty"`
}

type MoveEventDetailResponse struct {
	MoveEventResponse
	ConditionReports []ConditionReportResponse `json:"condition_reports"`
	MeterReadings    []MeterReadingResponse    `json:"meter_readings"`
	KeyCustody       []KeyCustodyResponse      `json:"key_custody"`
}

// ── Methods ──────────────────────────────────────────────────────────────────

// Create schedules a handover.
func (s *MoveEventService) Create(ctx context.Context, tenantID, actorID sharedDomain.ID, req CreateMoveEventRequest) (MoveEventResponse, error) {
	leaseID, err := sharedDomain.ParseID(req.LeaseID)
	if err != nil || leaseID.IsEmpty() {
		return MoveEventResponse{}, moveInvalid("invalid lease_id")
	}
	scheduledAt, err := parseOptTime(req.ScheduledAt)
	if err != nil {
		return MoveEventResponse{}, moveInvalid("scheduled_at must be RFC3339 or YYYY-MM-DD")
	}
	assignee, err := parseOptIDStr(req.AssigneeID)
	if err != nil {
		return MoveEventResponse{}, moveInvalid("invalid assignee_id")
	}
	m, err := domain.NewMoveEvent(s.newID(), tenantID, leaseID, actorID, domain.MoveDirection(req.Direction), scheduledAt, assignee, req.Notes, s.now())
	if err != nil {
		return MoveEventResponse{}, moveAsValidation(err)
	}
	if err := s.repo.Create(ctx, m); err != nil {
		return MoveEventResponse{}, err
	}
	return toMoveEventResponse(m), nil
}

// List returns a filtered page of handovers.
func (s *MoveEventService) List(ctx context.Context, tenantID sharedDomain.ID, direction, status, leaseID, from, to string, page, pageSize int) (ListMoveEventsResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	f := domain.MoveEventFilter{Limit: pageSize, Offset: (page - 1) * pageSize}
	if direction != "" {
		d := domain.MoveDirection(direction)
		f.Direction = &d
	}
	if status != "" {
		st := domain.MoveStatus(status)
		f.Status = &st
	}
	if leaseID != "" {
		if id, err := sharedDomain.ParseID(leaseID); err == nil {
			f.LeaseID = &id
		}
	}
	if t, err := parseOptTime(&from); err == nil && from != "" {
		f.From = t
	}
	if t, err := parseOptTime(&to); err == nil && to != "" {
		f.To = t
	}

	events, total, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return ListMoveEventsResponse{}, err
	}
	items := make([]MoveEventResponse, 0, len(events))
	for _, m := range events {
		items = append(items, toMoveEventResponse(m))
	}
	return ListMoveEventsResponse{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Summary returns the workspace KPI counts.
func (s *MoveEventService) Summary(ctx context.Context, tenantID sharedDomain.ID) (domain.MoveEventSummary, error) {
	return s.repo.Summary(ctx, tenantID)
}

// ResolveInspectionTemplate returns the configurable inspection template (rooms →
// items, condition scale, meters) the condition-report UI renders, so the checklist
// is a backend configuration rather than hardcoded client-side.
//
// Resolution runs through the customizations ladder (L0 platform → L1 country pack
// → L2 tenant) when a resolver is wired; without one — or if resolution errors —
// it falls back to the L0 platform default so the handover UI never breaks.
func (s *MoveEventService) ResolveInspectionTemplate(ctx context.Context, tenantID sharedDomain.ID, furnished bool) customizations.MoveInspectionTemplate {
	if s.templateRslv != nil {
		if tpl, err := s.templateRslv.Resolve(ctx, tenantID, furnished); err == nil {
			return tpl
		} else if s.logger != nil {
			s.logger.Warn("inspection template resolution failed; serving platform default",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}
	return customizations.DefaultInspectionTemplate(furnished)
}

// InspectionTemplateEditorResponse is the payload the tenant self-service editor
// loads: the resolved (effective) template, the raw L2 override (sections the
// tenant has customized), and the L0 platform default — so the UI can show, per
// section, whether a value is inherited or custom and offer "reset to inherited".
type InspectionTemplateEditorResponse struct {
	Effective customizations.MoveInspectionTemplate `json:"effective"`
	Override  customizations.MoveInspectionTemplate `json:"override"`
	Default   customizations.MoveInspectionTemplate `json:"default"`
	// HasOverride is true when any section of the L2 override is set.
	HasOverride bool `json:"has_override"`
}

// GetInspectionTemplateEditor returns the editor payload (effective + raw L2
// override + platform default) for the tenant.
func (s *MoveEventService) GetInspectionTemplateEditor(ctx context.Context, tenantID sharedDomain.ID, furnished bool) (InspectionTemplateEditorResponse, error) {
	if s.templateStore == nil {
		return InspectionTemplateEditorResponse{}, ErrInspectionTemplateStoreUnavailable
	}
	override, err := s.templateStore.GetMoveInspectionTemplateOverride(ctx, tenantID)
	if err != nil {
		return InspectionTemplateEditorResponse{}, err
	}
	return InspectionTemplateEditorResponse{
		Effective:   s.ResolveInspectionTemplate(ctx, tenantID, furnished),
		Override:    override,
		Default:     customizations.DefaultInspectionTemplate(furnished),
		HasOverride: !override.IsEmptyOverride(),
	}, nil
}

// SaveInspectionTemplateOverride persists the tenant's L2 override. Only the
// sections present (non-empty) in the request are stored as custom; empty
// sections inherit L1/L0. Passing an all-empty template clears the override.
func (s *MoveEventService) SaveInspectionTemplateOverride(ctx context.Context, tenantID sharedDomain.ID, tpl customizations.MoveInspectionTemplate) error {
	if s.templateStore == nil {
		return ErrInspectionTemplateStoreUnavailable
	}
	// Normalize: strip the furnished flag (never part of an override) and drop
	// empty/blank entries so a half-filled row doesn't persist as a custom value.
	clean := customizations.MoveInspectionTemplate{
		ConditionScale: sanitizeConditionScale(tpl.ConditionScale),
		Meters:         sanitizeMeters(tpl.Meters),
		Rooms:          sanitizeRooms(tpl.Rooms),
	}
	return s.templateStore.UpdateMoveInspectionTemplate(ctx, tenantID, clean)
}

// ResetInspectionTemplateOverride clears the tenant's L2 override (full inherit).
func (s *MoveEventService) ResetInspectionTemplateOverride(ctx context.Context, tenantID sharedDomain.ID) error {
	if s.templateStore == nil {
		return ErrInspectionTemplateStoreUnavailable
	}
	return s.templateStore.UpdateMoveInspectionTemplate(ctx, tenantID, customizations.MoveInspectionTemplate{})
}

func sanitizeConditionScale(in []customizations.InspectionConditionOption) []customizations.InspectionConditionOption {
	out := make([]customizations.InspectionConditionOption, 0, len(in))
	for _, c := range in {
		if strings.TrimSpace(c.Code) == "" {
			continue
		}
		out = append(out, customizations.InspectionConditionOption{Code: strings.TrimSpace(c.Code), Label: strings.TrimSpace(c.Label)})
	}
	return out
}

func sanitizeMeters(in []customizations.InspectionMeter) []customizations.InspectionMeter {
	out := make([]customizations.InspectionMeter, 0, len(in))
	for _, m := range in {
		if strings.TrimSpace(m.Code) == "" {
			continue
		}
		out = append(out, customizations.InspectionMeter{Code: strings.TrimSpace(m.Code), Unit: strings.TrimSpace(m.Unit), Label: strings.TrimSpace(m.Label)})
	}
	return out
}

func sanitizeRooms(in []customizations.InspectionRoom) []customizations.InspectionRoom {
	out := make([]customizations.InspectionRoom, 0, len(in))
	for _, r := range in {
		if strings.TrimSpace(r.Key) == "" {
			continue
		}
		items := make([]customizations.InspectionItem, 0, len(r.Items))
		for _, it := range r.Items {
			if strings.TrimSpace(it.Key) == "" {
				continue
			}
			items = append(items, customizations.InspectionItem{Key: strings.TrimSpace(it.Key), Label: strings.TrimSpace(it.Label)})
		}
		out = append(out, customizations.InspectionRoom{Key: strings.TrimSpace(r.Key), Label: strings.TrimSpace(r.Label), Items: items})
	}
	return out
}

// Get returns a handover with its artifacts.
func (s *MoveEventService) Get(ctx context.Context, tenantID sharedDomain.ID, idStr string) (MoveEventDetailResponse, error) {
	m, err := s.load(ctx, tenantID, idStr)
	if err != nil {
		return MoveEventDetailResponse{}, err
	}
	detail := MoveEventDetailResponse{
		MoveEventResponse: toMoveEventResponse(m),
		ConditionReports:  []ConditionReportResponse{},
		MeterReadings:     []MeterReadingResponse{},
		KeyCustody:        []KeyCustodyResponse{},
	}

	reports, err := s.repo.GetConditionReports(ctx, m.ID, tenantID)
	if err != nil {
		return MoveEventDetailResponse{}, err
	}
	for _, r := range reports {
		detail.ConditionReports = append(detail.ConditionReports, toConditionReportResponse(r))
	}
	meters, err := s.repo.GetMeterReadings(ctx, m.ID, tenantID)
	if err != nil {
		return MoveEventDetailResponse{}, err
	}
	for _, mr := range meters {
		detail.MeterReadings = append(detail.MeterReadings, toMeterReadingResponse(mr))
	}
	keys, err := s.repo.GetKeyCustody(ctx, m.ID, tenantID)
	if err != nil {
		return MoveEventDetailResponse{}, err
	}
	for _, k := range keys {
		detail.KeyCustody = append(detail.KeyCustody, toKeyCustodyResponse(k))
	}
	return detail, nil
}

// Update edits a handover or advances its lifecycle.
func (s *MoveEventService) Update(ctx context.Context, tenantID, actorID sharedDomain.ID, idStr string, req UpdateMoveEventRequest) (MoveEventResponse, error) {
	m, err := s.load(ctx, tenantID, idStr)
	if err != nil {
		return MoveEventResponse{}, err
	}
	now := s.now()
	switch req.Action {
	case "start":
		err = m.Start(actorID, now)
	case "complete_inspection":
		err = m.CompleteInspection(actorID, now)
	case "complete":
		err = m.Complete(actorID, now)
	case "cancel":
		err = m.Cancel(actorID, now)
	case "":
		if m.IsTerminal() {
			return MoveEventResponse{}, moveInvalid("cannot edit a %s move event", m.Status)
		}
		err = applyMoveEdits(m, req)
		if err == nil {
			m.UpdatedBy = actorID
			m.UpdatedAt = now.UTC()
		}
	default:
		return MoveEventResponse{}, moveInvalid("unknown action %q", req.Action)
	}
	if err != nil {
		return MoveEventResponse{}, moveAsValidation(err)
	}
	if err := s.repo.Update(ctx, m); err != nil {
		return MoveEventResponse{}, err
	}

	if req.Action == "complete" {
		// A completed move-in triggers lease activation (best-effort). The gate
		// rejects a lease that isn't ready/pending — expected, never fails the
		// handover; only unexpected errors are logged.
		if m.Direction == domain.MoveDirectionIn && s.lease != nil {
			if _, aerr := s.lease.ActivateLease(ctx, m.LeaseID, tenantID, actorID); aerr != nil && s.logger != nil {
				s.logger.Warn("move-in completion: lease activation skipped",
					sharedDomain.Field{Key: "lease_id", Value: m.LeaseID.String()},
					sharedDomain.Field{Key: "reason", Value: aerr.Error()},
				)
			}
		}
		// Publish the handover event (best-effort) for notifications/audit. Reuses
		// the existing stream-bound rental.tenant.move_in/move_out subjects.
		s.publishCompletion(ctx, m, tenantID, actorID)
	}
	return toMoveEventResponse(m), nil
}

// publishCompletion emits the move-in/move-out domain event on a completed
// handover. Best-effort and nil-safe: no publisher → skip; lease read failures
// just drop the property/renter enrichment (the event still carries lease_id).
func (s *MoveEventService) publishCompletion(ctx context.Context, m *domain.MoveEvent, tenantID, actorID sharedDomain.ID) {
	if s.publisher == nil {
		return
	}
	now := s.now()
	when := now
	if m.CompletedAt != nil {
		when = *m.CompletedAt
	}

	var propertyID, renterID sharedDomain.ID
	if s.lease != nil {
		if resp, err := s.lease.GetLease(ctx, m.LeaseID, tenantID); err == nil && resp != nil && resp.Lease != nil {
			propertyID = resp.Lease.PropertyID
			if resp.Lease.RenterID != nil {
				renterID = *resp.Lease.RenterID
			}
		}
	}

	var event sharedDomain.DomainEvent
	switch m.Direction {
	case domain.MoveDirectionIn:
		event = domain.TenantMoveInEvent{
			LeaseID: m.LeaseID, PropertyID: propertyID, TenantID: renterID,
			MoveInDate: when, ProcessedBy: actorID, ProcessedAt: now,
		}
	case domain.MoveDirectionOut:
		event = domain.TenantMoveOutEvent{
			LeaseID: m.LeaseID, PropertyID: propertyID, TenantID: renterID,
			MoveOutDate: when, ProcessedBy: actorID, ProcessedAt: now,
		}
	default:
		return
	}
	if err := s.publisher.PublishEvent(ctx, event); err != nil && s.logger != nil {
		s.logger.Warn("move completion: event publish failed",
			sharedDomain.Field{Key: "lease_id", Value: m.LeaseID.String()},
			sharedDomain.Field{Key: "direction", Value: string(m.Direction)},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}

// SaveConditionReport upserts the entry/exit report for a handover.
func (s *MoveEventService) SaveConditionReport(ctx context.Context, tenantID, actorID sharedDomain.ID, moveEventIDStr string, req SaveConditionReportRequest) (ConditionReportResponse, error) {
	m, err := s.load(ctx, tenantID, moveEventIDStr)
	if err != nil {
		return ConditionReportResponse{}, err
	}
	kind := domain.ConditionReportKind(req.Kind)
	if kind != domain.ConditionReportEntry && kind != domain.ConditionReportExit {
		return ConditionReportResponse{}, moveInvalid("kind must be entry or exit")
	}
	signedBy, err := parseOptIDStr(req.SignedBy)
	if err != nil {
		return ConditionReportResponse{}, moveInvalid("invalid signed_by")
	}
	// sign=true signs as the current actor (server-side; FE need not know the id).
	if req.Sign && !actorID.IsEmpty() {
		a := actorID
		signedBy = &a
	}

	// Reuse the existing report of this kind if present (idempotent upsert).
	existing, err := s.repo.GetConditionReports(ctx, m.ID, tenantID)
	if err != nil {
		return ConditionReportResponse{}, err
	}
	rep := &domain.ConditionReport{MoveEventID: m.ID, Kind: kind, SignedBy: signedBy, Acceptance: req.Acceptance}
	now := s.now()
	for _, e := range existing {
		if e.Kind == kind {
			rep.ID = e.ID
			rep.CreatedAt = e.CreatedAt
			rep.CreatedBy = e.CreatedBy
			break
		}
	}
	if rep.ID.IsEmpty() {
		rep.ID = s.newID()
		rep.CreatedAt = now.UTC()
		rep.CreatedBy = actorID
	}
	if signedBy != nil {
		t := now.UTC()
		rep.SignedAt = &t
	}
	rep.TenantID = tenantID
	rep.UpdatedBy = actorID
	rep.UpdatedAt = now.UTC()
	for _, it := range req.Items {
		photos, perr := parseIDList(it.PhotoFileIDs)
		if perr != nil {
			return ConditionReportResponse{}, moveInvalid("invalid photo_file_ids")
		}
		rep.Items = append(rep.Items, domain.ConditionReportItem{
			Area: it.Area, Item: it.Item, Condition: it.Condition, Notes: it.Notes, PhotoFileIDs: photos,
		})
	}
	if err := s.repo.SaveConditionReport(ctx, rep); err != nil {
		return ConditionReportResponse{}, err
	}
	return toConditionReportResponse(rep), nil
}

// SignConditionReport records a party's (renter|agency) signature on the entry/exit
// report. The report of that kind must already exist (save the inspection first).
// Typed acknowledgement requires a signatory_name; drawn/uploaded attach a file.
func (s *MoveEventService) SignConditionReport(ctx context.Context, tenantID, actorID sharedDomain.ID, moveEventIDStr string, req SignConditionReportRequest) (ConditionReportResponse, error) {
	m, err := s.load(ctx, tenantID, moveEventIDStr)
	if err != nil {
		return ConditionReportResponse{}, err
	}
	kind := domain.ConditionReportKind(req.Kind)
	if kind != domain.ConditionReportEntry && kind != domain.ConditionReportExit {
		return ConditionReportResponse{}, moveInvalid("kind must be entry or exit")
	}
	role := domain.SignatureRole(req.Role)
	if role != domain.SignatureRoleRenter && role != domain.SignatureRoleAgency {
		return ConditionReportResponse{}, moveInvalid("role must be renter or agency")
	}
	method := domain.SignatureMethod(req.Method)
	if method == "" {
		method = domain.SignatureMethodTyped
	}
	switch method {
	case domain.SignatureMethodTyped, domain.SignatureMethodDrawn, domain.SignatureMethodUploadedPDF, domain.SignatureMethodESign:
	default:
		return ConditionReportResponse{}, moveInvalid("invalid signature method")
	}
	fileID, err := parseOptIDStr(req.SignatureFileID)
	if err != nil {
		return ConditionReportResponse{}, moveInvalid("invalid signature_file_id")
	}
	if method == domain.SignatureMethodTyped && strings.TrimSpace(req.SignatoryName) == "" {
		return ConditionReportResponse{}, moveInvalid("signatory_name is required for a typed signature")
	}
	if (method == domain.SignatureMethodDrawn || method == domain.SignatureMethodUploadedPDF) && fileID == nil {
		return ConditionReportResponse{}, moveInvalid("signature_file_id is required for a drawn or uploaded signature")
	}

	reports, err := s.repo.GetConditionReports(ctx, m.ID, tenantID)
	if err != nil {
		return ConditionReportResponse{}, err
	}
	var target *domain.ConditionReport
	for _, r := range reports {
		if r.Kind == kind {
			target = r
			break
		}
	}
	if target == nil {
		return ConditionReportResponse{}, moveInvalid("no %s report to sign — save the inspection first", req.Kind)
	}

	now := s.now().UTC()
	sig := &domain.ConditionReportSignature{
		ConditionReportID: target.ID,
		Role:              role,
		Method:            method,
		SignatoryName:     strings.TrimSpace(req.SignatoryName),
		SignatureFileID:   fileID,
		SignedAt:          &now,
	}
	sig.ID = s.newID()
	sig.TenantID = tenantID
	sig.CreatedBy = actorID
	sig.CreatedAt = now
	if !actorID.IsEmpty() {
		a := actorID
		sig.SignedBy = &a
	}
	if err := s.repo.UpsertConditionReportSignature(ctx, sig); err != nil {
		return ConditionReportResponse{}, err
	}

	// Reload so the response carries the full signature set.
	reports, err = s.repo.GetConditionReports(ctx, m.ID, tenantID)
	if err != nil {
		return ConditionReportResponse{}, err
	}
	for _, r := range reports {
		if r.Kind == kind {
			return toConditionReportResponse(r), nil
		}
	}
	return toConditionReportResponse(target), nil
}

// ── Renter-portal (own-scoped) ─────────────────────────────────────────────────

// ErrMoveEventForbidden is returned when a renter accesses a move event that is
// not on one of their own leases.
var ErrMoveEventForbidden = errors.New("move event not owned by renter")

// renterOwns reports whether the move event is on a lease belonging to renterID.
// Requires the lease gateway (wired via WithLeaseActivator).
func (s *MoveEventService) renterOwns(ctx context.Context, tenantID, renterID sharedDomain.ID, m *domain.MoveEvent) (bool, error) {
	if s.lease == nil {
		return false, fmt.Errorf("lease gateway unavailable")
	}
	resp, err := s.lease.GetLease(ctx, m.LeaseID, tenantID)
	if err != nil || resp == nil || resp.Lease == nil {
		return false, err
	}
	return resp.Lease.RenterID != nil && resp.Lease.RenterID.String() == renterID.String(), nil
}

// loadOwned loads a move event and asserts the renter owns it.
func (s *MoveEventService) loadOwned(ctx context.Context, tenantID, renterID sharedDomain.ID, idStr string) (*domain.MoveEvent, error) {
	m, err := s.load(ctx, tenantID, idStr)
	if err != nil {
		return nil, err
	}
	owned, err := s.renterOwns(ctx, tenantID, renterID, m)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrMoveEventForbidden
	}
	return m, nil
}

// ListForRenter returns the renter's own handovers (scoped to their leases).
func (s *MoveEventService) ListForRenter(ctx context.Context, tenantID, renterID sharedDomain.ID, direction, status string, page, pageSize int) (ListMoveEventsResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	f := domain.MoveEventFilter{RenterID: &renterID, Limit: pageSize, Offset: (page - 1) * pageSize}
	if direction != "" {
		d := domain.MoveDirection(direction)
		f.Direction = &d
	}
	if status != "" {
		st := domain.MoveStatus(status)
		f.Status = &st
	}
	events, total, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return ListMoveEventsResponse{}, err
	}
	items := make([]MoveEventResponse, 0, len(events))
	for _, m := range events {
		items = append(items, toMoveEventResponse(m))
	}
	return ListMoveEventsResponse{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetForRenter returns a handover with its artifacts, own-scoped.
func (s *MoveEventService) GetForRenter(ctx context.Context, tenantID, renterID sharedDomain.ID, idStr string) (MoveEventDetailResponse, error) {
	if _, err := s.loadOwned(ctx, tenantID, renterID, idStr); err != nil {
		return MoveEventDetailResponse{}, err
	}
	return s.Get(ctx, tenantID, idStr)
}

// SaveConditionReportForRenter records the renter's own exit/entry inspection.
func (s *MoveEventService) SaveConditionReportForRenter(ctx context.Context, tenantID, renterID, actorID sharedDomain.ID, idStr string, req SaveConditionReportRequest) (ConditionReportResponse, error) {
	if _, err := s.loadOwned(ctx, tenantID, renterID, idStr); err != nil {
		return ConditionReportResponse{}, err
	}
	// A renter never signs via the save path — only via the explicit sign action.
	req.Sign = false
	req.SignedBy = nil
	return s.SaveConditionReport(ctx, tenantID, actorID, idStr, req)
}

// SignConditionReportForRenter records the renter's own signature (role forced to renter).
func (s *MoveEventService) SignConditionReportForRenter(ctx context.Context, tenantID, renterID, actorID sharedDomain.ID, idStr string, req SignConditionReportRequest) (ConditionReportResponse, error) {
	if _, err := s.loadOwned(ctx, tenantID, renterID, idStr); err != nil {
		return ConditionReportResponse{}, err
	}
	req.Role = string(domain.SignatureRoleRenter)
	return s.SignConditionReport(ctx, tenantID, actorID, idStr, req)
}

// AddMeterReading records one reading.
func (s *MoveEventService) AddMeterReading(ctx context.Context, tenantID, actorID sharedDomain.ID, moveEventIDStr string, req MeterReadingRequest) (MeterReadingResponse, error) {
	m, err := s.load(ctx, tenantID, moveEventIDStr)
	if err != nil {
		return MeterReadingResponse{}, err
	}
	if req.Utility == "" {
		return MeterReadingResponse{}, moveInvalid("utility is required")
	}
	readAt, err := parseOptTime(req.ReadAt)
	if err != nil {
		return MeterReadingResponse{}, moveInvalid("read_at must be RFC3339 or YYYY-MM-DD")
	}
	photo, err := parseOptIDStr(req.PhotoFileID)
	if err != nil {
		return MeterReadingResponse{}, moveInvalid("invalid photo_file_id")
	}
	now := s.now()
	reading := &domain.MeterReading{MoveEventID: m.ID, Utility: req.Utility, Value: req.Value, Unit: req.Unit, ReadAt: readAt, PhotoFileID: photo}
	reading.ID = s.newID()
	reading.TenantID = tenantID
	reading.CreatedBy = actorID
	reading.UpdatedBy = actorID
	reading.CreatedAt = now.UTC()
	reading.UpdatedAt = now.UTC()
	if err := s.repo.AddMeterReading(ctx, reading); err != nil {
		return MeterReadingResponse{}, err
	}
	return toMeterReadingResponse(reading), nil
}

// AddKeyCustody records one key handover/return.
func (s *MoveEventService) AddKeyCustody(ctx context.Context, tenantID, actorID sharedDomain.ID, moveEventIDStr string, req KeyCustodyRequest) (KeyCustodyResponse, error) {
	m, err := s.load(ctx, tenantID, moveEventIDStr)
	if err != nil {
		return KeyCustodyResponse{}, err
	}
	action := domain.KeyAction(req.Action)
	if action != domain.KeyActionHandedOver && action != domain.KeyActionReturned {
		return KeyCustodyResponse{}, moveInvalid("action must be handed_over or returned")
	}
	holder, err := parseOptIDStr(req.HolderID)
	if err != nil {
		return KeyCustodyResponse{}, moveInvalid("invalid holder_id")
	}
	occurredAt, err := parseOptTime(req.OccurredAt)
	if err != nil {
		return KeyCustodyResponse{}, moveInvalid("occurred_at must be RFC3339 or YYYY-MM-DD")
	}
	count := req.Count
	if count < 1 {
		count = 1
	}
	now := s.now()
	k := &domain.KeyCustody{MoveEventID: m.ID, Label: req.Label, Count: count, HolderID: holder, Action: action, OccurredAt: occurredAt}
	k.ID = s.newID()
	k.TenantID = tenantID
	k.CreatedBy = actorID
	k.UpdatedBy = actorID
	k.CreatedAt = now.UTC()
	k.UpdatedAt = now.UTC()
	if err := s.repo.AddKeyCustody(ctx, k); err != nil {
		return KeyCustodyResponse{}, err
	}
	return toKeyCustodyResponse(k), nil
}

func (s *MoveEventService) load(ctx context.Context, tenantID sharedDomain.ID, idStr string) (*domain.MoveEvent, error) {
	id, err := sharedDomain.ParseID(idStr)
	if err != nil || id.IsEmpty() {
		return nil, moveInvalid("invalid move event id")
	}
	m, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrMoveEventNotFound
	}
	return m, nil
}

func applyMoveEdits(m *domain.MoveEvent, req UpdateMoveEventRequest) error {
	if req.ScheduledAt != nil {
		t, err := parseOptTime(req.ScheduledAt)
		if err != nil {
			return fmt.Errorf("scheduled_at must be RFC3339 or YYYY-MM-DD")
		}
		m.ScheduledAt = t
	}
	if req.AssigneeID != nil {
		a, err := parseOptIDStr(req.AssigneeID)
		if err != nil {
			return fmt.Errorf("invalid assignee_id")
		}
		m.AssigneeID = a
	}
	if req.Notes != nil {
		m.Notes = *req.Notes
	}
	return nil
}

// ── mapping + parsing helpers ────────────────────────────────────────────────

const moveTimeLayout = "2006-01-02"

func parseOptTime(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	if t, err := time.Parse(time.RFC3339, *s); err == nil {
		u := t.UTC()
		return &u, nil
	}
	t, err := time.Parse(moveTimeLayout, *s)
	if err != nil {
		return nil, err
	}
	u := t.UTC()
	return &u, nil
}

func parseOptIDStr(s *string) (*sharedDomain.ID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func parseIDList(ss []string) ([]sharedDomain.ID, error) {
	out := make([]sharedDomain.ID, 0, len(ss))
	for _, s := range ss {
		if s == "" {
			continue
		}
		id, err := sharedDomain.ParseID(s)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func fmtOptTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func optIDString(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	s := id.String()
	return &s
}

func idListStrings(ids []sharedDomain.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

func toMoveEventResponse(m *domain.MoveEvent) MoveEventResponse {
	return MoveEventResponse{
		ID:               m.ID.String(),
		LeaseID:          m.LeaseID.String(),
		Direction:        string(m.Direction),
		Status:           string(m.Status),
		ScheduledAt:      fmtOptTime(m.ScheduledAt),
		StartedAt:        fmtOptTime(m.StartedAt),
		CompletedAt:      fmtOptTime(m.CompletedAt),
		AssigneeID:       optIDString(m.AssigneeID),
		Notes:            m.Notes,
		RenterName:       m.RenterName,
		RenterSalutation: m.RenterSalutation,
		PropertyTitle:    m.PropertyTitle,
		CreatedAt:        m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        m.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toConditionReportResponse(r *domain.ConditionReport) ConditionReportResponse {
	resp := ConditionReportResponse{
		ID: r.ID.String(), MoveEventID: r.MoveEventID.String(), Kind: string(r.Kind),
		SignedBy: optIDString(r.SignedBy), SignedAt: fmtOptTime(r.SignedAt), Acceptance: r.Acceptance,
		Items: []ConditionItemDTO{},
	}
	for _, it := range r.Items {
		resp.Items = append(resp.Items, ConditionItemDTO{
			ID: it.ID.String(), Area: it.Area, Item: it.Item, Condition: it.Condition, Notes: it.Notes,
			PhotoFileIDs: idListStrings(it.PhotoFileIDs),
		})
	}
	resp.Signatures = []ConditionSignatureResponse{}
	for _, sig := range r.Signatures {
		resp.Signatures = append(resp.Signatures, ConditionSignatureResponse{
			ID: sig.ID.String(), Role: string(sig.Role), Method: string(sig.Method),
			SignatoryName: sig.SignatoryName, SignedBy: optIDString(sig.SignedBy),
			SignatureFileID: optIDString(sig.SignatureFileID), SignedAt: fmtOptTime(sig.SignedAt),
		})
	}
	return resp
}

func toMeterReadingResponse(m *domain.MeterReading) MeterReadingResponse {
	return MeterReadingResponse{ID: m.ID.String(), Utility: m.Utility, Value: m.Value, Unit: m.Unit, ReadAt: fmtOptTime(m.ReadAt), PhotoID: optIDString(m.PhotoFileID)}
}

func toKeyCustodyResponse(k *domain.KeyCustody) KeyCustodyResponse {
	return KeyCustodyResponse{ID: k.ID.String(), Label: k.Label, Count: k.Count, HolderID: optIDString(k.HolderID), Action: string(k.Action), OccurredAt: fmtOptTime(k.OccurredAt)}
}
