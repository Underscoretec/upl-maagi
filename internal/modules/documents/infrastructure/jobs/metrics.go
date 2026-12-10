package jobs

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	renderJobsQueuedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "pdf_render_jobs_queued_total",
		Help: "Document render jobs queued.",
	})
	renderJobFailuresTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pdf_render_job_failures_total",
		Help: "Documents whose render job failed its last attempt, by kind and error code.",
	}, []string{"kind", "error_code"})
)
