package middleware

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jcostabe/go-demo-3/internal/telemetry"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Metrics returns a middleware that records Prometheus metrics for every request.
func Metrics(service string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// +1 while the request runs, -1 when it finishes (also on panic).
			telemetry.ClientConnections.WithLabelValues(service).Inc()
			defer telemetry.ClientConnections.WithLabelValues(service).Dec()

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			// Use the route template so /api/books/{isbn} is one series, not one per ISBN.
			path := r.URL.Path
			if route := mux.CurrentRoute(r); route != nil {
				if tpl, err := route.GetPathTemplate(); err == nil {
					path = tpl
				}
			}

			telemetry.RecordMetrics(service, path, r.Method, rec.status, start)
		})
	}
}
