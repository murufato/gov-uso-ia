package handler

import (
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder embrulha o ResponseWriter para guardar o status que o handler escreveu
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader anota o status e repassa para o ResponseWriter original
func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Logging loga método, rota, status e duração de cada requisição em JSON
func Logging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// status começa em 200: se o handler nunca chamar WriteHeader, o Go responde 200
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
