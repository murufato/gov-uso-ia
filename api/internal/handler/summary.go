package handler

import (
	"net/http"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/service"
)

// Summary trata o GET /developers/{developer_id}/summary?month=YYYY-MM
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	developerID := r.PathValue("developer_id")

	// month: padrão mês atual; se veio, tem que ser YYYY-MM
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().UTC().Format("2006-01")
	} else if _, err := time.Parse("2006-01", month); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "month deve estar no formato YYYY-MM"})
		return
	}

	events, err := h.repo.ListByMonth(r.Context(), developerID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
		return
	}

	// sem dados (404)
	if len(events) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "nenhum evento para esse developer no mês"})
		return
	}

	writeJSON(w, http.StatusOK, service.Summarize(developerID, month, events))
}
