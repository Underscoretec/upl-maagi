package modules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TemporalRequiredServiceRegistryKeys is the contract: the Temporal
// module's Startup looks up these keys in the ServiceRegistry. Any
// module that runs before Temporal MUST register them or the API will
// fail to boot when TEMPORAL_ENABLED=true.
//
// If you change this list, also update both:
//   - cmd/api/bootstrap/modules/temporal.go (the lookup site)
//   - cmd/api/bootstrap/modules/rental.go   (the MustRegister site)
var TemporalRequiredServiceRegistryKeys = []string{
	"rental.paymentRepository",
	"rental.reminderService",
	"rental.paymentService",
}

// TestTemporalModule_ServiceRegistryContract is a regression guard for
// the "silent-degradation" bug post-mortem'd in the rental.paymentRepository
// fix. In Wave 5B.2 + 5B.3, the Temporal module's lookup for
// rental.paymentRepository found nothing — but the prior bootstrap path
// logged a WARN and returned nil. As a result, lease activation,
// payment cycle, statement worker, and statement Schedule reconciler
// all silently skipped while heartbeat kept ticking, giving a false
// impression that Wave 5B.2 and 5B.3 were working in production.
//
// This test enforces consistency between the lookup site and the
// registration site via source-code grep. Not as principled as a full
// bootstrap integration test (which would require a real test DB), but
// catches the specific failure mode (a lookup with no matching
// registration) with zero setup.
//
// Companion: the Temporal module now FAILS LOUDLY (returns error)
// rather than logging a WARN when a required dependency is missing.
// See cmd/api/bootstrap/modules/temporal.go's Startup defensive guards.
func TestTemporalModule_ServiceRegistryContract(t *testing.T) {
	temporalSrc := readModuleSource(t, "temporal.go")
	rentalSrc := readModuleSource(t, "rental.go")

	for _, key := range TemporalRequiredServiceRegistryKeys {
		quoted := `"` + key + `"`

		if !strings.Contains(temporalSrc, quoted) {
			t.Errorf("temporal.go should look up ServiceRegistry key %s — keep TemporalRequiredServiceRegistryKeys in sync with the actual Get() calls", quoted)
		}

		// Look for the MustRegister call. Accept any whitespace between
		// the function name and the key string.
		needles := []string{
			"MustRegister(" + quoted + ",",
			"MustRegister(" + quoted + " ,",
			"MustRegister(\n\t\t" + quoted, // multi-line form
		}
		found := false
		for _, n := range needles {
			if strings.Contains(rentalSrc, n) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("rental.go should register ServiceRegistry key %s — Temporal module requires it (see TemporalRequiredServiceRegistryKeys)", quoted)
		}
	}
}

func readModuleSource(t *testing.T, filename string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filename))
	if err != nil {
		t.Fatalf("read %s: %v", filename, err)
	}
	return string(data)
}
