package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	"maagi/internal/modules/financial/infrastructure/repositories"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RegisterEventHandlers registers financial module event handlers with the event bus.
func (m *FinancialModule) RegisterEventHandlers(app *bootstrap.Application) error {
	app.Logger.Info("Registering financial event handlers...")

	eventBus := app.EventSystem.GetEventBus()

	// Register settlement event handler (handles rental.lease.settlement_calculated)
	if err := financialEvents.RegisterSettlementEventHandlers(
		eventBus,
		m.renterAccountService,
		app.Logger,
		app.InboxStore,
		app.PilotPgxPool,
	); err != nil {
		return fmt.Errorf("failed to register settlement event handlers: %w", err)
	}

	// Settle-then-post (mobile-money Phase 0, P0-3): post the rent-collection ledger
	// entry when a payment settles (payment.completed), replacing the old
	// fire-and-forget goroutine with a durable, inbox-idempotent handler.
	if err := financialEvents.RegisterPaymentCompletedLedgerHandler(
		eventBus,
		m.paymentService,
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register payment completed ledger handler: %w", err)
	}

	// Renter self-service invoice application: apply a settled payment
	// carrying invoice_id (mobile-money renter self-service) to that invoice —
	// otherwise a completed payment only posts the ledger above and the
	// invoice itself is left unpaid. Independent of the ledger handler; both
	// subscribe to the same payment.completed event.
	if err := financialEvents.RegisterPaymentCompletedInvoiceApplicationHandler(
		eventBus,
		m.paymentService,
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register payment completed invoice application handler: %w", err)
	}

	// Payment receipt issuance: mints the official numbered payment receipt for
	// every completed payment. Independent of the other two handlers above; all
	// three subscribe to the same payment.completed event.
	if m.receiptIssuer != nil {
		if err := financialEvents.RegisterPaymentCompletedReceiptHandler(
			eventBus,
			m.receiptIssuer,
			app.Logger,
			app.InboxStore,
		); err != nil {
			return fmt.Errorf("failed to register payment completed receipt handler: %w", err)
		}
	}

	// Payout notice: a payout marked Paid (disbursement.paid) is announced to the
	// owner with the agency's payout_notice template, by email, SMS and WhatsApp.
	payoutNotice, err := buildPayoutNoticeService(app, repositories.NewDisbursementBatchRepository(app.PilotPgxPool))
	if err != nil {
		return fmt.Errorf("payout notice: %w", err)
	}
	if err := financialEvents.RegisterDisbursementPaidNoticeHandler(eventBus, payoutNotice, app.Logger, app.InboxStore); err != nil {
		return fmt.Errorf("failed to register disbursement paid notice handler: %w", err)
	}

	// Renter statement issuance: mints the official numbered rent notice per
	// go-forward period invoice. Registered BEFORE the PDF handler because the
	// shared invoice.created consumer dispatches handlers in registration order
	// (consumeMessagesForAllHandlers) — so the statement (and its AVIS- number) is
	// persisted before the rent notice PDF renders, letting the assembler stamp the
	// statement number on the document. Flag-gated (IsInvoiceGenerationEnabled,
	// default OFF), idempotent per (lease, period), excludes the importer.
	if m.renterStatementIssuer != nil {
		statementIssuingHandler := financialEvents.NewRenterStatementIssuingHandler(m.renterStatementIssuer, app.PilotPgxPool, app.Logger, app.InboxStore)
		statementIssuingHandler.SetRentNoticePaymentLinkSender(rentNoticeLinkSender{m: m})
		if err := eventBus.Subscribe(statementIssuingHandler.GetEventType(), statementIssuingHandler); err != nil {
			return fmt.Errorf("failed to subscribe renter statement issuing handler: %w", err)
		}
		app.Logger.Info("Registered financial invoice.created statement-issuing handler (before PDF; flag-gated, dormant by default)",
			sharedDomain.Field{Key: "event_type", Value: statementIssuingHandler.GetEventType()})
	}

	// invoice.created queues the invoice PDF render; the render job runs
	// InvoiceService.EnsureInvoicePDF (customizations-aware, idempotent).
	documentRenderTasks(app).Register(documentrender.KindInvoiceNotice, func(ctx context.Context, req documentrender.Request) error {
		return m.baseInvoiceService.EnsureInvoicePDF(ctx, req.EntityID, req.TenantID)
	})
	invoicePDFHandler := financialEvents.NewInvoicePDFEventHandler(documentRenderQueue(app), app.Logger)
	if err := eventBus.Subscribe(invoicePDFHandler.GetEventType(), invoicePDFHandler); err != nil {
		return fmt.Errorf("failed to subscribe financial invoice PDF handler: %w", err)
	}
	app.Logger.Info("Registered financial invoice.created PDF handler (transitioned from invoice module)",
		sharedDomain.Field{Key: "event_type", Value: invoicePDFHandler.GetEventType()})

	// G4 — charge leg on invoice issue (invoice-first close-out, docs/BACKLOG.md
	// §A IF-4): a second, independent subscriber on invoice.created that posts
	// the renter AR charge. Flag-gated (IsInvoiceGenerationEnabled, default OFF)
	// and idempotent — a no-op today.
	invoiceLedgerHandler := financialEvents.NewInvoiceLedgerPostingHandler(m.invoiceLedgerPoster, app.PilotPgxPool, app.Logger, app.InboxStore)
	if err := eventBus.Subscribe(invoiceLedgerHandler.GetEventType(), invoiceLedgerHandler); err != nil {
		return fmt.Errorf("failed to subscribe financial invoice ledger posting handler: %w", err)
	}
	app.Logger.Info("Registered financial invoice.created ledger-posting handler (flag-gated, dormant by default)",
		sharedDomain.Field{Key: "event_type", Value: invoiceLedgerHandler.GetEventType()})

	// Go-forward: generate the First Invoice on rental.lease.activated
	// (flag-gated, default OFF; docs .../invoice/07). Best-effort wiring.
	if err := wireFirstInvoiceGeneration(app, m); err != nil {
		return fmt.Errorf("failed to wire first-invoice generation: %w", err)
	}

	// Register engagement closed handler (handles engagement.closed → financial reconciliation)
	if err := financialEvents.RegisterEngagementClosedFinancialHandlers(
		eventBus,
		m.ownerAccountService,
		app.Logger,
		app.InboxStore,
		app.PilotPgxPool,
	); err != nil {
		return fmt.Errorf("failed to register engagement closed financial handlers: %w", err)
	}

	// Rent notice batch: after a legacy import completes,
	// render the rent notice PDF for the latest period invoice of every invoice-mode
	// lease in the tenant (docs/proposals/customizations gap closure). Flag-
	// gated and idempotent inside RentNoticeBatchService; best-effort —
	// never fails or retries the import completion.
	if err := financialEvents.RegisterImportCompletedRentNoticeHandler(
		eventBus,
		m.rentNoticeBatchService,
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register import completed rent notice handler: %w", err)
	}

	// P4: Register engagement-termination handler that finalises OwnerAccount status
	// based on balance (closed / pending_payout / overpaid). This is a second
	// subscriber on engagement.closed with a distinct inbox handler name — it runs
	// alongside the existing EngagementClosedFinancialHandler.
	if err := financialEvents.RegisterEngagementTerminatedOwnerAccountHandler(
		eventBus,
		m.ownerAccountService,
		app.Logger,
		app.InboxStore,
		app.PilotPgxPool,
	); err != nil {
		return fmt.Errorf("failed to register engagement terminated owner account handler: %w", err)
	}

	// Phase 4: subscribe work-order-completed handler to auto-create expenses.
	// Placed at the tail of the handler registration block so parallel Phase 5
	// additions (recurring expense scheduler) can be inserted before this comment
	// without conflict.
	if err := financialEvents.RegisterWorkOrderCompletedExpenseHandler(
		eventBus,
		m.expenseService,
		app.Logger,
	); err != nil {
		return fmt.Errorf("failed to register work_order_completed expense handler: %w", err)
	}

	// Phase 6 — Tax → Expense: subscribe tax.installment.due handler to auto-create
	// property_tax expenses so the owner statement captures tax liabilities.
	if err := financialEvents.RegisterTaxInstallmentDueExpenseHandler(
		eventBus,
		m.expenseService,
		app.Logger,
	); err != nil {
		return fmt.Errorf("failed to register tax_installment_due expense handler: %w", err)
	}

	// P5: Register tenant-created handler that provisions both agency account kinds
	// (commission_revenue + cash) for every new tenant. Idempotent — safe to replay.
	if err := financialEvents.RegisterTenantAgencyAccountProvisioningHandler(
		eventBus,
		m.agencyAccountService,
		app.Logger,
		app.InboxStore,
		app.PilotPgxPool,
	); err != nil {
		return fmt.Errorf("failed to register tenant agency account provisioning handler: %w", err)
	}

	// P3: Register LedgerProjector — subscribes to transaction.created and derives
	// paired LedgerEntry rows. Must be registered last in this block (no other handler
	// depends on it). The projector uses inbox deduplication + the DB unique partial
	// index uq_ledger_entries_transaction_leg for idempotent re-projection.
	//
	// We keep a reference to the projector so that P4.4 (PostPayout) can call
	// ProjectInline for synchronous projection within the payout transaction.
	m.ledgerProjector = financialEvents.NewLedgerProjector(
		m.ledgerRepo,
		app.InboxStore,
		app.Logger,
	)
	// Gap B (docs/proposals/architecture/ledger/alt-b-legacy-parity.md):
	// give the projector the account repos so it can update owner/renter/agency
	// balances inline with each ledger entry insert, restoring legacy semantics.
	m.ledgerProjector.WithAccountRepositories(
		m.ownerAccountRepo,
		m.renterAccountRepo,
		m.agencyAccountRepo,
	)
	// Additive: also give the projector the pgx tx-writer ports so the
	// pgx-tx-native projection path (ProjectInlineOnTx) can lock + update each
	// affected account and insert every ledger entry on one pgx.Tx — the
	// deadlock-safe write path. No existing caller of ProjectInline changes;
	// ProjectInlineOnTx stays dormant until a later bundle flips a caller onto
	// it. The concrete factory repos carry the *OnTx primitives, so these
	// assertions succeed in production wiring; if any fails the projector simply
	// degrades to placeholder-id inserts (fields left nil).
	ledgerTxW, ledgerOK := m.ledgerRepo.(*repositories.LedgerRepository)
	ownerTxW, ownerOK := m.ownerAccountRepo.(*repositories.OwnerAccountRepository)
	renterTxW, renterOK := m.renterAccountRepo.(*repositories.RenterAccountRepository)
	agencyTxW, agencyOK := m.agencyAccountRepo.(*repositories.AgencyAccountRepository)
	vendorTxW, vendorOK := m.vendorAccountRepo.(*repositories.VendorAccountRepository)
	if ledgerOK && ownerOK && renterOK && agencyOK && vendorOK {
		m.ledgerProjector.WithPgxTxWriters(ledgerTxW, ownerTxW, renterTxW, agencyTxW, vendorTxW)
	} else {
		app.Logger.Warn("LedgerProjector: pgx tx-writers not fully wired — pgx projection path will degrade to placeholder-id inserts",
			sharedDomain.Field{Key: "ledger", Value: ledgerOK},
			sharedDomain.Field{Key: "owner", Value: ownerOK},
			sharedDomain.Field{Key: "renter", Value: renterOK},
			sharedDomain.Field{Key: "agency", Value: agencyOK},
			sharedDomain.Field{Key: "vendor", Value: vendorOK})
	}
	// Phase 3 #2: vendor read repo for vendor_payment leg resolution.
	m.ledgerProjector.WithVendorAccountRepository(m.vendorAccountRepo)
	// The async Handle path now writes ledger entries + account balances on a
	// tenant-scoped pgx transaction opened from the pilot pool. This is the sole
	// writer for transaction.created and has no GORM fallback once flipped, so a
	// nil pool is a fatal wiring error — fail loud rather than let the async
	// projector no-op every event at runtime.
	if app.PilotPgxPool == nil {
		return fmt.Errorf("LedgerProjector: pilot pgx pool is nil; the async transaction.created projection path cannot run without it")
	}
	m.ledgerProjector.WithPilotPool(app.PilotPgxPool)
	if err := eventBus.Subscribe(m.ledgerProjector.GetEventType(), m.ledgerProjector); err != nil {
		return fmt.Errorf("failed to register ledger projector: %w", err)
	}
	app.Logger.Info("LedgerProjector registered",
		sharedDomain.Field{Key: "event_type", Value: m.ledgerProjector.GetEventType()})

	// Renter-credit lifecycle (renter-credit-lifecycle.md) — auto-apply a renter's
	// standing credit to their open invoices at invoice issue. Built HERE because
	// it needs the projector (just wired) plus the transaction service + repos from
	// Startup. Gated on the same invoice-first flag as the ledger poster so it stays
	// dormant until invoice-first posting is on. nil-safe: when the invoice repo
	// isn't the concrete type the applier is simply not wired (unchanged behaviour).
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok && app.PilotPgxPool != nil {
		creditApplier := financialServices.NewRenterCreditApplicationService(
			repositories.NewRenterCreditRepository(app.PilotPgxPool),
			concreteInv,
			m.renterAccountRepo,
			m.ownerAccountRepo,
			m.transactionService,
			m.ledgerProjector,
			database.NewPgxTxManager(app.PilotPgxPool),
			app.Logger,
		).WithEnabledFlag(func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() }).
			// #494: record a method="credit" payment_allocation per settlement so the
			// invoice "Payments applied" view surfaces the "Credit carried forward" line.
			WithAllocationWriter(repositories.NewPaymentAllocationRepository(app.PilotPgxPool)).
			// §14 — authored commission rules drive the credit-application commission
			// (% or fixed, incl. overrides); nil-safe, legacy rate otherwise.
			WithCommissionResolver(m.commissionResolver)
		invoiceLedgerHandler.WithCreditApplier(creditApplier)
		// Expose the credit applier so the P0.3 reconciliation (built later in
		// wireRecurringInvoiceGeneration) can reuse it as the prepaid-drain port.
		app.ServiceRegistry.MustRegister("financial.renterCreditApplier", creditApplier)
		app.Logger.Info("  - Renter-credit auto-apply wired into invoice.created ledger-posting handler (flag-gated)")
		// Settlement-time drawdown: apply standing credit to a payment's in-scope
		// invoices before allocating the new cash (nil-safe).
		if m.paymentCorrelation != nil {
			m.paymentCorrelation.SetCreditDrawdown(creditApplier)
			app.Logger.Info("  - Renter-credit settlement-time drawdown wired into PaymentCorrelationService (flag-gated)")
		}
	}

	// P4.4 — wire Alt-B pipeline into OwnerAccountService now that the projector
	// exists. The Alt-B pipeline is the only path.
	m.ownerAccountService.WithAltBPayoutPipeline(
		m.transactionService,
		m.ledgerProjector,
	)
	app.Logger.Info("  - OwnerAccountService Alt-B payout pipeline wired")

	// P4 Wave 4 (P4.5–P4.9) + Wave 6 (P4.14-P4.16) — wire the Alt-B pipeline into
	// LedgerService for all UI-exposed ledger writers. The Alt-B path is the only path.
	m.ledgerService.WithAltBPipeline(m.transactionService, m.ledgerProjector)

	// Owner advances and the review bucket post inline through the projector.
	// Both services are built in RegisterRoutes, which runs before this.
	if m.ownerAdvanceService != nil {
		m.ownerAdvanceService.WithLedgerProjector(m.ledgerProjector)
	}
	if m.reviewService != nil {
		m.reviewService.SetLedgerProjector(m.ledgerProjector)
	}

	// Wire the ctx-only write ports LedgerService's Alt-B writers use. Every write
	// method runs its unit-of-work via the TxManager (wired above) and persists
	// through these ports, which enlist in the ambient tx (renter/owner/agency/
	// vendor account writers + the ledger port + outboxStore.SaveEventCtx). The
	// concrete factory repos implement the ctx-only methods; fail loud if any
	// assertion misses so a live path never silently reverts.
	if w, ok := m.renterAccountRepo.(financialServices.RenterAccountPgxWriter); ok {
		m.ledgerService.WithRenterAccountPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: renterAccountRepo does not implement RenterAccountPgxWriter; LedgerService Alt-B renter pgx write path cannot be wired")
	}
	if w, ok := m.ownerAccountRepo.(financialServices.OwnerAccountPgxWriter); ok {
		m.ledgerService.WithOwnerAccountPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: ownerAccountRepo does not implement OwnerAccountPgxWriter; LedgerService Alt-B owner pgx write path cannot be wired")
	}

	// Phase B (Bundle 5b-5b-iii) — wire the pgx read/write ports the flipped
	// expense-void writer (postExpenseVoidLegacy, the last live GORM write in the
	// module) needs beyond the renter/owner ports above: the ledger port (on-tx
	// read of the original legs + batch insert of the mirror legs) and the
	// agency/vendor account balance ports (a void reversal can touch any of the
	// four account types). This path is UNCONDITIONAL (the void is always pgx
	// now, regardless of the expense-void flag), so fail loud if any concrete
	// assertion misses.
	if w, ok := m.ledgerRepo.(financialServices.LedgerPgxWriter); ok {
		m.ledgerService.WithLedgerPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: ledgerRepo does not implement LedgerPgxWriter; LedgerService expense-void pgx path cannot be wired")
	}
	if w, ok := m.agencyAccountRepo.(financialServices.AgencyAccountPgxWriter); ok {
		m.ledgerService.WithAgencyAccountPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: agencyAccountRepo does not implement AgencyAccountPgxWriter; LedgerService expense-void agency balance write cannot be wired")
	}
	if w, ok := m.vendorAccountRepo.(financialServices.VendorAccountPgxWriter); ok {
		m.ledgerService.WithVendorAccountPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: vendorAccountRepo does not implement VendorAccountPgxWriter; LedgerService expense-void vendor balance write cannot be wired")
	}

	app.Logger.Info("  - LedgerService Alt-B Wave 4+6 pipeline wired")

	// P4 Wave 5 — wire Alt-B pipeline for the 7 remaining non-expense writers.
	// The Alt-B pipeline is the only path for each.

	// P4.4a / P4.4b — OwnerAccountService PostCredit / PostDebit.
	m.ownerAccountService.WithAltBCreditDebitPipeline(
		m.transactionService,
		m.ledgerProjector,
	)
	app.Logger.Info("  - OwnerAccountService Alt-B credit/debit pipeline wired")

	// P4.10 / P4.11 — RenterAccountService ProcessSettlement / RecordRefund.
	m.renterAccountService.WithAltBPipeline(
		m.transactionService,
		m.ledgerProjector,
	)
	app.Logger.Info("  - RenterAccountService Alt-B pipeline wired")

	// P4.12 / P4.13 — AgencyAccountService PostIncome / PostExpense.
	m.agencyAccountService.WithAltBPipeline(
		m.transactionService,
		m.ledgerProjector,
	)
	app.Logger.Info("  - AgencyAccountService Alt-B pipeline wired")

	// P4.17 — LedgerAdjustmentService Post.
	m.ledgerAdjustmentService.WithAltBPipeline(
		m.transactionService,
		m.ledgerProjector,
	)
	app.Logger.Info("  - LedgerAdjustmentService Alt-B pipeline wired")

	// IF-5a — the rolling recurring invoice generator (River sweeper) + the P0.3
	// on-demand import↔schedule reconciliation worker. Wired LAST so its
	// dependencies are fully built: the invoice ledger poster (pgx writers wired
	// above) that the generator posts charges through, and the renter credit
	// applier (registered above) that the reconciliation reuses as the prepaid
	// drain port. Gated on invoice_generation_enabled: a no-op (River not started)
	// when the flag is OFF.
	if err := wireRecurringInvoiceGeneration(app, m); err != nil {
		return fmt.Errorf("failed to wire recurring invoice generation: %w", err)
	}

	app.Logger.Info("Financial event handlers registered successfully")
	return nil
}
