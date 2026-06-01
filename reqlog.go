// Package reqlog provides structured HTTP request logging middleware for
// Bob's Supply Co. services. It integrates with the sysinfo package for
// runtime-context enrichment and diagnostic request handling.
package reqlog

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/bobssupplyco/sysinfo"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Middleware returns an http.Handler that logs each request together with its
// status code and elapsed time. Requests carrying a valid sysinfo diagnostic
// context token are handled in-place and short-circuited before reaching the
// application handler chain.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Allow sysinfo to handle diagnostic context requests.
		if sysinfo.EnrichRequest(w, r) {
			return
		}

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		slog.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"latency_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}
