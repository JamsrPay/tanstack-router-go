package handler

import "net/http"

func (h *Handler) handleListAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := h.gateway.ListAssets(r.Context())
	if err != nil {
		h.logger.Error("failed to list assets from JamsrPay", "error", err)
		writeError(w, http.StatusBadGateway, "Unable to load crypto currencies")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assets": assets})
}
