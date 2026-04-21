package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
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

func (h *FileHandler) IngestFile(w http.ResponseWriter, r *http.Request) {
	destDir := extractFilePath(r)
	destDir = strings.TrimSuffix(destDir, "/ingest")

	r.ParseMultipartForm(100 << 20) // 100MB max

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"no file in request"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Write uploaded file to temp location
	tmpDir, err := os.MkdirTemp("", "ingest-*")
	if err != nil {
		http.Error(w, `{"error":"failed to create temp dir"}`, http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tmpDir)

	tmpPath := filepath.Join(tmpDir, header.Filename)
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		http.Error(w, `{"error":"failed to create temp file"}`, http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(tmpFile, file); err != nil {
		tmpFile.Close()
		http.Error(w, `{"error":"failed to write temp file"}`, http.StatusInternalServerError)
		return
	}
	tmpFile.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))

	// Markdown/plaintext pass through as-is; everything else goes through markitdown.
	var output []byte
	if ext == ".md" || ext == ".markdown" || ext == ".txt" {
		output, err = os.ReadFile(tmpPath)
		if err != nil {
			http.Error(w, `{"error":"failed to read uploaded file"}`, http.StatusInternalServerError)
			return
		}
	} else {
		cmd := exec.Command("markitdown", tmpPath)
		output, err = cmd.Output()
		if err != nil {
			http.Error(w, `{"error":"markitdown conversion failed: `+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
	}

	// Derive .md filename from original
	baseName := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	mdName := baseName + ".md"
	mdPath := destDir + "/" + mdName

	etag, err := h.fs.WriteFile(mdPath, output, "")
	if err != nil {
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", etag)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"etag":     etag,
		"path":     mdPath,
		"original": header.Filename,
	})
}

func (h *FileHandler) RenameFile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		NewPath string `json:"new_path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewPath == "" {
		http.Error(w, `{"error":"new_path required"}`, http.StatusBadRequest)
		return
	}

	oldPath := extractFilePath(r)
	err := h.fs.RenameFile(oldPath, body.NewPath)
	if err != nil {
		if err == store.ErrNotFound {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		if err == store.ErrInvalidPath {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"rename failed: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"path": body.NewPath})
}

func (h *FileHandler) DeleteDir(w http.ResponseWriter, r *http.Request) {
	dirPath := extractFilePath(r)
	err := h.fs.DeleteDir(dirPath)
	if err != nil {
		if err == store.ErrNotFound {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"delete failed"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
