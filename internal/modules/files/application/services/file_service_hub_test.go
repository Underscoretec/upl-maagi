package services

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fileDomain "maagi/internal/modules/files/domain"
)

// The Documents Hub flag, the category of a file uploaded without an entity,
// and import files stored encrypted.

func TestUploadFile_RecordsTheHubFlagAndCategory(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())

	req := quotaUploadReq("a cheque scan")
	req.Category = fileDomain.FileCategoryFinancialDocument
	resp, err := svc.UploadFile(context.Background(), req)
	require.NoError(t, err)
	assert.False(t, resp.File.InDocumentsHub, "off unless the producer asks for it")
	assert.Equal(t, fileDomain.FileCategoryFinancialDocument, resp.File.FileCategory,
		"a file without an entity keeps its category")
	assert.Equal(t, fileDomain.StorageProviderLocal, resp.File.StorageProvider, "the storage names itself")

	req = quotaUploadReq("a generated notice")
	req.InDocumentsHub = true
	resp, err = svc.UploadFile(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, resp.File.InDocumentsHub)
}

func TestEncryptedImportFile_IsServedDecryptedByTheAPI(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())
	svc.SetBlobDecryptor(func(_ context.Context, r io.ReadCloser) (io.ReadCloser, error) {
		data, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			return nil, err
		}
		return io.NopCloser(strings.NewReader(strings.TrimPrefix(string(data), "MAAGIENC1"))), nil
	})

	req := quotaUploadReq("MAAGIENC1contract text")
	req.SelfDescribingEncryption = true
	req.InDocumentsHub = true
	resp, err := svc.UploadFile(context.Background(), req)
	require.NoError(t, err)
	require.True(t, resp.File.HasSelfDescribingEncryption())

	url, err := svc.GetFileURL(context.Background(), resp.File.ID, 0)
	require.NoError(t, err)
	assert.Equal(t, "/api/v1/files/"+resp.File.ID.String()+"/inline", url,
		"storage can't serve an encrypted blob: the API streams it decrypted")

	reader, err := svc.DownloadFile(context.Background(), resp.File.ID)
	require.NoError(t, err)
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Equal(t, "contract text", string(content))
}

func TestEncryptedImportFile_WithoutADecryptorIsRefused(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())
	req := quotaUploadReq("MAAGIENC1contract text")
	req.SelfDescribingEncryption = true
	resp, err := svc.UploadFile(context.Background(), req)
	require.NoError(t, err)

	_, err = svc.DownloadFile(context.Background(), resp.File.ID)
	assert.Error(t, err, "never serve ciphertext as the document")
}
