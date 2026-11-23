package services

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/modules/files/infrastructure/storage"
	"maagi/internal/shared/domain"
)

// fakeReserver is an in-memory StorageReserver for the storage-quota unit tests.
// It mimics the atomic reserve: ok=false when the reservation would exceed limit.
type fakeReserver struct {
	limit        int64
	used         int64
	reserveCalls int
	releaseCalls int
	reserveErr   error
}

func (f *fakeReserver) Reserve(_ context.Context, _ domain.ID, n int64) (bool, error) {
	f.reserveCalls++
	if f.reserveErr != nil {
		return false, f.reserveErr
	}
	if f.used+n > f.limit {
		return false, nil
	}
	f.used += n
	return true, nil
}

func (f *fakeReserver) Release(_ context.Context, _ domain.ID, n int64) error {
	f.releaseCalls++
	f.used -= n
	if f.used < 0 {
		f.used = 0
	}
	return nil
}

// failingCreateRepo wraps MockFileRepository but fails Create, to exercise the
// reserve-rollback path (a reservation must be released when the metadata persist
// fails after a successful storage write).
type failingCreateRepo struct {
	*MockFileRepository
}

func (r *failingCreateRepo) Create(_ context.Context, _ *fileDomain.File) error {
	return errors.New("boom: create failed")
}

func newQuotaTestService(t *testing.T, repo fileDomain.FileRepository) *FileService {
	t.Helper()
	logger := &mockLogger{}
	tempDir, err := os.MkdirTemp("", "fsquota-")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tempDir) })

	localStorage, err := storage.NewLocalStorage(
		storage.LocalStorageConfig{BasePath: tempDir, BaseURL: "http://localhost/files"}, logger)
	require.NoError(t, err)
	validator := storage.NewFileValidator(
		storage.FileValidatorConfig{MaxFileSize: 10 << 20, VirusScanning: false}, logger)

	return NewFileService(repo, localStorage, storage.NewImageProcessor(logger), validator,
		FileServiceConfig{DefaultBucket: "test-bucket", MaxFileSize: 10 << 20}, logger)
}

func quotaUploadReq(content string) UploadFileRequest {
	return UploadFileRequest{
		FileName:    "quota.txt",
		Content:     strings.NewReader(content),
		ContentType: "text/plain",
		FileSize:    int64(len(content)),
		Category:    fileDomain.FileCategoryOther,
		UploadedBy:  domain.NewID(),
		TenantID:    domain.NewID(),
	}
}

func TestUploadFile_ReserveWithinCap(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())
	r := &fakeReserver{limit: 1000}
	svc.SetStorageReserver(r)

	_, err := svc.UploadFile(context.Background(), quotaUploadReq(strings.Repeat("a", 100)))
	require.NoError(t, err)
	assert.Equal(t, 1, r.reserveCalls)
	assert.Equal(t, 0, r.releaseCalls, "a committed upload must not release")
	assert.Equal(t, int64(100), r.used)
}

func TestUploadFile_OverCapRejected(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())
	r := &fakeReserver{limit: 50}
	svc.SetStorageReserver(r)

	_, err := svc.UploadFile(context.Background(), quotaUploadReq(strings.Repeat("a", 100)))
	assert.ErrorIs(t, err, fileDomain.ErrStorageQuotaExceeded)
	assert.Equal(t, 0, r.releaseCalls, "a rejected reserve makes no change to release")
	assert.Equal(t, int64(0), r.used, "counter must not move when over cap")
}

func TestUploadFile_ReserveRolledBackOnPersistFailure(t *testing.T) {
	svc := newQuotaTestService(t, &failingCreateRepo{NewMockFileRepository()})
	r := &fakeReserver{limit: 1000}
	svc.SetStorageReserver(r)

	_, err := svc.UploadFile(context.Background(), quotaUploadReq(strings.Repeat("a", 100)))
	require.Error(t, err)
	assert.Equal(t, 1, r.reserveCalls)
	assert.Equal(t, 1, r.releaseCalls, "a failed persist must release the reservation")
	assert.Equal(t, int64(0), r.used, "rolled-back reservation returns the counter to zero")
}

func TestDeleteFile_ReleasesStorage(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository())
	r := &fakeReserver{limit: 1000}
	svc.SetStorageReserver(r)

	up, err := svc.UploadFile(context.Background(), quotaUploadReq(strings.Repeat("a", 100)))
	require.NoError(t, err)
	require.Equal(t, int64(100), r.used)

	require.NoError(t, svc.DeleteFile(context.Background(), up.File.ID))
	assert.Equal(t, 1, r.releaseCalls, "delete releases the file's bytes")
	assert.Equal(t, int64(0), r.used)
}

func TestUploadFile_NilReserverIsNoOp(t *testing.T) {
	svc := newQuotaTestService(t, NewMockFileRepository()) // no SetStorageReserver
	_, err := svc.UploadFile(context.Background(), quotaUploadReq(strings.Repeat("a", 100)))
	require.NoError(t, err, "with no reserver wired, uploads behave as before")
}
