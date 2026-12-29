package receiptreading

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
)

// The tests talk to a local test server only: the real site is never called.

func hostOf(t *testing.T, s *httptest.Server) string {
	t.Helper()
	u, err := url.Parse(s.URL)
	require.NoError(t, err)
	return u.Host
}

func fetchError(t *testing.T, err error) *interfaces.ReceiptFetchError {
	t.Helper()
	var fe *interfaces.ReceiptFetchError
	require.True(t, errors.As(err, &fe), "got %v", err)
	return fe
}

func pdfServer(body string, contentType string, status int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestFetchSuccessSendsOnlyTheLink(t *testing.T) {
	var gotPath, gotCookie, gotAuth, gotBody string
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotCookie, gotAuth = r.Method, r.URL.RequestURI(), r.Header.Get("Cookie"), r.Header.Get("Authorization")
		gotBody = r.Header.Get("Content-Length")
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4 invented"))
	}))
	defer srv.Close()
	f := NewFetcherForTest(nil)
	body, err := f.Fetch(context.Background(), srv.URL+"/services/index/document-qrcode/id1/TOKEN/id2/Q1/id3/ab/direct/1", hostOf(t, srv))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(body), "%PDF-"))
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/services/index/document-qrcode/id1/TOKEN/id2/Q1/id3/ab/direct/1", gotPath)
	assert.Empty(t, gotCookie)
	assert.Empty(t, gotAuth)
	assert.Empty(t, gotBody)
}

func TestFetchAcceptsOctetStream(t *testing.T) {
	srv := pdfServer("%PDF-1.4 invented", "application/octet-stream", 200)
	defer srv.Close()
	_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/x", hostOf(t, srv))
	assert.NoError(t, err)
}

func TestFetchRefusesWhatIsNotAPDF(t *testing.T) {
	cases := map[string]*httptest.Server{
		"html":            pdfServer("%PDF-1.4", "text/html", 200),
		"wrong magic":     pdfServer("<html>not a pdf</html>", "application/pdf", 200),
		"empty":           pdfServer("", "application/pdf", 200),
		"no content-type": pdfServer("%PDF-1.4", "", 200),
	}
	for name, srv := range cases {
		_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/x", hostOf(t, srv))
		fe := fetchError(t, err)
		assert.Equal(t, interfaces.LookupErrNotPDF, fe.Code, name)
		assert.False(t, fe.Retry, name)
		srv.Close()
	}
}

func TestFetchRefusesMoreThanFiveMegabytes(t *testing.T) {
	big := "%PDF-1.4" + strings.Repeat("x", MaxDocumentBytes)
	srv := pdfServer(big, "application/pdf", 200)
	defer srv.Close()
	_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/x", hostOf(t, srv))
	fe := fetchError(t, err)
	assert.Equal(t, interfaces.LookupErrTooLarge, fe.Code)
	assert.False(t, fe.Retry)

	// Without a content length (chunked), the limit still holds.
	chunked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
		w.(http.Flusher).Flush()
		chunk := []byte(strings.Repeat("x", 1<<20))
		for i := 0; i < 7; i++ {
			_, _ = w.Write(chunk)
		}
	}))
	defer chunked.Close()
	_, err = NewFetcherForTest(nil).Fetch(context.Background(), chunked.URL+"/x", hostOf(t, chunked))
	assert.Equal(t, interfaces.LookupErrTooLarge, fetchError(t, err).Code)

	// Exactly at the limit is fine.
	ok := pdfServer("%PDF-1.4"+strings.Repeat("x", MaxDocumentBytes-8), "application/pdf", 200)
	defer ok.Close()
	_, err = NewFetcherForTest(nil).Fetch(context.Background(), ok.URL+"/x", hostOf(t, ok))
	assert.NoError(t, err)
}

