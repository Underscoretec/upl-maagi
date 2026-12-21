package domain

import (
	"context"
	"sync"
)

// Whether an agency names people with their title (M., Mme…) in documents and
// messages (knob localization.party_titles: the agency's choice, else its
// country's, else on). The policy is set once at startup; without one, titles
// are shown.

// PartyTitlesPolicy reports whether the agency names people with their title.
type PartyTitlesPolicy func(ctx context.Context, tenantID ID) bool

var (
	partyTitlesMu     sync.RWMutex
	partyTitlesPolicy PartyTitlesPolicy
)

// SetPartyTitlesPolicy installs the policy (bootstrap); nil restores the default.
func SetPartyTitlesPolicy(p PartyTitlesPolicy) {
	partyTitlesMu.Lock()
	defer partyTitlesMu.Unlock()
	partyTitlesPolicy = p
}

// PartyTitlesShown reports whether the agency names people with their title.
func PartyTitlesShown(ctx context.Context, tenantID ID) bool {
	partyTitlesMu.RLock()
	p := partyTitlesPolicy
	partyTitlesMu.RUnlock()
	if p == nil {
		return true
	}
	return p(ctx, tenantID)
}

// TitleIfShown is the title code when the agency shows titles, else "".
func TitleIfShown(ctx context.Context, tenantID ID, code string) string {
	if code == "" || !PartyTitlesShown(ctx, tenantID) {
		return ""
	}
	return code
}
