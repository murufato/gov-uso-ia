package handler

import (
	"log/slog"
	"net/http"
)

// Health responde 200 se o banco está de pé e 503 se não está
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {

	// pergunta para o repository se o banco responde
	if err := h.repo.Ping(r.Context()); err != nil {
		slog.Error("banco não respondeu", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
