# MAAGI Backend — Codebase Reorganization Guidance (Modular Monolith)

Purpose: concrete, incremental guidance for keeping MAAGI a *healthy* modular monolith as it
grows — improving module boundaries, reducing coupling, and taming the parts that have sprawled —
**without** a risky rewrite or a premature jump to microservices. Grounded in the current layout
(`internal/`, `cmd/`) and the findings in [critical-analysis.md](./analysis/critical-analysis.md),
[api-surface.md](./analysis/api-surface.md), and [database-schema.md](./analysis/database-schema.md).

---

## 1. Guiding principle: stay a modular monolith, but enforce the modularity

MAAGI is already a modular monolith with DDD layering — the right choice for a team of this size
and a domain this interconnected (rent, invoices, ledgers, owners, and tax are tightly coupled by
nature). The goal is **not** to split into services. The goal is to make the module boundaries
*real and enforced* so the monolith stays changeable.

Three properties define a healthy modular monolith. Use them as the north star:
1. **Clear boundaries** — each module owns its domain, its schema, and the driving surface it
   exposes (its application API + published event types).
2. **Explicit, minimal coupling** — modules interact through **published events** and
   **consumer-defined ports satisfied by adapters** (hexagonal), not by reaching into each other's
   internals.
3. **Enforcement** — the boundaries are checked automatically (tests/lint), not just documented.

---

## 2. Current state (what to preserve, what to fix)

### Preserve
- The per-module DDD layering (`domain` / `application` / `infrastructure` / presentation).
- Schema-per-module in PostgreSQL (one DB schema per module) — a strong boundary.
- Event-driven integration via the transactional outbox/inbox (`internal/shared/...`).
- Database-enforced tenant isolation (RLS).

### Fix (observed problems)
- **P-1 Inconsistent HTTP-layer package names.** Modules use `presentation/`, `interfaces/http/`,
  or `api/` interchangeably; `owner` and `rental` have two of these trees at once
  (see api-surface I5).
- **P-2 Direct cross-module coupling.** Non-test code in `financial` imports other modules'
  `domain` packages directly — e.g. `financial/application/services/owner_account_service.go`,
  `payment_batch_service.go`, and `financial/presentation/handlers/payment_handler.go` import
  `maagi/internal/modules/{rental,owner,property,tenant}/domain`. This bypasses the intended
  event/contract boundary and creates compile-time entanglement.
- **P-3 Oversized modules & wiring.** `financial` has 73 domain files, ~105 repo dirs, ~113
  service dirs; `rental` ~50 domain files, ~54 service dirs. Bootstrap wiring files are enormous
  (`bootstrap/modules/financial.go` ~105 KB, `import.go` ~49 KB, `temporal.go` ~41 KB).
- **P-4 No boundary enforcement.** Nothing prevents a new PR from adding another cross-module
  `domain` import.
- **P-5 Residue.** 9 `*.go.bak` files, deprecated `CanBe*` validators, `cmd/migrate` name clash.

---

## 3. Target module shape (one convention for all modules)

Adopt a single, uniform internal structure. Recommended:

```
internal/modules/<module>/
├── domain/                 # entities, aggregates, value objects, domain events,
│                           #   repository INTERFACES, domain services. No framework imports.
├── application/            # use cases: services, command/query handlers, event handlers.
│   └── interfaces/         #   PORTS this module needs (consumer-defined) + its own DTOs.
│                           #   Orchestrates domain; depends only on domain + its ports.
├── infrastructure/         # repository IMPLEMENTATIONS (gorm/sqlc), event subscribers, gateways.
│   └── adapters/           #   ADAPTERS that implement this module's ports by wrapping
│                           #   another module's repos/services (cross-module coupling lives here).
├── interfaces/http/        # Gin handlers, routes, DTOs  (pick ONE name — see §4)
│   ├── handlers/
│   ├── routes/
│   └── dto/
└── module.go               # the module's own wiring + the driving surface it exposes (see §6)
```

Dependency rule (enforced): `interfaces → application → domain`, and `infrastructure → domain`
(implements the interfaces defined in `domain` and `application/interfaces`). **Nothing** imports
another module's `domain`, `application`, or `infrastructure`. A cross-module read is expressed as
a **port the consumer defines in its own `application/interfaces`**, implemented by an **adapter in
`infrastructure/adapters`** (hexagonal ports & adapters — see §5). State propagation prefers
**events**.

---

## 4. Step 1 — Normalize the HTTP layer naming *(low risk, high clarity)*

Pick **`interfaces/http`** (already used by auth, messaging, documents, import, user, health,
audit) as the single convention and migrate the `presentation/`-style modules and reporting's
`api/` to match. Remove the duplicate trees in `owner` and `rental`.

This is mechanical (mostly directory moves + import path updates) and immediately makes "where are
this module's endpoints?" answerable in one place. Do it module-by-module to keep PRs reviewable.

---

## 5. Step 2 — Cut direct coupling with hexagonal ports & adapters *(the important one)*

