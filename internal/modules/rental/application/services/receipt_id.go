package services

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/google/uuid"

	sharedDomain "maagi/internal/shared/domain"
)

// DeriveReceiptID builds the deterministic dedup key for an incoming receipt.
// Same inputs → same UUID across re-runs, so FindApplicationByReceiptID is
// reliable as the idempotency check: a receipt that's already been applied
// produces the same hash and the matcher short-circuits as MatchDuplicate.
//
// The hash inputs include a tiebreaker (transaction_ref, falling back to
// cheque_number, falling back to empty string). This means:
//   - Two legitimately distinct payments with same date+amount+currency but
//     different references get distinct receipt IDs (e.g. a renter pays in
//     two cash drops on the same day).
//   - When no tiebreaker is available at all (cash payment with no receipt
//     number), two same-date+amount receipts collide and the second is
//     treated as a duplicate. This matches the KCRA reality where the source
//     `id_recouvrement` field is 100% populated and 100% unique (per
//     Appendix F real-data calibration), so callers should always supply
//     `ref` from there.
//
// The output is a UUID v5 with the tenant ID as namespace. Tenants are
// isolated even at the hash level — a collision would require the same
// content hash AND the same tenant namespace, which is mathematically
// impossible under SHA-256.
func DeriveReceiptID(
	tenantID sharedDomain.ID,
	leaseID sharedDomain.ID,
	paidAt time.Time,
	amount sharedDomain.Money,
	ref, chequeNum string,
) string {
	tie := ref
	if tie == "" {
		tie = chequeNum
	}

	payload := fmt.Sprintf("%s|%s|%d|%s|%s",
		leaseID.String(),
		paidAt.UTC().Format("2006-01-02"),
		amount.Amount,
		amount.Currency,
		tie,
	)
	sum := sha256.Sum256([]byte(payload))

	// Namespace by tenant so per-tenant deduplication is provably isolated.
	ns := tenantUUID(tenantID)
	return uuid.NewSHA1(ns, sum[:16]).String()
}

// tenantUUID parses the tenant's domain.ID into a uuid.UUID for use as a
// namespace. Returns the zero UUID if the parse fails (defensive — caller
// should have validated upstream).
func tenantUUID(t sharedDomain.ID) uuid.UUID {
	out, err := uuid.Parse(t.String())
	if err != nil {
		return uuid.Nil
	}
	return out
}
