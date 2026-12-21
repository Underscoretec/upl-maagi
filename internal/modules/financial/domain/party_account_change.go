package domain

import (
	"context"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Change history of a PartyAccount ─────────────────────────────────────────

// PartyAccountChangeAction says what happened to an account.
type PartyAccountChangeAction string

const (
	PartyAccountChangeCreated  PartyAccountChangeAction = "created"
	PartyAccountChangeUpdated  PartyAccountChangeAction = "updated"
	PartyAccountChangeVerified PartyAccountChangeAction = "verified"
	PartyAccountChangeRemoved  PartyAccountChangeAction = "removed"
	// PartyAccountChangeViewed: someone was shown the account's full numbers
	// (no changes, just who and when).
	PartyAccountChangeViewed PartyAccountChangeAction = "viewed"
)

// FieldChange is one field's value before and after a change. Values of
// SensitiveDetailKeys are masked (see MaskTail), never in clear.
type FieldChange struct {
	From interface{} `json:"from"`
	To   interface{} `json:"to"`
}

// PartyAccountChange is one row of an account's append-only change history.
type PartyAccountChange struct {
	ID             sharedDomain.ID
	TenantID       sharedDomain.ID
	PartyAccountID sharedDomain.ID
	Action         PartyAccountChangeAction
	ChangedBy      *sharedDomain.ID
	// ChangedByName is the display name of ChangedBy, filled when listing
	// ("" when unknown).
	ChangedByName string
	ChangedAt     time.Time
	// Changes maps a field name to its from/to values. Detail fields are keyed
	// by their own name (account_name, bank_name...).
	Changes map[string]FieldChange
}

// PartyAccountChangeRepository stores and lists the change history. Writes join
// the caller's transaction (the account write and its history row commit
// together).
type PartyAccountChangeRepository interface {
	// RecordChange appends one history row.
	RecordChange(ctx context.Context, c *PartyAccountChange) error
	// ListChanges returns an account's history, newest first.
	ListChanges(ctx context.Context, accountID, tenantID sharedDomain.ID) ([]*PartyAccountChange, error)
	// LatestNumberChanges returns, for each of the accounts whose number
	// (NumberDetailKeys) was changed after creation, when it last changed.
	// Accounts absent from the map never had their number changed.
	LatestNumberChanges(ctx context.Context, tenantID sharedDomain.ID, accountIDs []sharedDomain.ID) (map[sharedDomain.ID]time.Time, error)
}

// NumberDetailKeys are the details that say where money goes: a change to any
// of them is an account number change.
var NumberDetailKeys = []string{"account_number", "iban", "swift_code", "routing_number", "rib_key", "phone"}

// MaskedDetailKeys are the details API responses show masked (MaskTail) to
// everyone; the full values are a separate, recorded read.
var MaskedDetailKeys = []string{"account_number", "iban", "rib_key", "routing_number"}

// MaskDetails masks the MaskedDetailKeys of a details map in place.
func MaskDetails(details map[string]interface{}) {
	for _, key := range MaskedDetailKeys {
		if v, ok := details[key].(string); ok && v != "" {
			details[key] = MaskTail(v)
		}
	}
}

// isMaskedValue reports whether v is what a response showed of stored (a
// masked value sent back unchanged by an edit form), rather than a new value.
func isMaskedValue(v, stored string) bool {
	return strings.HasPrefix(v, "••••") || (stored != "" && v == MaskTail(stored))
}

// KeepStoredNumbers returns incoming details in which every masked value of
// a MaskedDetailKey is replaced by the account's stored value: an edit never
// overwrites a number with its masked form. A masked value with nothing
// stored is dropped. incoming is not modified.
// pd may be nil (a new account): every masked value is then dropped.
func (pd *PartyAccount) KeepStoredNumbers(incoming map[string]interface{}) map[string]interface{} {
	if incoming == nil {
		return nil
	}
	out := make(map[string]interface{}, len(incoming))
	for k, v := range incoming {
		out[k] = v
	}
	for _, key := range MaskedDetailKeys {
		v, ok := out[key].(string)
		if !ok || v == "" {
			continue
		}
		stored := ""
		if pd != nil {
			stored = pd.DetailString(key)
		}
		if !isMaskedValue(v, stored) {
			continue
		}
		if stored == "" {
			delete(out, key)
		} else {
			out[key] = stored
		}
	}
	return out
}

// NewPartyAccountChange builds a history row for account at the current time.
func NewPartyAccountChange(account *PartyAccount, action PartyAccountChangeAction, by sharedDomain.ID, changes map[string]FieldChange) *PartyAccountChange {
	if changes == nil {
		changes = map[string]FieldChange{}
	}
	c := &PartyAccountChange{
		ID:             sharedDomain.NewID(),
		TenantID:       account.TenantID,
		PartyAccountID: account.ID,
		Action:         action,
		ChangedAt:      time.Now().UTC(),
		Changes:        changes,
	}
	if !by.IsEmpty() {
		b := by
		c.ChangedBy = &b
	}
	return c
}

// MaskTail keeps the last four characters: "003395090008" becomes "••••0008".
// Spaces are dropped first; a value of four characters or fewer is fully masked.
func MaskTail(v string) string {
	runes := []rune(strings.ReplaceAll(v, " ", ""))
	if len(runes) <= 4 {
		return strings.Repeat("•", len(runes))
	}
	return "••••" + string(runes[len(runes)-4:])
}

func isSensitiveDetailKey(k string) bool {
	for _, s := range SensitiveDetailKeys {
		if s == k {
			return true
		}
	}
	return false
}

// detailsMap decodes an account's details ("" and null values are dropped so an
// absent key and an empty one compare equal). account_number_last4 is derived
// from account_number by the repository and is not a change of its own.
func detailsMap(raw sharedDomain.JSONRaw) map[string]interface{} {
	out := map[string]interface{}{}
	if len(raw) == 0 {
		return out
	}
	var m map[string]interface{}
	if json.Unmarshal(raw, &m) != nil {
		return out
	}
	for k, v := range m {
		if k == "account_number_last4" || v == nil {
			continue
		}
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		out[k] = v
	}
	return out
}

// maskDetail returns what a history row may show of one detail value.
func maskDetail(key string, v interface{}) interface{} {
	if v == nil {
		return nil
	}
	if isSensitiveDetailKey(key) {
		if s, ok := v.(string); ok {
			return MaskTail(s)
		}
		return "••••"
	}
	return v
}

func idString(id *sharedDomain.ID) interface{} {
	if id == nil || id.IsEmpty() {
		return nil
	}
	return id.String()
}

func purposeList(p []AccountPurpose) []string {
	out := make([]string, 0, len(p))
	for _, x := range p {
		out = append(out, string(x))
	}
	sort.Strings(out)
	return out
}

// accountFields are the account's own editable fields, by history name.
func accountFields(a *PartyAccount) map[string]interface{} {
	return map[string]interface{}{
		"label":             a.Label,
		"is_primary":        a.IsPrimary,
		"purposes":          purposeList(a.Purposes),
		"currency":          a.Currency,
		"show_on_documents": a.ShowOnDocuments,
		"notes":             a.Notes,
		"bank_id":           idString(a.BankID),
		"sort_order":        a.SortOrder,
	}
}

// DiffPartyAccounts compares two states of an account and returns the fields
// that differ as field → {from, to}: label, is_primary, purposes, currency,
// show_on_documents, notes, bank_id, sort_order and every key of Details.
// Sensitive details are masked to their last four characters. A nil before
// means the account is new: every value then appears with a nil "from".
// The result is empty when nothing changed.
func DiffPartyAccounts(before, after *PartyAccount) map[string]FieldChange {
	changes := map[string]FieldChange{}
	if after == nil {
		return changes
	}

	var beforeFields, beforeDetails map[string]interface{}
	if before != nil {
		beforeFields = accountFields(before)
		beforeDetails = detailsMap(before.Details)
	} else {
		beforeFields = map[string]interface{}{}
		beforeDetails = map[string]interface{}{}
	}
	afterFields := accountFields(after)
	afterDetails := detailsMap(after.Details)

	for k, to := range afterFields {
		from, existed := beforeFields[k]
		if before != nil && existed && reflect.DeepEqual(from, to) {
			continue
		}
		if before == nil {
			if to == nil || to == "" {
				continue // a new account lists what it has, not what it lacks
			}
			from = nil
		}
		changes[k] = FieldChange{From: from, To: to}
	}

	keys := map[string]struct{}{}
	for k := range beforeDetails {
		keys[k] = struct{}{}
	}
	for k := range afterDetails {
		keys[k] = struct{}{}
	}
	for k := range keys {
		from, to := beforeDetails[k], afterDetails[k]
		if reflect.DeepEqual(from, to) {
			continue
		}
		changes[k] = FieldChange{From: maskDetail(k, from), To: maskDetail(k, to)}
	}
	return changes
}

// ─── Destination snapshot ─────────────────────────────────────────────────────

// NumberTail is the masked tail of the number money goes to ("••••1234"): the
// account number, else the IBAN, else, for Mobile Money, the phone. It is ""
// when the account has none (cash, cheque, other).
func (pd *PartyAccount) NumberTail() string {
	for _, key := range []string{"account_number", "iban"} {
		if v := pd.DetailString(key); v != "" {
			return MaskTail(v)
		}
	}
	if pd.Kind == DestinationKindMobileMoney {
		if v := pd.DetailString("phone"); v != "" {
			return MaskTail(v)
		}
	}
	return ""
}

// Snapshot is what a disbursement keeps of the account it was paid into: enough
// to recognise it later, even after the account changes or is removed.
// number_tail is the last 4 characters of its number; it is omitted when the
// account has none.
func (pd *PartyAccount) Snapshot() map[string]interface{} {
	m := map[string]interface{}{
		"id":         pd.ID.String(),
		"kind":       string(pd.Kind),
		"label":      pd.Label,
		"currency":   pd.Currency,
		"is_primary": pd.IsPrimary,
	}
	if tail := pd.NumberTail(); tail != "" {
		m["number_tail"] = tail
	}
	return m
}
