package handler

import "net/http"

// ListDevelopers responde com os developers que têm eventos, usado na lista do front
func (h *Handler) ListDevelopers(w http.ResponseWriter, r *http.Request) {
	devs, err := h.repo.ListDevelopers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro ao listar developers"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": devs})
}
