package llm

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"
)

// Settings is the per-user LLM configuration.
type Settings struct {
	Provider  string // "openai" | "anthropic" | "ollama" | "lmstudio"
	Model     string
	BaseURL   string // empty for default
	APIKey    string // plaintext in memory only
	HasAPIKey bool
}

// LoadSettings reads and decrypts the user's settings. Returns (nil, nil) if
// the user has not configured anything yet.
func LoadSettings(db *sql.DB, userID, jwtSecret string) (*Settings, error) {
	var s Settings
	var enc []byte
	var baseURL sql.NullString
	err := db.QueryRow(`
		SELECT provider, model, api_key_encrypted, base_url
		FROM user_llm_settings WHERE user_id = ?
	`, userID).Scan(&s.Provider, &s.Model, &enc, &baseURL)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if baseURL.Valid {
		s.BaseURL = baseURL.String
	}
	if len(enc) > 0 {
		plain, err := Open(enc, jwtSecret)
		if err != nil {
			return nil, fmt.Errorf("decrypt api key: %w", err)
		}
		s.APIKey = string(plain)
		s.HasAPIKey = true
	}
	return &s, nil
}

// SaveSettings upserts settings. If apiKey is empty the existing key is kept;
// pass the sentinel "__clear__" to remove a stored key.
func SaveSettings(db *sql.DB, userID, jwtSecret string, s *Settings) error {
	var enc []byte
	var err error
	existing, _ := LoadSettings(db, userID, jwtSecret)

	switch {
	case s.APIKey == "__clear__":
		enc = nil
	case s.APIKey == "" && existing != nil && existing.HasAPIKey:
		// keep existing encrypted value
		enc, err = reEncrypt(existing.APIKey, jwtSecret)
		if err != nil {
			return err
		}
	case s.APIKey == "":
		enc = nil
	default:
		enc, err = Seal([]byte(s.APIKey), jwtSecret)
		if err != nil {
			return err
		}
	}

	var baseURL any
	if s.BaseURL != "" {
		baseURL = s.BaseURL
	} else {
		baseURL = nil
	}
	now := time.Now().Unix()
	_, err = db.Exec(`
		INSERT INTO user_llm_settings (user_id, provider, model, api_key_encrypted, base_url, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			provider = excluded.provider,
			model = excluded.model,
			api_key_encrypted = excluded.api_key_encrypted,
			base_url = excluded.base_url,
			updated_at = excluded.updated_at
	`, userID, s.Provider, s.Model, enc, baseURL, now)
	return err
}

func reEncrypt(plain, secret string) ([]byte, error) {
	return Seal([]byte(plain), secret)
}

// Resolve returns the concrete Provider for a user's current settings along
// with the model to use. Falls back to OLLAMA_URL env for ollama.
func Resolve(db *sql.DB, userID, jwtSecret string) (Provider, string, error) {
	s, err := LoadSettings(db, userID, jwtSecret)
	if err != nil {
		return nil, "", err
	}
	if s == nil {
		return nil, "", fmt.Errorf("no LLM settings configured for user")
	}
	switch strings.ToLower(s.Provider) {
	case "openai":
		if s.APIKey == "" {
			return nil, "", fmt.Errorf("openai requires api_key")
		}
		return NewOpenAI(s.APIKey, s.BaseURL), s.Model, nil
	case "anthropic":
		if s.APIKey == "" {
			return nil, "", fmt.Errorf("anthropic requires api_key")
		}
		return NewAnthropicWithBase(s.APIKey, s.BaseURL), s.Model, nil
	case "ollama":
		base := s.BaseURL
		if base == "" {
			base = os.Getenv("OLLAMA_URL")
		}
		return NewOllama(base), s.Model, nil
	case "lmstudio":
		return NewLMStudio(s.BaseURL), s.Model, nil
	default:
		return nil, "", fmt.Errorf("unknown provider: %s", s.Provider)
	}
}
