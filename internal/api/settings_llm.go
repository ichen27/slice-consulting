package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"slice-consulting/internal/auth"
	"slice-consulting/internal/llm"
)

type LLMSettingsHandler struct {
	db        *sql.DB
	jwtSecret string
}

func NewLLMSettingsHandler(db *sql.DB, jwtSecret string) *LLMSettingsHandler {
	return &LLMSettingsHandler{db: db, jwtSecret: jwtSecret}
}

type llmSettingsResponse struct {
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	BaseURL    string `json:"base_url"`
	HasAPIKey  bool   `json:"has_api_key"`
	Configured bool   `json:"configured"`
}

type llmSettingsRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"base_url"`
	APIKey   string `json:"api_key"`
}

func (h *LLMSettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthenticated"}`, http.StatusUnauthorized)
		return
	}
	s, err := llm.LoadSettings(h.db, claims.UserID, h.jwtSecret)
	if err != nil {
		http.Error(w, `{"error":"load settings"}`, http.StatusInternalServerError)
		return
	}
	resp := llmSettingsResponse{}
	if s != nil {
		resp = llmSettingsResponse{
			Provider: s.Provider, Model: s.Model, BaseURL: s.BaseURL,
			HasAPIKey: s.HasAPIKey, Configured: true,
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *LLMSettingsHandler) Put(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthenticated"}`, http.StatusUnauthorized)
		return
	}
	var req llmSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"bad json"}`, http.StatusBadRequest)
		return
	}
	switch req.Provider {
	case "openai", "anthropic", "ollama", "lmstudio":
	default:
		http.Error(w, `{"error":"invalid provider"}`, http.StatusBadRequest)
		return
	}
	if req.Model == "" {
		http.Error(w, `{"error":"model required"}`, http.StatusBadRequest)
		return
	}
	s := &llm.Settings{
		Provider: req.Provider, Model: req.Model, BaseURL: req.BaseURL, APIKey: req.APIKey,
	}
	if err := llm.SaveSettings(h.db, claims.UserID, h.jwtSecret, s); err != nil {
		http.Error(w, `{"error":"save settings"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
