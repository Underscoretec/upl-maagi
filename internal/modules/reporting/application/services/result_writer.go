package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	csvspec "maagi/internal/modules/reporting/api/csv"
	rollupCmds "maagi/internal/modules/reporting/application/commands"
	"maagi/internal/modules/reporting/application/services/aggregators"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// StorageProvider returns a file-storage backend AND its default bucket on
// demand. It's invoked at every CSV / oversized-JSON write rather than once at
// construction so that the result writer is robust to module-startup ordering —
// the FilesModule initializes its `storageService` and `defaultBucket` fields
// inside its own Startup(), but the reporting module starts BEFORE the files
// module (priorities 3 and 5 respectively in cmd/api/main.go), so capturing
// either at construction would always read empty and break CSV submissions.
//
// The bucket name is required: the raw fileInterfaces.StorageService does not
// hold a default bucket, and Garage / S3 PutObject rejects an empty Bucket
// field with `minimum field size of 1, PutObjectInput.Bucket`. Callers
// MUST set BucketName on every UploadRequest.
//
// May return a nil service if no storage is wired (some test environments);
// in that case writeToStorage returns a clean error.
type StorageProvider func() (svc interfaces.StorageService, bucket string)

// ConcreteResultWriter is the concrete implementation of the ResultWriter interface.
// It persists the aggregation output into the ReportExecution row.
// For JSON payloads ≤ 2 MB the data is stored inline in result_data.
// For CSV or oversized JSON the data is written to file storage.
type ConcreteResultWriter struct {
	storageProvider StorageProvider
	localeResolver  TenantLocaleResolver
	logger          domain.Logger
}

// NewResultWriter constructs a ConcreteResultWriter that satisfies the ResultWriter interface.
// `provider` is called lazily at write time; pass nil to disable non-inline writes.
// `localeResolver` is consulted by the CSV path to translate header labels;
// pass nil to default every CSV to English.
func NewResultWriter(provider StorageProvider, localeResolver TenantLocaleResolver, logger domain.Logger) *ConcreteResultWriter {
	return &ConcreteResultWriter{storageProvider: provider, localeResolver: localeResolver, logger: logger}
}

// Write serialises result and stores it either inline or via file storage.
// It mutates exec in place (sets ResultData / OutputPath / OutputURL / ResultExpiresAt).
func (w *ConcreteResultWriter) Write(
	ctx context.Context,
	exec *reportingDomain.ReportExecution,
	result interface{},
	cmd rollupCmds.SubmitAgencyRollupCommand,
) error {
	if cmd.Format == "csv" {
		return w.writeCSV(ctx, exec, result, cmd)
	}
	return w.writeJSON(ctx, exec, result, cmd)
}

// ---------------------------------------------------------------------------
// JSON path
// ---------------------------------------------------------------------------

func (w *ConcreteResultWriter) writeJSON(
	ctx context.Context,
	exec *reportingDomain.ReportExecution,
	result interface{},
	cmd rollupCmds.SubmitAgencyRollupCommand,
) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("result_writer: failed to marshal result to JSON: %w", err)
	}

	if len(data) <= maxInlineBytes {
		exec.ResultData = json.RawMessage(data)
		exec.ResultSize = int64(len(data))
		exec.ResultCount = countRows(result)
		return nil
	}

	// Oversized JSON — fall through to file storage.
	return w.writeToStorage(ctx, exec, data, "json", cmd)
}

// ---------------------------------------------------------------------------
// CSV path
//
// All CSV output flows through the spec-driven writer in
// internal/modules/reporting/api/csv. The legacy `rollupCSVHeader` constant
// and the per-type switch below are GONE — see
// docs/proposals/agency/reporting/csv-export-consistency.md for the rationale.
// ---------------------------------------------------------------------------

