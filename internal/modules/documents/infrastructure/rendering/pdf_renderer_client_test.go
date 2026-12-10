package rendering

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRenderer answers like docker/pdf-renderer: answers[i] is the reply to the i-th request
// (the last one repeats).
type fakeRenderer struct {
	answers  []func(w http.ResponseWriter, r *http.Request)
	calls    atomic.Int32
	lastReq  *http.Request
	lastHTML string
}

func (f *fakeRenderer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := int(f.calls.Add(1)) - 1
	if n >= len(f.answers) {
		n = len(f.answers) - 1
	}
	f.lastReq = r
	if err := r.ParseMultipartForm(1 << 20); err == nil {
		if fh := r.MultipartForm.File["html"]; len(fh) > 0 {
			file, _ := fh[0].Open()
			buf := new(strings.Builder)
			b := make([]byte, 1024)
			for {
				k, err := file.Read(b)
				buf.Write(b[:k])
				if err != nil {
					break
				}
			}
			f.lastHTML = buf.String()
		}
	}
	f.answers[n](w, r)
}

func pdfOK(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	_, _ = w.Write([]byte("%PDF-1.7 test"))
}

func status(code int, errCode string, headers ...string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(`{"error":"` + errCode + `","detail":"x"}`))
	}
}

func newTestClient(t *testing.T, f *fakeRenderer) (*PDFRendererClient, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c, err := NewPDFRendererClient(PDFRendererClientConfig{BaseURL: srv.URL + "/", Token: "secret-token", BreakerThreshold: 3, BreakerCooldown: time.Minute})
	require.NoError(t, err)
	var waits []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	return c, &waits
}

func TestPDFRendererClient_RendersWithToken(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){pdfOK}}
	c, _ := newTestClient(t, f)

	pdf, err := c.RenderHTML(context.Background(), "<p>Avis</p>", HTMLRenderOptions{PageSize: "A4"}, nil)
	require.NoError(t, err)
	assert.Equal(t, "%PDF-1.7 test", string(pdf))
	assert.Equal(t, "/render/html", f.lastReq.URL.Path)
	assert.Equal(t, "Bearer secret-token", f.lastReq.Header.Get("Authorization"))
	assert.Equal(t, "<p>Avis</p>", f.lastHTML)
	assert.Contains(t, f.lastReq.MultipartForm.Value["options"][0], `"page_size":"A4"`)
}

func TestPDFRendererClient_RetriesWhenBusy(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){
		status(503, "renderer_busy", "Retry-After", "2"), status(504, "render_timeout"), pdfOK,
	}}
	c, waits := newTestClient(t, f)

	_, err := c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	require.NoError(t, err)
	assert.Equal(t, int32(3), f.calls.Load())
	assert.Equal(t, []time.Duration{2 * time.Second, time.Second}, *waits, "Retry-After honoured, then backoff doubled")
}

func TestPDFRendererClient_RefusedDocumentIsNotRetried(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){status(422, "too_many_pages")}}
	c, _ := newTestClient(t, f)

	_, err := c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	var rerr *RendererError
	require.True(t, errors.As(err, &rerr))
	assert.Equal(t, "too_many_pages", rerr.Code)
	assert.Equal(t, 422, rerr.Status)
	assert.False(t, rerr.Retryable)
	assert.Equal(t, int32(1), f.calls.Load())
}

func TestPDFRendererClient_WrongTokenIsAConfigurationError(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){status(401, "unauthorized")}}
	c, _ := newTestClient(t, f)

	_, err := c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	var rerr *RendererError
	require.True(t, errors.As(err, &rerr))
	assert.Equal(t, "renderer_unauthorized", rerr.Code)
	assert.Equal(t, int32(1), f.calls.Load())
}

func TestPDFRendererClient_CircuitOpensAfterRepeatedFailures(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){status(500, "render_crashed")}}
	c, _ := newTestClient(t, f)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }

	// Refused documents don't count against the renderer.
	for i := 0; i < 3; i++ {
		_, err := c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
		require.Error(t, err)
	}
	assert.Equal(t, int32(9), f.calls.Load(), "3 renders x 3 attempts")

	_, err := c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	assert.ErrorIs(t, err, ErrRendererUnavailable)
	assert.Equal(t, int32(9), f.calls.Load(), "the open circuit answers without calling")

	now = now.Add(2 * time.Minute)
	f.answers = []func(http.ResponseWriter, *http.Request){pdfOK}
	_, err = c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	assert.NoError(t, err, "closed again after the cooldown")
}

func TestPDFRendererClient_RefusedDocumentsDontOpenTheCircuit(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){status(422, "resource_refused")}}
	c, _ := newTestClient(t, f)
	for i := 0; i < 5; i++ {
		_, _ = c.RenderHTML(context.Background(), "<p/>", HTMLRenderOptions{}, nil)
	}
	assert.Equal(t, int32(5), f.calls.Load())
	assert.True(t, c.allow())
}

func TestPDFRendererClient_Typst(t *testing.T) {
	f := &fakeRenderer{answers: []func(http.ResponseWriter, *http.Request){pdfOK}}
	c, _ := newTestClient(t, f)

	_, err := c.RenderTypst(context.Background(), "#let d = json(bytes(sys.inputs.data))", []byte(`{"a":1}`),
		map[string][]byte{"maagi.typ": []byte("// module")})
	require.NoError(t, err)
	assert.Equal(t, "/render/typst", f.lastReq.URL.Path)
	assert.Equal(t, `{"a":1}`, f.lastReq.MultipartForm.Value["data"][0])
	assert.Len(t, f.lastReq.MultipartForm.File["assets"], 1)

	_, err = c.RenderTypst(context.Background(), "x", []byte("not json"), nil)
	assert.Error(t, err)
}

func TestNewPDFEngine(t *testing.T) {
	e, err := NewPDFEngine(PDFRendererConfig{Engine: PDFRendererChromium}, nil)
	require.NoError(t, err)
	assert.IsType(t, &ChromeDPPDFConverter{}, e)

	_, err = NewPDFEngine(PDFRendererConfig{Engine: PDFRendererWeasyPrint, URL: "http://r:8000"}, nil)
	assert.ErrorContains(t, err, "PDF_RENDERER_TOKEN", "WeasyPrint without a token refuses to start")

	e, err = NewPDFEngine(PDFRendererConfig{Engine: PDFRendererWeasyPrint, URL: "http://r:8000", Token: "t"}, nil)
	require.NoError(t, err)
	assert.IsType(t, &WeasyPrintPDFConverter{}, e)

	_, err = NewPDFEngine(PDFRendererConfig{Engine: "gotenberg"}, nil)
	assert.Error(t, err)
}

func TestPDFRendererConfigFromEnv_DefaultsToChromium(t *testing.T) {
	t.Setenv("PDF_RENDERER", "")
	assert.Equal(t, PDFRendererChromium, PDFRendererConfigFromEnv().Engine)
	t.Setenv("PDF_RENDERER", " WeasyPrint ")
	t.Setenv("PDF_RENDERER_TIMEOUT", "40s")
	cfg := PDFRendererConfigFromEnv()
	assert.Equal(t, PDFRendererWeasyPrint, cfg.Engine)
	assert.Equal(t, 40*time.Second, cfg.Timeout)
}
