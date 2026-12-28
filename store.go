package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type storedAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
	Content     []byte `json:"content,omitempty"`
}

type storedMessage struct {
	ID          string             `json:"id"`
	From        Address            `json:"from"`
	To          []Address          `json:"to"`
	CC          []Address          `json:"cc"`
	Rcpt        []string           `json:"rcpt"`
	Subject     string             `json:"subject"`
	Date        string             `json:"date"`
	Size        int                `json:"size"`
	HTML        string             `json:"html"`
	Text        string             `json:"text"`
	OTP         string             `json:"otp"`
	Snippet     string             `json:"snippet"`
	Headers     []string           `json:"headers"`
	Attachments []storedAttachment `json:"attachments"`
}

func defaultDBPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "munumail", "munumail.db")
}

func openStore(dbPath string) (*Store, error) {
	if dbPath == "" {
		dbPath = defaultDBPath()
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	schema := `
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS messages (
	id TEXT PRIMARY KEY,
	data BLOB NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at DESC);
CREATE TABLE IF NOT EXISTS users (
	email TEXT PRIMARY KEY,
	password_hash TEXT NOT NULL,
	is_admin INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	expires_at INTEGER NOT NULL
);
`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) GetPersist() bool {
	if s == nil {
		return false
	}
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'persist'`).Scan(&v)
	return err == nil && v == "true"
}

func (s *Store) SetPersist(enabled bool) error {
	if s == nil {
		return nil
	}
	v := "false"
	if enabled {
		v = "true"
	}
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES('persist', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, v)
	return err
}

func toStored(m *Message) storedMessage {
	atts := make([]storedAttachment, len(m.Attachments))
	for i, a := range m.Attachments {
		atts[i] = storedAttachment{
			Filename:    a.Filename,
			ContentType: a.ContentType,
			Size:        a.Size,
			Content:     a.Content,
		}
	}
	return storedMessage{
		ID:          m.ID,
		From:        m.From,
		To:          m.To,
		CC:          m.CC,
		Rcpt:        m.Rcpt,
		Subject:     m.Subject,
		Date:        m.Date,
		Size:        m.Size,
		HTML:        m.HTML,
		Text:        m.Text,
		OTP:         m.OTP,
		Snippet:     m.Snippet,
		Headers:     m.Headers,
		Attachments: atts,
	}
}

func fromStored(sm storedMessage) *Message {
	atts := make([]Attachment, len(sm.Attachments))
	for i, a := range sm.Attachments {
		atts[i] = Attachment{
			Filename:    a.Filename,
			ContentType: a.ContentType,
			Size:        a.Size,
			Content:     a.Content,
		}
	}
	return &Message{
		ID:          sm.ID,
		From:        sm.From,
		To:          sm.To,
		CC:          sm.CC,
		Rcpt:        sm.Rcpt,
		Subject:     sm.Subject,
		Date:        sm.Date,
		Size:        sm.Size,
		HTML:        sm.HTML,
		Text:        sm.Text,
		OTP:         sm.OTP,
		Snippet:     sm.Snippet,
		Headers:     sm.Headers,
		Attachments: atts,
	}
}

func (s *Store) SaveMessage(m *Message, max int) error {
	if s == nil || m == nil {
		return nil
	}
	b, err := json.Marshal(toStored(m))
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`INSERT OR REPLACE INTO messages(id, data, created_at) VALUES(?, ?, ?)`, m.ID, b, time.Now().UnixNano()); err != nil {
		return err
	}
	if max > 0 {
		_, _ = s.db.Exec(`DELETE FROM messages WHERE id NOT IN (SELECT id FROM messages ORDER BY created_at DESC LIMIT ?)`, max)
	}
	return nil
}

func (s *Store) SaveAll(msgs []*Message, max int) error {
	if s == nil {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixNano()
	for i, m := range msgs {
		b, err := json.Marshal(toStored(m))
		if err != nil {
			continue
		}
		// Preserve newest-first ordering
		if _, err := tx.Exec(`INSERT OR REPLACE INTO messages(id, data, created_at) VALUES(?, ?, ?)`, m.ID, b, now-int64(i)); err != nil {
			return err
		}
	}
	if max > 0 {
		_, _ = tx.Exec(`DELETE FROM messages WHERE id NOT IN (SELECT id FROM messages ORDER BY created_at DESC LIMIT ?)`, max)
	}
	return tx.Commit()
}

func (s *Store) LoadMessages(max int) ([]*Message, error) {
	if s == nil {
		return nil, nil
	}
	if max <= 0 {
		max = 500
	}
	rows, err := s.db.Query(`SELECT data FROM messages ORDER BY created_at DESC LIMIT ?`, max)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []*Message
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			continue
		}
		var sm storedMessage
		if err := json.Unmarshal(b, &sm); err == nil {
			msgs = append(msgs, fromStored(sm))
		}
	}
	return msgs, nil
}

func (s *Store) DeleteMessage(id string) error {
	if s == nil {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM messages WHERE id = ?`, id)
	return err
}

func (s *Store) ClearMessages() error {
	if s == nil {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM messages`)
	return err
}