func TestFetchStatuses(t *testing.T) {
	for status, want := range map[int]struct {
		code  string
		retry bool
	}{
		500: {interfaces.LookupErrServer, true},
		503: {interfaces.LookupErrServer, true},
		404: {interfaces.LookupErrNotFound, true},
		429: {interfaces.LookupErrRateLimited, true},
		403: {interfaces.LookupErrRefused, false},
		400: {interfaces.LookupErrRefused, false},
	} {
		srv := pdfServer("nope", "text/plain", status)
		_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/x", hostOf(t, srv))
		fe := fetchError(t, err)
		assert.Equal(t, want.code, fe.Code, status)
		assert.Equal(t, want.retry, fe.Retry, status)
		srv.Close()
	}
}

func TestFetchTimeoutAndUnreachableCanBeRetried(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	f := NewFetcherForTest(&http.Client{Timeout: 100 * time.Millisecond})
	_, err := f.Fetch(context.Background(), slow.URL+"/x", hostOf(t, slow))
	fe := fetchError(t, err)
	assert.Equal(t, interfaces.LookupErrUnreachable, fe.Code)
	assert.True(t, fe.Retry)
	assert.NotContains(t, err.Error(), slow.URL, "the link never reaches a log")

	closed := httptest.NewServer(http.NotFoundHandler())
	host := hostOf(t, closed)
	closed.Close()
	_, err = NewFetcherForTest(nil).Fetch(context.Background(), "http://"+host+"/x", host)
	fe = fetchError(t, err)
	assert.Equal(t, interfaces.LookupErrUnreachable, fe.Code)
	assert.True(t, fe.Retry)
}

func TestFetchRefusesARedirectOffTheHost(t *testing.T) {
	var hit atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit.Add(1)
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	defer other.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/stolen", http.StatusFound)
	}))
	defer origin.Close()
	_, err := NewFetcherForTest(nil).Fetch(context.Background(), origin.URL+"/x", hostOf(t, origin))
	fe := fetchError(t, err)
	assert.Equal(t, interfaces.LookupErrRedirectRefused, fe.Code)
	assert.False(t, fe.Retry)
	assert.Zero(t, hit.Load(), "the other host is never called")
}

func TestFetchFollowsARedirectOnTheHost(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, srv.URL+"/final", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	defer srv.Close()
	_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/start", hostOf(t, srv))
	assert.NoError(t, err)

	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer loop.Close()
	_, err = NewFetcherForTest(nil).Fetch(context.Background(), loop.URL+"/a", hostOf(t, loop))
	assert.Equal(t, interfaces.LookupErrRedirectRefused, fetchError(t, err).Code, "a redirect chain is cut")
}

func TestFetchRefusesLinksOffTheHostOrWithoutHTTPS(t *testing.T) {
	var hit atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit.Add(1) }))
	defer srv.Close()

	_, err := NewFetcherForTest(nil).Fetch(context.Background(), srv.URL+"/x", "e-impots.gouv.example")
	assert.Equal(t, interfaces.LookupErrRefused, fetchError(t, err).Code)
	assert.Zero(t, hit.Load())

	// The production fetcher refuses plain http even on the right host.
	_, err = NewFetcher().Fetch(context.Background(), "http://e-impots.gouv.example/x", "e-impots.gouv.example")
	assert.Equal(t, interfaces.LookupErrRefused, fetchError(t, err).Code)
	_, err = NewFetcher().Fetch(context.Background(), "https://user@e-impots.gouv.example/x", "e-impots.gouv.example")
	assert.Equal(t, interfaces.LookupErrRefused, fetchError(t, err).Code)
}

func TestFetchRateLimitSpacesRequests(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	var slept []time.Duration
	f := &Fetcher{minInterval: 2 * time.Second, now: func() time.Time { return now },
		sleep: func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }}
	require.NoError(t, f.wait(context.Background()))
	require.NoError(t, f.wait(context.Background()))
	require.NoError(t, f.wait(context.Background()))
	assert.Equal(t, []time.Duration{2 * time.Second, 4 * time.Second}, slept, "at most one request every two seconds")

	now = now.Add(time.Minute)
	slept = nil
	require.NoError(t, f.wait(context.Background()))
	assert.Empty(t, slept, "no wait after a quiet minute")
}
