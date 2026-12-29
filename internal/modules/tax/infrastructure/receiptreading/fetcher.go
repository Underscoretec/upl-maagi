package receiptreading

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
)

// fetcher.go — the one place the receipt lookup talks to the network: a GET of the official PDF, at the link the
// QR code held and nowhere else. Nothing but the link is sent (no cookie, no body, no identity of the agency).
// The answer must be a PDF of at most 5 MB, and a redirect may not leave the authority's host.

const (
	// FetchTimeout bounds one request.
	FetchTimeout = 20 * time.Second
	// MaxDocumentBytes bounds the official PDF.
	MaxDocumentBytes = 5 << 20
	// MinRequestInterval spaces the requests of the whole process, so a batch of receipts never hammers the site.
	MinRequestInterval = 2 * time.Second
	maxRedirects       = 3
)

// Fetcher fetches official receipts. Build it once per process: the rate limit is shared by its requests.
type Fetcher struct {
	client      *http.Client
	minInterval time.Duration
	allowHTTP   bool // tests only: the server of a test is not https
	now         func() time.Time
	sleep       func(ctx context.Context, d time.Duration) error

	mu   sync.Mutex
	next time.Time
}

// NewFetcher builds the fetcher with the production limits.
func NewFetcher() *Fetcher {
	return &Fetcher{client: &http.Client{Timeout: FetchTimeout}, minInterval: MinRequestInterval, now: time.Now, sleep: sleepCtx}
}

// NewFetcherForTest builds a fetcher for a plain http test server, with no spacing between requests.
func NewFetcherForTest(client *http.Client) *Fetcher {
	if client == nil {
		client = &http.Client{Timeout: FetchTimeout}
	}
	return &Fetcher{client: client, allowHTTP: true, now: time.Now, sleep: sleepCtx}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// wait takes the next slot of the process-wide rate limit.
func (f *Fetcher) wait(ctx context.Context) error {
	if f.minInterval <= 0 {
		return nil
	}
	f.mu.Lock()
	now := f.now()
	slot := f.next
	if slot.Before(now) {
		slot = now
	}
	f.next = slot.Add(f.minInterval)
	f.mu.Unlock()
	if d := slot.Sub(now); d > 0 {
		return f.sleep(ctx, d)
	}
	return nil
}

func fail(code string, retry bool, err error) error {
	return &interfaces.ReceiptFetchError{Code: code, Retry: retry, Err: err}
}

// Fetch gets the official PDF at rawURL, which must be on allowedHost.
func (f *Fetcher) Fetch(ctx context.Context, rawURL, allowedHost string) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || !f.hostAllowed(u, allowedHost) {
		return nil, fail(interfaces.LookupErrRefused, false, errors.New("the link is not on the authority's host"))
	}
	if err := f.wait(ctx); err != nil {
		return nil, fail(interfaces.LookupErrUnreachable, true, err)
	}
	client := *f.client
	if client.Timeout <= 0 || client.Timeout > FetchTimeout {
		client.Timeout = FetchTimeout
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects {
			return errRedirectRefused
		}
		if !f.hostAllowed(req.URL, allowedHost) {
			return errRedirectRefused
		}
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fail(interfaces.LookupErrRefused, false, err)
	}
	req.Header.Set("Accept", "application/pdf")
	req.Header.Set("User-Agent", "MAAGI-receipt-check")
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, errRedirectRefused) {
			return nil, fail(interfaces.LookupErrRedirectRefused, false, errRedirectRefused)
		}
		return nil, fail(interfaces.LookupErrUnreachable, true, redactURLError(err))
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusNotFound:
		return nil, fail(interfaces.LookupErrNotFound, true, nil) // the DGI may not have it yet
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, fail(interfaces.LookupErrRateLimited, true, nil)
	case resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode >= 500:
		return nil, fail(interfaces.LookupErrServer, true, fmt.Errorf("status %d", resp.StatusCode))
	default:
		return nil, fail(interfaces.LookupErrRefused, false, fmt.Errorf("status %d", resp.StatusCode))
	}
	if mt, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err != nil || (mt != "application/pdf" && mt != "application/octet-stream") {
		return nil, fail(interfaces.LookupErrNotPDF, false, nil)
	}
	if resp.ContentLength > MaxDocumentBytes {
		return nil, fail(interfaces.LookupErrTooLarge, false, nil)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxDocumentBytes+1))
	if err != nil {
		return nil, fail(interfaces.LookupErrUnreachable, true, redactURLError(err))
	}
	if len(body) > MaxDocumentBytes {
		return nil, fail(interfaces.LookupErrTooLarge, false, nil)
	}
	if !IsPDFHeader(body) {
		return nil, fail(interfaces.LookupErrNotPDF, false, nil)
	}
	return body, nil
}

var errRedirectRefused = errors.New("redirect off the authority's host refused")

// IsPDFHeader says the data starts with %PDF.
func IsPDFHeader(b []byte) bool { return len(b) >= 5 && string(b[:5]) == "%PDF-" }

func (f *Fetcher) hostAllowed(u *url.URL, allowedHost string) bool {
	if u == nil || u.User != nil || !strings.EqualFold(u.Host, allowedHost) {
		return false
	}
	return u.Scheme == "https" || (f.allowHTTP && u.Scheme == "http")
}

// redactURLError drops the URL from a transport error: the link's token never reaches a log.
func redactURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s: %w", ue.Op, ue.Err)
	}
	return err
}

// Reader reads the files of receipts: it implements interfaces.ReceiptDocuments.
type Reader struct{}

var _ interfaces.ReceiptDocuments = Reader{}

// QRCandidates implements interfaces.ReceiptDocuments.
func (Reader) QRCandidates(data []byte) ([]string, error) { return QRCandidates(data) }

// PDFText implements interfaces.ReceiptDocuments.
func (Reader) PDFText(data []byte) (string, error) { return ExtractPDFText(data) }
