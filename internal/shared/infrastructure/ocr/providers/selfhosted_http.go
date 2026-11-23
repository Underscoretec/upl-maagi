package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

const (
	defaultSidecarURLDev  = "http://maagi-ocr-dev:8000"
	defaultSidecarURLProd = "http://maagi-ocr:8000"
	envSidecarURL         = "OCR_SIDECAR_URL"
)

// SelfHostedHTTPProvider calls the maagi-ocr Python sidecar over HTTP.
// The sidecar runs PaddleOCR and exposes a minimal FastAPI application.
//
// To swap to a cloud provider, replace this provider in the bootstrap wiring —
// all callers use the OCRProvider interface and are unaware of the concrete type.
type SelfHostedHTTPProvider struct {
	baseURL        string
	timeoutSeconds int
	client         *http.Client
}

// NewSelfHostedHTTPProvider creates the provider, resolving the sidecar URL from
// the OCR_SIDECAR_URL environment variable with sensible defaults per environment.
func NewSelfHostedHTTPProvider(timeoutSeconds int) *SelfHostedHTTPProvider {
	url := os.Getenv(envSidecarURL)
	if url == "" {
		env := os.Getenv("ENVIRONMENT")
		if env == "" {
			env = os.Getenv("APP_ENV")
		}
		if env == "production" {
			url = defaultSidecarURLProd
		} else {
			url = defaultSidecarURLDev
		}
	}
	if timeoutSeconds <= 0 {
		timeoutSeconds = 30
	}
	return &SelfHostedHTTPProvider{
		baseURL:        url,
		timeoutSeconds: timeoutSeconds,
		client: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

// Name returns the stable provider identifier.
func (p *SelfHostedHTTPProvider) Name() string { return "selfhosted_paddleocr" }

// sidecarExtractResponse mirrors the JSON returned by the sidecar's POST /extract endpoint.
type sidecarExtractResponse struct {
	Fields   map[string]interface{} `json:"fields"`
	RawText  string                 `json:"raw_text"`
	Pages    int                    `json:"pages"`
	Language string                 `json:"language"`
}

// Extract posts the file as multipart/form-data to the sidecar's /extract endpoint.
// Query parameters document_type and language tune the extraction profile on the sidecar.
func (p *SelfHostedHTTPProvider) Extract(ctx context.Context, req ExtractRequest) (*ExtractResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	filePart, err := writer.CreateFormFile("file", "document")
	if err != nil {
		return nil, fmt.Errorf("selfhosted: create form file: %w", err)
	}
	if _, err := io.Copy(filePart, bytes.NewReader(req.FileContent)); err != nil {
		return nil, fmt.Errorf("selfhosted: write file content: %w", err)
	}
	if err := writer.WriteField("document_type", req.DocumentType); err != nil {
		return nil, fmt.Errorf("selfhosted: write document_type field: %w", err)
	}
	if err := writer.WriteField("language", req.Language); err != nil {
		return nil, fmt.Errorf("selfhosted: write language field: %w", err)
	}
	writer.Close()

	url := fmt.Sprintf("%s/extract?document_type=%s&language=%s",
		p.baseURL, req.DocumentType, req.Language)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return nil, fmt.Errorf("selfhosted: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	httpReq.Header.Set("X-Tenant-ID", req.TenantID)

	start := time.Now()
	resp, err := p.client.Do(httpReq)
	latency := int(time.Since(start).Milliseconds())
	if err != nil {
		return nil, fmt.Errorf("selfhosted: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("selfhosted: sidecar returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var sidecarResp sidecarExtractResponse
	if err := json.NewDecoder(resp.Body).Decode(&sidecarResp); err != nil {
		return nil, fmt.Errorf("selfhosted: decode response: %w", err)
	}

	return &ExtractResponse{
		Fields:    sidecarResp.Fields,
		RawText:   sidecarResp.RawText,
		Provider:  p.Name(),
		Pages:     sidecarResp.Pages,
		Language:  sidecarResp.Language,
		LatencyMS: latency,
	}, nil
}

// HealthCheck calls GET /health on the sidecar and returns an error if it is unreachable.
func (p *SelfHostedHTTPProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("selfhosted: healthcheck build: %w", err)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("selfhosted: healthcheck failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("selfhosted: unhealthy — HTTP %d", resp.StatusCode)
	}
	return nil
}

// compile-time interface check.
var _ OCRProvider = (*SelfHostedHTTPProvider)(nil)
