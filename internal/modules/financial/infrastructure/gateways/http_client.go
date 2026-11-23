package gateways

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// http_client.go — a net/http-backed sharedDomain.HTTPClient for gateway adapters
// (Orange/Wave/MTN). The webhook-validation path does not perform HTTP calls, but
// adapters are constructed with an HTTPClient for the outbound ProcessPayment /
// GetPaymentStatus calls used from later phases.

type httpClient struct {
	client *http.Client
}

// NewHTTPClient returns a sharedDomain.HTTPClient with a sane default timeout.
func NewHTTPClient() sharedDomain.HTTPClient {
	return &httpClient{client: &http.Client{Timeout: 30 * time.Second}}
}

// Request performs an HTTP request and returns the response body. A response with
// status >= 400 is returned as an error (with the body for context).
func (h *httpClient) Request(ctx context.Context, method, url string, body []byte, headers map[string]string) ([]byte, error) {
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rdr)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("http %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}
