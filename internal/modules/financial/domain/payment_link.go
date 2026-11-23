package domain

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// payment_link.go — a secure link that lets a renter pay without signing in
// (SMS / WhatsApp / email). See
// docs/proposals/architecture/mobile-money/mobile-money-out-of-band-payment-links.md.
//
// The raw token is shown once, in the link; only its SHA-256 hash is stored, so
// a database read never yields a usable link (same posture as a password-reset
// link). A link pays one lease's statement balance.

// PaymentLinkStatus is the lifecycle of a link.
type PaymentLinkStatus string

const (
	PaymentLinkActive  PaymentLinkStatus = "active"
	PaymentLinkUsed    PaymentLinkStatus = "used"    // a payment through it completed
	PaymentLinkRevoked PaymentLinkStatus = "revoked" // replaced by a newer link or cancelled
)

// DefaultPaymentLinkTTL is how long a link the agency sends by hand stays
// usable, unless the agency sets another validity (24 hours to 14 days).
const DefaultPaymentLinkTTL = 72 * time.Hour

// Validity bounds for links sent by hand, and the longest a link sent with a
// rent notice may live (it normally ends with the notice's grace period).
const (
	MinPaymentLinkTTL       = 24 * time.Hour
	MaxPaymentLinkTTL       = 14 * 24 * time.Hour
	MaxRentNoticeLinkTTL    = 31 * 24 * time.Hour
	MinRentNoticeLinkWindow = 24 * time.Hour
)

// RentNoticeLinkExpiry is when a link sent with a rent notice expires: at the
// end of the notice's grace period (the day after due date + grace days, 00:00
// UTC), at most MaxRentNoticeLinkTTL after issuance and at least
// MinRentNoticeLinkWindow. ok is false when the grace period is already over:
// such a notice gets no link.
func RentNoticeLinkExpiry(dueDate time.Time, graceDays int, now time.Time) (expiresAt time.Time, ok bool) {
	if graceDays < 0 {
		graceDays = 0
	}
	now = now.UTC()
	d := dueDate.UTC()
	end := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, graceDays+1)
	if !end.After(now) {
		return time.Time{}, false
	}
	if limit := now.Add(MaxRentNoticeLinkTTL); end.After(limit) {
		end = limit
	}
	if floor := now.Add(MinRentNoticeLinkWindow); end.Before(floor) {
		end = floor
	}
	return end, true
}

// PaymentLinkReceiptWindow is how long, after the payment completed, its receipt
// stays downloadable through the link. Later, the renter gets it from the agency
// or the portal.
const PaymentLinkReceiptWindow = 30 * 24 * time.Hour

