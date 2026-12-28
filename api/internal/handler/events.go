package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/model"
	"github.com/murufato/gov-uso-ia/api/internal/repository"
	"github.com/murufato/gov-uso-ia/api/internal/service"
)

// CreateEvent trata o POST /events: valida e grava o evento
func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {

	// 1. lê o json do corpo
	var in model.EventInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	// 2. valida
	e, errs := service.Validate(in, time.Now())
	if len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}

	// 3. grava
	if err := h.repo.Save(r.Context(), e); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "evento já existe"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
		return
	}

	// 4. sucesso
	writeJSON(w, http.StatusCreated, e)
}

// ListEvents trata o GET /developers/{developer_id}/events?limit=N
func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	developerID := r.PathValue("developer_id")

	// limit padrão 20
	limit := 20
	if s := r.URL.Query().Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 { // limitado entre 1 e 100
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit deve ser um número entre 1 e 100"})
			return
		}
		limit = n
	}

	events, err := h.repo.ListByDeveloper(r.Context(), developerID, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
		return
	}

	// caso o events seja nil ele devolve {"items": []} e não {"items": null}
	if events == nil {
		events = []model.Event{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": events})
}
