package rendering

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// pdf_renderer_client.go — the HTTP client of the maagi-pdf-renderer container
// (docker/pdf-renderer): WeasyPrint for HTML templates, Typst for platform
// templates. The renderer is stateless and reachable only on an internal
// network; every request carries its bearer token.
//
// Failures are classified so callers (and the render jobs) know what to do:
//   - the document's fault (400, 413, 422: a refused resource, too many pages,
//     a Typst error): never retried, the code is kept (RendererError.Code);
//   - the renderer's state (503 busy, 504 timeout, 500 crash, network errors):
//     retried here with a short backoff, then reported as retryable.
// A circuit breaker stops calling a renderer that keeps failing, so a down
// renderer costs one fast error per render instead of a timeout each.

// RendererError is a failed render.
type RendererError struct {
	Status    int    // HTTP status; 0 for a network error or an open circuit
	Code      string // the renderer's code: render_timeout, too_many_pages, resource_refused, typst_error, …
	Detail    string
	Retryable bool
	// RetryAfter is the wait the renderer asked for (503 busy), if any.
	RetryAfter time.Duration
}

func (e *RendererError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("pdf renderer: %s (%d): %s", e.Code, e.Status, e.Detail)
	}
	return fmt.Sprintf("pdf renderer: %s (%d)", e.Code, e.Status)
}

// ErrRendererUnavailable is returned without calling the renderer while the
// circuit is open.
var ErrRendererUnavailable = &RendererError{Code: "renderer_unavailable", Detail: "too many recent failures", Retryable: true}

// PDFRendererClientConfig configures a PDFRendererClient.
type PDFRendererClientConfig struct {
	BaseURL string        // e.g. http://maagi-pdf-renderer:8000
	Token   string        // bearer token (PDF_RENDERER_TOKEN)
	Timeout time.Duration // per attempt; the renderer stops a render at 30 s
	// Attempts per render, including the first (default 3).
	Attempts int
	// Backoff before the second attempt, doubled after (default 500 ms). A
	// Retry-After from the renderer is honoured up to MaxBackoff.
	Backoff    time.Duration
	MaxBackoff time.Duration
	// The circuit opens after BreakerThreshold consecutive failed renders
	// (default 5) and stays open for BreakerCooldown (default 30 s).
	BreakerThreshold int
	BreakerCooldown  time.Duration
	HTTPClient       *http.Client
}

// PDFRendererClient calls the renderer.
type PDFRendererClient struct {
	cfg  PDFRendererClientConfig
	http *http.Client

	mu        sync.Mutex
	failures  int
	openUntil time.Time
	now       func() time.Time
	sleep     func(context.Context, time.Duration) error
}

// NewPDFRendererClient creates a client; BaseURL and Token are required.
func NewPDFRendererClient(cfg PDFRendererClientConfig) (*PDFRendererClient, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, errors.New("pdf renderer: PDF_RENDERER_URL is not set")
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("pdf renderer: PDF_RENDERER_TOKEN is not set")
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.Timeout <= 0 {
		cfg.Timeout = 35 * time.Second
	}
	if cfg.Attempts <= 0 {
		cfg.Attempts = 3
	}
	if cfg.Backoff <= 0 {
		cfg.Backoff = 500 * time.Millisecond
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 5 * time.Second
	}
	if cfg.BreakerThreshold <= 0 {
		cfg.BreakerThreshold = 5
	}
	if cfg.BreakerCooldown <= 0 {
		cfg.BreakerCooldown = 30 * time.Second
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{}
	}
	return &PDFRendererClient{cfg: cfg, http: hc, now: time.Now, sleep: sleepCtx}, nil
}

// HTMLRenderOptions are the page options of an HTML render. A template's own
// @page rule wins over them.
type HTMLRenderOptions struct {
	PageSize     string `json:"page_size,omitempty"`
	Orientation  string `json:"orientation,omitempty"`
	MarginTop    string `json:"margin_top,omitempty"`
	MarginRight  string `json:"margin_right,omitempty"`
	MarginBottom string `json:"margin_bottom,omitempty"`
	MarginLeft   string `json:"margin_left,omitempty"`
}

// RenderHTML renders HTML with WeasyPrint. Images must be data: URIs or
// assets attached here (referenced as asset:///<name>); any other URL is
// refused by the renderer.
func (c *PDFRendererClient) RenderHTML(ctx context.Context, html string, opts HTMLRenderOptions, assets map[string][]byte) ([]byte, error) {
	optsJSON, err := json.Marshal(opts)
	if err != nil {
		return nil, err
	}
	return c.render(ctx, "/render/html", "html", []byte(html), "options", optsJSON, assets)
}

