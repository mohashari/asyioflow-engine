package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	jobsSubmitted = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "asyioflow_jobs_submitted_total",
		Help: "Total number of jobs submitted",
	}, []string{"type"})

	jobsCompleted = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "asyioflow_jobs_completed_total",
		Help: "Total number of jobs completed",
	}, []string{"type"})

	jobsFailed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "asyioflow_jobs_failed_total",
		Help: "Total number of jobs failed",
	}, []string{"type"})

	queueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "asyioflow_queue_depth",
		Help: "Current number of jobs in queue per type",
	}, []string{"type"})
)

func Handler() http.Handler {
	return promhttp.Handler()
}

func RecordJobSubmitted(jobType string) {
	jobsSubmitted.WithLabelValues(jobType).Inc()
}

func RecordJobCompleted(jobType string) {
	jobsCompleted.WithLabelValues(jobType).Inc()
}

func RecordJobFailed(jobType string) {
	jobsFailed.WithLabelValues(jobType).Inc()
}

func SetQueueDepth(jobType string, depth float64) {
	queueDepth.WithLabelValues(jobType).Set(depth)
}
