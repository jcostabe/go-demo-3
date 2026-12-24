package telemetry

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ClientConnections = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "active_connections",
		Help: "Number of active client connections",
	}, []string{"service"})

	TransactionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_req_processed_total",
		Help: "Total number of HTTP requests processed",
	}, []string{"code", "method"})

	ResponseTimeHistogram = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_req_duration_seconds",
		Help:    "Duration of all HTTP requests",
		Buckets: []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60},
	}, []string{
		"service",
		"code",
		"method",
		"path",
	})
)

func RecordMetrics(serviceName string, requestPath string, requestMethod string, statusCode int, start time.Time) {

	code := strconv.Itoa(statusCode)
	TransactionsTotal.WithLabelValues(code, requestPath).Inc()

	duration := time.Since(start)
	ResponseTimeHistogram.WithLabelValues(serviceName, code, requestMethod, requestPath).Observe(duration.Seconds())

}
