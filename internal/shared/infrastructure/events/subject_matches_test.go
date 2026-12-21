package events

import "testing"

func TestSubjectMatches(t *testing.T) {
	cases := []struct {
		pattern, subject string
		want             bool
	}{
		{"disbursement.*", "disbursement.paid", true},
		{"disbursement.*", "disbursement.paid.again", false},
		{"schedule.*.triggered", "schedule.invoice_generation.triggered", true},
		{"schedule.*.triggered", "schedule.invoice_generation.failed", false},
		{"financial.>", "financial.t1.payment_center.changed", true},
		{"financial.>", "financial", false},
		{"payment.completed", "payment.completed", true},
		{"payment.completed", "payment.failed", false},
	}
	for _, c := range cases {
		if got := SubjectMatches(c.pattern, c.subject); got != c.want {
			t.Errorf("SubjectMatches(%q, %q) = %v, want %v", c.pattern, c.subject, got, c.want)
		}
	}
}
