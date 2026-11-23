package domain

import "errors"

// ErrStorageQuotaExceeded is returned by FileService.UploadFile when reserving the
// file's bytes would push the tenant over its subscription-plan storage cap
// (config.plan_quotas storage_bytes). The presentation layer maps it to HTTP 413.
var ErrStorageQuotaExceeded = errors.New("files: storage quota exceeded")
