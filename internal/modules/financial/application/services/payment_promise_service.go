package services

// PaymentPromiseService backs the arrears payment-promise endpoints — the first
// slice of arrears case management. A promise is a renter's recorded commitment
// to pay an overdue amount by a date; the service records, lists, fetches and
// resolves (mark_kept/cancel/edit) them. Daily automatic resolution lives in the
// River sweep (see PaymentPromiseEvaluator), not here.
//
//	GET    /api/v1/arrears/promises            — List
//	POST   /api/v1/arrears/promises            — Create
//	GET    /api/v1/arrears/promises/:id        — Get
//	PATCH  /api/v1/arrears/promises/:id        — Update (edit | mark_kept | cancel)

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ErrPromiseNotFound is returned when a promise id does not resolve within the tenant.
var ErrPromiseNotFound = errors.New("payment promise not found")

// ErrPromiseValidation wraps client-fixable errors (bad input, business-rule
// violations) so the handler can map them to 400 rather than 500.
var ErrPromiseValidation = errors.New("payment promise validation error")

// invalid wraps a client-side validation error.
func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrPromiseValidation}, args...)...)
}

// asValidation re-wraps a domain error (business-rule violation) as a validation error.
func asValidation(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrPromiseValidation, err.Error())
}

// promiseRepo is the persistence port (implemented by *repositories.PaymentPromiseRepository).
type promiseRepo interface {
	Create(ctx context.Context, promise *domain.PaymentPromise) error
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentPromise, error)
	ListByRenter(ctx context.Context, tenantID, renterID sharedDomain.ID, statuses []domain.PromiseStatus, limit, offset int) ([]*domain.PaymentPromise, int64, error)
	Update(ctx context.Context, promise *domain.PaymentPromise) error
}

// scopedOutstandingReader resolves a promise scope's unpaid outstanding (minor
// units) + currency (implemented by *repositories.ArrearsReader).
type scopedOutstandingReader interface {
	GetScopedOutstanding(ctx context.Context, tenantID, renterID sharedDomain.ID, leaseID, invoiceID *sharedDomain.ID) (int64, string, error)
}

// CreatePromiseRequest is the POST body (minor-units money, snake_case).
type CreatePromiseRequest struct {
	RenterID       string  `json:"renter_id"`
	LeaseID        *string `json:"lease_id,omitempty"`
	InvoiceID      *string `json:"invoice_id,omitempty"`
	PromisedAmount int64   `json:"promised_amount"` // minor units
	Currency       string  `json:"currency,omitempty"`
	PromisedDate   string  `json:"promised_date"` // YYYY-MM-DD
	Channel        string  `json:"channel,omitempty"`
	Notes          string  `json:"notes,omitempty"`
}

// UpdatePromiseRequest is the PATCH body. Action "mark_kept"/"cancel" forces a
// terminal state; empty action edits the given fields (non-terminal only).
type UpdatePromiseRequest struct {
	Action         string  `json:"action,omitempty"` // "mark_kept" | "cancel" | ""
	PromisedAmount *int64  `json:"promised_amount,omitempty"`
	PromisedDate   *string `json:"promised_date,omitempty"`
	Channel        *string `json:"channel,omitempty"`
	Notes          *string `json:"notes,omitempty"`
}

// PromiseResponse is the API shape (minor-units money + currency, like the
// arrears DTOs; dates as strings).
type PromiseResponse struct {
	ID                    string  `json:"id"`
	RenterID              string  `json:"renter_id"`
	LeaseID               *string `json:"lease_id,omitempty"`
	InvoiceID             *string `json:"invoice_id,omitempty"`
	PromisedAmount        int64   `json:"promised_amount"` // minor units
	Currency              string  `json:"currency"`
	PromisedDate          string  `json:"promised_date"` // YYYY-MM-DD
	Status                string  `json:"status"`
	OutstandingAtCreation *int64  `json:"outstanding_at_creation,omitempty"` // minor units
	Channel               string  `json:"channel"`
	Notes                 string  `json:"notes"`
	ResolvedAt            *string `json:"resolved_at,omitempty"`
	CreatedAt             string  `json:"created_at"`
	UpdatedAt             string  `json:"updated_at"`
	CreatedBy             string  `json:"created_by"`
}