// RenderTypst compiles a Typst template with its data (JSON, read by the
// template as sys.inputs.data) and assets (images, modules).
func (c *PDFRendererClient) RenderTypst(ctx context.Context, template string, data []byte, assets map[string][]byte) ([]byte, error) {
	if !json.Valid(data) {
		return nil, &RendererError{Code: "bad_data", Detail: "data is not JSON"}
	}
	return c.render(ctx, "/render/typst", "template", []byte(template), "data", data, assets)
}

// Health reports whether the renderer answers its health check.
func (c *PDFRendererClient) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pdf renderer health: %d", resp.StatusCode)
	}
	return nil
}

func (c *PDFRendererClient) render(ctx context.Context, path, mainField string, main []byte, jsonField string, jsonBody []byte, assets map[string][]byte) ([]byte, error) {
	if !c.allow() {
		return nil, ErrRendererUnavailable
	}
	body, contentType, err := multipartBody(mainField, main, jsonField, jsonBody, assets)
	if err != nil {
		return nil, err
	}
	backoff := c.cfg.Backoff
	var lastErr *RendererError
	for attempt := 1; attempt <= c.cfg.Attempts; attempt++ {
		pdf, rerr := c.once(ctx, path, body, contentType)
		if rerr == nil {
			c.record(true)
			return pdf, nil
		}
		lastErr = rerr
		if !rerr.Retryable || ctx.Err() != nil || attempt == c.cfg.Attempts {
			break
		}
		wait := backoff
		if rerr.RetryAfter > wait {
			wait = rerr.RetryAfter
		}
		if wait > c.cfg.MaxBackoff {
			wait = c.cfg.MaxBackoff
		}
		if err := c.sleep(ctx, wait); err != nil {
			break
		}
		backoff *= 2
	}
	// Only the renderer's failures count against it: a refused document says
	// nothing about the renderer's health.
	c.record(!lastErr.Retryable)
	return nil, lastErr
}

// once sends one request.
func (c *PDFRendererClient) once(ctx context.Context, path string, body []byte, contentType string) ([]byte, *RendererError) {
	actx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(actx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, &RendererError{Code: "bad_request", Detail: err.Error()}
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	resp, err := c.http.Do(req)
	if err != nil {
		code := "renderer_unreachable"
		if errors.Is(err, context.DeadlineExceeded) {
			code = "render_timeout"
		}
		return nil, &RendererError{Code: code, Detail: err.Error(), Retryable: ctx.Err() == nil}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, &RendererError{Status: resp.StatusCode, Code: "renderer_unreachable", Detail: err.Error(), Retryable: true}
	}
	if resp.StatusCode == http.StatusOK {
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return nil, &RendererError{Status: resp.StatusCode, Code: "invalid_pdf", Retryable: true}
		}
		return data, nil
	}
	var payload struct {
		Error  string `json:"error"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(data, &payload)
	if payload.Error == "" {
		payload.Error = "renderer_error"
	}
	rerr := &RendererError{Status: resp.StatusCode, Code: payload.Error, Detail: payload.Detail}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		rerr.Code = "renderer_unauthorized" // a token mismatch: configuration, not retryable
	case payload.Error == "renderer_not_configured":
		// The renderer has no token: configuration, not retryable.
	case resp.StatusCode >= 500:
		rerr.Retryable = true
		if secs, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && secs > 0 {
			rerr.RetryAfter = time.Duration(secs) * time.Second
		}
	}
	return nil, rerr
}

// allow reports whether the circuit lets a render through.
func (c *PDFRendererClient) allow() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.now().Before(c.openUntil)
}

// record counts a render's outcome; ok resets the failure count.
func (c *PDFRendererClient) record(ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ok {
		c.failures = 0
		return
	}
	c.failures++
	if c.failures >= c.cfg.BreakerThreshold {
		c.openUntil = c.now().Add(c.cfg.BreakerCooldown)
		c.failures = 0
	}
}

func multipartBody(mainField string, main []byte, jsonField string, jsonBody []byte, assets map[string][]byte) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(mainField, mainField)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(main); err != nil {
		return nil, "", err
	}
	if err := w.WriteField(jsonField, string(jsonBody)); err != nil {
		return nil, "", err
	}
	for name, blob := range assets {
		p, err := w.CreateFormFile("assets", name)
		if err != nil {
			return nil, "", err
		}
		if _, err := p.Write(blob); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
