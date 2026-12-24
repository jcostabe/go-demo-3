package main

import (
	"context"
	"fmt"
	"net/http"
	"runtime"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"github.com/jcostabe/go-demo-3/internal/assets"
	"github.com/jcostabe/go-demo-3/internal/configuration"
	"github.com/jcostabe/go-demo-3/internal/db"
	"github.com/jcostabe/go-demo-3/internal/handler"
	"github.com/jcostabe/go-demo-3/internal/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func init() {

	logrus.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000",
		FullTimestamp:   true,
	})
}

// TODO: Added LOG LEVEL for the application

func initRestService(h *handler.Handler, cfg *configuration.Config) {

	r := mux.NewRouter()
	r.Use(middleware.Logging)
	r.Use(middleware.Metrics(cfg.Name))

	logrus.Infof("Application up & running!")

	// Route handlers / Endpoints
	r.HandleFunc("/livez", h.HealthCheckHandler).Methods("GET")
	r.HandleFunc("/readyz", h.CheckDependencies).Methods("GET")
	r.HandleFunc("/info", h.GetHostInfo).Methods("GET")
	r.HandleFunc("/version", h.GetVersion).Methods("GET")

	r.HandleFunc("/echoWithDelay", h.DelayedResponse).Methods("GET")
	r.HandleFunc("/randomError", h.RandomError).Methods("GET")

	r.Path("/metrics").Handler(promhttp.Handler())

	r.HandleFunc("/api/v1/books", h.GetBooks).Methods("GET")
	r.HandleFunc("/api/v1/books/{isbn}", h.GetBook).Methods("GET")

	r.HandleFunc("/api/v1/books", h.CreateBook).Methods("POST")
	r.HandleFunc("/api/v1/books/{isbn}", h.UpdateBook).Methods("PUT")

	r.HandleFunc("/api/v1/deletebook", h.DeleteBook).Methods("DELETE")
	r.HandleFunc("/api/v1/deletebooks", h.DeleteBooks).Methods("DELETE")

	logrus.Fatal(http.ListenAndServe(":8080", r))

}

func main() {

	ctx := context.Background()
	cfg := configuration.DefaultConfiguration()

	fmt.Println(assets.Banner)
	fmt.Printf("Service: %s Version: %s Config profile: %s\n", cfg.ServiceConfig.Name, cfg.ServiceConfig.Version, cfg.Environment)
	fmt.Println(runtime.Version())

	logrus.Infof("Application starting...")

	col, err := db.Connect(ctx, cfg)
	if err != nil {
		logrus.Fatal(err)
	}
	logrus.Infof("Application connected to database %s at port %d", cfg.DatabaseConfig.Host, cfg.DatabaseConfig.Port)
	ids, err := db.Seed(ctx, col)
	if err != nil {
		logrus.Fatal(err)
	}
	logrus.Infof("Inserted multiple documents: %v", ids)

	h := handler.New(cfg, col)
	initRestService(h, cfg)

}
