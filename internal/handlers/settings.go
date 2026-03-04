package handlers

import (
	"net/http"
	"strings"

	"physio/internal/models"
)

func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.Store.GetSettings()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Mask API keys for security
	masked := models.Settings{
		AIProvider: settings.AIProvider,
		Model:      settings.Model,
	}
	if settings.AnthropicAPIKey != "" {
		masked.AnthropicAPIKey = "••••••"
	}
	if settings.GeminiAPIKey != "" {
		masked.GeminiAPIKey = "••••••"
	}
	h.writeJSON(w, http.StatusOK, masked)
}

func (h *Handler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req models.Settings
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.AIProvider != "anthropic" && req.AIProvider != "gemini" {
		h.writeError(w, http.StatusBadRequest, "invalid provider")
		return
	}

	// If the key is the masked placeholder, preserve the existing key
	existing, err := h.Store.GetSettings()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if strings.Contains(req.AnthropicAPIKey, "•") {
		req.AnthropicAPIKey = existing.AnthropicAPIKey
	}
	if strings.Contains(req.GeminiAPIKey, "•") {
		req.GeminiAPIKey = existing.GeminiAPIKey
	}

	if err := h.Store.UpdateSettings(req); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}
