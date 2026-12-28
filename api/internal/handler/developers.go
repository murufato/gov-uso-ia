package handler

import "net/http"

// ListDevelopers responde com os developers que têm eventos, usado na lista do front
func (h *Handler) ListDevelopers(w http.ResponseWriter, r *http.Request) {
	devs, err := h.repo.ListDevelopers(r.Context())
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": devs})
}
