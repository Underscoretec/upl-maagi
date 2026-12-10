//go:build integration

// Renders through a running maagi-pdf-renderer. Skipped unless PDF_RENDERER_URL
// and PDF_RENDERER_TOKEN are set, e.g. with the dev compose service:
//
//	podman compose -f docker-compose.dev.yml up -d pdf-renderer
//	PDF_RENDERER_URL=http://localhost:8090 PDF_RENDERER_TOKEN=dev-renderer-token \
//	  go test -tags=integration ./internal/modules/documents/infrastructure/rendering/ -run Integration -v
package rendering

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func rendererOrSkip(t *testing.T) PDFRendererConfig {
	t.Helper()
	cfg := PDFRendererConfig{Engine: PDFRendererWeasyPrint, URL: os.Getenv("PDF_RENDERER_URL"), Token: os.Getenv("PDF_RENDERER_TOKEN")}
	if cfg.URL == "" || cfg.Token == "" {
		t.Skip("PDF_RENDERER_URL / PDF_RENDERER_TOKEN not set")
	}
	return cfg
}

func TestIntegration_WeasyPrintRendersATemplate(t *testing.T) {
	cfg := rendererOrSkip(t)
	engine, err := NewPDFEngine(cfg, nil)
	require.NoError(t, err)
	svc := NewRenderingServiceWithEngine(engine, nil)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pdf, err := svc.RenderTemplateToPDF(ctx,
		`<html><head><style>@page { size: A5; }</style></head><body><h1>{{data.title}}</h1><p>{{agency.legal.line}}</p></body></html>`,
		RenderContext{
			Data:     map[string]interface{}{"title": "Avis d'échéance"},
			Branding: domain.NewBrandSettings(sharedDomain.NewID()),
			Language: "fr",
			Agency:   map[string]interface{}{"legal": map[string]interface{}{"line": "SARL · RCCM CI-ABJ-2005-B-3439"}},
		},
		DefaultPDFOptions())
	require.NoError(t, err)
	assert.True(t, bytes.HasPrefix(pdf, []byte("%PDF-")))
}

func TestIntegration_RendererRefusesOutsideResources(t *testing.T) {
	cfg := rendererOrSkip(t)
	client, err := NewPDFRendererClient(PDFRendererClientConfig{BaseURL: cfg.URL, Token: cfg.Token})
	require.NoError(t, err)

	_, err = client.RenderHTML(context.Background(), `<img src="https://example.com/x.png">`, HTMLRenderOptions{}, nil)
	var rerr *RendererError
	require.True(t, errors.As(err, &rerr), "%v", err)
	assert.Equal(t, "resource_refused", rerr.Code)
	assert.False(t, rerr.Retryable)

	bad, err := NewPDFRendererClient(PDFRendererClientConfig{BaseURL: cfg.URL, Token: "wrong"})
	require.NoError(t, err)
	_, err = bad.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	require.True(t, errors.As(err, &rerr))
	assert.Equal(t, "renderer_unauthorized", rerr.Code)
}
