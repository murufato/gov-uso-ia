package handler

import (
	"encoding/json"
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
