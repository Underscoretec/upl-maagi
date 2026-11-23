package modules

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/cmd/api/bootstrap"
	documentsServices "maagi/internal/modules/documents/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// proformaSnapshotAdapter implements rentalServices.ProformaSnapshotComposer over the first-invoice
// previewer in lease mode — the proforma is composed by the first-invoice engine. The previewer is
// looked up on first use (registered by the Financial module's first-invoice wiring).
type proformaSnapshotAdapter struct {
	registry  *bootstrap.ServiceRegistry
	previewer financialServices.FirstInvoicePreviewer // tests
}

var _ rentalServices.ProformaSnapshotComposer = (*proformaSnapshotAdapter)(nil)

// proformaSnapshot is the stored composition of an issued / agreed proforma version.
type proformaSnapshot struct {
	Currency         string                          `json:"currency"`
	LeaseType        string                          `json:"lease_type"`
	MonthlyRentMinor int64                           `json:"monthly_rent_minor"`
	Lines            []financialServices.PreviewLine `json:"lines"`
	TotalMinor       int64                           `json:"total_minor"`
}

func (a *proformaSnapshotAdapter) ComposeLeaseProforma(ctx context.Context, tenantID, leaseID sharedDomain.ID) (json.RawMessage, int64, string, error) {
	p := a.previewer
	if p == nil && a.registry != nil {
		p, _ = bootstrap.GetTyped[financialServices.FirstInvoicePreviewer](a.registry, financialServices.FirstInvoicePreviewerName)
	}
	if p == nil {
		return nil, 0, "", fmt.Errorf("first-invoice previewer not registered")
	}
	preview, err := p.PreviewFirstInvoice(ctx, tenantID, leaseID, 0, "", "", "")
	if err != nil {
		return nil, 0, "", fmt.Errorf("compose proforma: %w", err)
	}
	lines := preview.Lines
	if lines == nil {
		lines = []financialServices.PreviewLine{}
	}
	raw, err := json.Marshal(proformaSnapshot{
		Currency: preview.Currency, LeaseType: preview.LeaseType, MonthlyRentMinor: preview.MonthlyRentMinor,
		Lines: lines, TotalMinor: preview.TotalMinor,
	})
	if err != nil {
		return nil, 0, "", err
	}
	return raw, preview.TotalMinor, preview.Currency, nil
}

// proformaAgreedDocsAdapter implements rentalServices.ProformaAgreedDocumentGenerator over the
// documents stage-output service: the tenant's configured proposal_invoice output on agreement.
type proformaAgreedDocsAdapter struct {
	outputs *documentsServices.WorkflowDocumentOutputService
}

var _ rentalServices.ProformaAgreedDocumentGenerator = (*proformaAgreedDocsAdapter)(nil)

func (a *proformaAgreedDocsAdapter) GenerateAgreedProforma(ctx context.Context, tenantID, prospectID, generatedBy sharedDomain.ID) error {
	return a.outputs.ProcessProformaAgreed(ctx, tenantID, "prospect:"+prospectID.String(), generatedBy)
}

// proformaValidityKey is the proforma validity knob.
const proformaValidityKey = "leasing.proforma_validity_days"

// proformaValidityAdapter implements rentalServices.ProformaValidityResolver: the tenant's override of
// leasing.proforma_validity_days, else the registry default.
type proformaValidityAdapter struct{ snap configSnapshotReader }

var _ rentalServices.ProformaValidityResolver = proformaValidityAdapter{}

func (a proformaValidityAdapter) ProformaValidityDays(ctx context.Context, tenantID sharedDomain.ID) int {
	if a.snap != nil {
		if snap, err := a.snap.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
			if v, ok := snap.Override(proformaValidityKey); ok {
				if n := intOf(v); n > 0 {
					return n
				}
			}
		}
	}
	if d, ok := customizations.Def(proformaValidityKey); ok {
		if n := intOf(d.Default); n > 0 {
			return n
		}
	}
	return 0 // the service falls back to the domain default
}

// intOf reads a knob value decoded from JSON (float64) or set in Go (int).
func intOf(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return 0
}
