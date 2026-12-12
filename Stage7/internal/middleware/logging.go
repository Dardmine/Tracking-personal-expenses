package middleware

import (
	"log"
	"net/http"
	"time"
)

// responseWriter-обёртка, чтобы запомнить статус ответа
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func Logging(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next(rec, r)
		log.Printf("%s %s -> %d (%v)",
			r.Method, r.URL.Path, rec.status, time.Since(start))
	}
}