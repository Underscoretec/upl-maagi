package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/modules/rental/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// PaymentService serves a lease's payment rows: its invoices, mapped to
// payment rows and enriched (authors, period, late-after). Payments are
// recorded through the financial module (invoice settlement); the legacy
// rental.rent_payments write paths are retired.
type PaymentService struct {
	leaseRepo  rentalDomain.LeaseRepository
	userLookup interfaces.UserLookupService

	periodLabel           *PeriodLabelService
	leaseSettingsResolver *LeaseSettingsResolver
	effProfileResolver    *LeaseEffectiveProfileResolver

	invoiceLeasePayments LeaseInvoicePaymentsReader
}

type LeaseInvoicePaymentsReader interface {
	PaymentsForLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error)
}

// WithInvoiceLeasePayments wires the invoice-native per-lease payment list reader
// (IF-11 G5). Nil-safe.
func (s *PaymentService) WithInvoiceLeasePayments(r LeaseInvoicePaymentsReader) *PaymentService {
	s.invoiceLeasePayments = r
	return s
}

// SetUserLookup sets the user lookup service for resolving author display names.
func (s *PaymentService) SetUserLookup(lookup interfaces.UserLookupService) {
	s.userLookup = lookup
}

// PaymentWithAuthor wraps a RentPayment with resolved author display names
// and Phase-3 computed fields (Period, LateAfter, decoded Applications).
type PaymentWithAuthor struct {
	*rentalDomain.RentPayment
	CreatedByName string `json:"created_by_name"`
	UpdatedByName string `json:"updated_by_name"`

	// Period is the lease-relative period this row covers, with a locale-
	// aware label rendered by PeriodLabelService. Nil for first-payment rows
	// (which use period_index=0 as a sentinel) and for legacy rows that
	// haven't been backfilled yet.
	Period *PaymentPeriodDTO `json:"period,omitempty"`

	// LateAfter is the date after which this period is overdue —
	// due_date + grace_days from the lease's effective PaymentProfile. Nil
	// for rows whose lease has grace_days = 0 (legacy "due day == late day"
	// semantics — the existing DueDate field already conveys the threshold).
	LateAfter *time.Time `json:"late_after,omitempty"`

	// Applications is the decoded receipt journal — one entry per receipt
	// applied to this period. Empty for never-paid rows. Read-only on the
	// wire; mutations go through the matcher / handler write path.
	Applications []rentalDomain.Application `json:"applications,omitempty"`
}

// PaymentPeriodDTO is the wire shape for the lease-relative period.
// Index is the 1-based ordinal; Label is the locale-rendered name
// (e.g. "Jan 2025", "Feb–Apr 2026", "janv. 2025", "févr.–avr. 2026").
type PaymentPeriodDTO struct {
	Index int    `json:"index"`
	Label string `json:"label"`
}

type PaymentsResponse struct {
	Payments   []*PaymentWithAuthor `json:"payments"`
	Total      int64                `json:"total"`
	TotalCount int64                `json:"total_count"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"page_size"`
}

func NewPaymentService(leaseRepo rentalDomain.LeaseRepository) *PaymentService {
	return &PaymentService{leaseRepo: leaseRepo}
}

// WithPeriodLabel wires the PeriodLabelService used by enrichWithAuthors to
// populate PaymentWithAuthor.Period. When not wired, Period stays nil and
// the wire-shape is unchanged from pre-Phase-3 — clients that don't yet
// know about Period simply see it absent. Phase 3b feature.
func (s *PaymentService) WithPeriodLabel(labelSvc *PeriodLabelService) *PaymentService {
	s.periodLabel = labelSvc
	return s
}

// WithLeaseSettingsResolver wires the LeaseSettingsResolver used to merge
// platform → tenant → lease payment profiles for the LateAfter computation.
// When not wired, LateAfter stays nil. Phase 3b feature.
func (s *PaymentService) WithLeaseSettingsResolver(r *LeaseSettingsResolver) *PaymentService {
	s.leaseSettingsResolver = r
	return s
}

// WithEffectiveProfileResolver wires the C3.5-safe full-ladder resolver (L0→L1→L2→L3). Nil-safe.
func (s *PaymentService) WithEffectiveProfileResolver(r *LeaseEffectiveProfileResolver) *PaymentService {
	s.effProfileResolver = r
	return s
}

// enrichWithAuthors resolves CreatedBy/UpdatedBy UUIDs to display names, and
// (when wired) populates the Phase 3 fields Period, LateAfter, Applications
// on each row.
//
// Locale comes from the request's Accept-Language header where available;
// callers from non-HTTP paths pass "" and fall back to "en".
//
// The period/late_after enrichment groups payments by lease_id and looks up
// each lease once. For lease-detail responses this is at most one lookup per
// response; for cross-lease list endpoints it costs O(distinct leases).
func (s *PaymentService) enrichWithAuthors(ctx context.Context, payments []*rentalDomain.RentPayment) []*PaymentWithAuthor {
	result := make([]*PaymentWithAuthor, len(payments))

	var ids []domain.ID
	for _, p := range payments {
		ids = append(ids, p.CreatedBy, p.UpdatedBy)
	}

	names := map[domain.ID]string{}
	if s.userLookup != nil && len(ids) > 0 {
		if resolved, err := s.userLookup.GetUserDisplayNames(ctx, ids); err == nil {
			names = resolved
		}
	}

	for i, p := range payments {
		result[i] = &PaymentWithAuthor{
			RentPayment:   p,
			CreatedByName: authorName(names, p),
			UpdatedByName: names[p.UpdatedBy],
		}
		// Phase 3: decode applications from JSONB. Always safe — empty for
		// rows that have never received a payment.
		if apps, err := p.DecodeApplications(); err == nil && len(apps) > 0 {
			result[i].Applications = apps
		}
	}

	// Phase 3: enrich with period + late_after when the optional deps are wired.
	s.enrichPeriodAndLateAfter(ctx, result, localeFromCtx(ctx))

	return result
}

