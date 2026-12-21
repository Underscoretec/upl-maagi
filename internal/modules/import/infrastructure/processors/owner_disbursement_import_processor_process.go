package processors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	filesDomain "maagi/internal/modules/files/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// ProcessRecord processes a single owner disbursement record
func (p *OwnerDisbursementImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Normalize the record
	record = p.normalizeRecord(record)

	// Validate the record
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		result.ValidationErrors = validationErrors
		return result, nil
	}

	// If validate-only mode, return success
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Claim a stable row index for this call — used to build deterministic
	// idempotency keys for the Alt-B path. Increment is atomic so the processor
	// is safe to call from concurrent goroutines even though the orchestrator
	// currently processes rows sequentially.
	rowIdx := atomic.AddInt64(&p.currentRowIdx, 1) - 1 // 0-based

	// Resolve owner — server-side legacy-id resolution first (no export/bundle): a legacy_owner_id (the
	// source `idpro`) resolves to the MAAGI owner via the per-job prefetch, ahead of the owner_code /
	// owner_email lookup. A legacy_owner_id present but unresolved is a hard error (reject), never a silent
	// fall-through. owner_code is preferred over owner_email in the business-key fallback (soft transition).
	legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"])
	ownerCode := strings.TrimSpace(record["owner_code"])
	ownerEmail := strings.TrimSpace(record["owner_email"])
	var ownerID *domain.ID
	ownerIdentifier := legacyOwnerID
	ownerIdentifierKind := "legacy_owner_id"
	if p.legacyMaps != nil && legacyOwnerID != "" {
		if id, ok := p.legacyMaps.ResolveOwner(legacyOwnerID); ok {
			ownerID = &id
		} else {
			result.ProcessingErrors = []importDomain.ProcessingError{{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("legacy_owner_id %q did not resolve to an owner", legacyOwnerID),
			}}
			return result, nil
		}
	}
	if ownerID == nil {
		if ownerCode != "" {
			ownerIdentifier = ownerCode
			ownerIdentifierKind = "owner_code"
		} else {
			ownerIdentifier = ownerEmail
			ownerIdentifierKind = "owner_email"
			// Log deprecation only when email is the SOLE identifier present.
			fmt.Printf("DEPRECATION: owner disbursement upload identified by owner_email (%s) — please switch to owner_code (stable identifier from MAAGI's properties export)\n", ownerEmail)
		}
		var oerr error
		ownerID, oerr = p.resolveOwner(ctx, tenantID, ownerIdentifier)
		if oerr != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("failed to resolve owner by %s %s: %v", ownerIdentifierKind, ownerIdentifier, oerr),
			}}
			return result, nil
		}
	}

	// Resolve property. A disbursement is an owner-level statement with no property in the source: when
	// property_id is blank and a legacy_owner_id is present, attribute it to the owner's deterministic
	// representative property (mirrors the bundle's "first property" choice; keeps the per-(property,
	// owner,date) idempotency key stable). Otherwise resolve the explicit property_id (bundle flow).
	propertyIdentifier := record["property_id"]
	var propertyID *domain.ID
	if strings.TrimSpace(propertyIdentifier) == "" && p.legacyMaps != nil && legacyOwnerID != "" {
		if id, ok := p.legacyMaps.ResolveOwnerRepresentativeProperty(legacyOwnerID); ok {
			propertyID = &id
		} else {
			result.ProcessingErrors = []importDomain.ProcessingError{{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("legacy_owner_id %q has no property to attribute the disbursement to", legacyOwnerID),
			}}
			return result, nil
		}
	}
	if propertyID == nil {
		var perr error
		propertyID, perr = p.resolveProperty(ctx, tenantID, propertyIdentifier)
		if perr != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("failed to resolve property: %v", perr),
			}}
			return result, nil
		}
	}

	// Ownership validation: verify the owner actually owns the property.
	// This is a soft warning — ownership may have changed since the legacy export.
	if p.verifyOwnership != nil && propertyID != nil {
		registeredOwnerID, verifyErr := p.verifyOwnership(ctx, *propertyID)
		if verifyErr == nil && registeredOwnerID != nil && *registeredOwnerID != *ownerID {
			// Mismatch — add warning to metadata but don't block the import
			fmt.Printf("Warning: ownership mismatch — CSV owner %s (%s) does not match registered owner %s for property %s\n",
				ownerIdentifier, ownerIdentifierKind, registeredOwnerID.String(), propertyIdentifier)
		}
	}

	// --- Opening balance handling (first row per owner only) ---
	currency := record["currency"]
	if currency == "" {
		currency = "XOF"
	}

	// Use the resolved owner UUID as the dedup key so opening-balance is
	// posted exactly once per owner regardless of which identifier (code or
	// email) the rows used to reach the resolver.
	seenOwnerKey := ownerID.String()
	if !p.seenOwners[seenOwnerKey] {
		// This is the first row for this owner — process opening_balance if present and non-zero.
		if obStr := strings.TrimSpace(record["opening_balance"]); obStr != "" {
			obAmount, parseErr := parseSignedAmount(obStr)
			if parseErr == nil && obAmount != 0 {
				absAmount := obAmount
				if absAmount < 0 {
					absAmount = -absAmount
				}

				obTx := financialDomain.NewTransaction(
					"opening_balance",
					"Solde reporté du système précédent / Opening balance from legacy system",
					domain.Money{
						Amount:   absAmount,
						Currency: currency,
					},
					*ownerID,           // clientID (owner)
					userID,             // agentID (importing user)
					*propertyID,        // propertyID
					tenantID,           // tenantID
					userID,             // createdBy
					ownerEmail,         // clientName
					"Import",           // agentName
					propertyIdentifier, // propertyTitle
				)
				obTx.Source = "import"
				// For opening balances, both transaction_date and effective_date are the
				// disbursement_date of the first row (i.e. the cutoff date).
				obTx.TransactionDate = disbursementDateForOB(record)
				obTx.EffectiveDate = obTx.TransactionDate
				obTx.LedgerStatus = "pending"
				obTx.Notes = fmt.Sprintf("opening_balance_amount=%d currency=%s sign=%s",
					obAmount, currency, signString(obAmount))

				obMetadata := map[string]interface{}{
					"import_source":   "owner_disbursement_import",
					"opening_balance": obAmount,
					"currency":        currency,
				}
				if obJSON, jsonErr := marshalMetadata(obMetadata); jsonErr == nil {
					obTx.Metadata = obJSON
				}

				// Status: completed when positive (agency owes owner), pending when negative.
				if obAmount > 0 {
					_ = obTx.UpdateStatus(financialDomain.TransactionStatusCompleted, &userID,
						"Opening balance — agency owes owner", "")
				}
				// Negative (owner advance): leave as pending for manual review.

				// Route through TransactionService so the projector (P3) derives
				// LedgerEntry rows from the emitted TransactionCreatedEvent. This is
				// the only path — fail loud if the service is unwired.
				if p.transactionService == nil {
					result.ProcessingErrors = []importDomain.ProcessingError{
						{
							Code:    importDomain.ProcessingErrorUnknown,
							Message: "import ledger pipeline not wired (transaction service is nil) for opening balance",
						},
					}
					p.seenOwners[seenOwnerKey] = true
					return result, nil
				}
				{
					obIdempotencyKey := ""
					if (p.currentJobID != domain.ID{}) {
						obIdempotencyKey = fmt.Sprintf("import:%s:%d:ob", p.currentJobID.String(), rowIdx)
					}
					obTxDate := obTx.TransactionDate
					obReq := financialServices.CreateTransactionRequest{
						TransactionType: obTx.TransactionType,
						Category:        financialDomain.CategoryOwnerPeriodPayout,
						Description:     obTx.Description,
						Amount:          obTx.Amount,
						ClientID:        obTx.ClientID,
						ClientName:      obTx.ClientName,
						AgentID:         obTx.AgentID,
						AgentName:       obTx.AgentName,
						PropertyID:      obTx.PropertyID,
						PropertyTitle:   obTx.PropertyTitle,
						TransactionDate: &obTxDate,
						EffectiveDate:   &obTxDate,
						Notes:           obTx.Notes,
						Source:          obTx.Source,
						SourceType:      "import_job",
						SourceID:        &p.currentJobID,
						IdempotencyKey:  obIdempotencyKey,
					}
					if _, err := p.transactionService.CreateTransaction(ctx, obReq, tenantID, userID); err != nil {
						result.ProcessingErrors = []importDomain.ProcessingError{
							{
								Code:    importDomain.ProcessingErrorUnknown,
								Message: fmt.Sprintf("failed to create opening balance transaction (event-driven-ledger): %v", err),
							},
						}
						p.seenOwners[seenOwnerKey] = true
						return result, nil
					}
					atomic.AddInt64(&p.altBSuccessCount, 1)
				}
			}
		}
		p.seenOwners[seenOwnerKey] = true
	}

	// --- Duplicate detection ---
	// Parse disbursement date now (needed for duplicate check and transaction creation).
	disbursementDate, _ := parseDate(record["disbursement_date"])

	// A payout made on a statement line (mobile money, cash to a relative) is
	// its own payment alongside the statement's main payout, on the same owner
	// and date: it is deduplicated by its line, not by property/owner/date.
	lineRef := strings.TrimSpace(record["statement_line_ref"])
	var existing *financialDomain.Transaction
	var err error
	if lineRef != "" {
		existing, err = p.transactionRepo.FindByIdempotencyKey(ctx, tenantID, statementLinePayoutKey(lineRef))
	} else {
		existing, err = p.transactionRepo.FindByPropertyOwnerDate(ctx, *propertyID, *ownerID, disbursementDate, tenantID)
	}
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: fmt.Sprintf("failed to check for duplicate transaction: %v", err),
			},
		}
		return result, nil
	}
	if existing != nil {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		result.Metadata = map[string]interface{}{
			"duplicate_transaction_id": existing.ID,
		}
		return result, nil
	}

	// Parse amounts
	amount, _ := parseAmount(record["amount"])

	var commissionAmount int64
	if commissionAmountStr := record["commission_amount"]; commissionAmountStr != "" {
		commissionAmount, _ = parseAmount(commissionAmountStr)
	}

	var commissionRate float64
	if commissionRateStr := record["commission_rate"]; commissionRateStr != "" {
		commissionRate, _ = strconv.ParseFloat(commissionRateStr, 64)
	}

	// Auto-calculate commission_amount from commission_rate when commission_amount is not provided.
	// This allows imports that only carry a rate column to compute the correct deduction.
	if commissionAmount == 0 && commissionRate > 0 {
		commissionAmount = int64(float64(amount) * commissionRate / 100)
	}

	// Calculate net amount: gross minus commission. Overridden by explicit net_amount if present.
	netAmount := amount - commissionAmount
	if netAmountStr := record["net_amount"]; netAmountStr != "" {
		if parsed, err := parseAmount(netAmountStr); err == nil {
			netAmount = parsed
		}
	}

	// Nothing was paid out to the owner for this period (net zero or negative), so there is
	// no disbursement to record. Posting one would take the gross collected out of the
	// owner's balance and the agency's cash.
	if netAmount <= 0 {
		result.Success, result.Action = true, importDomain.ImportActionSkipped
		result.Metadata = map[string]interface{}{"skip_reason": "nothing paid out (net amount is zero or negative)"}
		return result, nil
	}

	// Parse period dates
	var periodStart, periodEnd *time.Time
	if periodStartStr := record["period_start"]; periodStartStr != "" {
		if parsed, err := parseDate(periodStartStr); err == nil {
			periodStart = &parsed
		}
	}
	if periodEndStr := record["period_end"]; periodEndStr != "" {
		if parsed, err := parseDate(periodEndStr); err == nil {
			periodEnd = &parsed
		}
	}

	// Parse status
	status := strings.ToLower(record["status"])

	// Parse skip_ledger flag (defaults to true)
	skipLedger := parseBool(record["skip_ledger"], true)

	// Create description
	description := record["notes"]
	if description == "" {
		description = "Historical owner disbursement"
	}

	// Create transaction
	transaction := financialDomain.NewTransaction(
		"owner_disbursement",
		description,
		domain.Money{
			Amount:   amount,
			Currency: currency,
		},
		*ownerID,           // clientID (owner receives money)
		userID,             // agentID (importing user)
		*propertyID,        // propertyID
		tenantID,           // tenantID
		userID,             // createdBy
		ownerEmail,         // clientName
		"Import",           // agentName
		propertyIdentifier, // propertyTitle
	)

	// Set transaction metadata
	transaction.Source = "import"
	transaction.TransactionDate = disbursementDate
	transaction.EffectiveDate = disbursementDate

	// Set ledger status based on skip_ledger flag
	if skipLedger {
		transaction.LedgerStatus = "pending"
	} else {
		transaction.LedgerStatus = "posted"
	}

	// Set commission information if provided
	if commissionRate > 0 {
		transaction.CommissionRate = commissionRate
	}
	if commissionAmount > 0 {
		transaction.CommissionAmount = domain.Money{
			Amount:   commissionAmount,
			Currency: currency,
		}
	}

	// Set net amount
	transaction.NetAmount = domain.Money{
		Amount:   netAmount,
		Currency: currency,
	}

	// Set external reference if provided
	if transactionRef := record["transaction_reference"]; transactionRef != "" {
		transaction.ExternalReference = transactionRef
	}

	// Build metadata
	metadata := make(map[string]interface{})
	if periodStart != nil {
		metadata["period_start"] = periodStart.Format("2006-01-02")
	}
	if periodEnd != nil {
		metadata["period_end"] = periodEnd.Format("2006-01-02")
	}
	if paymentMethod := record["payment_method"]; paymentMethod != "" {
		metadata["payment_method"] = paymentMethod
	}
	if engagementID := record["engagement_id"]; engagementID != "" {
		metadata["engagement_id"] = engagementID
	}
	if attachments := record["attachment_files"]; attachments != "" {
		if p.zipArchive != nil && p.fileService != nil {
			fileNames := strings.Split(attachments, ",")
			var uploadedFiles []string
			for _, fn := range fileNames {
				fn = strings.TrimSpace(fn)
				if fn == "" {
					continue
				}
				if !p.zipArchive.HasFile(fn) {
					continue
				}
				fileReader, _, err := p.zipArchive.GetFile(fn)
				if err != nil {
					continue
				}
				content, err := io.ReadAll(fileReader)
				fileReader.Close()
				if err != nil {
					continue
				}
				contentType := mime.TypeByExtension(filepath.Ext(fn))
				if contentType == "" {
					contentType = "application/octet-stream"
				}
				fileID, err := p.fileService.SaveUploadedFileWithEntity(
					ctx, bytes.NewReader(content), filepath.Base(fn), contentType,
					tenantID, "transaction", transaction.ID, filesDomain.FileCategoryFinancialDocument,
				)
				if err == nil {
					uploadedFiles = append(uploadedFiles, fileID)
				}
			}
			if len(uploadedFiles) > 0 {
				metadata["attachments"] = uploadedFiles
			}
		} else {
			metadata["attachments"] = strings.Split(attachments, ",")
		}
	}

	// Update transaction status based on status field
	switch status {
	case "completed":
		_ = transaction.UpdateStatus(financialDomain.TransactionStatusCompleted, &userID, "Imported as completed", "")
	case "cancelled":
		_ = transaction.UpdateStatus(financialDomain.TransactionStatusCancelled, &userID, "Imported as cancelled", "")
	case "pending":
		// Already in pending status by default
	}

	// Save transaction via TransactionService.CreateTransaction so the
	// LedgerProjector (P3) derives the paired LedgerEntry rows from the outbox
	// event. SourceType + SourceID + IdempotencyKey enable traceability and
	// at-most-once semantics on import reruns. This is the only path — fail loud
	// if the service is unwired.
	if p.transactionService == nil && p.inlineProjector == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: "import ledger pipeline not wired (transaction service / inline projector are nil)",
			},
		}
		return result, nil
	}
	{
		disbIdempotencyKey := ""
		if ref := strings.TrimSpace(record["statement_line_ref"]); ref != "" {
			disbIdempotencyKey = statementLinePayoutKey(ref)
		} else if (p.currentJobID != domain.ID{}) {
			disbIdempotencyKey = fmt.Sprintf("import:%s:%d", p.currentJobID.String(), rowIdx)
		}
		txDate := transaction.TransactionDate
		// Pre-localised per-leg descriptions so the projector's deriveOwnerPayout
		// emits clean single-language entries (Gap F-equivalent for disbursements).
		// Uses the TenantLanguageResolver so the
		// language follows the tenant's primary locale (falls back to "fr" when
		// the resolver is unwired or returns empty).
		lang := "fr"
		if p.tenantLangResolver != nil {
			if l := p.tenantLangResolver.GetPrimaryLanguage(ctx, tenantID); l != "" {
				lang = l
			}
		}
		jobIDStr := p.currentJobID.String()
		descOwnerPayment := i18n.T(lang, "LedgerHistoricalDisbursementOwner", map[string]interface{}{
			"JobID": jobIDStr,
		})
		descAgencyPayment := i18n.T(lang, "LedgerHistoricalDisbursementAgency", map[string]interface{}{
			"JobID": jobIDStr,
		})
		// UI-facing context — projector copies these whitelisted keys onto each
		// ledger entry via extractEntryMetadata so the row can show period and
		// payment method without re-fetching the source CSV.
		entryMeta := map[string]interface{}{
			"desc_owner_payment":  descOwnerPayment,
			"desc_agency_payment": descAgencyPayment,
		}
		if periodStart != nil {
			entryMeta["period_start"] = periodStart.Format("2006-01-02")
		}
		if periodEnd != nil {
			entryMeta["period_end"] = periodEnd.Format("2006-01-02")
		}
		if pm := strings.TrimSpace(record["payment_method"]); pm != "" {
			entryMeta["payment_method"] = pm
		}
		altBReq := financialServices.CreateTransactionRequest{
			TransactionType: transaction.TransactionType,
			Category:        financialDomain.CategoryOwnerPeriodPayout,
			Description:     transaction.Description,
			Amount:          transaction.Amount,
			// Amount is the gross collected for the period; NetAmount is the
			// solde_à_reverser actually paid out. deriveOwnerPayout keys the
			// owner-payable reduction + agency trust-cash-out off NetAmount, so pass
			// it explicitly — otherwise it defaults to Amount (gross) and the payout
			// over-reduces by the commission/expense slice.
			NetAmount:       &transaction.NetAmount,
			ClientID:        transaction.ClientID,
			ClientName:      transaction.ClientName,
			AgentID:         transaction.AgentID,
			AgentName:       transaction.AgentName,
			PropertyID:      transaction.PropertyID,
			PropertyTitle:   transaction.PropertyTitle,
			CommissionRate:  transaction.CommissionRate,
			TransactionDate: &txDate,
			EffectiveDate:   &txDate,
			Notes:           transaction.Notes,
			Source:          transaction.Source,
			SourceType:      "import_job",
			SourceID:        &p.currentJobID,
			IdempotencyKey:  disbIdempotencyKey,
			Metadata:        entryMeta,
		}
		created, err := p.createDisbursementLedgerTx(ctx, altBReq, tenantID, userID)
		if err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorUnknown,
					Message: fmt.Sprintf("failed to create transaction (event-driven-ledger): %v", err),
				},
			}
			return result, nil
		}
		// Merge the returned ID back so downstream code (ledger posting, metadata) uses
		// the canonical persisted ID.
		transaction.ID = created.ID
		atomic.AddInt64(&p.altBSuccessCount, 1)
	}

	// --- Historical commission rate persistence (D4, P6b) ---
	// When a historicalCommissionRateRepo is wired and the row carries a non-zero
	// commission_rate, persist a HistoricalCommissionRate row so that
	// CommissionLookupService (P6c) can apply per-statement accuracy when posting
	// historical renter payments.
	//
	// Edge guards (per D4):
	//   • rate < 0          → fallback skipped; warning logged
	//   • rate > 100        → fallback skipped; warning logged
	//   • total_recouvre = 0 → rate cannot be derived; skip silently
	//
	// The "implied" rate here is the rate stored in commission_rate (already
	// computed by the adapter from the D4 formula). If commission_amount was
	// provided instead, derive rate = commission_amount / amount * 100.
	if p.historicalCommissionRateRepo != nil && periodStart != nil && periodEnd != nil {
		effectiveRate := commissionRate
		if effectiveRate == 0 && amount > 0 && commissionAmount > 0 {
			effectiveRate = float64(commissionAmount) / float64(amount) * 100.0
		}

		rateValid := effectiveRate >= 0 && effectiveRate <= 100
		if !rateValid {
			fmt.Printf("[OwnerDisbursementImport] Warning: implied commission rate %.4f out of valid range [0,100] for property=%s owner=%s period=%s–%s; skipping historical rate row\n",
				effectiveRate, propertyIdentifier, ownerIdentifier,
				periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"))
		} else if effectiveRate > 0 {
			stmtRef := record["transaction_reference"]
			var stmtRefPtr *string
			if stmtRef != "" {
				stmtRefPtr = &stmtRef
			}
			createdByPtr := &userID
			hcr := financialDomain.NewHistoricalCommissionRate(
				tenantID,
				*ownerID,
				propertyID,
				*periodStart,
				*periodEnd,
				effectiveRate,
				stmtRefPtr,
				createdByPtr,
			)
			if hcrErr := p.historicalCommissionRateRepo.Create(ctx, hcr); hcrErr != nil {
				// Non-fatal: log and continue; the disbursement record itself was saved.
				fmt.Printf("[OwnerDisbursementImport] Warning: failed to persist historical commission rate for owner=%s period=%s–%s: %v\n",
					ownerIdentifier, periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"), hcrErr)
				metadata["historical_commission_rate_error"] = hcrErr.Error()
			} else {
				metadata["historical_commission_rate"] = effectiveRate
			}
		}
	}

	// No direct PostCredit to the owner account here: the owner_period_payout
	// transaction created above (via TransactionService.CreateTransaction) routes
	// through the projector's deriveOwnerPayout, which produces both the owner-side
	// and agency-side ledger entries with the right sign convention AND updates
	// account balances. A direct PostCredit would create a redundant
	// manual_adjustment transaction and double-apply the owner balance.

	// Mirror the imported transaction into financial.disbursement so it shows up
	// in the Payment Center. Historical rows are stamped as 'validated' (payout
	// already happened) and linked back to the transaction we just created.
	// Failure is non-fatal: the transaction is the source of truth for accounting;
	// the disbursement is a view-layer mirror — we log and continue.
	if p.disbursementRepo != nil {
		// Resolve display name + code from the owner module if a lookup is wired.
		// Failure here is non-fatal — we fall back to the import identifier so the
		// snapshot still has something readable (better than just a UUID).
		ownerDisplayName := strings.TrimSpace(ownerEmail)
		ownerDisplayCode := ""
		if p.ownerLookup != nil {
			if name, code, lookupErr := p.ownerLookup(ctx, *ownerID, tenantID); lookupErr == nil {
				if name != "" {
					ownerDisplayName = name
				}
				ownerDisplayCode = code
			}
		}
		if ownerDisplayName == "" {
			ownerDisplayName = ownerIdentifier
		}
		payeeSnapshot, _ := marshalMetadata(map[string]interface{}{
			"name":              ownerDisplayName,
			"code":              ownerDisplayCode,
			"property":          propertyIdentifier,
			"import_identifier": ownerIdentifier,
			"identifier_kind":   ownerIdentifierKind,
		})
		disb, dErr := financialDomain.NewImportedDisbursement(
			tenantID, userID,
			financialDomain.PayeeTypeOwner, *ownerID, payeeSnapshot,
			transaction.NetAmount, disbursementMethodFor(record["payment_method"]),
			disbursementDate,
		)
		if dErr != nil {
			metadata["disbursement_mirror_error"] = fmt.Sprintf("failed to build disbursement: %v", dErr)
		} else {
			disb.LedgerTransactionID = &transaction.ID
			disb.SourceType = "import_job"
			if (p.currentJobID != domain.ID{}) {
				jobID := p.currentJobID
				disb.SourceID = &jobID
			}
			if ref := strings.TrimSpace(record["transaction_reference"]); ref != "" {
				disb.Reference = ref
			}
			if err := p.disbursementRepo.Create(ctx, disb); err != nil {
				metadata["disbursement_mirror_error"] = fmt.Sprintf("failed to create disbursement: %v", err)
				if p.logger != nil {
					p.logger.Warn("disbursement mirror failed",
						domain.Field{Key: "tag", Value: "disbursement_mirror_failed"},
						domain.Field{Key: "job_id", Value: p.currentJobID.String()},
						domain.Field{Key: "row", Value: rowIdx},
						domain.Field{Key: "transaction_id", Value: transaction.ID.String()},
						domain.Field{Key: "owner_id", Value: ownerID.String()},
						domain.Field{Key: "owner_identifier", Value: ownerIdentifier},
						domain.Field{Key: "net_amount", Value: transaction.NetAmount.Amount},
						domain.Field{Key: "currency", Value: transaction.NetAmount.Currency},
						domain.Field{Key: "error", Value: err.Error()})
				}
			} else {
				p.mirrorPayment(ctx, disb, strings.TrimSpace(record["payment_method"]))
				metadata["disbursement_id"] = disb.ID
			}
		}
	}

	// Set result
	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &transaction.ID
	result.Metadata = metadata

	return result, nil
}

// statementLinePayoutKey is the idempotency key of a payout imported from a
// statement line: stable across re-imports of the same line.
func statementLinePayoutKey(lineRef string) string {
	return "owner_payout_line:" + lineRef
}
