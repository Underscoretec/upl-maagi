package population

import (
	"io"
	"log/slog"
	"testing"
)

func testWriter() *ApiCallLogWriter {
	// nil pool is fine: these tests never Start() the flush loop, so no DB is touched.
	return NewApiCallLogWriter(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// The request path must never block on logging — a full buffer drops entries.
func TestApiCallLogWriter_RecordNeverBlocks(t *testing.T) {
	w := testWriter()
	for i := 0; i < 10000; i++ { // far beyond the 4096 buffer, with no drainer running
		w.Record(ApiCallLog{TenantID: "550e8400-e29b-41d4-a716-446655440001", Method: "GET", Path: "/x", StatusCode: 200})
	}
	if got := len(w.ch); got != cap(w.ch) {
		t.Fatalf("buffer should be full (cap %d), got %d", cap(w.ch), got)
	}
	if w.dropped.Load() == 0 {
		t.Fatal("expected dropped > 0 once the buffer is full")
	}
}

// Entries with no tenant can't be attributed and must be skipped.
func TestApiCallLogWriter_SkipsBlankTenant(t *testing.T) {
	w := testWriter()
	w.Record(ApiCallLog{TenantID: "", Method: "GET", Path: "/x", StatusCode: 200})
	if len(w.ch) != 0 {
		t.Fatalf("blank-tenant entry should be skipped, buffered %d", len(w.ch))
	}
}
