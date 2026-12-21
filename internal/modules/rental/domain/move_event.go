package domain

import (
	"context"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// move_event.go — the Move-ins/Move-outs (handover) aggregate.
//
// A MoveEvent is one handover for a lease (move_in | move_out) with a small
// lifecycle. It owns the handover artifacts: a ConditionReport (etat des lieux)
// with line items, MeterReadings, and KeyCustody records. Modeled as its own
// aggregate rather than bloating LeaseStatus (which has no handover states).
// A completed move_in gates lease activation; a completed move_out gates deposit
// settlement (wired in later increments).

// MoveDirection is which end of the lease the handover is for.
type MoveDirection string

const (
	MoveDirectionIn  MoveDirection = "move_in"
	MoveDirectionOut MoveDirection = "move_out"
)

// ValidMoveDirection reports whether d is a known direction.
func ValidMoveDirection(d MoveDirection) bool {
	return d == MoveDirectionIn || d == MoveDirectionOut
}

// MoveStatus is the handover lifecycle state.
type MoveStatus string

const (
	MoveStatusScheduled      MoveStatus = "scheduled"
	MoveStatusInProgress     MoveStatus = "in_progress"
	MoveStatusInspectionDone MoveStatus = "inspection_done"
	MoveStatusCompleted      MoveStatus = "completed"
	MoveStatusCancelled      MoveStatus = "cancelled"
)

// MoveEvent is the handover aggregate.
type MoveEvent struct {
	sharedDomain.BaseEntity

	LeaseID     sharedDomain.ID  `json:"lease_id"`
	Direction   MoveDirection    `json:"direction"`
	Status      MoveStatus       `json:"status"`
	ScheduledAt *time.Time       `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time       `json:"started_at,omitempty"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`
	AssigneeID  *sharedDomain.ID `json:"assignee_id,omitempty"`
	Notes       string           `json:"notes"`

	// Display-only, populated by the list reader's join (not persisted) so the
	// queue can show who/where without an N+1 fetch.
	RenterName string `json:"renter_name,omitempty"`
	// RenterSalutation is the renter's title code; empty for a company.
	RenterSalutation string `json:"renter_salutation,omitempty"`
	PropertyTitle    string `json:"property_title,omitempty"`
}

// NewMoveEvent builds and validates a scheduled handover.
func NewMoveEvent(
	id, tenantID, leaseID, createdBy sharedDomain.ID,
	direction MoveDirection,
	scheduledAt *time.Time,
	assigneeID *sharedDomain.ID,
	notes string,
	now time.Time,
) (*MoveEvent, error) {
	if leaseID.IsEmpty() {
		return nil, fmt.Errorf("move event requires a lease")
	}
	if !ValidMoveDirection(direction) {
		return nil, fmt.Errorf("invalid move direction %q", direction)
	}
	m := &MoveEvent{
		LeaseID:     leaseID,
		Direction:   direction,
		Status:      MoveStatusScheduled,
		ScheduledAt: scheduledAt,
		AssigneeID:  assigneeID,
		Notes:       notes,
	}
	m.ID = id
	m.TenantID = tenantID
	m.CreatedBy = createdBy
	m.UpdatedBy = createdBy
	m.CreatedAt = now.UTC()
	m.UpdatedAt = now.UTC()
	return m, nil
}

// IsTerminal reports whether the handover has reached an end state.
func (m *MoveEvent) IsTerminal() bool {
	return m.Status == MoveStatusCompleted || m.Status == MoveStatusCancelled
}

// Start moves a scheduled handover into progress.
func (m *MoveEvent) Start(by sharedDomain.ID, now time.Time) error {
	if m.Status != MoveStatusScheduled {
		return fmt.Errorf("cannot start a %s move event", m.Status)
	}
	m.Status = MoveStatusInProgress
	t := now.UTC()
	m.StartedAt = &t
	m.touch(by, now)
	return nil
}

// CompleteInspection marks the condition report captured.
func (m *MoveEvent) CompleteInspection(by sharedDomain.ID, now time.Time) error {
	if m.Status != MoveStatusInProgress {
		return fmt.Errorf("cannot complete inspection from %s", m.Status)
	}
	m.Status = MoveStatusInspectionDone
	m.touch(by, now)
	return nil
}

// Complete finalizes the handover (keys + meters recorded). Allowed from
// in_progress or inspection_done so a handover without a formal inspection step
// can still complete.
func (m *MoveEvent) Complete(by sharedDomain.ID, now time.Time) error {
	if m.Status != MoveStatusInProgress && m.Status != MoveStatusInspectionDone {
		return fmt.Errorf("cannot complete a %s move event", m.Status)
	}
	m.Status = MoveStatusCompleted
	t := now.UTC()
	m.CompletedAt = &t
	m.touch(by, now)
	return nil
}

// Cancel voids a non-terminal handover.
func (m *MoveEvent) Cancel(by sharedDomain.ID, now time.Time) error {
	if m.IsTerminal() {
		return fmt.Errorf("move event is already %s", m.Status)
	}
	m.Status = MoveStatusCancelled
	m.touch(by, now)
	return nil
}

func (m *MoveEvent) touch(by sharedDomain.ID, now time.Time) {
	m.UpdatedBy = by
	m.UpdatedAt = now.UTC()
}

// ── Handover artifacts ───────────────────────────────────────────────────────

// ConditionReportKind distinguishes the entry (move-in) from the exit (move-out) report.
type ConditionReportKind string

const (
	ConditionReportEntry ConditionReportKind = "entry"
	ConditionReportExit  ConditionReportKind = "exit"
)

// ConditionReport is an etat des lieux for a handover, with its line items.
type ConditionReport struct {
	sharedDomain.BaseEntity

	MoveEventID sharedDomain.ID       `json:"move_event_id"`
	Kind        ConditionReportKind   `json:"kind"`
	SignedBy    *sharedDomain.ID      `json:"signed_by,omitempty"`
	SignedAt    *time.Time            `json:"signed_at,omitempty"`
	Acceptance  map[string]any        `json:"acceptance,omitempty"`
	Items       []ConditionReportItem `json:"items"`
	// Signatures are the going-forward two-party (renter + agency) signatures.
	// The single SignedBy/SignedAt above is kept for back-compat.
	Signatures []ConditionReportSignature `json:"signatures"`
}

// SignatureRole is the signing party on a condition report.
type SignatureRole string

const (
	SignatureRoleRenter SignatureRole = "renter"
	SignatureRoleAgency SignatureRole = "agency"
)

// SignatureMethod is how a party signed. Typed acknowledgement is the baseline;
// drawn (on-device image) / uploaded_pdf (printed, signed, scanned) attach a file;
// esign is a later third-party method.
type SignatureMethod string

const (
	SignatureMethodTyped       SignatureMethod = "typed"
	SignatureMethodDrawn       SignatureMethod = "drawn"
	SignatureMethodUploadedPDF SignatureMethod = "uploaded_pdf"
	SignatureMethodESign       SignatureMethod = "esign"
)

// ConditionReportSignature is one party's signature on a condition report.
type ConditionReportSignature struct {
	sharedDomain.BaseEntity

	ConditionReportID sharedDomain.ID  `json:"condition_report_id"`
	Role              SignatureRole    `json:"role"`
	Method            SignatureMethod  `json:"method"`
	SignatoryName     string           `json:"signatory_name"`
	SignedBy          *sharedDomain.ID `json:"signed_by,omitempty"`
	SignatureFileID   *sharedDomain.ID `json:"signature_file_id,omitempty"`
	SignedAt          *time.Time       `json:"signed_at,omitempty"`
}

// ConditionReportItem is one room/item line of a condition report.
type ConditionReportItem struct {
	ID           sharedDomain.ID   `json:"id"`
	Area         string            `json:"area"`
	Item         string            `json:"item"`
	Condition    string            `json:"condition"`
	Notes        string            `json:"notes"`
	PhotoFileIDs []sharedDomain.ID `json:"photo_file_ids"`
}

// MeterReading is a utility meter reading captured at a handover.
type MeterReading struct {
	sharedDomain.BaseEntity

	MoveEventID sharedDomain.ID  `json:"move_event_id"`
	Utility     string           `json:"utility"`
	Value       float64          `json:"value"`
	Unit        string           `json:"unit"`
	ReadAt      *time.Time       `json:"read_at,omitempty"`
	PhotoFileID *sharedDomain.ID `json:"photo_file_id,omitempty"`
}

// KeyAction is whether keys were handed over (move-in) or returned (move-out).
type KeyAction string

const (
	KeyActionHandedOver KeyAction = "handed_over"
	KeyActionReturned   KeyAction = "returned"
)

// KeyCustody is a key/badge inventory record for a handover.
type KeyCustody struct {
	sharedDomain.BaseEntity

	MoveEventID sharedDomain.ID  `json:"move_event_id"`
	Label       string           `json:"label"`
	Count       int              `json:"count"`
	HolderID    *sharedDomain.ID `json:"holder_id,omitempty"`
	Action      KeyAction        `json:"action"`
	OccurredAt  *time.Time       `json:"occurred_at,omitempty"`
}

// MoveEventFilter is the queue query for the operations workspace.
type MoveEventFilter struct {
	Direction *MoveDirection
	Status    *MoveStatus
	LeaseID   *sharedDomain.ID
	// RenterID scopes the list to move events on the given renter's leases
	// (renter-portal own-scoping). Nil = no renter filter (agency queue).
	RenterID *sharedDomain.ID
	From     *time.Time // scheduled_at >= From
	To       *time.Time // scheduled_at < To
	Limit    int
	Offset   int
}

// MoveEventSummary is the workspace KPI header (counts).
type MoveEventSummary struct {
	ScheduledMoveIns  int `json:"scheduled_move_ins"`
	ScheduledMoveOuts int `json:"scheduled_move_outs"`
	InProgress        int `json:"in_progress"`
	CompletedRecent   int `json:"completed_recent"` // completed in the last 30 days
	Overdue           int `json:"overdue"`          // scheduled in the past, not yet completed
}

// MoveEventRepository is the persistence port for the handover aggregate and its
// artifacts (RLS-fenced pilot pool, implemented in infrastructure/repositories).
type MoveEventRepository interface {
	Create(ctx context.Context, m *MoveEvent) error
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*MoveEvent, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter MoveEventFilter) ([]*MoveEvent, int64, error)
	Summary(ctx context.Context, tenantID sharedDomain.ID) (MoveEventSummary, error)
	Update(ctx context.Context, m *MoveEvent) error

	// Condition report (etat des lieux): upsert the report + replace its items.
	SaveConditionReport(ctx context.Context, r *ConditionReport) error
	GetConditionReports(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*ConditionReport, error)
	// UpsertConditionReportSignature records a party's signature (one per role per
	// report; re-signing updates in place).
	UpsertConditionReportSignature(ctx context.Context, sig *ConditionReportSignature) error

	// Meter readings + key custody.
	AddMeterReading(ctx context.Context, r *MeterReading) error
	GetMeterReadings(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*MeterReading, error)
	AddKeyCustody(ctx context.Context, k *KeyCustody) error
	GetKeyCustody(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*KeyCustody, error)
}
