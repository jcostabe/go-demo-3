package handler

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/jcostabe/go-demo-3/internal/respond"
	"github.com/sirupsen/logrus"
)

func (h *Handler) DelayedResponse(w http.ResponseWriter, r *http.Request) {

	//start := time.Now()
	code := http.StatusOK
	//serviceName := h.cfg.ServiceConfig.Name

	// TODO; Move to the middleware
	//telemetry.ClientConnections.WithLabelValues(serviceName).Inc()
	//defer func() { telemetry.RecordMetrics(serviceName, r.URL.Path, r.Method, code, start) }()

	randDuration := rand.Intn(3)
	sleep := time.Duration(randDuration) * time.Second
	logrus.Infof("Delayed response with a duration of %v", sleep)
	time.Sleep(sleep)

	params := r.URL.Query()
	message := params.Get("message")

	respond.JSON(w, code, message)

}

func (h *Handler) RandomError(w http.ResponseWriter, r *http.Request) {

	//start := time.Now()
	code := http.StatusOK
	message := ""
	//serviceName := h.cfg.ServiceConfig.Name
	//telemetry.ClientConnections.WithLabelValues(h.cfg.ServiceConfig.Name).Inc()
	//defer func() { telemetry.RecordMetrics(serviceName, r.URL.Path, r.Method, code, start) }()

	switch randErr := rand.Intn(3); randErr {
	case 1:
		code = http.StatusNotFound
		message = "404 - Not found"
	case 2:
		code = http.StatusInternalServerError
		message = "500 - Internal server error"

	default:
		message = "200 - It works fine!"

	}

	respond.JSON(w, code, message)
}
