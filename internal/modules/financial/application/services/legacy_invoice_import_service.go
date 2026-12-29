package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// LegacyInvoiceStore is the narrow persistence port the legacy-invoice writer
// needs. Satisfied by the concrete InvoiceRepository.
type LegacyInvoiceStore interface {
	// FindByExternalID resolves an already-imported invoice by its legacy id
	// (idempotency key), or (nil, nil).
	FindByExternalID(ctx context.Context, tenantID sharedDomain.ID, externalID string) (*domain.Invoice, error)
	// FindByNumber resolves an invoice by number for collision checks, or (nil, nil).
	FindByNumber(ctx context.Context, tenantID sharedDomain.ID, invoiceNumber string) (*domain.Invoice, error)
	Create(ctx context.Context, invoice *domain.Invoice) error
}

// LegacyInvoicePgxWriter is the CTX-ONLY insert port the legacy-import write path
// needs: the invoice insert resolving the active transaction from ctx (set by
// TxManager.WithinTenantTx) so the numbering reservation, the insert, and the
// invoice.created emission commit together on ONE transaction — no driver type in
// the signature. Satisfied structurally by the concrete
// *repositories.InvoiceRepository (kept in services to avoid an import cycle),
// mirroring the generators' writers. The idempotency + collision READS stay on
// LegacyInvoiceStore — they return the full existing invoice the AlreadyPresent
// result and skip-report metadata need, and run before the tx.
type LegacyInvoicePgxWriter interface {
	CreateInvoice(ctx context.Context, invoice *domain.Invoice) error
}

// LegacyIDMode selects how the legacy invoice id is treated.
type LegacyIDMode string

const (
	// LegacyIDPreserve keeps the legacy id verbatim as the invoice number.
	LegacyIDPreserve LegacyIDMode = "preserve"
	// LegacyIDRegenerate assigns a fresh number from the tenant scheme; the
	// legacy id is retained only as external_id.
	LegacyIDRegenerate LegacyIDMode = "regenerate"
)

// CollisionPolicy selects what happens when a preserved legacy number collides
// with an existing invoice number in the tenant.
type CollisionPolicy string

const (
	CollisionError  CollisionPolicy = "error"  // fail the row (default)
	CollisionSkip   CollisionPolicy = "skip"   // return the existing colliding invoice
	CollisionSuffix CollisionPolicy = "suffix" // append -2, -3, … until free
)

// UpsertOptions are the per-import knobs from proposal §5/§8.
type UpsertOptions struct {
	IDMode      LegacyIDMode
	OnCollision CollisionPolicy
}

// LegacyInvoiceLine is one line of a legacy invoice's composition.
type LegacyInvoiceLine struct {
	Code        string
	Kind        domain.LineKind
	Description string
	Quantity    float64
	UnitPrice   sharedDomain.Money
	TaxRate     float64
}

// LegacyInvoiceSpec is a resolved legacy invoice to import (one row).
type LegacyInvoiceSpec struct {
	TenantID    sharedDomain.ID
	By          sharedDomain.ID
	ClientID    sharedDomain.ID
	ClientName  string
	ClientEmail string

	LegacyID    string // the legacy invoice id (becomes external_id; and number in preserve mode)
	Type        domain.InvoiceType
	BillingRole domain.BillingRole
	Currency    string
	Country     string
	LeaseType   string
	LeaseID     *sharedDomain.ID
	// PropertyID is the invoice's property; when empty it is taken from the lease (LeasePropertyReader).
	PropertyID  *sharedDomain.ID
	IssueDate   time.Time
	DueDate     time.Time
	PeriodStart *time.Time
	PeriodEnd   *time.Time
	Notes       string

	// Composition: explicit Lines, or a single summary line when only a total is
	// known (a single summary line is acceptable per decision #6). Exactly one of
	// Lines / TotalAmount must be provided.
	Lines       []LegacyInvoiceLine
	TotalAmount *sharedDomain.Money
}

