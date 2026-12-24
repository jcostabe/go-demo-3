package handler

import (
	"net/http"
	"os"

	"github.com/jcostabe/go-demo-3/internal/respond"
)

func (h *Handler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, "{alive: true}")
	//io.WriteString(w, `{"alive": true}`)

}

func (h *Handler) CheckDependencies(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, `{"dependencies": isAlive}`)
}

func (h *Handler) GetHostInfo(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	respond.JSON(w, http.StatusOK, host)
}

func (h *Handler) GetVersion(w http.ResponseWriter, r *http.Request) {
	v := h.cfg.ServiceConfig.Version

	if v == "" {
		respond.JSON(w, http.StatusOK, "Version not defined")
	} else {
		respond.JSON(w, http.StatusOK, v)
	}

}