// PaymentLink is one issued link.
type PaymentLink struct {
	ID        sharedDomain.ID
	TenantID  sharedDomain.ID
	LeaseID   sharedDomain.ID
	RenterID  sharedDomain.ID // renter profile id (= invoices.client_id)
	TokenHash string
	Status    PaymentLinkStatus
	ExpiresAt time.Time
	// PaymentID is the latest payment started through the link, if any.
	PaymentID *sharedDomain.ID
	// StatementID is the rent notice the link was sent with; nil when the
	// agency sent it by hand. A notice sends at most one link.
	StatementID *sharedDomain.ID
	Channel     string // how it was sent: email, sms, whatsapp, none
	SentTo      string // masked recipient ("•••• 56", "a•••@example.com"); "" when not sent
	OpenedAt    *time.Time
	UsedAt      *time.Time
	CreatedBy   sharedDomain.ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewPaymentLink issues a link and returns it with its raw token (never stored).
func NewPaymentLink(tenantID, leaseID, renterID, createdBy sharedDomain.ID, channel string, ttl time.Duration, now time.Time) (*PaymentLink, string, error) {
	if tenantID.IsEmpty() || leaseID.IsEmpty() || renterID.IsEmpty() {
		return nil, "", sharedDomain.NewDomainError("invalid_payment_link", "tenant, lease and renter are required")
	}
	if ttl <= 0 {
		ttl = DefaultPaymentLinkTTL
	}
	token, err := newPaymentLinkToken()
	if err != nil {
		return nil, "", err
	}
	now = now.UTC()
	return &PaymentLink{
		ID:        sharedDomain.NewID(),
		TenantID:  tenantID,
		LeaseID:   leaseID,
		RenterID:  renterID,
		TokenHash: HashPaymentLinkToken(token),
		Status:    PaymentLinkActive,
		ExpiresAt: now.Add(ttl),
		Channel:   channel,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdatedAt: now,
	}, token, nil
}

// newPaymentLinkToken returns 32 random bytes, URL-safe base64 (43 characters).
func newPaymentLinkToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashPaymentLinkToken is the stored form of a token (hex SHA-256).
func HashPaymentLinkToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ValidPaymentLinkToken reports whether s has the shape of an issued token, so
// garbage is refused before any lookup.
func ValidPaymentLinkToken(s string) bool {
	if len(s) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil
}

// Usable reports whether a payment can still be started through the link.
func (l *PaymentLink) Usable(now time.Time) bool {
	return l.Status == PaymentLinkActive && now.Before(l.ExpiresAt)
}

// State is what the public page shows: active, used, revoked or expired.
func (l *PaymentLink) State(now time.Time) string {
	if l.Status == PaymentLinkActive && !now.Before(l.ExpiresAt) {
		return "expired"
	}
	return string(l.Status)
}

// AttachPayment records the payment just started through the link.
func (l *PaymentLink) AttachPayment(paymentID sharedDomain.ID, now time.Time) {
	l.PaymentID = &paymentID
	l.UpdatedAt = now.UTC()
}

// Revoke cancels an active link (the agency withdrew it or delivery failed).
func (l *PaymentLink) Revoke(now time.Time) bool {
	if l.Status != PaymentLinkActive {
		return false
	}
	l.Status = PaymentLinkRevoked
	l.UpdatedAt = now.UTC()
	return true
}

// MarkUsed closes the link once a payment through it completed.
func (l *PaymentLink) MarkUsed(now time.Time) {
	if l.Status != PaymentLinkActive {
		return
	}
	t := now.UTC()
	l.Status = PaymentLinkUsed
	l.UsedAt = &t
	l.UpdatedAt = t
}

// PaymentLinkRepository persists links. Create revokes the lease's other active
// links in the same transaction, so a renter only ever holds one live link per
// lease. All methods except FindByTokenHash run under the tenant's RLS scope.
type PaymentLinkRepository interface {
	Create(ctx context.Context, link *PaymentLink) error
	// FindByTokenHash resolves a token for a PUBLIC request, which has no tenant
	// context (SECURITY DEFINER lookup returns the tenant), then loads the link.
	FindByTokenHash(ctx context.Context, tokenHash string) (*PaymentLink, error)
	Update(ctx context.Context, link *PaymentLink) error
	// MarkOpened records the first time the public page was opened.
	MarkOpened(ctx context.Context, link *PaymentLink, at time.Time) error
	// ListForLease returns the lease's links, newest first (tenant-scoped).
	ListForLease(ctx context.Context, tenantID, leaseID sharedDomain.ID, limit int) ([]*PaymentLink, error)
	// Get loads one link by id (tenant-scoped).
	Get(ctx context.Context, tenantID, linkID sharedDomain.ID) (*PaymentLink, error)
	// FindByPayment returns the link a payment was made through
	// (ErrPaymentLinkNotFound when none; tenant-scoped).
	FindByPayment(ctx context.Context, tenantID, paymentID sharedDomain.ID) (*PaymentLink, error)
	// ExistsForStatement reports whether a link was already sent with the rent
	// notice (tenant-scoped).
	ExistsForStatement(ctx context.Context, tenantID, statementID sharedDomain.ID) (bool, error)
}

// ErrPaymentLinkNotFound is returned for an unknown token.
var ErrPaymentLinkNotFound = sharedDomain.NewDomainError("payment_link_not_found", "payment link not found")

// RenterPaymentPreference remembers how a renter last paid, so the next payment
// (portal or link) can be prefilled. Phone and alias are personal data: they are
// only ever shown masked outside the renter's own session.
type RenterPaymentPreference struct {
	TenantID   sharedDomain.ID
	RenterID   sharedDomain.ID
	Provider   string
	Phone      string
	PISPIAlias string
	UpdatedAt  time.Time
}

// RenterPaymentPreferenceRepository persists preferences (RLS-scoped).
type RenterPaymentPreferenceRepository interface {
	Get(ctx context.Context, tenantID, renterID sharedDomain.ID) (*RenterPaymentPreference, error)
	Upsert(ctx context.Context, p *RenterPaymentPreference) error
}