// LegacyInvoiceImportService creates legacy invoices as first-class, issued
// obligations (draft -> compose -> send), idempotent on (tenant, external_id),
// honoring the legacy-id policy and collision handling. It does NOT record
// payments — the importer records those separately and correlates them (by the
// invoice's id) via PaymentCorrelationService. Proposal §7.
type LegacyInvoiceImportService struct {
	store LegacyInvoiceStore
	// outbox emits invoice.created in the same transaction as the invoice write
	// so the G4 renter-AR ledger charge posts for imported invoices too (without
	// it the renter is only credited by payments → balances go negative and
	// "outstanding" reads 0). Optional; nil → no event (legacy behaviour).
	outbox FirstInvoiceOutbox

	// --- driver-agnostic write path (Track C GORM-exit). Wire via WithSQLCPilot. ---
	tx          persistence.TxManager
	pgxWriter   LegacyInvoicePgxWriter
	pgxNumberer *InvoiceNumberer // concrete: needs Next (gap-free, in-tx)

	logger sharedDomain.Logger // optional; nil-safe (used to mark the pgx write path)
	// leaseProperty resolves an invoice's property from its lease when the spec has none. Nil-safe.
	leaseProperty LeasePropertyReader
}

// LeasePropertyReader returns the property a lease is on (nil when the lease is unknown). Implemented in
// bootstrap over the rental module's lease repository.
type LeasePropertyReader interface {
	LeasePropertyID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*sharedDomain.ID, error)
}

// WithLeaseProperty wires the lease-to-property lookup, so an imported invoice carries its lease's property.
func (s *LegacyInvoiceImportService) WithLeaseProperty(r LeasePropertyReader) *LegacyInvoiceImportService {
	s.leaseProperty = r
	return s
}

// invoiceProperty is the spec's property, else its lease's.
func (s *LegacyInvoiceImportService) invoiceProperty(ctx context.Context, spec LegacyInvoiceSpec) (*sharedDomain.ID, error) {
	if spec.PropertyID != nil && !spec.PropertyID.IsEmpty() {
		return spec.PropertyID, nil
	}
	if s.leaseProperty == nil || spec.LeaseID == nil || spec.LeaseID.IsEmpty() {
		return nil, nil
	}
	id, err := s.leaseProperty.LeasePropertyID(ctx, *spec.LeaseID, spec.TenantID)
	if err != nil {
		return nil, fmt.Errorf("resolve the lease's property: %w", err)
	}
	return id, nil
}

// NewLegacyInvoiceImportService wires the writer. Persistence is pgx-only
// (Phase 0 — §5.5a): wire the pgx path via WithSQLCPilot.
func NewLegacyInvoiceImportService(store LegacyInvoiceStore) *LegacyInvoiceImportService {
	return &LegacyInvoiceImportService{store: store}
}

// WithOutbox wires the transactional outbox so each imported invoice emits
// invoice.created (renter-AR charge posts; PDF is intentionally skipped). Nil-safe.
func (s *LegacyInvoiceImportService) WithOutbox(o FirstInvoiceOutbox) *LegacyInvoiceImportService {
	s.outbox = o
	return s
}

// WithSQLCPilot enables the driver-agnostic write path (Track C GORM-exit): the
// WRITE (gap-free numbering + insert + invoice.created) runs on one
// TxManager.WithinTenantTx. numberer must be the concrete *InvoiceNumberer (it
// needs Next). The write path is mandatory wherever the TxManager is wired.
func (s *LegacyInvoiceImportService) WithSQLCPilot(tx persistence.TxManager, writer LegacyInvoicePgxWriter, numberer *InvoiceNumberer) *LegacyInvoiceImportService {
	s.tx = tx
	s.pgxWriter = writer
	s.pgxNumberer = numberer
	return s
}

// WithLogger wires an optional logger used only to mark when the pgx write path
// ran (a soak-verification aid). Nil-safe: unset → no marker logging.
func (s *LegacyInvoiceImportService) WithLogger(l sharedDomain.Logger) *LegacyInvoiceImportService {
	s.logger = l
	return s
}

// UsesPgxWritePath reports whether UpsertLegacyInvoice will persist on its own
// unit-of-work transaction right now (fully wired). Exposed for wiring/tests.
func (s *LegacyInvoiceImportService) UsesPgxWritePath() bool {
	return s.tx != nil && s.pgxWriter != nil && s.pgxNumberer != nil
}

// UpsertResult reports what the upsert did.
type UpsertResult struct {
	Invoice        *domain.Invoice
	AlreadyPresent bool // true when an invoice with this external_id already existed
}

