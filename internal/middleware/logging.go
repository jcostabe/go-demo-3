package middleware

import (
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logrus.Infof("%s %s took %v", r.Method, r.URL.Path, time.Since(start))
		next.ServeHTTP(w, r)
	})
}