MAAGI already follows a **hexagonal (ports & adapters)** convention. Align with it rather than
inventing a new package — the codebase already has the right idioms in place:

- **Driven ports are defined by the _consumer_ module**, in its `application/interfaces/` package,
  together with **consumer-owned DTOs** (never the provider's domain types). Examples in the tree:
  - `owner/application/interfaces` defines `RentalQueryServiceInterface` + its own `LeaseInfo` DTO.
  - `documents/files/application/interfaces/storage_service.go` defines `StorageService`.
  - `auth/application/interfaces/tenant_switch_reader.go` defines the tenant-switch reader port.
- **Adapters implement those ports in `infrastructure/adapters/`**, wrapping the *other* module's
  repositories/services and mapping into the consumer's DTOs — with a compile-time assertion. The
  existing `rental/infrastructure/adapters/owner_query_adapter.go` is the model:

```go
// infrastructure/adapters/owner_query_adapter.go — implements the CONSUMER's port
var _ ownerInterfaces.RentalQueryServiceInterface = (*OwnerQueryAdapter)(nil)

func (a *OwnerQueryAdapter) GetLeaseByID(ctx context.Context, leaseID, tenantID domain.ID) (*ownerInterfaces.LeaseInfo, error) {
    lease, err := a.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID) // wraps rental's repo
    // ... map rental domain → owner-owned LeaseInfo DTO ...
}
```

Its own doc comment states the rule: *"exposes only the narrow subset … keeping the coupling
direction correct (owner → adapter, not owner → rental internals)."* That is exactly the target.

### The pattern to standardize (no new `contract/` package)

For a synchronous cross-module dependency (e.g. financial needs an owner's commission rate):

1. **Consumer defines the port + DTOs** in its own `application/interfaces/`:

```go
// internal/modules/financial/application/interfaces/owner_reader.go   (CONSUMER-owned)
package interfaces
type OwnerCommissionReader interface {
    CommissionRate(ctx context.Context, ownerID, tenantID domain.ID) (Rate, error)
}
```

2. **An adapter implements it** in `infrastructure/adapters/`, wrapping owner's repositories and
   mapping into financial-owned DTOs, with `var _ interfaces.OwnerCommissionReader = (*...)(nil)`.
3. **Wiring injects the adapter**; financial's services depend on **their own port**, never on
   `owner/domain`. This inverts the dependency and removes the compile-time edge (fixes P-2).

Prefer **events** for state propagation (already the primary integration mechanism); reserve
**ports + adapters** for synchronous reads.

> **Why not a `contract/` package?** An earlier draft of this doc proposed a per-module
> `contract/` package as the single public surface. That is a *foreign* idiom here — it would
> centralize the provider's exported surface, whereas MAAGI (correctly, for hexagonal) lets the
> **consumer** own the port and DTOs so each consumer depends only on the slice it needs. Stay with
> `application/interfaces` (ports) + `infrastructure/adapters` (implementations). Where a module
> wants to *advertise* a stable driving surface (its own application service API + published event
> types), expose that through its existing `application` package and the events package — not a new
> `contract/` directory.

---

## 6. Step 3 — Make each module own its wiring; shrink the mega bootstrap files

Today construction lives in giant `cmd/api/bootstrap/modules/*.go` files (`financial.go` ~105 KB).
The dependencies are implicit and ordering-sensitive, with no compile-time guarantee. Move each
module's construction **into the module**, behind two things: an explicit **`Deps` struct** (its
inputs) and a **`Module`** (its outputs + route registration). `bootstrap` shrinks to "resolve
shared infra → build each module's `Deps` → call `New` → `RegisterRoutes`".

### 6.1 The `Deps` struct — what goes in it

`Deps` is the module's **explicit dependency contract**. It should contain exactly three kinds of
things, and nothing else:

1. **Shared infrastructure** the module needs — taken from the `Application` container
   (`cmd/api/bootstrap/application.go`): `*config.Config`, the GORM `*gorm.DB` (RLS-bound) and/or a
   pgx pool, `domain.Logger`, the `*events.EventSystem`, and the outbox/inbox stores.
2. **Cross-module ports** — interfaces the module *defines in its own `application/interfaces`*
   (§5), satisfied by adapters the composition root injects. This is how coupling stays explicit:
   if `financial.Deps` lists an `OwnerCommissionReader`, the dependency on owner is visible in one
   struct instead of buried in a 105 KB file.
3. **Feature flags / tuning** the module reads at construction (e.g. the event-driven-ledger
   flags financial captures at bootstrap).

`Deps` must **not** contain another module's concrete services or `domain` types — only shared
infra, the module's own ports, and config. A `Validate()` method fails fast on missing required
deps.

### 6.2 Complete example — `financial`

```go
// internal/modules/financial/application/interfaces/owner_reader.go
// PORT: financial defines what it needs from "owner", in its OWN package (§5).
package interfaces

import (
	"context"
	"maagi/internal/shared/domain"
)

// OwnerCommissionReader is the narrow slice of owner data the financial module
// needs. The owner module never imports this; an ADAPTER implements it.
type OwnerCommissionReader interface {
	CommissionRate(ctx context.Context, ownerID, tenantID domain.ID) (Rate, error)
}

type Rate struct {
	Type    string // "percentage" | "flat"
	Percent float64
	Flat    domain.Money
}
```

```go
// internal/modules/financial/module.go
package financial

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"

	fininterfaces "maagi/internal/modules/financial/application/interfaces"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// Deps is the explicit dependency contract for the financial module.
// Everything the module needs to be constructed is listed here — nothing implicit.
type Deps struct {
	// ---- Shared infrastructure (from the Application container) ----
	Config      *config.Config
	DB          *gorm.DB          // RLS-bound app connection
	PgxPool     *pgxpool.Pool     // optional; sqlc pilot reads (nil ⇒ fall back to GORM)
	Logger      domain.Logger
	EventBus    domain.EventBus   // from Application.EventSystem.GetEventBus()
	OutboxStore *outbox.OutboxStore

	// ---- Cross-module ports (implemented by adapters, injected by the composition root) ----
	// financial depends on its OWN interface, never on owner/domain (§5, fixes P-2).
	OwnerCommission fininterfaces.OwnerCommissionReader

	// ---- Feature flags captured at construction ----
	EventDrivenLedger bool
}

// Validate fails fast if a required dependency is missing.
func (d Deps) Validate() error {
	switch {
	case d.Config == nil:
		return fmt.Errorf("financial: Config is required")
	case d.DB == nil:
		return fmt.Errorf("financial: DB is required")
	case d.Logger == nil:
		return fmt.Errorf("financial: Logger is required")
	case d.EventBus == nil:
		return fmt.Errorf("financial: EventBus is required")
	case d.OutboxStore == nil:
		return fmt.Errorf("financial: OutboxStore is required")
	case d.OwnerCommission == nil:
		return fmt.Errorf("financial: OwnerCommission port is required")
	}
	return nil
}

// Module is the constructed financial module: its handlers/services (private)
// plus the surface bootstrap needs (RegisterRoutes, and any driving API/events).
type Module struct {
	deps Deps

	// built graph (unexported — the outside world uses ports/events, not these)
	invoiceHandler *invoiceHandler
	paymentHandler *paymentHandler
	// ... ledger service, projector subscription, etc.
}

// New builds the module's object graph from Deps. All the wiring that used to
// live in bootstrap/modules/financial.go moves here, next to the code it wires.
func New(deps Deps) (*Module, error) {
	if err := deps.Validate(); err != nil {
		return nil, err
	}

	// repositories (choose sqlc pgx path when the pool is present, else GORM)
	invoiceRepo := newInvoiceRepository(deps.DB, deps.PgxPool)
	ledgerRepo := newLedgerRepository(deps.DB, deps.PgxPool)

	// application services — note they receive the PORT, not owner internals
	ledgerSvc := newLedgerService(ledgerRepo, deps.EventBus, deps.Logger)
	invoiceSvc := newInvoiceService(invoiceRepo, deps.OwnerCommission, ledgerSvc,
		deps.OutboxStore, deps.EventDrivenLedger, deps.Logger)

	// event subscriptions (e.g. the ledger projector on transaction.created)
	if err := registerLedgerProjector(deps.EventBus, ledgerSvc, deps.Logger); err != nil {
		return nil, fmt.Errorf("financial: register ledger projector: %w", err)
	}

	return &Module{
		deps:           deps,
		invoiceHandler: newInvoiceHandler(invoiceSvc),
		paymentHandler: newPaymentHandler(/* ... */),
	}, nil
}

// RegisterRoutes mounts the module's HTTP surface. bootstrap just calls this.
func (m *Module) RegisterRoutes(r *gin.Engine, mw ...gin.HandlerFunc) {
	g := r.Group("/api/v1/financial", mw...)
	m.invoiceHandler.register(g)
	m.paymentHandler.register(g)
	// ... split per sub-resource (§7.1)
}
```

### 6.3 The composition root (`bootstrap`) after the change

`bootstrap` no longer knows *how* a module is built — only how to supply its `Deps` and where to
mount it. It also builds the adapters that satisfy each module's ports:

```go
// cmd/api/bootstrap/wire.go  (illustrative)
func (app *Application) buildModules() error {
	// Adapter that satisfies financial's OwnerCommissionReader port by wrapping
	// the owner module's repository. Lives in owner's or financial's
	// infrastructure/adapters (§5); constructed here in the composition root.
	ownerCommissionAdapter := owneradapters.NewCommissionReader(app.ownerRepo)

	financialMod, err := financial.New(financial.Deps{
		Config:            app.Config,
		DB:                app.DB,
		PgxPool:           app.PilotPgxPool,
		Logger:            app.Logger,
		EventBus:          app.EventSystem.GetEventBus(),
		OutboxStore:       app.OutboxStore,
		OwnerCommission:   ownerCommissionAdapter,      // ← port injected
		EventDrivenLedger: app.Config.Flags.EventDrivenLedger,
	})
	if err != nil {
		return fmt.Errorf("build financial module: %w", err)
	}

	financialMod.RegisterRoutes(app.Router,
		sharedMiddleware.AuthMiddleware(),
		sharedMiddleware.TenantContextMiddleware(),
		sharedMiddleware.DataAccessMiddleware(),
	)

	app.ModuleRegistry.Register("financial", financialMod)
	return nil
}
```

For **compile-time-checked** wiring at scale, `google/wire` can generate `New(...)`/adapter
provider graphs from provider sets — but the hand-written `Deps` + `New` above is enough and keeps
the wiring readable. Either way:

- **Benefits:** wiring lives next to the code it wires; each file shrinks to a reviewable size;
  cross-module dependencies are **visible and typed** in one `Deps` struct (so §10's boundary test
  and any P-2 violation are obvious); construction fails fast via `Deps.Validate()`.
- **Target:** `< ~500` lines per module's `module.go`; `bootstrap` becomes a thin composition root
  that resolves shared infra, builds adapters, and assembles modules.

> **Ordering note.** Some modules must be constructed before others because an adapter for module A
> wraps module B's repository (e.g. financial's `OwnerCommission` adapter needs owner's repo). Make
> that ordering explicit in the composition root (build B's repos → build A's adapter → build A).
> This ordering is implicit and fragile in today's mega files; `Deps` makes it a compile error if
> you forget.

---

## 7. Step 4 — Split the two oversized modules into sub-contexts

`financial` and `rental` are effectively several bounded contexts each. The recommended split
keeps them **inside** the `financial`/`rental` module directory at first (as sub-packages), with
one narrow, published driving surface as the only external surface. This reduces the cognitive load
of any single change without a big-bang move, and it can be done sub-context by sub-context.

The core rule after the split: **sub-contexts talk to each other through the parent module's
internal ports (each consumer's `application/interfaces`) and events, and other modules never
import a sub-context's `domain`.** They depend on a port they define themselves (§5), satisfied by
an adapter that wraps the sub-context. No other module ever imports `financial/ledger/domain`
directly.

### 7.1 `financial` — before / after

The pain today is concentration: `application/services/` alone holds ~113 entries, including
`ledger_service.go` (**86 KB**), `invoice_service.go` (**51 KB**), `payment_service.go`
(**48 KB**), `ledger_adjustment_service.go` (37 KB), `owner_account_service.go` (38 KB),
`owner_advance_service.go` (29 KB), `transaction_service.go` (30 KB), plus 73 domain files in one
`domain/` directory. Everything is one flat package, so any change touches a huge blast radius and
the `bootstrap/modules/financial.go` wiring file is ~105 KB.

**Before (flattened — abbreviated):**

```
internal/modules/financial/
├── domain/                      # 73 files: ledger_entry, invoice, payment, payment_allocation,
│                                #   disbursement, transaction, expense, owner_advance,
│                                #   renter_account, owner_account, agency_account, vendor*,
│                                #   invoice_composition, recurring_*, ledger_adjustment, ...
├── application/
│   ├── services/                # ~113 entries: ledger_service.go (86KB), invoice_service.go (51KB),
│   │                            #   payment_service.go (48KB), disbursement_service.go,
│   │                            #   owner_advance_service.go, expense_service.go,
│   │                            #   *_alt_b.go dual-path files, numberers, gateways/webhook, ...
│   └── queries/
├── infrastructure/              # ~105 repo dirs + events + gateways + jobs + scheduler + reconciliation
└── presentation/                # 185-route financial_routes.go + ~50 handler dirs
```

**After (sub-contexts under the module):**

```
internal/modules/financial/
├── events/                      # published domain event types — the async driving surface
│                                #   other modules subscribe to (state propagation).
├── ledger/                      # immutable double-entry: LedgerEntry, LedgerProjector,
│   ├── domain/                  #   ledger_service.go, invoice_ledger_poster.go, ledger_rebuild
│   ├── application/
│   │   └── interfaces/          #   ports this sub-context needs
│   └── infrastructure/
├── invoicing/                   # Invoice, InvoiceComposition, fee calc, numberers, PDF assembly,
│   ├── domain/                  #   recurring invoice generation
│   ├── application/
│   └── infrastructure/
├── payments/                    # Payment, PaymentAllocation, payment_center, gateways + webhooks,
│   ├── domain/                  #   payment_provider_credentials, payment_destination
│   ├── application/
│   └── infrastructure/
├── disbursement/                # Disbursement lifecycle + payment batches
├── expenses/                    # Expense, recurring_expense_schedule, vendor + vendor_account
├── accounts/                    # RenterAccount, OwnerAccount, AgencyAccount, owner_advance,
│                                #   ledger_adjustment, agency_period_summary
├── interfaces/http/             # routes split per sub-resource (invoice_routes, payment_routes, ...)
└── module.go                    # wires the sub-contexts + exposes the application service API + RegisterRoutes
```

> A *consumer* that needs financial data (e.g. rental reading an invoice) defines its **own** port
> in `rental/application/interfaces` and provides an adapter in `rental/infrastructure/adapters`
> that wraps financial's application service — financial does not publish a `contract/` package.

Sub-context dependency notes (all internal to `financial`, wired in `module.go`):
- `invoicing`, `payments`, `disbursement`, `expenses` **write** to `ledger` via a `ledger.Poster`
  port — they never reach into `ledger/domain` directly.
- `accounts` balances are **projected** from `ledger` (read model), consistent with today's
  event-driven projector.
- The Alt-B dual-feeder logic (`*_alt_b.go`) collapses into `ledger` + `invoicing`; **once the
  schedule→invoice cutover is done, the legacy feeder files are deleted** (this split is much
  cleaner to do *after* Alt-B finishes — see §12 sequencing).

### 7.2 `rental` — before / after

Same shape of problem: `application/services/` has `lease_service.go` (**101 KB**),
`payment_service.go` (**71 KB**), `prospect_service.go` (36 KB), `renter_service.go` (31 KB),
`reminder_service.go`, `vetting_workflow_service.go` (22 KB), `settlement_service.go`, all in one
package, over a 50-file `domain/`.

**Before (flattened — abbreviated):**

```
internal/modules/rental/
├── domain/                      # ~50 files: lease, lease_terms, lease_amendment, lease_transfer,
│                                #   lease_numbering, rent_payment, recurring_schedule,
│                                #   effective_schedule, payment_profile, prospect, vetting_workflow,
│                                #   renter (54KB), renter_activation, settlement, ...
├── application/
│   ├── services/                # lease_service.go (101KB), payment_service.go (71KB),
│   │                            #   prospect_service.go, renter_service.go, reminder_service.go,
│   │                            #   settlement_service.go, invoice_preview_service.go, ...
│   ├── handlers/
│   ├── queries/
│   └── dto/
├── infrastructure/              # ~40 repo dirs + adapters + scheduler + pdf + eventstore + encryption
├── presentation/                # 105-route rental_routes.go + ~27 handler dirs
└── api/                         # a SECOND http tree (api/handlers) — remove during Step 2
```

**After (sub-contexts under the module):**

```
internal/modules/rental/
├── events/                      # published lease/renter domain event types (async driving surface)
├── lease/                       # Lease aggregate + state machine, lease_terms, amendments,
│   ├── domain/                  #   transfers, numbering, auto-renewal
│   ├── application/
│   │   └── interfaces/          #   ports this sub-context needs
│   └── infrastructure/
├── billing/                     # rent_payment, recurring_schedule, effective_schedule,
│   ├── domain/                  #   payment_profile/cadence engine, reminders, invoice_preview,
│   ├── application/             #   payment matching/clearance
│   └── infrastructure/
├── renter/                      # renter (+ encryption), renter_activation, renter_code,
│   ├── domain/                  #   prospect, vetting_workflow, invitation
│   ├── application/
│   └── infrastructure/
├── settlement/                  # move-out settlement / net-balance calculation
├── interfaces/http/             # routes split per sub-resource; the old api/ tree folded in here
└── module.go                    # wires sub-contexts + exposes the application service API + RegisterRoutes
```

Sub-context dependency notes (internal to `rental`):
- `billing` depends on `lease` (read the active lease + effective schedule) via a port `billing`
  defines in its own `application/interfaces`.
- `renter`'s prospect→vetting→activation flow hands off to `lease` through events, matching the
  current event-driven workflow.
- `settlement` reads from `lease` + `billing`; it is the natural first sub-context to carve out
  because it is the most self-contained.
- The financial coupling (rental reads financial) is expressed as a **port rental defines in
  `rental/application/interfaces`**, implemented by an adapter in `rental/infrastructure/adapters`
  (the existing `financial_service_adapter.go` / `financial_service_bridge.go` are exactly this) —
  never a direct import of `financial/domain`. This is where the §5 ports & adapters work pays off.

### 7.3 Why keep them as sub-packages (not new top-level modules) — for now

`financial` and `rental` are the transactional heart of the system and are tightly coupled to each
other (rent → invoice → ledger → owner statement). Promoting their sub-contexts to top-level
`internal/modules/*` siblings prematurely would multiply cross-module contracts before the
coupling is understood. Sub-packages give you the smaller blast radius and clearer ownership now,
while keeping a single module boundary and a single wiring unit. Promotion to top-level can happen
later if a sub-context earns its own release cadence.

---

## 8. Should `documents/files` stay nested, or move up?

Today the file-storage bounded context lives **inside** the documents module at
`internal/modules/documents/files/` and is, notably, a **complete DDD module in its own right**:

```
internal/modules/documents/files/
├── domain/          # file.go (19KB), repositories.go  — File aggregate, classification
├── application/
│   ├── interfaces/  # storage_service.go port
│   └── services/    # file_service, secure_file_service, encrypted_file_service
├── infrastructure/
│   ├── storage/     # S3, MinIO, local, bucket_manager, secure_path_generator, image_processing
│   ├── cdn/         # cdn_manager
│   ├── repositories/# file_repository (sqlc)
│   └── migration/   # storage backend migrator
└── presentation/
    ├── handlers/    # file_handler, file_serving_handler, secure_file_serving_handler
    └── routes/      # file_routes, file_serving_routes
```

### Recommendation: **promote `files` to a top-level module** — `internal/modules/files/`

Move it up and out of `documents`. Reasons, all grounded in the current code:

1. **It is not a sub-part of documents; it is a shared capability.** File storage/serving is used
   well beyond document rendering — property images, prospect receipts, owner legal documents,
   import uploads, OCR inputs. Nesting it under `documents` implies a false ownership: every other
   module that stores a file conceptually depends on `documents`, which is wrong.
2. **It already has the full, independent DDD stack** (its own domain, application ports,
   infrastructure with S3/MinIO/CDN/local backends, presentation, and even its own storage-backend
   migrator). It is self-contained — the cheapest possible promotion.
3. **Distinct technical profile.** It is I/O-bound (object storage, CDN, image processing) with its
   own scaling and failure characteristics, unlike the document *rendering* pipeline
   (Handlebars + chromedp, CPU-bound). Keeping them separate clarifies both. `files` is also a
   plausible *future* service-extraction candidate (see §13) — promotion is a prerequisite.
4. **Boundary clarity.** After promotion, `documents` becomes a *consumer* of `files` through the
   existing `StorageService` port (store the rendered PDF, get a URL), exactly like every other
   module — instead of `documents` being a privileged owner.

**Target:**

```
internal/modules/files/           # promoted, top-level
├── domain/
├── application/
│   └── interfaces/                # StorageService port (already exists) — the driving surface
│                                  #   consumers depend on; + file event types
├── infrastructure/                #   (S3/MinIO/CDN/local backends, adapters, migrator)
├── interfaces/http/
└── module.go

internal/modules/documents/        # now a plain CONSUMER of files
└── ... (rendering, templates) — depends on files' StorageService port to persist/fetch artifacts
```

Migration is low-risk because it is mostly a directory move plus import-path updates
(`.../documents/files/...` → `.../files/...`), and the package already exposes the
`storage_service.go` **port** that consumers depend on. Do the move, then update `documents` and
any other importers to depend on the `files` `StorageService` port (in `files/application/interfaces`).
Add the §10 boundary test afterward so nothing re-nests it.

> If, for release-timing reasons, you cannot promote it immediately, at minimum stop other modules
> from importing `documents/files/...` directly and route them through the `storage_service.go`
> interface — so the eventual promotion is a pure move.

---

## 9. Grouping `auth` + `user` + `tenant` under an `identity` (IAM) module

**Yes — this is a sound grouping, and the code already behaves as if it were one bounded
context.** These three answer the three halves of "identity": `user` = *who you are*, `auth` =
*how you prove it*, `tenant` = *what organization you belong to*. Access control (RBAC/PBAC, RLS
tenant context) spans all three.

### The coupling is already there (grounded)

`auth` imports `user` and `tenant` packages across **33 files** — `auth`'s application services
(`authentication_service.go`, `registration_service.go`, `magic_link_service.go`,
`tenant_switching_service.go`, `unified_authorization.go`, …) depend directly on the `user` domain
/ repositories and the `tenant` domain. Today that is exactly the kind of cross-module coupling
§5 warns about; grouping the three into one module **reclassifies it as legitimate intra-module
coupling** and lets the boundary tests (§10) forbid everyone *else* from reaching into them.

### Recommended shape (mirrors the financial/rental sub-context pattern in §7)

```
internal/modules/identity/
├── auth/              # sessions, OTP, magic links, passkeys/WebAuthn, JWT, password reset
│   ├── domain/
│   ├── application/
│   │   └── interfaces/  # ports: AuthN result, current-user/tenant readers, authorization check
│   └── infrastructure/
├── user/              # users, roles/permissions, activation, invitations, onboarding,
│   ├── domain/        #   cross-tenant access, preferences
│   ├── application/
│   └── infrastructure/
├── tenant/            # agency provisioning, tenant settings, lease defaults, registration
│   ├── domain/
│   ├── application/
│   └── infrastructure/
├── interfaces/http/   # auth routes, user/role routes, tenant routes (public + system-admin planes)
└── module.go          # wires the three sub-contexts; exposes the identity application API + RegisterRoutes
```

Benefits:
- The heavy `auth → user`/`tenant` imports become internal wiring; the ~13 *other* modules that
  need "current user / current tenant / can-this-user-do-X" depend on an **identity port they
  define in their own `application/interfaces`** (satisfied by an identity adapter), not on three
  separate modules' internals.
- It gives the `/me` self-service resolver (api-surface §9, R-me-6) a natural home — one shared
  `owner_id`/`renter_id`-style resolution lives next to the identity primitives.
- It aligns the module map with the security model (one place owns authN, authZ, and tenancy).

### Important: **do NOT merge the database schemas**

Grouping the *code* into one module does **not** require touching the database, and the two should
not be conflated. The three PostgreSQL schemas — `auth`, `user_management`, `tenant` — should
**stay as they are**:

- **45 RLS-enabling migrations, 34+ RLS policies, and 67 `SECURITY DEFINER` functions reference
  these schemas by name** (e.g. `find_user_auth_context`, `session_lookup_bypass_rls`,
  `lookup_tenant_name`, membership/role lookups). Renaming or merging schemas would be a
  high-risk, low-value migration touching the most security-sensitive SQL in the system.
- **A module folder is not a database schema.** Go package layout and PostgreSQL schema layout are
  independent concerns; a single `identity` Go module can perfectly well own three DB schemas,
  exactly as the `financial` module already spans `financial` + related tables.
- The only zero-risk, optional change is **documentation**: describe `auth` + `user_management` +
  `tenant` as the *"identity schema group"* in `database-schema.md`. Any actual schema rename
  should be treated as "lazily, or never."

So: **consolidate the code, keep the schemas.** This is the cheapest high-value grouping in the
reorg — it matches existing coupling, needs no data migration, and directly enables the `/me`
scoping and authz-cutover work.

### Risk: `tenant` is referenced "everywhere" — does grouping it break things?

This is the right question to ask, and the answer is: **the risk is low, but only because two
things called "tenant" must not be confused.** Separating them is the key to a safe grouping.

**1. The ubiquitous "tenant" plumbing is NOT the tenant module.** The thing that is truly called
on every request — tenant *isolation* — lives in `shared/`, not in `internal/modules/tenant`:
- `internal/shared/infrastructure/database/tenant_context.go` — `ContextWithTenant`,
  `TenantFromContext`, the RLS `SET LOCAL app.current_tenant_id` / `SET ROLE` plumbing, and the
  `app.current_tenant()` SQL helper behind every RLS policy.
- `internal/shared/presentation/middleware/tenant_context.go` — `TenantContextMiddleware`.

Grouping the `tenant` **module** into `identity` **does not touch any of this.** The RLS
mechanism, the middleware, and `app.current_tenant()` stay exactly where they are in `shared`.
So the "everywhere" property — the multi-tenant isolation that gives the system its importance —
is unaffected by the move. This is the single most important point: *tenant isolation ≠ the tenant
module.*

**2. The tenant _module_'s actual external coupling is narrow and read-only.** Grounded in the
import graph, once you exclude the tenant module's own internal files and the auth/user files
(which become intra-`identity`), the genuine *external* consumers of `internal/modules/tenant/...`
are just:
- **rental** — `lease_service.go`, `renter_service.go`, `reminder_service.go`,
  `document_service.go` read `tenant/domain` for **lease defaults / tenant settings**.
- **financial** — payment handlers read tenant **payment-method catalog / country-pack** config,
  and integration wiring uses `tenant/application/resolvers` + `infrastructure/repositories`.

These are **configuration reads** (settings, lease defaults, fee/payment catalogs, regulatory
profile), not writes and not hot-path calls. That is exactly the shape that a **consumer-defined
port + adapter** (§5) handles cleanly.

**3. What the move actually changes.** Moving `internal/modules/tenant` →
`internal/modules/identity/tenant` changes **import paths** (`.../modules/tenant/...` →
`.../modules/identity/tenant/...`). That is mechanical and compiler-checked. The residual risks:

| Risk | Likelihood | Mitigation |
|---|---|---|
| Import-path churn across rental/financial consumers | Certain (mechanical) | One rename commit; the compiler finds every site. Do it in isolation from behavior changes. |
| A consumer keeps importing `tenant/domain` directly (coupling not actually reduced) | Medium | Introduce a **`TenantConfigReader` port** in each consumer's `application/interfaces` + an adapter; flip the §10 boundary test to forbid `identity/tenant/domain` imports from outside `identity`. |
| Confusing `identity/tenant` (the module) with tenant *isolation* (shared) for new engineers | Medium | Documentation: state plainly that isolation lives in `shared`; the module is agency/config. Consider naming the shared piece "tenant isolation" and the module "organization/agency config" if churn is acceptable (optional, low value). |
| DB coupling | None | The `tenant` schema and its RLS policies are untouched — code move only (see "do NOT merge schemas" above). |
| Circular import inside `identity` (auth↔user↔tenant) | Low | They already compile today with auth→user/tenant edges; keeping them in one module *removes* cross-module cycles rather than creating them. Shared ports live in each sub-context's `application/interfaces`. |

**4. Recommended safe path for `tenant` specifically.**
- Introduce a `TenantConfigReader` (or `TenantSettingsReader`) **port** in the `application/interfaces`
  of the *consumers* that read tenant config — primarily `rental` and `financial` — exposing only
  the slices they use (lease defaults, payment-method catalog, regulatory profile).
- Provide adapters (`rental/infrastructure/adapters`, `financial/infrastructure/adapters`) that wrap
  the tenant sub-context's repositories/resolvers.
- Only **then** do the folder move, so the move is a pure path rename over code that already talks
  through ports. Consumers never import `identity/tenant/domain`.
- Keep everything in `shared` (RLS, middleware, `app.current_tenant()`) untouched.

**Net:** the "tenant is called everywhere" concern is mostly about the RLS mechanism in `shared`,
which the grouping doesn't move. The tenant *module*'s real external coupling is a handful of
config reads in rental and financial — small, read-only, and exactly what ports & adapters were
made for. Grouping it under `identity` is safe provided you (a) leave the `shared` isolation
plumbing alone, (b) front the config reads with consumer ports before the move, and (c) keep the DB
schemas as-is.

### Sequencing note

Do the `identity` grouping **after** phase 3 (ports & adapters), because the whole point is to let
the ~13 external importers depend on **identity ports they define in their own
`application/interfaces`** (satisfied by identity adapters) instead of importing the three modules'
internals. It pairs
naturally with finishing the Casbin authz cutover (critical-analysis S2), since both converge on
"one place decides identity and access."

---

## 10. Step 5 — Enforce boundaries automatically *(so it doesn't regress)*

MAAGI already has an `internal/architecture/` package with guard tests (GORM baseline, migration
role, persistence abstraction). Extend it with import-boundary tests, for example:
- **No cross-module internal imports.** A test that scans imports and fails if any
  `internal/modules/<A>/...` imports `internal/modules/<B>/{domain,application,infrastructure}`
  for `A != B`. The sanctioned cross-module edges are: importing another module's **published
  event types** (`<B>/events`) and an adapter (`<A>/infrastructure/adapters`) satisfying a port
  `<A>` defined in its own `application/interfaces`. Everything else fails.
- **Layer direction.** Fail if `domain` imports `gin`, `gorm`, or a sibling module.
- **One HTTP convention.** Fail if a module reintroduces `presentation/` after migration.

Tools: a simple AST/`go/packages` test, or an off-the-shelf linter
(`go-arch-lint`, `depguard` in golangci-lint). Wire it into CI. This is what makes the
reorganization *stick*.

---

## 11. Step 6 — Housekeeping (quick wins, do anytime)

- Delete the 9 `*.go.bak` files and the deprecated `maintenance` `CanBe*` validators (git history
  is the backup).
- Rename `cmd/migrate` (file-storage tool) to avoid the clash with the `api migrate` subcommand.
- Decide gRPC's fate (complete it or remove the stubs) to cut dead surface area.
- Move seed data out of schema migrations (see database-schema R2).

---

## 12. Sequencing & risk

Do these in order; each is independently shippable and low-risk:

| Phase | Work | Risk | Payoff |
|---|---|---|---|
| 0 | Housekeeping (§11): delete `.bak`, rename `cmd/migrate` | Trivial | Immediate clarity |
| 1 | Add boundary-enforcement tests in `internal/architecture` (§10), initially as warnings | Low | Stops new coupling |
| 2 | Normalize HTTP layer naming to `interfaces/http` (§4) | Low, mechanical | One place for endpoints |
| 2b | Promote `documents/files` → top-level `internal/modules/files` (§8) | Low, mechanical | Removes false ownership; shared file capability |
| 3 | Consumer-defined ports (`application/interfaces`) + adapters (`infrastructure/adapters`); migrate the ~13 financial cross-module imports off `owner/domain` etc. (§5) | Medium | Real boundaries; flip §10 tests to errors |
| 4 | Per-module `Module` wiring; shrink `bootstrap/modules/*` (§6) | Medium | Reviewable wiring |
| 4b | Group `auth`+`user`+`tenant` into an `identity` module; external callers use identity ports (§9) — **code only, keep DB schemas** | Low–medium | Matches existing coupling; enables `/me` + authz work |
| 5 | Split `financial`/`rental` into sub-contexts (§7) | Higher | Tames the biggest modules |

**Do not** attempt phases 3–5 while the in-flight migrations (Alt-B ledger, GORM→sqlc, Casbin
cutover — see critical-analysis C3) are still live in parallel; finishing those first removes the
dual code paths that would otherwise double the reorganization work. In particular, the
`financial` split (§7.1) is best done *after* the Alt-B cutover so the `*_alt_b.go` dual-feeder
files can be deleted rather than carried into the new sub-contexts.

---

## 13. When (not) to extract a service

Stay a monolith until a *specific* module has a genuinely independent scaling profile, release
cadence, or team ownership — and its coupling has already been reduced to events + a contract
(phases 3–5). The most plausible first candidates for extraction *if* that day comes are the
promoted **`files`** module (I/O-bound object storage/CDN, §8), the **realtime hub**, and
**OCR / document rendering** (CPU-heavy chromedp) — precisely because they are I/O- or CPU-bound
differently from the transactional core, and (for `files`) already self-contained behind a
storage contract. The financial/ledger core should be the *last* thing to leave the monolith,
because it is the most transactionally coupled to everything else. The reorganization above is
what makes any future extraction cheap — but it is valuable on its own even if nothing is ever
extracted.