// UpsertLegacyInvoice creates (or returns the existing) legacy invoice for the
// spec, atomically. Re-import is a no-op (returns the existing invoice).
func (s *LegacyInvoiceImportService) UpsertLegacyInvoice(ctx context.Context, spec LegacyInvoiceSpec, opts UpsertOptions) (UpsertResult, error) {
	if spec.LegacyID == "" {
		return UpsertResult{}, sharedDomain.NewDomainError("legacy_id_required", "legacy invoice id is required")
	}
	if len(spec.Lines) == 0 && spec.TotalAmount == nil {
		return UpsertResult{}, sharedDomain.NewDomainError("composition_required", "provide line items or a total amount")
	}
	if opts.IDMode == "" {
		opts.IDMode = LegacyIDRegenerate
	}
	if opts.OnCollision == "" {
		opts.OnCollision = CollisionError
	}

	// The validation above runs first, so unwired unit tests still exercise the
	// guards without a wired TxManager.
	return s.upsertLegacyInvoiceOnTx(ctx, spec, opts)
}

// upsertLegacyInvoiceOnTx is the driver-agnostic write path of
// UpsertLegacyInvoice (Track C GORM-exit). The idempotency + preserve-mode
// collision READS run on the incoming ctx (which already carries the tenant RLS
// context the import runner established) via the LegacyInvoiceStore — they return
// the full existing invoice the AlreadyPresent result + skip-report metadata need
// — while the WRITE (gap-free numbering + insert + invoice.created) runs on one
// TxManager.WithinTenantTx. Numbering for regenerate mode MUST stay in that tx to
// remain gap-free, so it's deferred to the tx closure; preserve-mode numbers are
// collision-resolved (reads) up front. The idempotency-read→insert window is
// guarded for lease rows by uq_invoice_lease_role_period, and imports run
// sequentially, so a concurrent duplicate is not a live scenario.
func (s *LegacyInvoiceImportService) upsertLegacyInvoiceOnTx(ctx context.Context, spec LegacyInvoiceSpec, opts UpsertOptions) (UpsertResult, error) {
	// Idempotency: same legacy id already imported → return it (unchanged contract).
	existing, err := s.store.FindByExternalID(ctx, spec.TenantID, spec.LegacyID)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("idempotency check: %w", err)
	}
	if existing != nil {
		return UpsertResult{Invoice: existing, AlreadyPresent: true}, nil
	}

	// Preserve mode: resolve the (possibly suffixed) number via collision reads
	// up front. Regenerate mode allocates from the scheme INSIDE the tx.
	var preservedNumber string
	if opts.IDMode != LegacyIDRegenerate {
		preservedNumber, err = s.resolveNumber(ctx, spec, opts)
		if err != nil {
			return UpsertResult{}, err
		}
		if preservedNumber == "" {
			return UpsertResult{}, nil // collision policy = skip returned the colliding invoice
		}
	}
	clientCode := s.pgxNumberer.ResolveClientCode(ctx, spec.TenantID, spec.ClientID)
	propertyID, err := s.invoiceProperty(ctx, spec)
	if err != nil {
		return UpsertResult{}, err
	}

	var result UpsertResult
	err = s.tx.WithinTenantTx(ctx, spec.TenantID.String(),
		func(ctx context.Context) error {
			number := preservedNumber
			if opts.IDMode == LegacyIDRegenerate {
				n, nErr := s.pgxNumberer.Next(ctx, spec.TenantID, clientCode, docRef(spec.LeaseID, nil, nil))
				if nErr != nil {
					return fmt.Errorf("assign imported invoice number: %w", nErr)
				}
				number = n
			}

			inv := domain.NewImportedInvoice(domain.ImportedInvoiceInput{
				TenantID: spec.TenantID, CreatedBy: spec.By, ClientID: spec.ClientID,
				ClientName: spec.ClientName, ClientEmail: spec.ClientEmail,
				InvoiceNumber: number, ExternalID: spec.LegacyID,
				Type: spec.Type, BillingRole: spec.BillingRole, Currency: spec.Currency,
				Country: spec.Country, LeaseType: spec.LeaseType, LeaseID: spec.LeaseID,
				IssueDate: spec.IssueDate, DueDate: spec.DueDate,
				PeriodStart: spec.PeriodStart, PeriodEnd: spec.PeriodEnd, Notes: spec.Notes,
			})
			inv.PropertyID = propertyID

			if err := s.compose(inv, spec); err != nil {
				return err
			}
			// Issue it (draft -> sent) so it's a real receivable that payments settle.
			if err := inv.Send(spec.IssueDate, spec.ClientEmail, spec.By); err != nil {
				return fmt.Errorf("issue imported invoice: %w", err)
			}
			if err := s.pgxWriter.CreateInvoice(ctx, inv); err != nil {
				return fmt.Errorf("persist imported invoice: %w", err)
			}
			// Emit invoice.created in the SAME tx (mirrors the runtime generators).
			// PDF is disabled for imports — see BuildImportedInvoiceCreatedEvent.
			// Nil-safe.
			if s.outbox != nil {
				if err := s.outbox.SaveEventCtx(ctx, BuildImportedInvoiceCreatedEvent(inv)); err != nil {
					return fmt.Errorf("save imported invoice.created event: %w", err)
				}
			}
			result = UpsertResult{Invoice: inv}
			return nil
		})
	if err != nil {
		return UpsertResult{}, err
	}
	// Marker so a soak can confirm the legacy-import pgx write path actually ran
	// (only on a real write — the AlreadyPresent/skip early-returns above don't
	// reach here).
	if s.logger != nil && result.Invoice != nil {
		s.logger.Info("Imported legacy invoice via pgx write path",
			sharedDomain.Field{Key: "invoice_id", Value: result.Invoice.ID.String()},
			sharedDomain.Field{Key: "invoice_number", Value: result.Invoice.InvoiceNumber},
			sharedDomain.Field{Key: "external_id", Value: result.Invoice.ExternalID},
			sharedDomain.Field{Key: "tenant_id", Value: spec.TenantID.String()})
	}
	return result, nil
}

