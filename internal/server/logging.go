package server

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	written, err := r.ResponseWriter.Write(data)
	r.bytes += written
	return written, err
}

func requestLoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &responseRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}

		requestID := middleware.GetReqID(r.Context())
		durationMS := time.Since(start).Milliseconds()
		log.Printf(
			"event=request method=%s path=%s status=%d bytes=%d duration_ms=%d remote_ip=%s request_id=%s",
			r.Method,
			r.URL.Path,
			recorder.status,
			recorder.bytes,
			durationMS,
			r.RemoteAddr,
			requestID,
		)
	})
}
