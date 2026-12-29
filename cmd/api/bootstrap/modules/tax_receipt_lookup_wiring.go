package modules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"maagi/cmd/api/bootstrap"
	fileServices "maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	taxInterfaces "maagi/internal/modules/tax/application/interfaces"
	taxServices "maagi/internal/modules/tax/application/services"
	taxCountryPack "maagi/internal/modules/tax/infrastructure/countrypack"
	taxJobs "maagi/internal/modules/tax/infrastructure/jobs"
	taxReading "maagi/internal/modules/tax/infrastructure/receiptreading"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

// tax_receipt_lookup_wiring.go — reading DGI receipts from their QR code (property tax redesign P0.4d, section 8).
// The lookup service, its background job on the process's River host, the agency's and the platform's switches,
// the files of receipts and the live update of the receipt screen.

// receiptLookupAgencyKey is the agency setting "read receipts from the DGI". Unset, it follows the country.
const receiptLookupAgencyKey = "tax.receipts.dgi_lookup"

// receiptLookupSettings decides whether the lookup is on for an agency: the country's pack has the capability,
// the platform has not switched it off for the country (country profile, tax.receipt_lookup.enabled), and the
// agency has not switched it off (tax.receipts.dgi_lookup, on unless the agency says otherwise).
type receiptLookupSettings struct {
	country  taxServices.TenantCountryResolver
	platform interface {
		ReceiptLookupEnabled(ctx context.Context, countryCode string) (bool, error)
	}
	// snap is resolved per call: the Tenant module registers its repository in its own startup.
	snap func() configSnapshotReader
}

func (s receiptLookupSettings) Enabled(ctx context.Context, tenantID sharedDomain.ID) bool {
	country := s.country(ctx, tenantID)
	if _, ok := taxCountryPack.ReceiptLookupFor(country); !ok {
		return false
	}
	if on, err := s.platform.ReceiptLookupEnabled(ctx, country); err != nil || !on {
		return false
	}
	if s.snap != nil {
		if reader := s.snap(); reader != nil {
			snap, err := reader.GetConfigLayerSnapshot(ctx, tenantID)
			if err != nil {
				return false
			}
			if v, ok := snap.Override(receiptLookupAgencyKey); ok {
				if b, ok := v.(bool); ok {
					return b
				}
			}
		}
	}
	if d, ok := customizations.Def(receiptLookupAgencyKey); ok {
		if b, ok := d.Default.(bool); ok {
			return b
		}
	}
	return true
}

// receiptFiles reads and stores the files of receipts through the files module, resolved per call.
type receiptFiles struct{ app *bootstrap.Application }

func (f receiptFiles) service() (*fileServices.FileService, error) {
	svc, ok := bootstrap.GetTyped[*fileServices.FileService](f.app.ServiceRegistry, "files.fileService")
	if !ok || svc == nil {
		return nil, fmt.Errorf("receipt files: the files service is unavailable")
	}
	return svc, nil
}

func (f receiptFiles) Read(ctx context.Context, tenantID, fileID sharedDomain.ID) ([]byte, error) {
	svc, err := f.service()
	if err != nil {
		return nil, err
	}
	file, err := svc.GetFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if file.TenantID != tenantID {
		return nil, fmt.Errorf("receipt files: file not found")
	}
	rc, err := svc.DownloadFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, taxServices.MaxReceiptFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > taxServices.MaxReceiptFileBytes {
		return nil, fmt.Errorf("receipt files: file too large to read")
	}
	return data, nil
}

func (f receiptFiles) StorePDF(ctx context.Context, tenantID, userID, receiptID sharedDomain.ID, name string, pdf []byte) (sharedDomain.ID, error) {
	svc, err := f.service()
	if err != nil {
		return sharedDomain.ID{}, err
	}
	resp, err := svc.UploadFile(ctx, fileServices.UploadFileRequest{
		FileName: name, Content: bytes.NewReader(pdf), ContentType: "application/pdf", FileSize: int64(len(pdf)),
		Category: fileDomain.FileCategoryFinancialDocument, EntityType: "tax_receipt", EntityID: &receiptID,
		UploadedBy: userID, TenantID: tenantID,
	})
	if err != nil {
		return sharedDomain.ID{}, err
	}
	return resp.File.ID, nil
}

// receiptNotifier tells the agency's open screens a receipt settled, on the financial stream the staff screens
// already listen to (subject financial.<tenant>.tax_receipt.changed). It carries no data to act on: screens refetch.
type receiptNotifier struct{ app *bootstrap.Application }

func (n receiptNotifier) ReceiptChanged(_ context.Context, tenantID, receiptID sharedDomain.ID, status string, dossierIDs []sharedDomain.ID) {
	if n.app.EventSystem == nil {
		return
	}
	conn, err := n.app.EventSystem.GetNATSConnection()
	if err != nil || conn == nil {
		return
	}
	ids := make([]string, 0, len(dossierIDs))
	for _, id := range dossierIDs {
		ids = append(ids, id.String())
	}
	payload, err := json.Marshal(map[string]interface{}{
		"type": "tax_receipt.changed", "aggregate_id": receiptID.String(),
		"data":        map[string]interface{}{"receipt_id": receiptID.String(), "status": status, "dossier_ids": ids},
		"occurred_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return
	}
	_ = conn.Publish(fmt.Sprintf("financial.%s.tax_receipt.changed", tenantID), payload)
}

// buildReceiptLookupService wires the lookup service and registers its job on the River host. The same service
// serves the receipt routes (QR reading of an uploaded file, queueing of the lookup).
func (m *TaxModule) buildReceiptLookupService(app *bootstrap.Application, fieldEncryptor *encryption.FieldEncryptor) (*taxServices.ReceiptLookupService, error) {
	pool := app.PilotPgxPool
	var events taxServices.EventSaver
	if app.OutboxStore != nil {
		events = app.OutboxStore
	}
	host := riverJobHost(app)
	settings := receiptLookupSettings{
		country:  tenantCountryResolver(app),
		platform: taxRepositories.NewCountryTaxConfigL1Reader(pool),
		snap:     func() configSnapshotReader { return tenantConfigSnapshots(app) },
	}
	svc := taxServices.NewReceiptLookupService(
		taxRepositories.NewSqlcTaxReceiptRepository(pool),
		taxRepositories.NewSqlcPropertyTaxAccountRepository(pool, fieldEncryptor),
		database.NewPgxTxManager(pool),
		events,
		taxCountryPack.ReceiptLookupFor,
		tenantCountryResolver(app),
		taxReading.NewFetcher(),
		taxReading.Reader{},
		receiptFiles{app: app},
		settings,
		taxJobs.NewRiverReceiptQueue(host.Client),
	).WithNotifier(receiptNotifier{app: app}).WithLogger(riverJobsLogger())

	if err := host.Add("tax-receipts", taxJobs.ReceiptLookupJobConfig(host.Workers(), svc, riverJobsLogger())); err != nil {
		return nil, err
	}
	app.Logger.Info("DGI receipt lookup registered (River queue tax_receipts, 3 attempts over about an hour)")
	return svc, nil
}

var _ taxInterfaces.ReceiptLookupSettings = receiptLookupSettings{}
