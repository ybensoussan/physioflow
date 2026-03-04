package handlers

import (
	"net/http"
	"physio/internal/models"
	"strconv"
)

func (h *Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	f := models.ExerciseFilter{
		Pathology:  r.URL.Query().Get("pathology"),
		Phase:      r.URL.Query().Get("phase"),
		Difficulty: r.URL.Query().Get("difficulty"),
		Query:      r.URL.Query().Get("q"),
	}
	exercises, err := h.Store.ListExercises(f)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exercises == nil {
		exercises = []models.Exercise{}
	}
	h.writeJSON(w, http.StatusOK, exercises)
}

func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	var req models.CreateExerciseRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Title == "" {
		h.writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	exercise, err := h.Store.CreateExercise(req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, exercise)
}

func (h *Handler) GetExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	exercise, err := h.Store.GetExercise(id)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exercise == nil {
		h.writeError(w, http.StatusNotFound, "exercise not found")
		return
	}
	h.writeJSON(w, http.StatusOK, exercise)
}

func (h *Handler) UpdateExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req models.CreateExerciseRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	exercise, err := h.Store.UpdateExercise(id, req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exercise == nil {
		h.writeError(w, http.StatusNotFound, "exercise not found")
		return
	}
	h.writeJSON(w, http.StatusOK, exercise)
}

func (h *Handler) PatchExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req models.PatchRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := h.Store.PatchExercise(id, req.Field, req.Value); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) DeleteExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeleteExercise(id); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) ReorderExercises(w http.ResponseWriter, r *http.Request) {
	var req models.ReorderRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := h.Store.ReorderExercises(req.IDs); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── Instructions ──────────────────────────────────────────────────────────────

func (h *Handler) AddInstruction(w http.ResponseWriter, r *http.Request) {
	eid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	var inp models.InstructionInput
	if err := h.decodeJSON(r, &inp); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	inst, err := h.Store.AddInstruction(eid, inp)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, inst)
}

func (h *Handler) UpdateInstruction(w http.ResponseWriter, r *http.Request) {
	eid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	iid, err := strconv.ParseInt(r.PathValue("iid"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid instruction id")
		return
	}
	var inp models.InstructionInput
	if err := h.decodeJSON(r, &inp); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	inst, err := h.Store.UpdateInstruction(iid, eid, inp)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, inst)
}

func (h *Handler) DeleteInstruction(w http.ResponseWriter, r *http.Request) {
	eid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	iid, err := strconv.ParseInt(r.PathValue("iid"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid instruction id")
		return
	}
	if err := h.Store.DeleteInstruction(iid, eid); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ── Exercise Pathologies ──────────────────────────────────────────────────────

func (h *Handler) AddExercisePathology(w http.ResponseWriter, r *http.Request) {
	eid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := h.decodeJSON(r, &body); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := h.Store.AddExercisePathology(eid, body.Name); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) RemoveExercisePathology(w http.ResponseWriter, r *http.Request) {
	eid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	name := r.PathValue("name")
	if err := h.Store.RemoveExercisePathology(eid, name); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
