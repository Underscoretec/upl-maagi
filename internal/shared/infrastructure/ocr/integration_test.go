//go:build integration

// Package ocr integration tests require a running maagi-ocr sidecar.
// Set OCR_SIDECAR_URL to run these tests:
//
//	OCR_SIDECAR_URL=http://localhost:9100 go test ./internal/shared/infrastructure/ocr/... -tags=integration -v
//
// These tests are intentionally excluded from `make test` (unit-only target)
// and are run via `make ocr-test` after `make ocr-up`.
//
// Playwright sidecar-dependent E2E tests are deferred — see PROGRESS_TRACKER.md.
package ocr_test

import (
	"context"
	"net"
	neturl "net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/infrastructure/ocr/providers"
)

func TestSidecarHealthCheck_Integration(t *testing.T) {
	sidecarURLOrSkip(t)

	provider := providers.NewSelfHostedHTTPProvider(10)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := provider.HealthCheck(ctx)
	require.NoError(t, err, "sidecar health check failed")
}

func TestSidecarExtract_SmallReceipt_Integration(t *testing.T) {
	url := sidecarURLOrSkip(t)
	_ = url // the provider reads it from env

	// Use a minimal 1×1 white PNG as a smoke-test document.
	// The sidecar should return successfully even if it extracts nothing.
	whitePNG := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, // PNG signature
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x00, 0x02, 0x00, 0x01, 0xe2, 0x21, 0xbc,
		0x33, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}

	provider := providers.NewSelfHostedHTTPProvider(15)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	resp, err := provider.Extract(ctx, providers.ExtractRequest{
		TenantID:     "00000000-0000-0000-0000-000000000001",
		FileContent:  whitePNG,
		DocumentType: "receipt",
		Language:     "fr",
	})
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "selfhosted_paddleocr", resp.Provider)
}

// sidecarURLOrSkip returns OCR_SIDECAR_URL, skipping the test when it is unset
// or nothing answers there (a dev shell often exports the URL without the
// sidecar running).
func sidecarURLOrSkip(t *testing.T) string {
	t.Helper()
	raw := os.Getenv("OCR_SIDECAR_URL")
	if raw == "" {
		t.Skip("OCR_SIDECAR_URL not set — skipping sidecar integration test")
	}
	u, err := neturl.Parse(raw)
	if err != nil || u.Host == "" {
		t.Skipf("OCR_SIDECAR_URL %q is not a URL — skipping sidecar integration test", raw)
	}
	conn, err := net.DialTimeout("tcp", u.Host, 2*time.Second)
	if err != nil {
		t.Skipf("OCR sidecar not reachable at %s (%v) — skipping; start it with make ocr-up", u.Host, err)
	}
	_ = conn.Close()
	return raw
}
