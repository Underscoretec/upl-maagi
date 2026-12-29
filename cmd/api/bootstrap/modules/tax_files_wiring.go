package modules

import (
	"context"
	"fmt"
	"io"
	"time"

	"maagi/cmd/api/bootstrap"
	fileServices "maagi/internal/modules/files/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_files_wiring.go — the tax module's access to the files module (property tax redesign P0.4d): the presigned link
// of a verified receipt for the owner portal, and the receipt's bytes to attach to the owner's email. The files
// service is looked up per call: the Files module starts before Tax, but a partial bootstrap (tests) may not have it.

type taxFileAccess struct{ app *bootstrap.Application }

var _ taxServices.OwnerTaxFileLinks = taxFileAccess{}
var _ taxServices.OwnerTaxReceiptFiles = taxFileAccess{}

func (a taxFileAccess) service() (*fileServices.FileService, error) {
	m, ok := a.app.ModuleRegistry.GetModule("Files").(*FilesModule)
	if !ok || m == nil || m.GetFileService() == nil {
		return nil, fmt.Errorf("files module unavailable")
	}
	return m.GetFileService(), nil
}

// FileURL is the presigned link of a stored file, as GET /files/{id}/url gives it.
func (a taxFileAccess) FileURL(ctx context.Context, fileID sharedDomain.ID, expiry time.Duration) (string, error) {
	svc, err := a.service()
	if err != nil {
		return "", err
	}
	return svc.GetFileURL(ctx, fileID, expiry)
}

// ReadFile returns a stored file's name, media type and bytes.
func (a taxFileAccess) ReadFile(ctx context.Context, fileID sharedDomain.ID) (taxServices.OwnerTaxAttachment, error) {
	svc, err := a.service()
	if err != nil {
		return taxServices.OwnerTaxAttachment{}, err
	}
	file, err := svc.GetFile(ctx, fileID)
	if err != nil {
		return taxServices.OwnerTaxAttachment{}, err
	}
	reader, err := svc.DownloadFile(ctx, fileID)
	if err != nil {
		return taxServices.OwnerTaxAttachment{}, err
	}
	defer reader.Close()
	content, err := io.ReadAll(reader)
	if err != nil {
		return taxServices.OwnerTaxAttachment{}, err
	}
	return taxServices.OwnerTaxAttachment{Filename: file.OriginalName, ContentType: file.MimeType, Content: content}, nil
}
