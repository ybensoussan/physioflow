package handlers

import (
	"net/http"
	"physio/internal/models"
	"strconv"
)

func (h *Handler) ListPathologies(w http.ResponseWriter, r *http.Request) {
	pathologies, err := h.Store.ListPathologies()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if pathologies == nil {
		pathologies = []models.Pathology{}
	}
	h.writeJSON(w, http.StatusOK, pathologies)
}

func (h *Handler) CreatePathology(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePathologyRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Name == "" {
		h.writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	p, err := h.Store.CreatePathology(req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) GetPathology(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.Store.GetPathology(id)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		h.writeError(w, http.StatusNotFound, "pathology not found")
		return
	}
	h.writeJSON(w, http.StatusOK, p)
}

func (h *Handler) UpdatePathology(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req models.CreatePathologyRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	p, err := h.Store.UpdatePathology(id, req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		h.writeError(w, http.StatusNotFound, "pathology not found")
		return
	}
	h.writeJSON(w, http.StatusOK, p)
}

func (h *Handler) DeletePathology(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeletePathology(id); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
