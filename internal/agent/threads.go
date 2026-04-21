package agent

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"slice-consulting/internal/llm"
)

type Thread struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type StoredMessage struct {
	ID        string      `json:"id"`
	ThreadID  string      `json:"thread_id"`
	Role      llm.Role    `json:"role"`
	Content   string      `json:"content"`
	ToolCalls []llm.ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	CreatedAt int64       `json:"created_at"`
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func CreateThread(db *sql.DB, userID string) (*Thread, error) {
	t := Thread{
		ID:        newID(),
		UserID:    userID,
		Title:     "New chat",
		CreatedAt: time.Now().Unix(),
	}
	t.UpdatedAt = t.CreatedAt
	_, err := db.Exec(`INSERT INTO chat_threads (id,user_id,title,created_at,updated_at) VALUES (?,?,?,?,?)`,
		t.ID, t.UserID, t.Title, t.CreatedAt, t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func ListThreads(db *sql.DB, userID string) ([]Thread, error) {
	rows, err := db.Query(`SELECT id,user_id,title,created_at,updated_at FROM chat_threads WHERE user_id = ? ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Thread{}
	for rows.Next() {
		var t Thread
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func GetThread(db *sql.DB, userID, id string) (*Thread, error) {
	var t Thread
	err := db.QueryRow(`SELECT id,user_id,title,created_at,updated_at FROM chat_threads WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&t.ID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func RenameThread(db *sql.DB, userID, id, title string) error {
	res, err := db.Exec(`UPDATE chat_threads SET title = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		title, time.Now().Unix(), id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func DeleteThread(db *sql.DB, userID, id string) error {
	_, err := db.Exec(`DELETE FROM chat_messages WHERE thread_id = ?`, id)
	if err != nil {
		return err
	}
	res, err := db.Exec(`DELETE FROM chat_threads WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func TouchThread(db *sql.DB, id string) error {
	_, err := db.Exec(`UPDATE chat_threads SET updated_at = ? WHERE id = ?`, time.Now().Unix(), id)
	return err
}

func ListMessages(db *sql.DB, threadID string) ([]StoredMessage, error) {
	rows, err := db.Query(`SELECT id,thread_id,role,content,tool_calls,tool_call_id,created_at FROM chat_messages WHERE thread_id = ? ORDER BY created_at ASC`, threadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StoredMessage{}
	for rows.Next() {
		var m StoredMessage
		var toolCallsJSON sql.NullString
		var toolCallID sql.NullString
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.Role, &m.Content, &toolCallsJSON, &toolCallID, &m.CreatedAt); err != nil {
			return nil, err
		}
		if toolCallsJSON.Valid && toolCallsJSON.String != "" {
			_ = json.Unmarshal([]byte(toolCallsJSON.String), &m.ToolCalls)
		}
		if toolCallID.Valid {
			m.ToolCallID = toolCallID.String
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AppendMessage persists a message and returns its ID.
func AppendMessage(db *sql.DB, threadID string, m llm.Message) (string, error) {
	id := newID()
	var toolCalls any
	if len(m.ToolCalls) > 0 {
		b, err := json.Marshal(m.ToolCalls)
		if err != nil {
			return "", err
		}
		toolCalls = string(b)
	}
	var toolCallID any
	if m.ToolCallID != "" {
		toolCallID = m.ToolCallID
	}
	_, err := db.Exec(`INSERT INTO chat_messages (id,thread_id,role,content,tool_calls,tool_call_id,created_at) VALUES (?,?,?,?,?,?,?)`,
		id, threadID, string(m.Role), m.Content, toolCalls, toolCallID, time.Now().Unix())
	if err != nil {
		return "", err
	}
	_ = TouchThread(db, threadID)
	return id, nil
}

// AutoTitle picks the first ~60 chars of the first user message as the thread title.
// Called after the first user message lands.
func AutoTitle(db *sql.DB, threadID, content string) error {
	if len(content) > 60 {
		content = content[:60] + "…"
	}
	_, err := db.Exec(`UPDATE chat_threads SET title = ?, updated_at = ? WHERE id = ? AND title = 'New chat'`,
		content, time.Now().Unix(), threadID)
	if err != nil {
		return fmt.Errorf("auto title: %w", err)
	}
	return nil
}