func (w *ConcreteResultWriter) writeCSV(
	ctx context.Context,
	exec *reportingDomain.ReportExecution,
	result interface{},
	cmd rollupCmds.SubmitAgencyRollupCommand,
) error {
	spec, ok := csvspec.SpecFor(cmd.ReportType, cmd.Granularity)
	if !ok {
		return fmt.Errorf("result_writer: no CSV spec for (%s, %s)", cmd.ReportType, cmd.Granularity)
	}

	var (
		rows     []map[string]string
		preamble csvspec.Preamble
		err      error
	)
	switch cmd.Granularity {
	case reportingDomain.GranularityDetail:
		rows, preamble, err = w.buildDetailCSV(result, cmd)
	default:
		rows, preamble, err = w.buildRollupCSV(result, cmd)
	}
	if err != nil {
		return err
	}

	// Locale resolution: tenant.organizations.localization->>'primary_language'.
	// nil resolver (test environments) → "en".
	locale := "en"
	if w.localeResolver != nil {
		locale = w.localeResolver.Resolve(ctx, cmd.TenantID)
	}

	var buf bytes.Buffer
	if writeErr := csvspec.Write(&buf, spec, locale, preamble, rows); writeErr != nil {
		return fmt.Errorf("result_writer: csv write: %w", writeErr)
	}

	return w.writeToStorage(ctx, exec, buf.Bytes(), "csv", cmd)
}

