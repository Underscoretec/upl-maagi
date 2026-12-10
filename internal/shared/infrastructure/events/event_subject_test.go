package events

import "testing"

// Subjects are case-sensitive and every stream subject is lowercase: a CamelCase
// type must publish on its dotted lowercase subject, and a dotted type is unchanged.
func TestEventSubject(t *testing.T) {
	for in, want := range map[string]string{
		"PropertyRegistered":        "property.registered",
		"PropertyStatusChanged":     "property.status.changed",
		"invoice.created":           "invoice.created",
		"owner_advance.approved":    "owner_advance.approved",
		"rental.lease.auto_renewed": "rental.lease.auto_renewed",
	} {
		if got := EventSubject(in); got != want {
			t.Errorf("EventSubject(%q) = %q, want %q", in, got, want)
		}
	}
}
