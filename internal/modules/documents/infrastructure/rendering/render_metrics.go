package rendering

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Render metrics: how long renders wait for a slot and take, by mode
// (interactive or bulk), and how many fail.
var (
	pdfRenderWaitSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "pdf_render_wait_seconds",
		Help:    "Time a PDF render waited for a free render slot.",
		Buckets: []float64{0.01, 0.1, 0.5, 1, 5, 20, 60, 300, 1800},
	}, []string{"mode"})
	pdfRenderDurationSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "pdf_render_duration_seconds",
		Help:    "Time to render one PDF once a slot was free.",
		Buckets: []float64{0.25, 0.5, 1, 2, 3, 5, 10, 20, 30},
	}, []string{"mode"})
	pdfRenderFailuresTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pdf_render_failures_total",
		Help: "PDF renders that failed, by mode and reason (busy, timeout, error).",
	}, []string{"mode", "reason"})
)

func renderMode(bulk bool) string {
	if bulk {
		return "bulk"
	}
	return "interactive"
}