// enrichPeriodAndLateAfter populates result[i].Period and result[i].LateAfter
// when periodLabel + leaseSettingsResolver are wired. Groups by lease so each
// lease is looked up at most once per response.
//
// Errors during lookup are silently swallowed — enrichment is best-effort;
// the wire shape stays valid (Period stays nil; LateAfter stays nil).
func (s *PaymentService) enrichPeriodAndLateAfter(
	ctx context.Context,
	rows []*PaymentWithAuthor,
	locale string,
) {
	if s.periodLabel == nil || s.leaseSettingsResolver == nil {
		return
	}

	// Group by lease_id; one lookup per distinct lease.
	byLease := map[domain.ID][]int{}
	for i, row := range rows {
		if row.RentPayment == nil || row.LeaseID == (domain.ID{}) {
			continue
		}
		byLease[row.LeaseID] = append(byLease[row.LeaseID], i)
	}

	platformDefault := rentalDomain.DefaultPaymentProfile()

	for leaseID, indexes := range byLease {
		// Tenant comes from the row (all rows share the same tenant in a
		// single response — handler enforces that).
		tenantID := rows[indexes[0]].RentPayment.TenantID
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if err != nil || lease == nil {
			continue
		}

		// Full-ladder resolution (L0→L1→L2→L3): a default-matching lease (nil Settings post-C3.5) still
		// resolves its tenant's L1/L2 default. While lease.Settings is populated this is identical to the
		// prior L0+L3 resolve (the lease layer wins). Falls back to the legacy short-circuit if the
		// full-ladder resolver isn't wired (unit tests).
		var profile rentalDomain.PaymentProfile
		if s.effProfileResolver != nil {
			profile = s.effProfileResolver.ResolveForLease(ctx, lease)
		} else {
			var leaseOverride *rentalDomain.PaymentProfile
			if lease.Settings != nil {
				leaseOverride = lease.Settings.PaymentProfile
			}
			profile = s.leaseSettingsResolver.Resolve(platformDefault, nil, nil, leaseOverride)
		}
		grace := profile.EffectiveGraceDays()

		for _, i := range indexes {
			row := rows[i]
			// Late-after when grace_days > 0.
			if grace > 0 && !row.DueDate.IsZero() {
				late := row.DueDate.AddDate(0, 0, grace)
				row.LateAfter = &late
			}
			// Period for recurring rows with a populated period_index.
			if row.PaymentKind == rentalDomain.PaymentKindRecurring &&
				row.PeriodIndex != nil && *row.PeriodIndex > 0 {
				row.Period = &PaymentPeriodDTO{
					Index: *row.PeriodIndex,
					Label: s.periodLabel.Render(lease.StartDate, profile.Frequency, *row.PeriodIndex, locale),
				}
			}
		}
	}
}

// localeFromCtx extracts the locale from the request context. Falls back to
// "en" when no locale is present. Recognises both Vue-i18n style values
// ("en", "fr") and full Accept-Language tags ("en-US", "fr-CI") by taking
// the leading 2-character code.
func localeFromCtx(ctx context.Context) string {
	if ctx == nil {
		return "en"
	}
	if v := ctx.Value(localeContextKey{}); v != nil {
		if s, ok := v.(string); ok && len(s) >= 2 {
			lc := strings.ToLower(s[:2])
			if lc == "fr" {
				return "fr"
			}
		}
	}
	return "en"
}

// localeContextKey is the context key under which the request's locale is
// stored by the locale-extracting middleware (or by handlers that read
// Accept-Language directly). Unexported — set via WithLocale below.
type localeContextKey struct{}

// WithLocale returns a new context carrying the given locale tag, used by
// the lease-detail handler to plumb Accept-Language into enrichment. Callers
// from non-HTTP paths can skip it; the enrichment defaults to "en".
func WithLocale(ctx context.Context, locale string) context.Context {
	if locale == "" {
		return ctx
	}
	return context.WithValue(ctx, localeContextKey{}, locale)
}

// enrichSingle is a convenience wrapper for a single payment.
func (s *PaymentService) enrichSingle(ctx context.Context, payment *rentalDomain.RentPayment) *PaymentWithAuthor {
	return s.enrichWithAuthors(ctx, []*rentalDomain.RentPayment{payment})[0]
}

// authorName is the display name of whoever recorded the row: the user behind
// CreatedBy, else the name carried on the row (a renter who paid online).
func authorName(names map[domain.ID]string, p *rentalDomain.RentPayment) string {
	if n := names[p.CreatedBy]; n != "" {
		return n
	}
	return p.RecordedByName
}
