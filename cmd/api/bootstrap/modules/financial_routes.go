package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	authServices "maagi/internal/modules/auth/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/infrastructure/repositories"
	financialHandlers "maagi/internal/modules/financial/presentation/handlers"
	financialRoutes "maagi/internal/modules/financial/presentation/routes"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userServices "maagi/internal/modules/user/application/services"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// RegisterRoutes sets up financial routes following Pattern B
// Creates audited invoice service wrapper and handlers from module's services, then passes them to route setup function
func (m *FinancialModule) RegisterRoutes(
	app *bootstrap.Application,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
	userActivityService *userServices.UserActivityService,
) error {
	app.Logger.Info("Registering financial HTTP routes...")

	// Get Documents Module service for audited invoice service
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*DocumentsModule)

	// Create audited wrapper around the base invoice service (needs userActivityService)
	m.invoiceService = financialServices.NewAuditedInvoiceService(
		m.invoiceRepo,
		documentsModule.GetDocumentGenerationService(), // NEW: Documents Module integration
		app.EventSystem.GetEventBus(),
		app.Logger,
		userActivityService,
		app.OutboxStore,
	)

	// Mark-paid records a real payment (allocation + ledger post) instead of only
	// flipping the invoice status.
	if m.invoicePaymentService != nil {
		m.invoiceService.SetInvoiceSettler(m.invoicePaymentService)
		m.baseInvoiceService.SetInvoiceSettler(m.invoicePaymentService)
	}

	// Cancelling an invoice releases its unpaid charge on the renter account.
	if m.invoiceLedgerPoster != nil {
		m.invoiceService.SetInvoiceChargeReverser(m.invoiceLedgerPoster)
		m.baseInvoiceService.SetInvoiceChargeReverser(m.invoiceLedgerPoster)
	}

	// Create handlers from module's services (Pattern B: handlers created by module)
	invoiceHandler := financialHandlers.NewInvoiceHandler(m.invoiceService, repositories.NewPaymentAllocationRepository(app.PilotPgxPool))
	// #499 — country-pack tax-line policy (invoice.tax_line: auto|hidden|always)
	// overrides the DTO's automatic show_tax_line. Nil-safe: without the reader the
	// automatic rule (show only when tax ≠ 0) stands, which already suits CI.
	if reader, ok := bootstrap.GetTyped[taxLinePackCountryReader](app.ServiceRegistry, "tenant.countryPackReader"); ok {
		taxLineResolver := tenantResolvers.NewTaxLinePolicyResolver(reader)
		// CFG.1c: source the L0 default from config.platform_configs (admin-editable),
		// falling back to the Go const. Nil-safe if the provider isn't registered.
		if p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName); err == nil && p != nil {
			taxLineResolver.SetL0Provider(p)
		}
		invoiceHandler.SetTaxLinePolicyResolver(taxLineResolver)
		app.Logger.Info("Invoice tax-line policy resolver wired (L0 config + country-pack L1; invoice.tax_line)")
	}
	m.invoiceHandler = invoiceHandler
	m.revenueHandler = financialHandlers.NewRevenueHandler(m.revenueService)

	// Renter Statements (avis d'échéance): list / generate-PDF / download for the
	// agency Statements UI. The period-invoice lookup is a narrow port satisfied
	// structurally by *repositories.InvoiceRepository (FindRecurringInvoiceForLeasePeriod
	// is not on the domain.InvoiceRepository interface — same pattern as the
	// LatestRecurringInvoicesForTenant port used elsewhere in this file).
	// Best-effort lease/property/renter display fields are wired only when the
	// rental+property repositories are already registered.
	if m.renterStatementRepo != nil {
		var invoiceLookup financialHandlers.RenterStatementInvoiceLookup
		if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
			invoiceLookup = concreteInv
		}
		var enrichment financialHandlers.StatementEnrichmentResolver
		if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
			if propertyRepo, ok := bootstrap.GetTypedRepo[propertyDomain.PropertyRepository](app.RepositoryRegistry, "property.property"); ok {
				enrichment = statementEnrichmentAdapter{
					leases:     rentalRepo.Leases(),
					renters:    rentalRepo.RenterProfiles(),
					properties: propertyRepo,
				}
			}
		}
		m.renterStatementHandler = financialHandlers.NewRenterStatementHandler(
			m.renterStatementRepo,
			invoiceLookup,
			m.invoiceService,
			documentsModule.GetDocumentGenerationService(),
			enrichment,
			app.Logger,
		)
	}

	// Phase 1C: resolve tenant repo from registry for ListPaymentMethods.
	var tenantRepo tenantDomain.TenantRepository
	if raw := app.RepositoryRegistry.Get("tenant.tenant"); raw != nil {
		if r, ok := raw.(tenantDomain.TenantRepository); ok {
			tenantRepo = r
		}
	}

	// Mobile-money: build the credential-management handler now that tenantRepo is
	// available (it resolves the tenant country for the supported-gateways check).
	if m.paymentProviderCredentialService != nil {
		m.paymentProviderCredentialHandler = financialHandlers.NewPaymentProviderCredentialHandler(
			m.paymentProviderCredentialService, tenantRepo)
	}

	// P3 — i18n: wire tenant language resolver into ledger services so that
	// ledger entry descriptions are generated in the tenant's primary language.
	if tenantRepo != nil {
		langResolver := newTenantLangResolverAdapter(tenantRepo)
		m.ledgerService.SetTenantLanguageResolver(langResolver)
		m.ownerAccountService.SetTenantLanguageResolver(langResolver)
		app.Logger.Info("P3: tenant language resolver wired into ledger + owner-account services")

		// Invoice-module retirement: render invoice PDFs in the tenant's country
		// civil date format (DD/MM/YYYY for CI, etc.) via the shared helper. The
		// GormTenantRepository satisfies financialServices.TenantCountryReader
		// (GetCountry). Ports the customizations-awareness the invoice module owned.
		m.baseInvoiceService.SetTenantCountryReader(tenantRepo)
		app.Logger.Info("Invoice PDF: tenant country reader wired for civil date formatting")
	} else {
		app.Logger.Info("P3: tenant repo not available — ledger descriptions will default to 'fr'")
	}

	// Renter statements: wire the renter-portal self-scoped read path, the
	// agency can_send gating, and the "send avis" email. All optional — a missing
	// dependency disables only its own capability, never panics.
	if m.renterStatementHandler != nil {
		if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
			renters := rentalRepo.RenterProfiles()
			m.renterStatementHandler.SetRenterIdentityResolver(renterIdentityAdapter{renters: renters})
			var lang tenantLanguageGetter
			if tenantRepo != nil {
				lang = newTenantLangResolverAdapter(tenantRepo)
			}
			m.renterStatementHandler.SetRenterContactResolver(renterContactAdapter{renters: renters, lang: lang})
			app.Logger.Info("Renter statements: renter-portal /me + can_send resolvers wired")
		}
		if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
			m.renterStatementHandler.SetAvisSender(avisEmailAdapter{emailService: emailSvc}, app.Config.GetFrontendURL())
			app.Logger.Info("Renter statements: avis email sender wired")
		} else {
			app.Logger.Info("Renter statements: email service unavailable — send action disabled")
		}
	}

	// Tenant-configurable invoice numbering: assign invoice numbers from the
	// tenant's numbering scheme (document_type=invoice), falling back to the
	// built-in default. Replaces the timestamp+random placeholder on the persist
	// paths (CreateInvoice + First Invoice generator).
	// Numberer/writer/correlation were built in Startup; here we just wire the
	// numberer into the invoice service (baseInvoiceService is built above).
	if m.invoiceNumberer != nil {
		// Wire the numberer into BOTH invoice-creation services: baseInvoiceService
		// (recurring generation) AND the audited service the HTTP handler uses
		// (its own wrapped base). Without the audited wiring, API-created invoices
		// kept the domain placeholder number instead of a tenant-scheme number.
		m.baseInvoiceService.SetNumberer(m.invoiceNumberer)
		if m.invoiceService != nil {
			m.invoiceService.SetNumberer(m.invoiceNumberer)
		}
		app.Logger.Info("Invoice numbering: tenant-configurable numberer wired into InvoiceService (base + audited)")
	}
	// The audited service the HTTP handlers use wraps its own base: it takes
	// the same render job queue and rent notice numbering as
	// baseInvoiceService (wired in Startup).
	if m.invoiceService != nil {
		m.invoiceService.SetRenderQueue(documentRenderQueueImpl(app), interactiveWait())
		if m.renterStatementIssuer != nil && m.renterStatementRepo != nil {
			m.invoiceService.SetRentNoticeNumberer(
				financialServices.NewStatementRentNoticeNumberer(m.renterStatementIssuer, m.renterStatementRepo))
		}
		app.Logger.Info("Invoice PDFs: render job queue and rent notice numbering wired into the audited InvoiceService")
	}
	if m.invoiceNumberer != nil {
		// sqlc pilot WRITE path (Track C — GORM-exit): route CreateInvoice's number
		// reservation + invoice/item inserts + outbox events onto ONE
		// database.RunInTenantTx. The writer is the concrete invoice repository's
		// tx-bound CreateInvoiceOnTx. The pgx write path is mandatory (Phase 0 —
		// §5.5a; the GORM write path was retired), so the pool is wired in every
		// runtime. Wired on both services so the HTTP create path uses pgx too, not
		// just recurring gen.
		if app.PilotPgxPool != nil {
			if writer, ok := m.invoiceRepo.(financialServices.InvoicePgxWriter); ok {
				invoiceTxManager := database.NewPgxTxManager(app.PilotPgxPool)
				m.baseInvoiceService.WithSQLCPilot(invoiceTxManager, writer)
				if m.invoiceService != nil {
					m.invoiceService.WithSQLCPilot(invoiceTxManager, writer)
				}
				app.Logger.Info("Invoice sqlc pilot WRITE path wired (base + audited; pgx mandatory)")
			}
		}
	}

	// Payment Method Catalog Phase 2, Stage B — wire the resolver's L1
	// (country pack) and L2 (tenant override) ports so ListForTenant resolves
	// L0 -> L1 -> L2 instead of L0-only region filtering. Both are nil-safe:
	// if either dependency is unavailable, that layer simply contributes
	// nothing and ListForTenant falls back to its pre-Stage-B behavior. See
	// docs/proposals/customizations/01-framework-proposal.md
	// §"Payment Method Catalog Phase 2 alignment".
	var paymentMethodPackReader financialServices.PaymentMethodPackReader
	if reader, ok := bootstrap.GetTyped[paymentMethodPackCountryReader](app.ServiceRegistry, "tenant.countryPackReader"); ok {
		paymentMethodPackReader = reader
	} else {
		app.Logger.Warn("Payment method catalog: tenant.countryPackReader unavailable — L1 country-pack methods will not be consulted")
	}
	m.paymentMethodCatalog.SetResolverPorts(paymentMethodPackReader, paymentMethodTenantOverrideAdapter{tenants: tenantRepo})

	// Expense and payout-payment channels are checked against the same tenant
	// catalog as payments.
	catalog := m.paymentMethodCatalog
	channelValidator := func(ctx context.Context, tenantID sharedDomain.ID, code string) bool {
		profile := ""
		if tenantRepo != nil {
			if rp, err := tenantRepo.GetRegulatoryProfile(ctx, tenantID); err == nil {
				profile = rp
			}
		}
		return catalog.IsValidForTenant(ctx, code, tenantID, profile)
	}
	if m.expenseService != nil {
		m.expenseService.SetChannelValidator(channelValidator)
	}

	m.paymentHandler = financialHandlers.NewPaymentHandler(m.paymentService, m.paymentMethodCatalog, tenantRepo)

	// Renter-safe payment self-service (task #427: POST/GET /payments/me*).
	// Reuses the SAME user→renter-profile identity resolver already wired for
	// the renter-statement /me endpoints (renterIdentityAdapter, above) rather
	// than introducing a second lookup path. Nil-safe like that wiring — a
	// missing rental repo disables only /payments/me*, never the rest of
	// PaymentHandler. The invoice reader is mandatory (fail loud): m.invoiceService
	// is constructed unconditionally earlier in this function, so a nil here would
	// mean a real wiring regression, not an expected runtime absence.
	paymentHandlerConcrete := m.paymentHandler.(*financialHandlers.PaymentHandler)
	if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
		paymentHandlerConcrete.SetRenterIdentityResolver(renterIdentityAdapter{renters: rentalRepo.RenterProfiles()})
		if m.invoiceService == nil {
			app.Logger.Fatal("financial: invoice service is nil — renter payment self-service requires invoice lookup")
		}
		paymentHandlerConcrete.SetInvoiceReader(m.invoiceService)
		// Pay-toward-account (per-lease) balance + FIFO settlement source.
		if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
			paymentHandlerConcrete.SetLeaseInvoiceReader(concreteInv)
		}
		if m.paymentProviderCredentialService != nil {
			paymentHandlerConcrete.SetPaymentProviderCredentialService(m.paymentProviderCredentialService)
		} else {
			app.Logger.Warn("Renter payment self-service: mobile-money credential service unavailable — POST /payments/me will return 503")
		}
		if m.receiptRepo != nil && m.receiptPDFGenerator != nil {
			paymentHandlerConcrete.SetReceiptSupport(m.receiptRepo, m.receiptPDFGenerator)
			app.Logger.Info("Renter payment receipt download wired (GET /renters/me/payments/:id/receipt)")
		}
		app.Logger.Info("Renter payment self-service wired (POST /payments/me, GET /payments/me/:id)")

		// Payment links: a renter pays a lease balance without signing in, from a
		// link sent by the agency (email first; SMS / WhatsApp plug in as notifiers).
		leaseContacts := repositories.NewLeaseRenterContactReader(app.PilotPgxPool)
		paymentHandlerConcrete.SetLeaseRenterContactReader(leaseContacts)
		if receiptGen, ok := m.receiptPDFGenerator.(*receiptPDFGeneratorAdapter); ok {
			receiptGen.renterContacts = leaseContacts
			if tenantRepo != nil {
				receiptGen.tenantLanguage = newTenantLangResolverAdapter(tenantRepo)
			}
		}
		linkService := financialServices.NewPaymentLinkService(
			repositories.NewPaymentLinkRepository(app.PilotPgxPool),
			leaseContacts,
			app.Config.GetFrontendURL(),
			paymentHandlerConcrete.AgencyName,
		)
		if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
			linkService.RegisterNotifier(paymentLinkEmailNotifier{emailService: emailSvc})
		} else {
			app.Logger.Warn("Payment links: email service unavailable — links can be issued but not emailed")
		}
		if smsSvc, ok := bootstrap.GetTyped[notificationInterfaces.SMSService](app.ServiceRegistry, "notification.smsService"); ok {
			linkService.RegisterNotifier(paymentLinkPhoneNotifier{channel: "sms", sms: smsSvc, country: paymentHandlerConcrete.TenantCountry})
		}
		if waSvc, ok := bootstrap.GetTyped[notificationInterfaces.WhatsAppService](app.ServiceRegistry, "notification.whatsAppService"); ok {
			linkService.RegisterNotifier(paymentLinkPhoneNotifier{channel: "whatsapp", whatsApp: waSvc, country: paymentHandlerConcrete.TenantCountry})
		}
		if snap, ok := tenantRepo.(configSnapshotReader); ok {
			linkService.SetPolicyReader(paymentLinkPolicyAdapter{snap: snap})
		} else {
			linkService.SetPolicyReader(paymentLinkPolicyAdapter{})
		}
		paymentHandlerConcrete.SetPaymentLinkSupport(linkService, repositories.NewRenterPaymentPreferenceRepository(app.PilotPgxPool))
		// A payment link goes out with each new rent notice (agency setting, on by default).
		if m.renterStatementRepo != nil {
			grace := leaseGraceDaysAdapter{leases: rentalRepo.Leases()}
			if eff, ok := bootstrap.GetTyped[*rentalServices.LeaseEffectiveProfileResolver](app.ServiceRegistry, LeaseEffectiveProfileResolverName); ok && eff != nil {
				grace.profiles = eff
			}
			m.rentNoticeLinks.Store(financialServices.NewRentNoticePaymentLinks(m.invoiceRepo, m.renterStatementRepo, grace, linkService))
		}
		// The receipt of a payment made through a link goes to the renter on the link's channel.
		if m.receiptIssuer != nil {
			m.receiptIssuer.SetReceiptDelivery(paymentLinkReceiptDelivery{links: linkService, pdf: m.receiptPDFGenerator})
		}
		paymentHandlerConcrete.SetPublicFrontendURL(app.Config.GetFrontendURL())
		app.Logger.Info("Payment links wired (POST /payment-links, /public/payment-links/:token)")
	} else {
		app.Logger.Warn("Renter payment self-service disabled: rental.rental repository unavailable")
	}

	m.reportingHandler = financialHandlers.NewReportingHandler(
		m.trackingService,
		m.transactionService,
		m.commissionService,
	)
	m.recurringScheduleHandler = financialHandlers.NewRecurringScheduleHandler(
		m.recurringScheduleService,
		m.recurringInvoiceGenerationService,
		app.Logger,
	)

	// Create account handler
	accountHandler := financialHandlers.NewAccountHandler(
		m.renterAccountService,
		m.ownerAccountService,
		m.agencyAccountService,
		m.ledgerService,
	)

	// P2 — Agency period summary: three-card header on the agency tab.
	agencyPeriodSummaryService := financialServices.NewAgencyPeriodSummaryService(repositories.NewAgencyPeriodSummaryReader(app.PilotPgxPool))
	accountHandler.WithAgencyPeriodSummaryService(agencyPeriodSummaryService)

	// Surface standing renter credit (overpayments + opening-balance seeds) on the
	// renter Account Ledger so those movements aren't invisible.
	accountHandler.WithRenterCreditReader(repositories.NewRenterCreditRepository(app.PilotPgxPool))
	ownerFundsService := financialServices.NewOwnerFundsService(repositories.NewOwnerFundsRepository(app.PilotPgxPool))
	accountHandler.WithOwnerFundsService(ownerFundsService)

	// Create expense and vendor handlers
	m.expenseHandler = financialHandlers.NewExpenseHandler(m.expenseService).
		WithSummarizer(repositories.NewExpenseRepository(app.PilotPgxPool).(*repositories.ExpenseRepository))
	m.vendorHandler = financialHandlers.NewVendorHandler(m.vendorService)

	// Phase 2b: Create LedgerAdjustmentHandler
	m.ledgerAdjustmentHandler = financialHandlers.NewLedgerAdjustmentHandler(m.ledgerAdjustmentService)

	// Phase 5: Create RecurringExpenseScheduleHandler
	m.recurringExpenseScheduleHandler = financialHandlers.NewRecurringExpenseScheduleHandler(m.recurringExpenseScheduleService)

	// Phase 8 — Owner Advances: create handler from service instantiated in Startup.
	m.ownerAdvanceHandler = financialHandlers.NewOwnerAdvanceHandler(m.ownerAdvanceService).
		WithOwnerNames(repositories.NewOwnerNameReader(app.PilotPgxPool))

	// P6c — Payment Center: ad-hoc vendor payment + renter refund.
	m.paymentCenterService = financialServices.NewPaymentCenterService(
		m.transactionService,
		m.ledgerProjector,
		repositories.NewPaymentCenterKPIReader(app.PilotPgxPool),
		app.Logger,
	)
	if app.PilotPgxPool == nil {
		app.Logger.Fatal("financial: PilotPgxPool is nil — PaymentCenterService record-payment write paths require it")
	}
	m.paymentCenterService.WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	m.paymentCenterHandler = financialHandlers.NewPaymentCenterHandler(m.paymentCenterService, app.Logger)

	// P6 — Batch payout UX: status polling + partial retry.
	m.paymentBatchService = financialServices.NewPaymentBatchService(repositories.NewPaymentBatchRepository(app.PilotPgxPool), app.Logger)
	m.paymentBatchHandler = financialHandlers.NewPaymentBatchHandler(m.paymentBatchService, app.Logger)

	// P1 Wave 4: Disbursement + PartyAccount services and handlers.
	//
	// PayeeResolver: stub for Phase 1 — returns a minimal snapshot map so the
	// disbursement can be persisted without real owner/vendor/rental resolution.
	// TODO Phase 3: wire real owner/vendor/rental resolvers here.
	stubPayeeResolver := &stubPayeeResolverImpl{}

	partyAccountChanges, ok := m.partyAccountRepo.(financialDomain.PartyAccountChangeRepository)
	if !ok {
		return fmt.Errorf("financial: party account repository cannot record account changes")
	}
	m.partyAccountService = financialServices.NewPartyAccountService(
		m.partyAccountRepo,
		partyAccountChanges,
		database.NewPgxTxManager(app.PilotPgxPool),
		app.Logger,
	)
	m.disbursementService = financialServices.NewDisbursementService(
		m.disbursementRepo,
		m.partyAccountRepo,
		m.transactionService, // disbursementTransactionCreator (CreateTransactionCtx)
		m.ledgerProjector,    // disbursementLedgerProjector (non-nil after RegisterEventHandlers)
		app.Logger,
		stubPayeeResolver,
	)
	// Transition runs its disbursement-write + ledger-post on one driver-agnostic
	// unit-of-work (persistence.TxManager over the pilot pgx pool).
	if app.PilotPgxPool == nil {
		app.Logger.Fatal("financial: PilotPgxPool is nil — DisbursementService.Transition requires it")
	}
	if w, ok := m.disbursementRepo.(*repositories.DisbursementRepository); ok {
		m.disbursementService.WithDisbursementPgxWriter(w).WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)).
			WithPaymentRepository(repositories.NewDisbursementPaymentRepository(app.PilotPgxPool)).
			WithChannelValidator(channelValidator)
		// disbursement.paid → the owner's payout notice; without the outbox no notice would go out.
		if app.OutboxStore == nil {
			app.Logger.Fatal("financial: the outbox is not wired — payout notices cannot be sent")
		}
		m.disbursementService.WithOutbox(app.OutboxStore)
	} else {
		app.Logger.Fatal("financial: disbursementRepo does not implement the pgx tx-writer — DisbursementService.Transition cannot run on pgx")
	}
	m.disbursementHandler = financialHandlers.NewDisbursementHandler(m.disbursementService)
	m.partyAccountHandler = financialHandlers.NewPartyAccountHandler(m.partyAccountService)
	if reader, ok := m.paymentRepo.(financialDomain.CollectionAccountPaymentReader); ok {
		m.partyAccountHandler.WithPaymentReader(reader)
	} else {
		return fmt.Errorf("financial: payment repository cannot list collection account payments")
	}

	// F2b-B scaffold: derived per-owner cleared-funds reader, backing both the
	// GET /disbursements/cleared-funds observability endpoint and (once
	// DisbursementClearanceGateEnabled is flipped on) the Create clearance
	// gate. SumOwnerClearedFunds lives on the concrete ledger repo (not the
	// domain.LedgerRepository interface — same reasoning as the IF-1b
	// owner/agency slices wiring above), so type-assert it. Reuses
	// m.ownerAccountRepo (already constructed in financial_startup.go) rather
	// than creating a second instance.
	if concreteLedger, ok := m.ledgerRepo.(*repositories.LedgerRepository); ok {
		clearedFundsReader := financialServices.NewOwnerClearedFundsReader(concreteLedger, m.ownerAccountRepo)

		// Owner tax reserve (property tax redesign P0.3): the posting primitive for set-asides and releases,
		// used by the deduction run on rent allocation and by the plan's year close and termination.
		var lockAcct financialServices.OwnerAccountPgxWriter
		if w, ok := m.ownerAccountRepo.(*repositories.OwnerAccountRepository); ok {
			lockAcct = w
		}
		m.ownerTaxReserveService = financialServices.NewOwnerTaxReserveService(
			concreteLedger, m.ownerAccountRepo, database.NewPgxTxManager(app.PilotPgxPool), lockAcct)
		// Rent allocated to an owner with an approved funding plan sets money aside for property tax, after
		// commission and before advance recovery (property tax redesign P0.3 part B).
		if m.invoiceLedgerPoster != nil {
			m.invoiceLedgerPoster.SetTaxSetAside(taxSetAsideAdapter{app: app}, m.ownerTaxReserveService)
		}
		m.disbursementService.
			WithFeatureFlags(sharedConfig.GetGlobalFlags()).
			WithOwnerClearedFundsReader(clearedFundsReader)
		m.disbursementHandler.WithClearedFundsReader(clearedFundsReader)

		// Owner advances: an owner's funds in reserve are what has been
		// collected for them and not paid out (cleared funds), capped by their
		// account balance (which also carries costs and earlier advances), less
		// payouts already prepared. Only the shortfall is advanced.
		if m.ownerAdvanceService != nil {
			pending, _ := m.disbursementRepo.(*repositories.DisbursementRepository)
			ownerAccounts := m.ownerAccountRepo
			// The ledger projector is wired in RegisterEventHandlers.
			m.ownerAdvanceService.
				WithReserveReader(func(ctx context.Context, ownerID, tenantID sharedDomain.ID, currency string) (sharedDomain.Money, error) {
					cleared, err := clearedFundsReader.ClearedFundsForOwner(ctx, ownerID, tenantID)
					if err != nil {
						return sharedDomain.Money{}, err
					}
					reserve := cleared.Available.Amount
					// The balance includes money set aside for the owner's property tax, which cannot fund a cost.
					if acct, aErr := ownerAccounts.GetByOwnerID(ctx, ownerID, tenantID); aErr == nil && acct.Balance.Amount-cleared.TaxReserved.Amount < reserve {
						reserve = acct.Balance.Amount - cleared.TaxReserved.Amount
					}
					if pending != nil {
						if p, pErr := pending.SumPendingOwnerDisbursements(ctx, ownerID, tenantID); pErr == nil {
							reserve -= p.Amount
						}
					}
					return sharedDomain.NewMoneyFromMinorUnits(reserve, currency), nil
				})
		}
	} else {
		app.Logger.Warn("Disbursement clearance gate / cleared-funds endpoint not wired: concrete ledger repository unavailable")
	}

	// F2b-A: per-org override reader + reservation-aware ceiling +
	// concurrency guard, all layered on top of the F2b-B scaffold above.
	// Both the pending-disbursements sum and the advisory-lock method live on
	// the concrete pgx disbursement repository (same `w` the pgx tx-writer
	// setter above type-asserted) — reuses that one repository instance, no
	// second one constructed.
	if app.PilotPgxPool != nil {
		m.disbursementService.WithTenantGateFlagReader(newDisbursementGateFlagProvider(app.PilotPgxPool))
	} else {
		app.Logger.Warn("Disbursement clearance gate: per-org override not wired — PilotPgxPool unavailable; tenants fall back to the global flag")
	}
	if w, ok := m.disbursementRepo.(*repositories.DisbursementRepository); ok {
		m.disbursementService.
			WithPendingOwnerDisbursementsReader(w).
			WithOwnerGateLocker(w)
	} else {
		app.Logger.Warn("Disbursement clearance gate: reservation ceiling / concurrency lock not wired — concrete pgx disbursement repository unavailable")
	}

	// Tenant language resolver — same adapter used by ledger + owner-account
	// services above. Without it the mark_deposited transition emits raw
	// English descriptions with a bare UUID into the per-leg ledger entries
	// shown on the operator-facing ledger view.
	if tenantRepo != nil {
		m.disbursementService.SetTenantLanguageResolver(newTenantLangResolverAdapter(tenantRepo))
	}
	// A payment to the tax authority names one of its accounting posts (country pack); the payee id is
	// derived from it (property tax redesign P0.4a).
	postAdapter := taxAuthorityPostAdapter{country: tenantCountryResolver(app)}
	if tenantRepo != nil {
		postAdapter.language = newTenantLangResolverAdapter(tenantRepo).GetPrimaryLanguage
	}
	m.disbursementService.SetTaxAuthorityPostResolver(postAdapter)
	// A payment to the tax authority pays owners' instalments from their tax reserves (property tax redesign P0.4b).
	if m.ownerTaxReserveService != nil {
		m.disbursementService.WithTaxAllocations(taxPaymentAllocatorAdapter{app: app, country: tenantCountryResolver(app)}, m.ownerTaxReserveService)
		// An owner's shortfall may be advanced by the agency, approved like any advance (P0.4c).
		if m.ownerAdvanceService != nil {
			m.disbursementService.WithTaxAdvances(m.ownerAdvanceService)
		}
	} else {
		app.Logger.Warn("Payments to the tax authority not wired: owner tax reserve service unavailable")
	}
	m.disbursementService.SetPayoutHoldChecker(ownerPayoutHoldsAdapter{app: app}) // successions not cleared

	// P1 Wave 5: wire disbursementService into the legacy account handler so that
	// POST /api/v1/accounts/owners/{id}/ledger/payouts internally drives the full
	// Disbursement lifecycle (compat shim). The setter is nil-safe so existing
	// deployments that have not yet run the disbursement migrations are unaffected.
	accountHandler.WithDisbursementService(m.disbursementService)

	// Payment Center batches with a funding plan: batch disbursements are checked against the
	// owner funds read model (locked), and any excess becomes an owner advance request.
	// Batch advances are approved without being paid and leave with the owner's disbursement when
	// the batch is sent; every agency-funded advance approval checks the agency funds available.
	batchStore := repositories.NewDisbursementBatchRepository(app.PilotPgxPool)
	if m.disbursementHandler != nil {
		m.disbursementHandler.WithFundingReader(batchStore).
			WithDetailReader(repositories.NewDisbursementDetailRepository(app.PilotPgxPool)).
			WithSummarizer(repositories.NewDisbursementRepository(app.PilotPgxPool).(*repositories.DisbursementRepository))
	}
	// Vendor payments pay approved bills: sending one marks its bills paid and posts their
	// payments; a bill being paid can't be paid or voided by hand.
	billStore := repositories.NewDisbursementBillRepository(app.PilotPgxPool)
	m.disbursementService.WithBills(billStore, m.expenseService)
	m.expenseService.WithOpenBillPayments(billStore)
	if m.expenseHandler != nil {
		m.expenseHandler.WithOpenBillPayments(billStore)
	}
	if m.disbursementHandler != nil {
		m.disbursementHandler.WithBillsReader(m.disbursementService)
	}
	m.disbursementService.WithOwnerAvailableFundsReader(ownerFundsService).WithBatchAdvanceChecker(batchStore).
		WithSummarizer(repositories.NewDisbursementRepository(app.PilotPgxPool).(*repositories.DisbursementRepository))
	if m.ownerAdvanceService != nil {
		m.ownerAdvanceService.WithAgencyFundsGuard(batchStore)
	}
	if m.paymentBatchHandler != nil && m.ownerAdvanceService != nil {
		m.paymentBatchHandler.WithDisbursementBatches(financialServices.NewDisbursementBatchService(
			batchStore, ownerFundsService, m.disbursementService, m.ownerAdvanceService,
		).WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)))
	}
	// Approvals and exceptions: the Payment Center tab, and the same items in My Work.
	paymentExceptions := financialServices.NewPaymentExceptionService(
		repositories.NewPaymentExceptionRepository(app.PilotPgxPool), ownerFundsService)
	paymentExceptions.SetHeldPayeeLister(ownerPayoutHoldsAdapter{app: app}) // successions not cleared
	if m.paymentBatchHandler != nil {
		m.paymentBatchHandler.WithPaymentExceptions(paymentExceptions).
			WithRecoveryPlans(financialServices.NewOwnerRecoveryPlanService(
				repositories.NewOwnerRecoveryPlanRepository(app.PilotPgxPool), ownerFundsService,
			).WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)))
	}
	if rm, ok := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule); ok && rm != nil {
		if kt, ok := rm.GetKPITrackerService().(*reportingServices.KPITrackerService); ok {
			kt.SetWorkItemApprovalReader(paymentExceptionWorkItems{svc: paymentExceptions})
		}
	}

	// Phase 11 — Dashboard: create handler composing expense, vendor, advance services.
	m.dashboardHandler = financialHandlers.NewDashboardHandler(
		m.expenseService,
		m.vendorService,
		m.ownerAdvanceService,
	)

	// P0b — Financial Dashboard KPI: create service + handler for Aperçu Financier.
	m.financialDashboardService = financialServices.NewFinancialDashboardService(repositories.NewFinancialDashboardReader(app.PilotPgxPool))
	m.financialDashboardHandler = financialHandlers.NewFinancialDashboardHandler(m.financialDashboardService, app.Logger)

	// F2a — Collections workspace: read-only incoming-payments view with a
	// derived clearance_state (no new state machine, no gate).
	m.collectionsService = financialServices.NewCollectionsService(repositories.NewCollectionsReader(app.PilotPgxPool))
	m.collectionsHandler = financialHandlers.NewCollectionsHandler(m.collectionsService, app.Logger)
	arrearsReader := repositories.NewArrearsReader(app.PilotPgxPool)
	m.arrearsService = financialServices.NewArrearsService(arrearsReader)
	m.arrearsHandler = financialHandlers.NewArrearsHandler(m.arrearsService, app.Logger)

	// Payment promises (arrears case management). The promise service reuses the
	// arrears reader for scoped-outstanding snapshots.
	m.paymentPromiseService = financialServices.NewPaymentPromiseService(
		repositories.NewPaymentPromiseRepository(app.PilotPgxPool), arrearsReader)
	m.paymentPromiseHandler = financialHandlers.NewPaymentPromiseHandler(m.paymentPromiseService, app.Logger)

	// Setup financial routes with handlers (eliminates service duplication)
	// Invoice-first payment-recording path: record a payment + correlate it to
	// the renter's open invoices (allocate → settle → overpayment→credit).
	// m.invoicePaymentService is constructed in Startup (see the IF-11 note there).
	// Here we only wire the settlement HTTP handler from it.
	if m.invoicePaymentService != nil {
		m.invoiceSettlementHandler = financialHandlers.NewInvoiceSettlementHandler(m.invoicePaymentService, app.Logger)
	} else {
		app.Logger.Warn("Invoice-settlement handler not wired: invoice payment service unavailable")
	}

	financialRoutes.SetupFinancialRoutes(
		app.Router,
		m.invoiceHandler.(*financialHandlers.InvoiceHandler),
		m.revenueHandler.(*financialHandlers.RevenueHandler),
		m.paymentHandler.(*financialHandlers.PaymentHandler),
		m.reportingHandler.(*financialHandlers.ReportingHandler),
		m.recurringScheduleHandler.(*financialHandlers.RecurringScheduleHandler),
		accountHandler,
		m.expenseHandler,
		m.vendorHandler,
		m.ledgerAdjustmentHandler,
		authService,
		authzService,
		m.ownerAdvanceHandler,              // Phase 8 — Owner Advances
		m.paymentCenterHandler,             // P6c — Payment Center
		m.invoiceSettlementHandler,         // Invoice-first: POST /payments/invoice-settlement
		m.paymentProviderCredentialHandler, // Mobile-money: BYO credential management
		entitlementModuleChecker(app),      // S3b.5: vendors module gate (nil-safe)
		m.recurringExpenseScheduleHandler,  // Phase 5: variadic last param
	)

	// Renter Statements: list / generate-PDF / download (agency Statements UI).
	// Flag-independent — statements are readable regardless of the invoice-first
	// go-forward flag.
	financialRoutes.SetupRenterStatementRoutes(app.Router, m.renterStatementHandler, authService, authzService)

	// Generic tenant numbering settings surface (/api/v1/numbering/:documentType),
	// e.g. /api/v1/numbering/invoice. Document-type-keyed so the same API + UI
	// serves invoice today and lease/receipt/… once they migrate onto the
	// consolidated numbering system.
	numberingHandler := financialHandlers.NewNumberingHandler(
		numbering.NewService(numbering.NewPgxPoolRepository(app.PilotPgxPool)),
	)
	financialRoutes.SetupNumberingRoutes(app.Router, numberingHandler, authService, authzService)
	app.Logger.Info("Registered numbering settings routes (/api/v1/numbering/:documentType)")

	// Commission-override authoring (commission-resolution.md §14): agency admins
	// create/manage the dedicated commission_rules (per-unit / per-lease overrides,
	// % or fixed). Shares the module resolver for the effective-rule preview.
	if app.PilotPgxPool != nil {
		commissionRuleSvc := financialServices.NewCommissionRuleService(
			repositories.NewCommissionRuleRepository(app.PilotPgxPool), m.commissionResolver)
		financialRoutes.SetupCommissionRuleRoutes(
			app.Router, financialHandlers.NewCommissionRuleHandler(commissionRuleSvc), authService, authzService)
		app.Logger.Info("Registered commission-rule authoring routes (/api/v1/commission-rules)")
	}

	// First-invoice simulator (CFG A1c): read-only preview of the composed first invoice from the
	// effective config. The previewer is registered by wireFirstInvoiceGeneration, which runs in
	// RegisterEventHandlers — AFTER RegisterRoutes — so the route must resolve it lazily at request
	// time (a nil previewer yields HTTP 501), not capture it eagerly here.
	financialRoutes.SetupFirstInvoicePreviewRoutes(app.Router,
		financialHandlers.NewFirstInvoicePreviewHandler(func() financialServices.FirstInvoicePreviewer {
			p, _ := bootstrap.GetTyped[financialServices.FirstInvoicePreviewer](app.ServiceRegistry, financialServices.FirstInvoicePreviewerName)
			return p
		}), authService, authzService)
	app.Logger.Info("Registered first-invoice simulator route (GET /api/v1/settings/config/first-invoice)")

	// Renewal simulator (billing.renewal.*) — same lazy-provider pattern (registered in
	// RegisterEventHandlers, after RegisterRoutes).
	financialRoutes.SetupRenewalPreviewRoutes(app.Router,
		financialHandlers.NewRenewalPreviewHandler(func() financialServices.RenewalPreviewer {
			p, _ := bootstrap.GetTyped[financialServices.RenewalPreviewer](app.ServiceRegistry, financialServices.RenewalPreviewerName)
			return p
		}), authService, authzService)
	app.Logger.Info("Registered renewal simulator route (GET /api/v1/settings/config/renewal)")

	// Platform-admin COUNTRY first-invoice simulator (L0→L1, no tenant) — same lazy-provider pattern.
	financialRoutes.SetupCountryFirstInvoicePreviewRoutes(app.Router,
		financialHandlers.NewCountryFirstInvoicePreviewHandler(func() financialServices.CountryFirstInvoicePreviewer {
			p, _ := bootstrap.GetTyped[financialServices.CountryFirstInvoicePreviewer](app.ServiceRegistry, financialServices.CountryFirstInvoicePreviewerName)
			return p
		}), authService, authzService)
	app.Logger.Info("Registered country first-invoice simulator route (GET /api/v1/admin/config/countries/:code/first-invoice)")

	// Admin force-run endpoint (POST /api/v1/invoices/runs). The sweeper is wired
	// later (financial Start → wireRecurringInvoiceGeneration) and only when the
	// rolling generator is enabled, so resolve it lazily at request time; a nil
	// runner yields HTTP 503.
	invoiceRunHandler := financialHandlers.NewInvoiceRunHandler(
		func() financialHandlers.InvoiceForceRunner {
			sweeper, ok := bootstrap.GetTyped[*financialServices.RecurringSweeper](app.ServiceRegistry, "financial.recurringSweeper")
			if !ok || sweeper == nil {
				return nil
			}
			return sweeper
		},
		app.Logger,
	)
	financialRoutes.SetupInvoiceRunRoutes(app.Router, invoiceRunHandler, authService, authzService)
	app.Logger.Info("Registered invoice force-run route (POST /api/v1/invoices/runs)")

	// P0.3 — import↔schedule reconciliation (POST /api/v1/invoices/reconciliations,
	// GET .../:id). Agency-admin only; enqueues a River job that backfills active
	// invoice-mode leases' missing recurring periods and drains prepaid credit,
	// recording status + report in financial.reconciliation_runs. The enqueuer is
	// the River runtime, wired later in wireRecurringInvoiceGeneration (flag ON),
	// so resolve it lazily; a nil runtime yields HTTP 503.
	if app.PilotPgxPool != nil {
		reconcileRuns := repositories.NewReconciliationRunRepository(app.PilotPgxPool)
		invoiceReconcileHandler := financialHandlers.NewInvoiceReconcileHandler(
			reconcileRuns,
			func() financialHandlers.ReconcileEnqueuer {
				if !m.invoiceJobsWired {
					return nil
				}
				return reconcileEnqueuer{host: riverJobHost(app)}
			},
			app.Logger,
		)
		financialRoutes.SetupInvoiceReconcileRoutes(app.Router, invoiceReconcileHandler, authService, authzService)
		app.Logger.Info("Registered invoice reconciliation route (POST /api/v1/invoices/reconciliations)")
	}

	// Entity-aware numbering: resolve {RENTER_CODE} from the renter repo so the
	// default INV-{RENTER_CODE}-{YYYY}-{SEQ} renders the real code. Best-effort —
	// the numberer falls back to an id-derived code when unavailable.
	if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok && m.invoiceNumberer != nil {
		resolver := renterClientCodeResolver{renters: rentalRepo.RenterProfiles()}
		m.invoiceNumberer.WithClientCodeResolver(resolver)
		app.Logger.Info("Invoice numbering: renter client-code resolver wired ({RENTER_CODE} token)")
		if m.statementNumberer != nil {
			m.statementNumberer.WithClientCodeResolver(resolver)
			app.Logger.Info("Statement numbering: renter client-code resolver wired ({RENTER_CODE} token)")
		}
	}

	// Phase 11 — Dashboard aggregate endpoints
	financialRoutes.SetupPhase11Routes(
		app.Router,
		m.dashboardHandler,
		authService,
		authzService,
	)

	// P0b — Aperçu Financier KPI endpoint
	financialRoutes.SetupFinancialDashboardRoutes(
		app.Router,
		m.financialDashboardHandler,
		authService,
		authzService,
	)

	// F2a — Collections workspace read endpoint
	financialRoutes.SetupCollectionsRoutes(
		app.Router,
		m.collectionsHandler,
		authService,
		authzService,
	)

	// Arrears (Impayés) case queue — read-only per-lease overdue aggregation,
	// plus payment promises (arrears case management).
	financialRoutes.SetupArrearsRoutes(
		app.Router,
		m.arrearsHandler,
		m.paymentPromiseHandler,
		authService,
		authzService,
	)

	// IF-1 — read-only invoice/ledger reconciliation harness (renter AR slice).
	// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
	// docs/BACKLOG.md §A IF-1. Reuses the already-constructed invoice/renter-account
	// repos plus ad-hoc allocation/credit repos (same construction style as
	// m.invoiceHandler's allocationRepo above — these two repos have no factory
	// method, every call site new()s them directly).
	if concreteInvoiceRepo, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
		reconciliationService := financialServices.NewInvoiceLedgerReconciliationService(
			m.renterAccountRepo,
			concreteInvoiceRepo,
			repositories.NewPaymentAllocationRepository(app.PilotPgxPool),
			repositories.NewRenterCreditRepository(app.PilotPgxPool),
		)
		// IF-1b — owner/agency cash-basis rent slices. SumBySource lives on the
		// concrete ledger repo (not the domain interface), so type-assert it.
		if concreteLedger, ok := m.ledgerRepo.(*repositories.LedgerRepository); ok {
			reconciliationService = reconciliationService.WithOwnerAgencySlices(
				repositories.NewOwnerAccountRepository(app.PilotPgxPool),
				concreteLedger,
			)
		} else {
			app.Logger.Warn("Reconciliation owner/agency slices not wired: concrete ledger repository unavailable")
		}
		// §14 — re-derive the expected owner/agency split through the SAME resolution
		// the poster uses (per-property engagement rate + authored commission rules),
		// so expected and posted stay lockstep once rules are authored. nil-safe.
		if em, ok := app.ModuleRegistry.GetModule("Engagement").(*EngagementModule); ok && em != nil {
			reconciliationService = reconciliationService.WithCommissionResolution(rentalEngagementReaderAdapter{repo: em.GetEngagementRepository(), pool: app.PilotPgxPool}, m.commissionResolver)
		} else {
			reconciliationService = reconciliationService.WithCommissionResolution(nil, m.commissionResolver)
		}
		reconciliationHandler := financialHandlers.NewInvoiceLedgerReconciliationHandler(reconciliationService)
		financialRoutes.SetupInvoiceLedgerReconciliationRoutes(
			app.Router,
			reconciliationHandler,
			authService,
			authzService,
		)
		app.Logger.Info("Registered invoice/ledger reconciliation route (GET /api/v1/financial/reconciliation/invoice-ledger)")
	} else {
		app.Logger.Warn("Invoice/ledger reconciliation route not wired: invoiceRepo is not *repositories.InvoiceRepository")
	}

	// Phase 1 (Cheque) — Bank catalog endpoints
	// Agencies see the banks of their own country (nil tenantRepo → none).
	var bankCountries financialHandlers.AgencyCountryReader
	if tenantRepo != nil {
		bankCountries = tenantRepo
	}
	m.bankCatalogHandler = financialHandlers.NewBankCatalogHandler(m.bankCatalogRepo, bankCountries)
	financialRoutes.SetupBankCatalogRoutes(
		app.Router,
		m.bankCatalogHandler,
		authService,
		authzService,
	)

	// P5 — Ledger rebuild admin endpoint (platform admin only).
	// LedgerProjector is created in RegisterEventHandlers; it is always non-nil by
	// the time RegisterRoutes is called because the module start-order guarantees
	// RegisterEventHandlers runs before RegisterRoutes.
	m.ledgerRebuildService = financialServices.NewLedgerRebuildService(
		m.transactionRepo,
		m.ledgerProjector,
		app.Logger,
	)
	// Phase B: RebuildForTenant runs its wipe+replay on a single tenant-scoped
	// transaction (TxManager.WithinTenantTx over the pilot pool) via the ctx-only
	// ledger/transaction ports. The projector shared with the rebuild service
	// already carries WithPgxTxWriters (wired in RegisterEventHandlers, which runs
	// before RegisterRoutes) so ProjectInlineCtx can insert legs + apply balances.
	// All dependencies are mandatory — fail loud rather than let RebuildForTenant
	// nil-panic at runtime.
	rebuildLedgerPgx, rebuildLedgerOK := m.ledgerRepo.(*repositories.LedgerRepository)
	rebuildTxnPgx, rebuildTxnOK := m.transactionRepo.(*repositories.TransactionRepository)
	if !rebuildLedgerOK || !rebuildTxnOK {
		return fmt.Errorf("financial: LedgerRebuildService pgx ports not wired (ledger=%t, transaction=%t)", rebuildLedgerOK, rebuildTxnOK)
	}
	if app.PilotPgxPool == nil {
		return fmt.Errorf("financial: PilotPgxPool is nil — LedgerRebuildService.RebuildForTenant requires it")
	}
	m.ledgerRebuildService.
		WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)).
		WithLedgerPgx(rebuildLedgerPgx).
		WithTransactionPgx(rebuildTxnPgx)
	// Owner-balance-non-accumulation remediation (see owner_balance_reconciliation_service.go).
	// Reuses the same pgx ports (ownerAccountRepo / ownerAcctPgx / ledgerPgx) and
	// tx manager as LedgerService's Alt-B writers above — not run automatically;
	// an operator triggers it via POST /api/v1/outbox/reconcile-owner-balances.
	rebuildOwnerPgx, rebuildOwnerOK := m.ownerAccountRepo.(*repositories.OwnerAccountRepository)
	if !rebuildOwnerOK {
		return fmt.Errorf("financial: OwnerBalanceReconciliationService pgx port not wired (ownerAccountRepo is not *repositories.OwnerAccountRepository)")
	}
	m.ownerBalanceReconciliationService = financialServices.NewOwnerBalanceReconciliationService(
		m.ownerAccountRepo,
		rebuildOwnerPgx,
		rebuildLedgerPgx,
		database.NewPgxTxManager(app.PilotPgxPool),
		app.Logger,
	)
	m.adminHandler = financialHandlers.NewAdminHandler(m.ledgerRebuildService, m.ownerBalanceReconciliationService)
	financialRoutes.SetupAdminRoutes(
		app.Router,
		m.adminHandler,
		authService,
		authzService,
	)

	// P6 — Batch payout UX: status polling + partial retry.
	financialRoutes.SetupPaymentBatchRoutes(
		app.Router,
		m.paymentBatchHandler,
		authService,
		authzService,
	)

	// Review bucket: paid lines that can't be placed yet. Holding posts trust
	// cash into under_review; deciding creates the real record (expense or
	// advance) and reverses the hold.
	// The ledger projector is built later, in RegisterEventHandlers, which
	// wires it onto this service (SetLedgerProjector).
	if m.expenseService == nil || m.ownerAdvanceService == nil || m.transactionService == nil {
		app.Logger.Fatal("financial: review bucket needs the expense, advance and transaction services")
	}
	m.reviewService = financialServices.NewReviewService(
		repositories.NewReviewItemRepository(app.PilotPgxPool),
		database.NewPgxTxManager(app.PilotPgxPool),
		m.transactionService,
		nil, // ledger projector: wired in RegisterEventHandlers
		m.expenseService,
		m.ownerAdvanceService,
		app.Logger,
	).WithPayoutMirror(m.disbursementRepo, repositories.NewDisbursementPaymentRepository(app.PilotPgxPool),
		repositories.NewOwnerNameReader(app.PilotPgxPool))
	financialRoutes.SetupReviewRoutes(app.Router,
		financialHandlers.NewReviewHandler(m.reviewService).WithOwnerNames(repositories.NewOwnerNameReader(app.PilotPgxPool)),
		authService, authzService)

	// P1 Wave 4 — Disbursement center endpoints.
	financialRoutes.SetupDisbursementRoutes(
		app.Router,
		m.disbursementHandler,
		authService,
		authzService,
	)

	// P1 Wave 4 — Payment destination endpoints.
	financialRoutes.SetupPartyAccountRoutes(
		app.Router,
		m.partyAccountHandler,
		authService,
		authzService,
	)

	app.Logger.Info("Financial routes registered successfully")
	return nil
}
