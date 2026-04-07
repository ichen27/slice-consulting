package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"slice-consulting/internal/store"
)

type FileHandler struct {
	fs       *store.Filesystem
	sessions *store.SessionTracker
}

func NewFileHandler(fs *store.Filesystem, sessions *store.SessionTracker) *FileHandler {
	return &FileHandler{fs: fs, sessions: sessions}
}

func extractFilePath(r *http.Request) string {
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/files/")
	path = strings.TrimSuffix(path, "/status")
	return path
}

func (h *FileHandler) ReadFile(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)

	content, etag, err := h.fs.ReadFile(filePath)
	if err != nil {
		if err == store.ErrNotFound {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", etag)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Write(content)
}

func (h *FileHandler) CreateFile(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}

	etag, err := h.fs.WriteFile(filePath, body, "")
	if err != nil {
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", etag)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"etag": etag})
}

func (h *FileHandler) UpdateFile(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)

	if h.sessions.HasActiveSession(filePath) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "file is locked by an active editing session",
		})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}

	ifMatch := r.Header.Get("If-Match")
	etag, err := h.fs.WriteFile(filePath, body, ifMatch)
	if err != nil {
		if err == store.ErrETagMismatch {
			http.Error(w, `{"error":"ETag mismatch"}`, http.StatusConflict)
			return
		}
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", etag)
	json.NewEncoder(w).Encode(map[string]string{"etag": etag})
}

func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)

	if h.sessions.HasActiveSession(filePath) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "file is locked by an active editing session",
		})
		return
	}

	err := h.fs.DeleteFile(filePath)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)
	filePath = strings.TrimSuffix(filePath, "/upload")

	r.ParseMultipartForm(50 << 20)

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"no file in request"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, `{"error":"failed to read file"}`, http.StatusBadRequest)
		return
	}

	etag, err := h.fs.WriteFile(filePath, data, "")
	if err != nil {
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", etag)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"etag": etag, "path": filePath})
}

func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	dirPath := extractFilePath(r)

	entries, err := h.fs.ListFiles(dirPath)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

func (h *FileHandler) FileStatus(w http.ResponseWriter, r *http.Request) {
	filePath := extractFilePath(r)

	locked := h.sessions.HasActiveSession(filePath)
	clients := h.sessions.GetClients(filePath)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"locked":  locked,
		"clients": len(clients),
	})
}
