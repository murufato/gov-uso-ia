package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/murufato/gov-uso-ia/api/internal/repository"
)

type Handler struct {
	repo repository.Repository
}

// New cria um Handler com o repository recebido, seja memória ou DynamoDB
func New(repo repository.Repository) *Handler {
	return &Handler{repo: repo}
}

// writeJSON responde com o status e o valor convertido em JSON
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json") // avisa que a resp é json
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeInternalError loga a causa do erro e responde 500 sem expor o detalhe ao cliente
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("erro interno", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
}