// buildRollupCSV walks the rollup payload at the right grain per report type
// and produces (rows, preamble) for the spec-driven writer.
//
// Subtotal rows are kept (decision 2): lease_total + renter_total for
// renter_balances, owner_total for owner_disbursements, bearer_total for
// expenses_by_bearer. The `scope` column discriminates so Excel pivots can
// filter to "one row per entity".
func (w *ConcreteResultWriter) buildRollupCSV(
	result interface{},
	cmd rollupCmds.SubmitAgencyRollupCommand,
) ([]map[string]string, csvspec.Preamble, error) {
	preamble := csvspec.Preamble{
		ReportType:  string(cmd.ReportType),
		Granularity: string(cmd.Granularity),
		Filters:     buildPreambleFilters(cmd),
	}

	switch v := result.(type) {
	case *reportingDomain.AgencyRenterBalanceRollup:
		preamble.Currency = v.Currency
		preamble.StartDate = v.Period.StartDate
		preamble.EndDate = v.Period.EndDate

		var rows []map[string]string
		for _, r := range v.Renters {
			for _, lease := range r.Leases {
				for _, yr := range lease.ByYear {
					rows = append(rows, map[string]string{
						"renter_name":  r.RenterName,
						"renter_code":  r.RenterCode,
						"lease_number": lease.LeaseNumber,
						"scope":        csvspec.ScopeYear,
						"year":         fmt.Sprint(yr.Year),
						"due":          fmt.Sprint(yr.Due),
						"paid":         fmt.Sprint(yr.Paid),
						"outstanding":  fmt.Sprint(yr.Outstanding),
					})
				}
				rows = append(rows, map[string]string{
					"renter_name":  r.RenterName,
					"renter_code":  r.RenterCode,
					"lease_number": lease.LeaseNumber,
					"scope":        csvspec.ScopeLeaseTotal,
					"due":          fmt.Sprint(lease.TotalDue),
					"paid":         fmt.Sprint(lease.TotalPaid),
					"outstanding":  fmt.Sprint(lease.Outstanding),
				})
			}
			// One renter_total row per renter (only meaningful when there's
			// more than one lease, but emit unconditionally for shape stability).
			rows = append(rows, map[string]string{
				"renter_name": r.RenterName,
				"renter_code": r.RenterCode,
				"scope":       csvspec.ScopeRenterTotal,
				"due":         fmt.Sprint(r.TotalDue),
				"paid":        fmt.Sprint(r.TotalPaid),
				"outstanding": fmt.Sprint(r.Outstanding),
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	case *reportingDomain.AgencyOwnerDisbursementRollup:
		preamble.Currency = v.Currency
		preamble.StartDate = v.Period.StartDate
		preamble.EndDate = v.Period.EndDate

		var rows []map[string]string
		for _, o := range v.Owners {
			for _, yr := range o.ByYear {
				rows = append(rows, map[string]string{
					"owner_name":    o.OwnerName,
					"owner_code":    o.OwnerCode,
					"properties":    fmt.Sprint(o.PropertyCount),
					"scope":         csvspec.ScopeYear,
					"year":          fmt.Sprint(yr.Year),
					"disbursed":     fmt.Sprint(yr.Disbursed),
					"advances":      fmt.Sprint(yr.AdvanceCount),
					"ledger_debits": fmt.Sprint(yr.LedgerDebitCount),
				})
			}
			rows = append(rows, map[string]string{
				"owner_name": o.OwnerName,
				"owner_code": o.OwnerCode,
				"properties": fmt.Sprint(o.PropertyCount),
				"scope":      csvspec.ScopeOwnerTotal,
				"disbursed":  fmt.Sprint(o.TotalDisbursed),
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	case *reportingDomain.AgencyExpenseBearerRollup:
		preamble.Currency = v.Currency
		preamble.StartDate = v.Period.StartDate
		preamble.EndDate = v.Period.EndDate

		var rows []map[string]string
		for _, b := range v.Bearers {
			bearerTypeLabel := w.translateBearerType(b.BearerType, cmd)
			for _, yc := range b.ByYearAndCategory {
				rows = append(rows, map[string]string{
					"bearer_name": b.BearerName,
					"bearer_type": bearerTypeLabel,
					"category":    w.translateCategory(yc.Category, cmd),
					"scope":       csvspec.ScopeYearCategory,
					"year":        fmt.Sprint(yc.Year),
					"amount":      fmt.Sprint(yc.Amount),
				})
			}
			rows = append(rows, map[string]string{
				"bearer_name": b.BearerName,
				"bearer_type": bearerTypeLabel,
				"scope":       csvspec.ScopeBearerTotal,
				"amount":      fmt.Sprint(b.Total),
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	default:
		return nil, csvspec.Preamble{}, fmt.Errorf("result_writer: unsupported rollup result type %T", result)
	}
}

// translateBearerType / translateCategory resolve the enum value to the
// tenant-locale label using the same i18n catalog as the JSON view (decision
// 7). Wraps the resolver lookup so the row builders stay terse.
func (w *ConcreteResultWriter) translateBearerType(value string, cmd rollupCmds.SubmitAgencyRollupCommand) string {
	if value == "" {
		return ""
	}
	locale := "en"
	if w.localeResolver != nil {
		locale = w.localeResolver.Resolve(context.Background(), cmd.TenantID)
	}
	return csvspec.Lookup(locale, "reports.submit.bearer_type."+value)
}

func (w *ConcreteResultWriter) translateCategory(value string, cmd rollupCmds.SubmitAgencyRollupCommand) string {
	if value == "" {
		return ""
	}
	locale := "en"
	if w.localeResolver != nil {
		locale = w.localeResolver.Resolve(context.Background(), cmd.TenantID)
	}
	return csvspec.Lookup(locale, "reports.submit.category."+value)
}

// buildPreambleFilters extracts the user-supplied filters from the command
// params and returns them as a flat string map for the preamble line. Only
// non-empty filters are included so the preamble stays compact.
func buildPreambleFilters(cmd rollupCmds.SubmitAgencyRollupCommand) map[string]string {
	out := map[string]string{}
	switch p := cmd.Params.(type) {
	case *rollupCmds.RenterBalancesParams:
		if p == nil {
			return out
		}
		if p.Source != "" {
			out["source"] = p.Source
		}
		if len(p.Status) > 0 {
			joined := ""
			for i, s := range p.Status {
				if i > 0 {
					joined += "|"
				}
				joined += s
			}
			out["status"] = joined
		}
		if p.RenterID != nil {
			out["renter_id"] = p.RenterID.String()
		}
		if p.MinOutstanding != nil {
			out["min_outstanding"] = fmt.Sprint(*p.MinOutstanding)
		}
	case *rollupCmds.OwnerDisbursementsParams:
		if p == nil {
			return out
		}
		if p.Mode != "" {
			out["mode"] = p.Mode
		}
		if p.OwnerID != nil {
			out["owner_id"] = p.OwnerID.String()
		}
	case *rollupCmds.ExpensesByBearerParams:
		if p == nil {
			return out
		}
		if p.BearerType != "" {
			out["bearer_type"] = p.BearerType
		}
		if p.SourceType != "" {
			out["source_type"] = p.SourceType
		}
		if len(p.Category) > 0 {
			joined := ""
			for i, s := range p.Category {
				if i > 0 {
					joined += "|"
				}
				joined += s
			}
			out["category"] = joined
		}
	}
	return out
}

// buildDetailCSV walks the detail-mode payload (one record per source row)
// and produces (rows, preamble) for the spec-driven writer. UUIDs are not
// emitted in any default detail spec — codes + names are sufficient for the
// accountant audience that asked for detail mode (decision 1).
func (w *ConcreteResultWriter) buildDetailCSV(
	result interface{},
	cmd rollupCmds.SubmitAgencyRollupCommand,
) ([]map[string]string, csvspec.Preamble, error) {
	preamble := csvspec.Preamble{
		ReportType:  string(cmd.ReportType),
		Granularity: string(cmd.Granularity),
		Filters:     buildPreambleFilters(cmd),
	}

	switch v := result.(type) {
	case *aggregators.RenterBalanceDetailResult:
		// Detail rows don't carry the period or currency at the result level —
		// they're per-payment. Pull from the command (period) and the first
		// row (currency) so the preamble stays informative.
		preamble.Currency = detailCurrency(v.Rows)
		preamble.StartDate, preamble.EndDate = detailPeriod(cmd)

		rows := make([]map[string]string, 0, len(v.Rows))
		for _, r := range v.Rows {
			rows = append(rows, map[string]string{
				"renter_name":  r.RenterName,
				"renter_code":  r.RenterCode,
				"lease_number": r.LeaseNumber,
				"period_start": r.PeriodStart,
				"period_end":   r.PeriodEnd,
				"due_date":     r.DueDate,
				"total_amount": fmt.Sprint(r.TotalAmount),
				"paid_amount":  fmt.Sprint(r.PaidAmount),
				"balance":      fmt.Sprint(r.Balance),
				"late_fee":     fmt.Sprint(r.LateFee),
				"status":       r.Status,
				"source":       r.Source,
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	case *aggregators.OwnerDisbursementDetailResult:
		preamble.Currency = detailOwnerCurrency(v.Rows)
		preamble.StartDate, preamble.EndDate = detailPeriod(cmd)

		rows := make([]map[string]string, 0, len(v.Rows))
		for _, r := range v.Rows {
			rows = append(rows, map[string]string{
				"owner_name":   r.OwnerName,
				"owner_code":   r.OwnerCode,
				"source_table": r.SourceTable,
				"occurred_at":  r.OccurredAt,
				"amount":       fmt.Sprint(r.Amount),
				"status":       r.Status,
				"entry_type":   r.EntryType,
				"source_type":  r.SourceType,
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	case *aggregators.ExpensesByBearerDetailResult:
		preamble.Currency = detailExpenseCurrency(v.Rows)
		preamble.StartDate, preamble.EndDate = detailPeriod(cmd)

		rows := make([]map[string]string, 0, len(v.Rows))
		for _, r := range v.Rows {
			rows = append(rows, map[string]string{
				"bearer_name":   r.BearerName,
				"bearer_type":   w.translateBearerType(r.BearerType, cmd),
				"bearer_label":  r.BearerLabel,
				"vendor_name":   r.VendorName,
				"category":      w.translateCategory(r.Category, cmd),
				"description":   r.Description,
				"amount":        fmt.Sprint(r.Amount),
				"tax_amount":    fmt.Sprint(r.TaxAmount),
				"total_amount":  fmt.Sprint(r.TotalAmount),
				"incurred_date": r.IncurredDate,
				"paid_date":     r.PaidDate,
				"status":        r.Status,
				"source_type":   r.SourceType,
			})
		}
		preamble.RowCount = len(rows)
		return rows, preamble, nil

	default:
		return nil, csvspec.Preamble{}, fmt.Errorf("result_writer: unsupported detail result type %T", result)
	}
}

// detailPeriod extracts start/end dates from the command params for the
// preamble. Detail-mode rows don't carry a tenant-wide period, but the user
// always submitted one via the params.
func detailPeriod(cmd rollupCmds.SubmitAgencyRollupCommand) (string, string) {
	switch p := cmd.Params.(type) {
	case *rollupCmds.RenterBalancesParams:
		if p == nil {
			return "", ""
		}
		return p.StartDate, p.EndDate
	case *rollupCmds.OwnerDisbursementsParams:
		if p == nil {
			return "", ""
		}
		return p.StartDate, p.EndDate
	case *rollupCmds.ExpensesByBearerParams:
		if p == nil {
			return "", ""
		}
		return p.StartDate, p.EndDate
	}
	return "", ""
}

// detailCurrency / detailOwnerCurrency / detailExpenseCurrency pull the
// currency code off the first row (single-currency-per-tenant assumption).
func detailCurrency(rows []reportingDomain.RenterPaymentDetailRow) string {
	if len(rows) > 0 && rows[0].Currency != "" {
		return rows[0].Currency
	}
	return "XOF"
}

func detailOwnerCurrency(rows []reportingDomain.OwnerDisbursementDetailRow) string {
	if len(rows) > 0 && rows[0].Currency != "" {
		return rows[0].Currency
	}
	return "XOF"
}

func detailExpenseCurrency(rows []reportingDomain.ExpenseDetailRow) string {
	if len(rows) > 0 && rows[0].Currency != "" {
		return rows[0].Currency
	}
	return "XOF"
}

// ---------------------------------------------------------------------------
// File storage
// ---------------------------------------------------------------------------

func (w *ConcreteResultWriter) writeToStorage(
	ctx context.Context,
	exec *reportingDomain.ReportExecution,
	data []byte,
	ext string,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) error {
	var (
		storage interfaces.StorageService
		bucket  string
	)
	if w.storageProvider != nil {
		storage, bucket = w.storageProvider()
	}
	if storage == nil {
		return fmt.Errorf("result_writer: no storage backend configured for non-inline result")
	}
	if bucket == "" {
		return fmt.Errorf("result_writer: no default bucket configured for non-inline result")
	}

	fileName := fmt.Sprintf("reports/%s/%s.%s",
		cmd.TenantID.String(), exec.ID.String(), ext)
	contentType := "application/octet-stream"
	if ext == "json" {
		contentType = "application/json"
	} else if ext == "csv" {
		contentType = "text/csv"
	}

	req := interfaces.UploadRequest{
		BucketName:  bucket,
		FileName:    fileName,
		ContentType: contentType,
		FileSize:    int64(len(data)),
		Content:     bytes.NewReader(data),
		ACL:         "private",
		Metadata: map[string]string{
			"tenant_id":   cmd.TenantID.String(),
			"job_id":      exec.ID.String(),
			"report_type": string(cmd.ReportType),
		},
	}

	uploadResult, err := storage.UploadFile(ctx, req)
	if err != nil {
		return fmt.Errorf("result_writer: storage upload failed: %w", err)
	}

	exec.OutputPath = uploadResult.StoragePath
	exec.OutputURL = uploadResult.URL
	exec.ResultSize = int64(len(data))
	exec.ResultCount = countRows(nil) // row count only tracked for inline JSON

	// Presigned URL with 7-day TTL.
	presigned, urlErr := storage.GetFileURL(ctx, uploadResult.StoragePath, 7*24*time.Hour)
	if urlErr != nil {
		// Non-fatal: use the direct URL; Phase 5 may generate the presigned URL on demand.
		w.logger.Warn("result_writer: failed to generate presigned URL, using direct URL",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "error", Value: urlErr.Error()},
		)
	} else {
		exec.OutputURL = presigned
	}

	expiry := time.Now().Add(7 * 24 * time.Hour)
	exec.ResultExpiresAt = &expiry

	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// countRows returns the number of result rows for inline JSON payloads.
func countRows(result interface{}) int64 {
	switch v := result.(type) {
	case *reportingDomain.AgencyRenterBalanceRollup:
		return int64(len(v.Renters))
	case *reportingDomain.AgencyOwnerDisbursementRollup:
		return int64(len(v.Owners))
	case *reportingDomain.AgencyExpenseBearerRollup:
		return int64(len(v.Bearers))
	case *aggregators.RenterBalanceDetailResult:
		return int64(len(v.Rows))
	case *aggregators.OwnerDisbursementDetailResult:
		return int64(len(v.Rows))
	case *aggregators.ExpensesByBearerDetailResult:
		return int64(len(v.Rows))
	}
	return 0
}
