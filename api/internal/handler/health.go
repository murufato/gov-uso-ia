package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Health responde 200 se o banco está de pé e 503 se não está
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	// sem limite, um banco travado deixaria o healthcheck pendurado até o cliente desistir
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// pergunta para o repository se o banco responde
	if err := h.repo.Ping(ctx); err != nil {
		slog.Error("banco não respondeu", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
