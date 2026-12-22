package handlers

import (
	"strconv"
	"time"
)

func (h *Handler) recordMetrics(requestPath string, requestMethod string, statusCode int, start time.Time) {

	code := strconv.Itoa(statusCode)
	transactionsTotal.WithLabelValues(code, requestPath).Inc()

	clientConnections.WithLabelValues(h.cfg.ServiceConfig.Name).Dec()

	duration := time.Since(start)
	responseTimeHistogram.WithLabelValues(h.cfg.ServiceConfig.Name, code, requestMethod, requestPath).Observe(duration.Seconds())

}
