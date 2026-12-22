package handlers

import (
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

func (h *Handler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	logrus.Infof("Alive method")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	io.WriteString(w, `{"alive": true}`)
	logrus.Infof("Elapsed time of /isAlive: %v", time.Since(start))

}

func (h *Handler) GetHostInfo(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	logrus.Infof("Host info")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	host, _ := os.Hostname()
	io.WriteString(w, host)
	logrus.Infof("Elapsed time of /info: %v", time.Since(start))

}

func (h *Handler) GetVersion(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	v := h.cfg.ServiceConfig.Version

	logrus.Infof("Version info")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if v == "" {
		io.WriteString(w, "Version not defined")
	} else {
		io.WriteString(w, v)
	}

	logrus.Infof("Elapsed time of /version: %v", time.Since(start))

}

func (h *Handler) DelayedResponse(w http.ResponseWriter, r *http.Request) {

	start := time.Now()
	code := http.StatusOK
	clientConnections.WithLabelValues(h.cfg.ServiceConfig.Name).Inc()
	defer func() { h.recordMetrics(r.URL.Path, r.Method, code, start) }()

	randDuration := rand.Intn(3)
	sleep := time.Duration(randDuration) * time.Second
	logrus.Infof("Delayed response with a duration of %v", sleep)
	time.Sleep(sleep)

	params := r.URL.Query()
	message := params.Get("message")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	io.WriteString(w, message)
	logrus.Infof("Elapsed time of %s: %v", r.URL.Path, time.Since(start))

}

func (h *Handler) RandomError(w http.ResponseWriter, r *http.Request) {

	start := time.Now()
	code := http.StatusOK
	clientConnections.WithLabelValues(h.cfg.ServiceConfig.Name).Inc()
	defer func() { h.recordMetrics(r.URL.Path, r.Method, code, start) }()

	switch randErr := rand.Intn(3); randErr {
	case 1:
		code = http.StatusNotFound
		w.WriteHeader(code)
		w.Write([]byte("404 - Not found"))
	case 2:
		code = http.StatusInternalServerError
		w.WriteHeader(code)
		w.Write([]byte("500 - Internal server error"))
	default:
		w.WriteHeader(code)
		w.Write([]byte("200 - It works fine!"))

	}

	logrus.Infof("Elapsed time of %s: %v", r.URL.Path, time.Since(start))
}
