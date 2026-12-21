package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// GetOwnerHomeDashboard retrieves aggregated dashboard data for the owner portal home
func (s *OwnerPortalService) GetOwnerHomeDashboard(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) (*ownerDomain.OwnerHomeDashboard, error) {
	s.logger.Info("Getting owner home dashboard",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	dashboard, err := s.portalRepo.GetOwnerHomeDashboard(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner home dashboard: %w", err)
	}

	s.logger.Info("Retrieved owner home dashboard successfully",
		domain.Field{Key: "owner_name", Value: dashboard.OwnerProfile.Name},
		domain.Field{Key: "total_properties", Value: dashboard.OwnerProfile.TotalProperties},
		domain.Field{Key: "unread_messages", Value: dashboard.Alerts.UnreadMessages},
	)

	return dashboard, nil
}

// GetOwnerProperties retrieves all properties owned by the authenticated owner with lease and agreement information
func (s *OwnerPortalService) GetOwnerProperties(
	ctx context.Context,
	request GetOwnerPropertiesRequest,
) (*ownerDomain.PaginatedProperties, error) {
	s.logger.Info("Getting owner properties",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return nil, err
	}

	properties, err := s.portalRepo.GetOwnerProperties(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner properties: %w", err)
	}

	s.logger.Info("Retrieved owner properties successfully",
		domain.Field{Key: "total", Value: properties.Total},
		domain.Field{Key: "page", Value: properties.Page},
	)

	return properties, nil
}

// GetOwnerFinancialBalance retrieves the current financial balance for an owner
func (s *OwnerPortalService) GetOwnerFinancialBalance(ctx context.Context, ownerID, tenantID domain.ID) (*ownerDomain.OwnerFinancialBalance, error) {
	s.logger.Info("Getting owner financial balance",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "tenant_id", Value: tenantID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		s.logger.Error("Invalid owner access", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	balance, err := s.portalRepo.GetOwnerFinancialBalance(ctx, tenantID, ownerID)
	if err != nil {
		s.logger.Error("Failed to get owner financial balance", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner financial balance: %w", err)
	}

	s.logger.Info("Retrieved owner financial balance successfully",
		domain.Field{Key: "current_balance", Value: balance.CurrentBalance.Amount},
		domain.Field{Key: "pending_credits", Value: balance.PendingCredits.Amount},
	)

	return balance, nil
}

// GetOwnerFinancialSummary retrieves financial summary for a specified period
func (s *OwnerPortalService) GetOwnerFinancialSummary(ctx context.Context, request GetOwnerFinancialSummaryRequest) (*ownerDomain.OwnerFinancialSummary, error) {
	s.logger.Info("Getting owner financial summary",
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "start_date", Value: request.Filters.StartDate},
		domain.Field{Key: "end_date", Value: request.Filters.EndDate},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		s.logger.Error("Invalid owner access", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	summary, err := s.portalRepo.GetOwnerFinancialSummary(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		s.logger.Error("Failed to get owner financial summary", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner financial summary: %w", err)
	}

	s.logger.Info("Retrieved owner financial summary successfully",
		domain.Field{Key: "net_income", Value: summary.NetIncome.Amount},
		domain.Field{Key: "properties_count", Value: summary.PropertiesCount},
	)

	return summary, nil
}

// GetOwnerStatements retrieves paginated statements for an owner
func (s *OwnerPortalService) GetOwnerStatements(ctx context.Context, request GetOwnerStatementsRequest) (*ownerDomain.PaginatedPortalStatements, error) {
	s.logger.Info("Getting owner statements",
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "year", Value: request.Filters.Year},
		domain.Field{Key: "month", Value: request.Filters.Month},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		s.logger.Error("Invalid owner access", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	statements, err := s.portalRepo.GetOwnerStatements(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		s.logger.Error("Failed to get owner statements", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner statements: %w", err)
	}

	s.logger.Info("Retrieved owner statements successfully",
		domain.Field{Key: "total", Value: statements.Total},
		domain.Field{Key: "page", Value: statements.Page},
	)

	return statements, nil
}

// GetOwnerAgreements retrieves paginated agreements for an owner
func (s *OwnerPortalService) GetOwnerAgreements(ctx context.Context, request GetOwnerAgreementsRequest) (*ownerDomain.PaginatedPortalAgreements, error) {
	s.logger.Info("Getting owner agreements",
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "status", Value: request.Filters.Status},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		s.logger.Error("Invalid owner access", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	agreements, err := s.portalRepo.GetOwnerAgreements(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		s.logger.Error("Failed to get owner agreements", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner agreements: %w", err)
	}

	s.logger.Info("Retrieved owner agreements successfully",
		domain.Field{Key: "total", Value: agreements.Total},
		domain.Field{Key: "page", Value: agreements.Page},
	)

	return agreements, nil
}

// GetOwnerAgreementByID retrieves detailed information about a specific agreement
func (s *OwnerPortalService) GetOwnerAgreementByID(ctx context.Context, ownerID, tenantID, agreementID domain.ID) (*ownerDomain.OwnerAgreementDetail, error) {
	s.logger.Info("Getting owner agreement by ID",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "agreement_id", Value: agreementID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		s.logger.Error("Invalid owner access", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	if agreementID.IsEmpty() {
		return nil, domain.NewDomainError("missing_agreement_id", "Agreement ID is required")
	}

	agreement, err := s.portalRepo.GetOwnerAgreementByID(ctx, tenantID, ownerID, agreementID)
	if err != nil {
		s.logger.Error("Failed to get owner agreement", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner agreement: %w", err)
	}

	s.logger.Info("Retrieved owner agreement successfully",
		domain.Field{Key: "agreement_id", Value: agreement.ID},
		domain.Field{Key: "status", Value: agreement.Status},
	)

	return agreement, nil
}

// GetOwnerEngagements retrieves all engagements for an owner.
// Engagements are a lightweight view derived from management agreements and surface
// the fields most relevant to the owner portal home and engagement list screens.
func (s *OwnerPortalService) GetOwnerEngagements(ctx context.Context, ownerID, tenantID domain.ID, filter ownerDomain.OwnerEngagementFilter) ([]ownerDomain.OwnerEngagement, error) {
	s.logger.Info("Getting owner engagements",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		s.logger.Error("Invalid owner access for engagements", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	engagements, err := s.portalRepo.GetEngagementsByOwner(ctx, tenantID, ownerID, filter)
	if err != nil {
		s.logger.Error("Failed to get owner engagements", domain.Field{Key: "error", Value: err})
		return nil, fmt.Errorf("failed to get owner engagements: %w", err)
	}

	s.logger.Info("Retrieved owner engagements successfully",
		domain.Field{Key: "count", Value: len(engagements)},
	)

	return engagements, nil
}

// GetOwnerAnalytics retrieves revenue and occupancy trend data for the owner's properties.
func (s *OwnerPortalService) GetOwnerAnalytics(ctx context.Context, ownerID, tenantID domain.ID) (*ownerDomain.OwnerAnalytics, error) {
	s.logger.Info("Getting owner analytics",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	analytics, err := s.portalRepo.GetOwnerAnalytics(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner analytics: %w", err)
	}

	s.logger.Info("Retrieved owner analytics successfully",
		domain.Field{Key: "total_properties", Value: analytics.TotalProperties},
		domain.Field{Key: "monthly_revenue", Value: analytics.MonthlyRevenue},
	)

	return analytics, nil
}

// GetOwnerMaintenance retrieves all maintenance requests across the owner's properties.
func (s *OwnerPortalService) GetOwnerMaintenance(ctx context.Context, ownerID, tenantID domain.ID, propertyID *domain.ID) ([]ownerDomain.OwnerMaintenanceRequest, error) {
	s.logger.Info("Getting owner maintenance requests",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	requests, err := s.portalRepo.GetMaintenanceByOwner(ctx, tenantID, ownerID, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner maintenance requests: %w", err)
	}

	s.logger.Info("Retrieved owner maintenance requests successfully",
		domain.Field{Key: "count", Value: len(requests)},
	)

	return requests, nil
}

// GetMyStatementPreview runs the aggregator on demand for the given "YYYY-MM" period
// and returns a read-only snapshot. No DB write. Returns an empty but well-shaped
// response when no data exists for the period.
func (s *OwnerPortalService) GetMyStatementPreview(
	ctx context.Context,
	tenantID, ownerID domain.ID,
	periodStr string,
) (*StatementPreview, error) {
	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	period, err := aggregator.ParsePeriod(periodStr)
	if err != nil {
		return nil, domain.NewDomainError("INVALID_PERIOD_FORMAT", "period must be in YYYY-MM format")
	}

	// Read attribution mode once before calling the aggregator.
	opts := aggregator.AggregateOptions{}
	if s.attributionModeProvider != nil {
		mode, modeErr := s.attributionModeProvider.GetOwnerStatementAttributionMode(ctx, tenantID)
		if modeErr != nil {
			s.logger.Error("failed to read attribution mode for preview; falling back to clearance",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: modeErr.Error()},
			)
		} else {
			opts.AttributionMode = aggregator.AttributionMode(mode)
		}
	}

	currency := "XOF"

	if s.stmtAggregator == nil {
		// Aggregator not wired (test env). Return zero-value preview with correct shape.
		return buildEmptyPreview(period, currency), nil
	}

	snap, err := s.stmtAggregator.Aggregate(ctx, tenantID, ownerID, period, opts)
	if err != nil {
		return nil, fmt.Errorf("aggregator error for preview: %w", err)
	}

	if snap.Currency != "" {
		currency = snap.Currency
	}

	return projectSnapshotToPreview(snap, period, currency), nil
}

// GetAnnualStatement returns the annual owner account statement for the given year.
//
// Phase C of the owner-statements-unification work (decisions.md Q4): the
// **recovery side** of the report (Properties[], per-tenant monthly cells,
// Collections, ArrearsRecovered) is sourced from the canonical aggregator,
// looped once per calendar month. The **disbursement side**
// (CumulativeRemitted, OutstandingBalance) stays on the legacy portal-repo
// SQL path because disbursements are a separate state machine with their own
// audit trail (decisions.md Q4: "the aggregator owns the recovery side; the
// disbursement side stays separate").
//
// F3: Expenses[] and ExpenseTotals are now sourced from the aggregator alongside
// Collections. BalanceToRemit is recomputed as Collections - ExpenseTotals using
// the refreshed values. The KPI block is recomputed from the refreshed Collections.
//
// When the aggregator is nil (unit-test bootstraps without the full dependency
// graph), the entire response falls back to the legacy portalRepo path.
func (s *OwnerPortalService) GetAnnualStatement(ctx context.Context, ownerID, tenantID domain.ID, year int) (*ownerDomain.AnnualOwnerStatement, error) {
	s.logger.Info("Getting annual owner statement",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "year", Value: year},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		s.logger.Error("Invalid owner access for annual statement", domain.Field{Key: "error", Value: err})
		return nil, err
	}

	if year < 2000 || year > 2100 {
		return nil, domain.NewDomainError("invalid_year", "Year must be between 2000 and 2100")
	}

	// Always fetch the legacy statement first — it provides the disbursement-side
	// fields (CumulativeRemitted, OutstandingBalance) that stay on the legacy path
	// per Q4. Expenses[] are now overwritten by the aggregator (F3). KPIs are
	// recomputed after the aggregator run.
	statement, err := s.portalRepo.GetAnnualStatement(ctx, tenantID, ownerID, year)
	if err != nil {
		s.logger.Error("Failed to build annual statement (legacy path)",
			domain.Field{Key: "error", Value: err},
			domain.Field{Key: "year", Value: year},
		)
		return nil, fmt.Errorf("failed to get annual statement: %w", err)
	}

	// When the aggregator is not wired (test environments without the full
	// dependency graph), return the legacy statement as-is. Production always
	// wires the aggregator via NewOwnerPortalService.
	if s.stmtAggregator == nil {
		s.logger.Info("Annual statement built successfully (legacy path only)",
			domain.Field{Key: "year", Value: year},
			domain.Field{Key: "total_properties", Value: len(statement.Properties)},
			domain.Field{Key: "total_collections", Value: statement.Collections.Total},
		)
		return statement, nil
	}

	// Aggregator-driven path: replace recovery-side fields with sums of 12
	// per-month aggregator snapshots. Disbursement-side fields stay untouched.
	if err := s.populateRecoveryFromAggregator(ctx, statement, tenantID, ownerID, year); err != nil {
		// On aggregator error, surface the legacy statement rather than 500ing
		// the user. Log loudly so we notice in metrics.
		s.logger.Error("Aggregator-driven recovery population failed; returning legacy statement",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "year", Value: year},
		)
		return statement, nil
	}

	s.logger.Info("Annual statement built successfully (aggregator-driven recovery side)",
		domain.Field{Key: "year", Value: year},
		domain.Field{Key: "total_properties", Value: len(statement.Properties)},
		domain.Field{Key: "total_collections", Value: statement.Collections.Total},
		domain.Field{Key: "cumulative_remitted", Value: statement.CumulativeRemitted},
	)

	return statement, nil
}
