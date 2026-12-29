package services

// PaymentExceptionService is the Payment Center's "Approvals and exceptions" queue
// (docs/proposals/agency/payments/owner-funds-before-payout.md §4): everything about paying out
// that needs a person. Items are worked out on read from advances, disbursements and the owner funds
// read model, so the queue always agrees with the other tabs; only who handles each item is stored.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Kinds of item in the queue.
const (
	PaymentExceptionAdvanceApproval  = "advance_approval"  // an advance waits for the agency owner
	PaymentExceptionRecoveryPlan     = "recovery_plan"     // a recovery plan waits for the agency owner
	PaymentExceptionSignature        = "signature"         // a disbursement waits for its signature
	PaymentExceptionMissingBank      = "missing_bank"      // a bank transfer has no bank details
	PaymentExceptionFailedPayment    = "failed_payment"    // a payment failed recently
	PaymentExceptionWaitingClearance = "waiting_clearance" // an owner's money is not cleared yet
	PaymentExceptionOwesAgency       = "owes_agency"       // an owner owes the agency
	PaymentExceptionStatementLine    = "statement_line"    // an imported statement line to sort out
	PaymentExceptionPayoutHeld       = "payout_held"       // an owner's payouts are held (succession not cleared)
)

// Groups of the queue. Approvals and exceptions need someone to act; monitoring items (owners who owe
// the agency, money not cleared yet) resolve themselves as rent comes in, so they are shown apart and
// left out of the counts and of My Work unless someone takes one on.
const (
	PaymentExceptionGroupApproval   = "approval"
	PaymentExceptionGroupException  = "exception"
	PaymentExceptionGroupMonitoring = "monitoring"
)

// PaymentExceptionGroup is the group a kind belongs to.
func PaymentExceptionGroup(kind string) string {
	switch kind {
	case PaymentExceptionAdvanceApproval, PaymentExceptionRecoveryPlan, PaymentExceptionSignature:
		return PaymentExceptionGroupApproval
	case PaymentExceptionMissingBank, PaymentExceptionFailedPayment, PaymentExceptionStatementLine, PaymentExceptionPayoutHeld:
		return PaymentExceptionGroupException
	default:
		return PaymentExceptionGroupMonitoring
	}
}

var paymentExceptionKinds = map[string]bool{
	PaymentExceptionAdvanceApproval: true, PaymentExceptionRecoveryPlan: true, PaymentExceptionSignature: true, PaymentExceptionMissingBank: true,
	PaymentExceptionFailedPayment: true, PaymentExceptionWaitingClearance: true, PaymentExceptionOwesAgency: true,
	PaymentExceptionStatementLine: true, PaymentExceptionPayoutHeld: true,
}

// failedPaymentWindow is how long a failed payment stays in the queue.
const failedPaymentWindow = 60 * 24 * time.Hour

