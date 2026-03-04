package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		h.writeError(w, http.StatusBadRequest, "failed to parse form")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "missing image field")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	name := uuid.New().String() + ext
	dst, err := os.Create(filepath.Join(h.UploadsDir, name))
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to save file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to write file")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"url": fmt.Sprintf("/uploads/%s", name)})
}