// resolveNumber returns the invoice number to use, or "" when the collision
// policy is "skip" and a collision occurred (result is set by the caller path).
func (s *LegacyInvoiceImportService) resolveNumber(ctx context.Context, spec LegacyInvoiceSpec, opts UpsertOptions) (string, error) {
	// Only the preserve path reaches resolveNumber: the pgx write path reserves
	// regenerate-mode numbers in-tx via InvoiceNumberer.Next and calls this
	// only for LegacyIDPreserve.
	// preserve: legacy id verbatim, with collision handling.
	number := spec.LegacyID
	coll, err := s.store.FindByNumber(ctx, spec.TenantID, number)
	if err != nil {
		return "", fmt.Errorf("collision check: %w", err)
	}
	if coll == nil {
		return number, nil
	}
	switch opts.OnCollision {
	case CollisionSkip:
		return "", nil // signal skip
	case CollisionSuffix:
		for i := 2; i < 1000; i++ {
			candidate := fmt.Sprintf("%s-%d", number, i)
			hit, err := s.store.FindByNumber(ctx, spec.TenantID, candidate)
			if err != nil {
				return "", fmt.Errorf("collision check: %w", err)
			}
			if hit == nil {
				return candidate, nil
			}
		}
		return "", sharedDomain.NewDomainError("collision_unresolved", "could not find a free suffixed invoice number")
	default: // CollisionError
		return "", sharedDomain.NewDomainError("invoice_number_collision",
			fmt.Sprintf("invoice number %q already exists for this tenant", number))
	}
}

// compose adds the spec's line items to a draft invoice.
func (s *LegacyInvoiceImportService) compose(inv *domain.Invoice, spec LegacyInvoiceSpec) error {
	if len(spec.Lines) > 0 {
		for _, l := range spec.Lines {
			kind := l.Kind
			if kind == "" {
				kind = domain.LineKindRent
			}
			if err := inv.AddComposedItem(domain.ComposedLine{
				Code: l.Code, Kind: kind, CalcKind: domain.CalcKindFixed,
				Description: l.Description, Quantity: l.Quantity, UnitPrice: l.UnitPrice, TaxRate: l.TaxRate,
			}); err != nil {
				return fmt.Errorf("compose line %q: %w", l.Code, err)
			}
		}
		return nil
	}
	// Single summary line from the total (decision #6).
	return inv.AddComposedItem(domain.ComposedLine{
		Code: "rent", Kind: domain.LineKindRent, CalcKind: domain.CalcKindFixed,
		Description: "Loyer", Quantity: 1, UnitPrice: *spec.TotalAmount,
	})
}