// PaymentException is one item of the queue. Key ("<kind>:<entity_id>") identifies it for assignment.
type PaymentException struct {
	Key             string     `json:"key"`
	Kind            string     `json:"kind"`
	Group           string     `json:"group"`
	EntityID        string     `json:"entity_id"`
	PayeeType       string     `json:"payee_type"`
	PayeeID         string     `json:"payee_id"`
	PayeeName       string     `json:"payee_name"`
	PayeeSalutation string     `json:"payee_salutation,omitempty"`
	Amount          int64      `json:"amount"`
	Currency        string     `json:"currency"`
	Since           *time.Time `json:"since"`
	Reference       string     `json:"reference"`
	BatchID         *string    `json:"batch_id"`
	Detail          string     `json:"detail"`
	// Description and Category are a statement line's text and the cost category the import suggested.
	Description  string  `json:"description,omitempty"`
	Category     string  `json:"category,omitempty"`
	AssigneeID   *string `json:"assignee_id"`
	AssigneeName string  `json:"assignee_name"`
	// Note is a free-text note on the item, with who wrote it and when.
	Note   string     `json:"note"`
	NoteBy string     `json:"note_by"`
	NoteAt *time.Time `json:"note_at"`
	// Resolution is "resolved" or "dismissed" while the item still has the amount it had then;
	// such an item is closed. A changed amount opens it again.
	Resolution string     `json:"resolution,omitempty"`
	ResolvedBy string     `json:"resolved_by,omitempty"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// PaymentExceptionList is the queue with a count per kind and per group. ActionTotal counts the items
// that need someone (approvals and exceptions); OwedTotal is what owners owe the agency (minor units).
type PaymentExceptionList struct {
	Items       []PaymentException `json:"items"`
	Counts      map[string]int     `json:"counts"`
	GroupCounts map[string]int     `json:"group_counts"`
	Total       int                `json:"total"`
	ActionTotal int                `json:"action_total"`
	OwedTotal   int64              `json:"owed_total"`
	Currency    string             `json:"currency"`
	// ClosedTotal counts items resolved or dismissed (not in the other counts).
	ClosedTotal int `json:"closed_total"`
}

// PaymentExceptionState is what is stored for an item: who handles it, its note, its resolution.
type PaymentExceptionState struct {
	AssigneeID     string
	AssigneeName   string
	Note           string
	NoteBy         string
	NoteAt         *time.Time
	Resolution     string
	ResolvedAmount *int64
	ResolvedBy     string
	ResolvedAt     *time.Time
}

// Item resolutions.
const (
	PaymentExceptionResolved  = "resolved"
	PaymentExceptionDismissed = "dismissed"
)

const maxPaymentExceptionNote = 1000

// PaymentExceptionStore reads the records behind the queue and stores assignments. Implemented by
// *repositories.PaymentExceptionRepository.
type PaymentExceptionStore interface {
	ListRecords(ctx context.Context, tenantID sharedDomain.ID, failedSince time.Time) ([]PaymentException, error)
	ListStates(ctx context.Context, tenantID sharedDomain.ID) (map[string]PaymentExceptionState, error)
	Assign(ctx context.Context, tenantID sharedDomain.ID, key string, assigneeID, assignedBy sharedDomain.ID) error
	Unassign(ctx context.Context, tenantID sharedDomain.ID, key string) error
	SetNote(ctx context.Context, tenantID sharedDomain.ID, key, note string, by sharedDomain.ID) error
	// SetResolution records a resolution at an amount; an empty resolution reopens the item.
	SetResolution(ctx context.Context, tenantID sharedDomain.ID, key, resolution string, amount int64, by sharedDomain.ID) error
}

// PaymentExceptionService builds the queue and records who handles each item.
type PaymentExceptionService struct {
	store PaymentExceptionStore
	funds batchFundsLister
	holds HeldPayeeLister // nil-safe
	now   func() time.Time
}

// HeldPayee is an owner whose payouts are held, with the reason (succession_not_verified,
// representative_not_verified).
type HeldPayee struct {
	OwnerID sharedDomain.ID
	Label   string
	Reason  string
}

// HeldPayeeLister lists the owners whose payouts are held (owner module: successions not cleared).
type HeldPayeeLister interface {
	HeldPayees(ctx context.Context, tenantID sharedDomain.ID) ([]HeldPayee, error)
}

// SetHeldPayeeLister wires the owners whose payouts are held, listed as payout_held items.
func (s *PaymentExceptionService) SetHeldPayeeLister(l HeldPayeeLister) {
	s.holds = l
}

// NewPaymentExceptionService wires the service.
func NewPaymentExceptionService(store PaymentExceptionStore, funds batchFundsLister) *PaymentExceptionService {
	return &PaymentExceptionService{store: store, funds: funds, now: time.Now}
}

// PaymentExceptionFilter narrows the queue: to one person's items, to one kind, or to one group.
type PaymentExceptionFilter struct {
	AssigneeID *sharedDomain.ID
	Kind       string
	Group      string
	// Closed lists the resolved and dismissed items instead of the open ones.
	Closed bool
}

// List returns the queue, oldest first; counts cover the whole queue whatever the filter.
func (s *PaymentExceptionService) List(ctx context.Context, tenantID sharedDomain.ID, filter PaymentExceptionFilter) (*PaymentExceptionList, error) {
	items, err := s.store.ListRecords(ctx, tenantID, s.now().UTC().Add(-failedPaymentWindow))
	if err != nil {
		return nil, fmt.Errorf("payment exceptions: %w", err)
	}
	funds, err := s.funds.List(ctx, tenantID, nil)
	if err != nil {
		return nil, fmt.Errorf("owner funds: %w", err)
	}
	for _, o := range funds.Owners {
		item := PaymentException{EntityID: o.OwnerID, PayeeType: "owner", PayeeID: o.OwnerID, PayeeName: o.OwnerName, PayeeSalutation: o.OwnerSalutation, Currency: o.Currency}
		switch o.Status {
		case OwnerFundsStatusWaitingClearance:
			item.Kind, item.Amount = PaymentExceptionWaitingClearance, o.NotCleared
		case OwnerFundsStatusOwesAgency:
			// What is owed now: a debt on a recovery plan only counts for the instalments due.
			item.Kind, item.Amount = PaymentExceptionOwesAgency, -(o.Balance + o.Deferred)
		default:
			continue
		}
		items = append(items, item)
	}
	held, err := s.heldItems(ctx, tenantID, funds)
	if err != nil {
		return nil, err
	}
	items = append(items, held...)

	states, err := s.store.ListStates(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("payment exception states: %w", err)
	}
	out := &PaymentExceptionList{Items: []PaymentException{}, Counts: map[string]int{}, GroupCounts: map[string]int{}, Currency: "XOF"}
	for _, item := range items {
		item.Key = item.Kind + ":" + item.EntityID
		item.Group = PaymentExceptionGroup(item.Kind)
		closed := false
		if st, ok := states[item.Key]; ok {
			if st.AssigneeID != "" {
				id := st.AssigneeID
				item.AssigneeID, item.AssigneeName = &id, st.AssigneeName
			}
			item.Note, item.NoteBy, item.NoteAt = st.Note, st.NoteBy, st.NoteAt
			if st.Resolution != "" && st.ResolvedAmount != nil && *st.ResolvedAmount == item.Amount {
				closed = true
				item.Resolution, item.ResolvedBy, item.ResolvedAt = st.Resolution, st.ResolvedBy, st.ResolvedAt
			}
		}
		if closed {
			out.ClosedTotal++
			if filter.Closed {
				out.Items = append(out.Items, item)
			}
			continue
		}
		if filter.Closed {
			continue
		}
		out.Counts[item.Kind]++
		out.GroupCounts[item.Group]++
		out.Total++
		if item.Group != PaymentExceptionGroupMonitoring {
			out.ActionTotal++
		}
		if item.Kind == PaymentExceptionOwesAgency {
			out.OwedTotal += item.Amount
			if item.Currency != "" {
				out.Currency = item.Currency
			}
		}
		if filter.Kind != "" && item.Kind != filter.Kind {
			continue
		}
		if filter.Group != "" && item.Group != filter.Group {
			continue
		}
		if filter.AssigneeID != nil && (item.AssigneeID == nil || *item.AssigneeID != filter.AssigneeID.String()) {
			continue
		}
		out.Items = append(out.Items, item)
	}
	sort.SliceStable(out.Items, func(i, j int) bool {
		a, b := out.Items[i].Since, out.Items[j].Since
		if (a == nil) != (b == nil) {
			return a != nil // dated items first, oldest first
		}
		return a != nil && a.Before(*b)
	})
	return out, nil
}

// heldItems lists the owners whose payouts are held, each with its balance (what waits to be paid) and
// the reason as detail.
func (s *PaymentExceptionService) heldItems(ctx context.Context, tenantID sharedDomain.ID, funds *OwnerFundsList) ([]PaymentException, error) {
	if s.holds == nil {
		return nil, nil
	}
	held, err := s.holds.HeldPayees(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("held payouts: %w", err)
	}
	out := make([]PaymentException, 0, len(held))
	for _, h := range held {
		item := PaymentException{Kind: PaymentExceptionPayoutHeld, EntityID: h.OwnerID.String(), PayeeType: "owner",
			PayeeID: h.OwnerID.String(), PayeeName: h.Label, Detail: h.Reason}
		for _, o := range funds.Owners {
			if o.OwnerID == h.OwnerID.String() {
				item.Currency, item.PayeeName = o.Currency, o.OwnerName
				if o.Balance > 0 {
					item.Amount = o.Balance
				}
				break
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func validExceptionKey(key string) error {
	kind, id, ok := strings.Cut(key, ":")
	if !ok || !paymentExceptionKinds[kind] {
		return sharedDomain.NewDomainError("invalid_exception_key", "unknown approvals and exceptions item")
	}
	if _, err := sharedDomain.ParseID(id); err != nil {
		return sharedDomain.NewDomainError("invalid_exception_key", "unknown approvals and exceptions item")
	}
	return nil
}

// Note sets the item's note (empty clears it).
func (s *PaymentExceptionService) Note(ctx context.Context, tenantID, actorID sharedDomain.ID, key, note string) error {
	if err := validExceptionKey(key); err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > maxPaymentExceptionNote {
		return sharedDomain.NewDomainError("exception_note_too_long", fmt.Sprintf("a note takes at most %d characters", maxPaymentExceptionNote))
	}
	return s.store.SetNote(ctx, tenantID, key, note, actorID)
}

// Resolve closes an item as resolved or dismissed at its current amount; "" reopens it. An item that
// is no longer in the queue cannot be closed.
func (s *PaymentExceptionService) Resolve(ctx context.Context, tenantID, actorID sharedDomain.ID, key, resolution string) error {
	if err := validExceptionKey(key); err != nil {
		return err
	}
	if strings.HasPrefix(key, PaymentExceptionStatementLine+":") {
		// Closing it without sorting it out would leave the money charged to no one.
		return sharedDomain.NewDomainError("statement_line_needs_sorting", "sort out this statement line instead")
	}
	switch resolution {
	case "":
		return s.store.SetResolution(ctx, tenantID, key, "", 0, actorID)
	case PaymentExceptionResolved, PaymentExceptionDismissed:
	default:
		return sharedDomain.NewDomainError("invalid_exception_resolution", "resolution must be resolved or dismissed")
	}
	list, err := s.List(ctx, tenantID, PaymentExceptionFilter{})
	if err != nil {
		return err
	}
	for _, item := range list.Items {
		if item.Key == key {
			return s.store.SetResolution(ctx, tenantID, key, resolution, item.Amount, actorID)
		}
	}
	return sharedDomain.NewDomainError("exception_not_open", "this item is not open in the approvals and exceptions queue")
}

// Assign gives an item to someone; a nil assignee takes it back to the agency queue.
func (s *PaymentExceptionService) Assign(ctx context.Context, tenantID, actorID sharedDomain.ID, key string, assigneeID *sharedDomain.ID) error {
	if err := validExceptionKey(key); err != nil {
		return err
	}
	if assigneeID == nil {
		return s.store.Unassign(ctx, tenantID, key)
	}
	return s.store.Assign(ctx, tenantID, key, *assigneeID, actorID)
}
