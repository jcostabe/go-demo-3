package main

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"runtime"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"github.com/jcostabe/go-demo-3/db"
	"github.com/jcostabe/go-demo-3/handlers"
	"github.com/jcostabe/go-demo-3/model"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var cfg *model.Config
var ctx = context.TODO()

//go:embed assets/banner.txt
var banner string

func init() {

	logrus.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000",
		FullTimestamp:   true,
	})
}

// debug mode for production environment
/*func init() {
    profile := flag.String("profile", "test", "Environment profile")
	if *profile == "dev" {
		logrus.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000",
			FullTimestamp: true,
		})
	} else {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	}
}*/

func initRestService(h *handlers.Handler) {

	r := mux.NewRouter()

	logrus.Infof("Application up & running!")

	// Route handlers / Endpoints
	r.HandleFunc("/isAlive", h.HealthCheckHandler).Methods("GET")
	r.HandleFunc("/info", h.GetHostInfo).Methods("GET")
	r.HandleFunc("/version", h.GetVersion).Methods("GET")

	r.HandleFunc("/echoWithDelay", h.DelayedResponse).Methods("GET")
	r.HandleFunc("/randomError", h.RandomError).Methods("GET")

	r.Path("/metrics").Handler(promhttp.Handler())

	r.HandleFunc("/api/books", h.GetBooks).Methods("GET")
	r.HandleFunc("/api/books/{isbn}", h.GetBook).Methods("GET")
	r.HandleFunc("/api/books", h.CreateBook).Methods("POST")
	r.HandleFunc("/api/books/{isbn}", h.UpdateBook).Methods("PUT")
	r.HandleFunc("/api/deletebook", h.DeleteBook).Methods("DELETE")
	r.HandleFunc("/api/deletebooks", h.DeleteBooks).Methods("DELETE")

	logrus.Fatal(http.ListenAndServe(":8080", r))

}

func main() {

	ctx = context.Background()
	cfg = model.DefaultConfiguration()

	fmt.Println(banner)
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

	h := handlers.New(cfg, col)
	initRestService(h)

}