// ListPromisesResponse is the paged list payload.
type ListPromisesResponse struct {
	Promises []PromiseResponse `json:"promises"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// PaymentPromiseService records and resolves payment promises.
type PaymentPromiseService struct {
	repo        promiseRepo
	outstanding scopedOutstandingReader
	newID       func() sharedDomain.ID
	now         func() time.Time
}

// NewPaymentPromiseService builds the service.
func NewPaymentPromiseService(repo promiseRepo, outstanding scopedOutstandingReader) *PaymentPromiseService {
	return &PaymentPromiseService{
		repo:        repo,
		outstanding: outstanding,
		newID:       sharedDomain.NewID,
		now:         time.Now,
	}
}

const promiseDateLayout = "2006-01-02"

// Create records a new promise, snapshotting the scope's current outstanding.
func (s *PaymentPromiseService) Create(ctx context.Context, tenantID, actorID sharedDomain.ID, req CreatePromiseRequest) (PromiseResponse, error) {
	renterID, err := sharedDomain.ParseID(req.RenterID)
	if err != nil || renterID.IsEmpty() {
		return PromiseResponse{}, invalid("invalid renter_id")
	}
	leaseID, err := optionalID(req.LeaseID)
	if err != nil {
		return PromiseResponse{}, invalid("invalid lease_id")
	}
	invoiceID, err := optionalID(req.InvoiceID)
	if err != nil {
		return PromiseResponse{}, invalid("invalid invoice_id")
	}
	if req.PromisedAmount <= 0 {
		return PromiseResponse{}, invalid("promised_amount must be positive")
	}
	promisedDate, err := time.Parse(promiseDateLayout, req.PromisedDate)
	if err != nil {
		return PromiseResponse{}, invalid("promised_date must be YYYY-MM-DD")
	}

	// Snapshot the scope's outstanding (and default the currency from it).
	outstanding, currency, err := s.outstanding.GetScopedOutstanding(ctx, tenantID, renterID, leaseID, invoiceID)
	if err != nil {
		return PromiseResponse{}, err
	}
	if req.Currency != "" {
		currency = req.Currency
	}
	if currency == "" {
		currency = "XOF"
	}
	snapshot := &sharedDomain.Money{Amount: outstanding, Currency: currency}

	promise, err := domain.NewPaymentPromise(
		s.newID(), tenantID, renterID, actorID,
		leaseID, invoiceID,
		sharedDomain.Money{Amount: req.PromisedAmount, Currency: currency},
		promisedDate,
		domain.PromiseChannel(req.Channel),
		req.Notes,
		snapshot,
		s.now(),
	)
	if err != nil {
		return PromiseResponse{}, asValidation(err)
	}
	if err := s.repo.Create(ctx, promise); err != nil {
		return PromiseResponse{}, err
	}
	return toPromiseResponse(promise), nil
}

// List returns a renter's promises (optionally filtered by status), newest first.
func (s *PaymentPromiseService) List(ctx context.Context, tenantID sharedDomain.ID, renterIDStr, status string, page, pageSize int) (ListPromisesResponse, error) {
	renterID, err := sharedDomain.ParseID(renterIDStr)
	if err != nil || renterID.IsEmpty() {
		return ListPromisesResponse{}, invalid("invalid renter_id")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var statuses []domain.PromiseStatus
	if status != "" {
		statuses = []domain.PromiseStatus{domain.PromiseStatus(status)}
	}

	promises, total, err := s.repo.ListByRenter(ctx, tenantID, renterID, statuses, pageSize, (page-1)*pageSize)
	if err != nil {
		return ListPromisesResponse{}, err
	}
	out := make([]PromiseResponse, 0, len(promises))
	for _, p := range promises {
		out = append(out, toPromiseResponse(p))
	}
	return ListPromisesResponse{Promises: out, Total: total, Page: page, PageSize: pageSize}, nil
}

// Get returns a single promise.
func (s *PaymentPromiseService) Get(ctx context.Context, tenantID sharedDomain.ID, idStr string) (PromiseResponse, error) {
	id, err := sharedDomain.ParseID(idStr)
	if err != nil || id.IsEmpty() {
		return PromiseResponse{}, invalid("invalid promise id")
	}
	promise, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return PromiseResponse{}, err
	}
	if promise == nil {
		return PromiseResponse{}, ErrPromiseNotFound
	}
	return toPromiseResponse(promise), nil
}

// Update edits a promise or forces a terminal state (mark_kept/cancel).
func (s *PaymentPromiseService) Update(ctx context.Context, tenantID, actorID sharedDomain.ID, idStr string, req UpdatePromiseRequest) (PromiseResponse, error) {
	id, err := sharedDomain.ParseID(idStr)
	if err != nil || id.IsEmpty() {
		return PromiseResponse{}, invalid("invalid promise id")
	}
	promise, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return PromiseResponse{}, err
	}
	if promise == nil {
		return PromiseResponse{}, ErrPromiseNotFound
	}

	now := s.now()
	switch req.Action {
	case "mark_kept":
		if err := promise.MarkKept(actorID, now); err != nil {
			return PromiseResponse{}, asValidation(err)
		}
	case "cancel":
		if err := promise.Cancel(actorID, now); err != nil {
			return PromiseResponse{}, asValidation(err)
		}
	case "":
		if promise.IsTerminal() {
			return PromiseResponse{}, invalid("cannot edit a %s promise", promise.Status)
		}
		if err := applyPromiseEdits(promise, req); err != nil {
			return PromiseResponse{}, asValidation(err)
		}
		promise.UpdatedBy = actorID
		promise.UpdatedAt = now.UTC()
	default:
		return PromiseResponse{}, invalid("unknown action %q", req.Action)
	}

	if err := s.repo.Update(ctx, promise); err != nil {
		return PromiseResponse{}, err
	}
	return toPromiseResponse(promise), nil
}

// applyPromiseEdits mutates the editable fields present in the request.
func applyPromiseEdits(p *domain.PaymentPromise, req UpdatePromiseRequest) error {
	if req.PromisedAmount != nil {
		if *req.PromisedAmount <= 0 {
			return fmt.Errorf("promised_amount must be positive")
		}
		p.PromisedAmount = sharedDomain.Money{Amount: *req.PromisedAmount, Currency: p.PromisedAmount.Currency}
	}
	if req.PromisedDate != nil {
		d, err := time.Parse(promiseDateLayout, *req.PromisedDate)
		if err != nil {
			return fmt.Errorf("promised_date must be YYYY-MM-DD")
		}
		p.PromisedDate = dateOnly(d)
	}
	if req.Channel != nil {
		ch := domain.PromiseChannel(*req.Channel)
		if !domain.ValidPromiseChannel(ch) {
			return fmt.Errorf("invalid channel")
		}
		p.Channel = ch
	}
	if req.Notes != nil {
		p.Notes = *req.Notes
	}
	return nil
}

// optionalID parses a nullable id string ("" / nil → nil pointer).
func optionalID(s *string) (*sharedDomain.ID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// dateOnly truncates to the UTC calendar date (midnight UTC).
func dateOnly(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// toPromiseResponse maps a domain promise to its API shape.
func toPromiseResponse(p *domain.PaymentPromise) PromiseResponse {
	resp := PromiseResponse{
		ID:             p.ID.String(),
		RenterID:       p.RenterID.String(),
		LeaseID:        idStringPtr(p.LeaseID),
		InvoiceID:      idStringPtr(p.InvoiceID),
		PromisedAmount: p.PromisedAmount.Amount,
		Currency:       p.PromisedAmount.Currency,
		PromisedDate:   p.PromisedDate.Format(promiseDateLayout),
		Status:         string(p.Status),
		Channel:        string(p.Channel),
		Notes:          p.Notes,
		CreatedAt:      p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      p.UpdatedAt.UTC().Format(time.RFC3339),
		CreatedBy:      p.CreatedBy.String(),
	}
	if p.OutstandingAtCreation != nil {
		v := p.OutstandingAtCreation.Amount
		resp.OutstandingAtCreation = &v
	}
	if p.ResolvedAt != nil {
		s := p.ResolvedAt.UTC().Format(time.RFC3339)
		resp.ResolvedAt = &s
	}
	return resp
}

// idStringPtr maps a nullable domain ID pointer to a nullable string.
func idStringPtr(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	s := id.String()
	return &s
}
