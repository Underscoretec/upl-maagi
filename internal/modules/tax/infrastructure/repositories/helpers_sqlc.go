package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// helpers_sqlc.go — pgtype <-> domain conversion helpers shared by the tax
// module's sqlc/pgx repositories. Mirrors the per-package helpers in the tenant +
// documents + financial repositories packages; kept package-private so each module
// owns its own conversion surface. This set covers the property_tax_account
// repository; it grows as further tax repositories are migrated off GORM.

// --- UUID -------------------------------------------------------------------

func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// --- text -------------------------------------------------------------------

// pgText wraps a Go string as a non-NULL pgtype.Text.
func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// pgTextFromPtr maps a nullable *string to a pgtype.Text (nil ⇒ SQL NULL).
func pgTextFromPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// textVal returns the string ("" when NULL), matching the GORM read of a
// non-pointer string column.
func textVal(t pgtype.Text) string { return t.String }

// textPtr returns nil for a NULL text, else a *string.
func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// optBool maps a nullable *bool to a pgtype.Bool (nil ⇒ SQL NULL).
func optBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

// --- timestamps / dates -----------------------------------------------------

func pgTimestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func tstzToTime(ts pgtype.Timestamptz) time.Time { return ts.Time }

// pgTimestamptzFromPtr maps a nullable *time.Time to a pgtype.Timestamptz (nil ⇒ SQL NULL).
func pgTimestamptzFromPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// tstzToTimePtr returns nil for a NULL timestamptz, else a *time.Time.
func tstzToTimePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// pgDateFromPtr maps a nullable *time.Time onto a pgtype.Date (nil ⇒ SQL NULL).
func pgDateFromPtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

// dateToTimePtr returns nil for a NULL date, else a *time.Time.
func dateToTimePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

// pgDate wraps a time.Time as a non-NULL pgtype.Date.
func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// parseDate parses a date string ("2006-01-02" or RFC3339) into a pgtype.Date — used
// where the domain carries a date as a string (PG used to cast it implicitly).
func parseDate(s string) (pgtype.Date, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return pgtype.Date{Time: t, Valid: true}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// --- numbers / bool ---------------------------------------------------------

func pgInt8(v int64) pgtype.Int8 { return pgtype.Int8{Int64: v, Valid: true} }

func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }

// pgBoolVal reads a pgtype.Bool (NULL ⇒ false).
func pgBoolVal(b pgtype.Bool) bool { return b.Valid && b.Bool }

// pgUUIDToIDPtr maps a nullable pgtype.UUID to *ID (NULL ⇒ nil).
func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := pgUUIDToID(u)
	return &id
}

// pgInt4FromIntPtr maps a nullable *int to a pgtype.Int4 (nil ⇒ SQL NULL).
func pgInt4FromIntPtr(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

// --- UUID (nullable) + role -------------------------------------------------

// idPtrToPgUUID maps a nullable *ID to a pgtype.UUID (nil ⇒ SQL NULL).
func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

// role returns the tenant user-role GUC value from ctx (for InTenantTx).
func role(ctx context.Context) string { return database.UserRoleFromContext(ctx) }

// --- Money (split-column helpers) -------------------------------------------

// money reconstructs a domain.Money from split *_amount / *_currency columns,
// defaulting an empty currency to XOF (the inline equivalent of the GORM hooks).
func money(amount int64, currency pgtype.Text) sharedDomain.Money {
	cur := currency.String
	if cur == "" {
		cur = "XOF"
	}
	return sharedDomain.Money{Amount: amount, Currency: cur}
}

// pgCurrency writes a currency column, defaulting empty to XOF.
func pgCurrency(cur string) pgtype.Text {
	if cur == "" {
		cur = "XOF"
	}
	return pgtype.Text{String: cur, Valid: true}
}

// currencyOrDefault reads a MAX(currency) aggregate (typed interface{}), default XOF.
func currencyOrDefault(v interface{}) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return "XOF"
}

// --- Money (jsonb helpers) --------------------------------------------------

// moneyJSON marshals a domain.Money to jsonb bytes ({amount,currency}), defaulting an
// empty currency to XOF (the inline equivalent of the GORM Value() hook). Used for the
// tax jsonb Money columns (declared_amount, assessed_amount, previous_arrears, penalties).
func moneyJSON(m sharedDomain.Money) ([]byte, error) {
	if m.Currency == "" {
		m.Currency = "XOF"
	}
	return json.Marshal(m)
}

// moneyFromJSON reconstructs a domain.Money from jsonb bytes, defaulting an empty/NULL
// value to a zero XOF amount (the inline equivalent of the GORM Scan() hook).
func moneyFromJSON(b []byte) (sharedDomain.Money, error) {
	if len(b) == 0 || string(b) == "null" {
		return sharedDomain.Money{Currency: "XOF"}, nil
	}
	var m sharedDomain.Money
	if err := json.Unmarshal(b, &m); err != nil {
		return sharedDomain.Money{}, err
	}
	if m.Currency == "" {
		m.Currency = "XOF"
	}
	return m, nil
}

// moneyJSONPtr marshals a nullable *domain.Money to jsonb bytes (nil ⇒ SQL NULL).
func moneyJSONPtr(m *sharedDomain.Money) ([]byte, error) {
	if m == nil {
		return nil, nil
	}
	return moneyJSON(*m)
}

// moneyFromJSONPtr reconstructs a nullable *domain.Money from jsonb bytes (NULL/empty ⇒ nil).
func moneyFromJSONPtr(b []byte) (*sharedDomain.Money, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	m, err := moneyFromJSON(b)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
