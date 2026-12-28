package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	uatDomain      = "staging.my"
	uatAdminEmail  = "super@staging.my"
	sessionCookie  = "munumail_session"
	sessionTTL     = 7 * 24 * time.Hour
	hashIterations = 10000
)

var reLocalPart = regexp.MustCompile(`^[a-z0-9._+-]+$`)

type User struct {
	Email     string `json:"email"`
	IsAdmin   bool   `json:"isAdmin"`
	CreatedAt int64  `json:"createdAt"`
}

func normalizeUATEmail(input string) (string, error) {
	s := strings.TrimSpace(strings.ToLower(input))
	if s == "" {
		return "", errors.New("Emel diperlukan")
	}
	if idx := strings.IndexByte(s, '@'); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if !reLocalPart.MatchString(s) {
		return "", errors.New("Nama pengguna tidak sah (guna huruf, nombor, ., _, +, -)")
	}
	return s + "@" + uatDomain, nil
}

func deriveHash(salt []byte, password string) []byte {
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	sum := h.Sum(nil)
	for i := 1; i < hashIterations; i++ {
		h.Reset()
		h.Write(sum)
		h.Write(salt)
		sum = h.Sum(nil)
	}
	return sum
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := deriveHash(salt, password)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(sum), nil
}

func verifyPassword(password, stored string) bool {
	saltHex, hashHex, ok := strings.Cut(stored, ":")
	if !ok {
		return false
	}
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(hashHex)
	if err != nil {
		return false
	}
	actual := deriveHash(salt, password)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Store) CreateUser(email, password string) (*User, error) {
	if s == nil {
		return nil, errors.New("store unavailable")
	}
	if len(password) < 4 {
		return nil, errors.New("Kata laluan minimum 4 aksara")
	}
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	isAdmin := email == uatAdminEmail
	adminInt := 0
	if isAdmin {
		adminInt = 1
	}
	now := time.Now().Unix()
	_, err = s.db.Exec(
		`INSERT INTO users(email, password_hash, is_admin, created_at) VALUES(?, ?, ?, ?)`,
		email, hash, adminInt, now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "primary key") {
			return nil, errors.New("Emel sudah didaftarkan")
		}
		return nil, err
	}
	return &User{Email: email, IsAdmin: isAdmin, CreatedAt: now}, nil
}

func (s *Store) AuthenticateUser(email, password string) (*User, error) {
	if s == nil {
		return nil, errors.New("store unavailable")
	}
	var hash string
	var isAdmin int
	var createdAt int64
	err := s.db.QueryRow(
		`SELECT password_hash, is_admin, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&hash, &isAdmin, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("Emel atau kata laluan tidak sah")
	}
	if err != nil {
		return nil, err
	}
	if !verifyPassword(password, hash) {
		return nil, errors.New("Emel atau kata laluan tidak sah")
	}
	return &User{
		Email:     email,
		IsAdmin:   isAdmin == 1 || email == uatAdminEmail,
		CreatedAt: createdAt,
	}, nil
}

func (s *Store) ListUsers() ([]User, error) {
	if s == nil {
		return nil, errors.New("store unavailable")
	}
	rows, err := s.db.Query(`SELECT email, is_admin, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		var isAdmin int
		if err := rows.Scan(&u.Email, &isAdmin, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsAdmin = isAdmin == 1 || u.Email == uatAdminEmail
		users = append(users, u)
	}
	if users == nil {
		users = []User{}
	}
	return users, rows.Err()
}

func (s *Store) CreateSession(email string) (string, error) {
	if s == nil {
		return "", errors.New("store unavailable")
	}
	token, err := generateToken()
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(sessionTTL).Unix()
	_, err = s.db.Exec(
		`INSERT INTO sessions(token, email, expires_at) VALUES(?, ?, ?)`,
		token, email, expiresAt,
	)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Store) GetSessionUser(token string) (*User, error) {
	if s == nil || token == "" {
		return nil, nil
	}
	var email string
	var isAdmin int
	var createdAt int64
	var expiresAt int64
	err := s.db.QueryRow(`
		SELECT u.email, u.is_admin, u.created_at, s.expires_at
		FROM sessions s
		JOIN users u ON u.email = s.email
		WHERE s.token = ?`, token,
	).Scan(&email, &isAdmin, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if time.Now().Unix() > expiresAt {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return nil, nil
	}
	return &User{
		Email:     email,
		IsAdmin:   isAdmin == 1 || email == uatAdminEmail,
		CreatedAt: createdAt,
	}, nil
}

func (s *Store) DeleteSession(token string) error {
	if s == nil || token == "" {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func normalizeAddr(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if start := strings.IndexByte(s, '<'); start >= 0 {
		if end := strings.IndexByte(s[start+1:], '>'); end >= 0 {
			s = s[start+1 : start+1+end]
		}
	}
	return strings.TrimSpace(s)
}

func messageVisibleTo(m *Message, u *User) bool {
	if m == nil || u == nil {
		return false
	}
	if u.IsAdmin {
		return true
	}
	target := normalizeAddr(u.Email)
	if target == "" {
		return false
	}
	for _, r := range m.Rcpt {
		if normalizeAddr(r) == target {
			return true
		}
	}
	for _, a := range m.To {
		if normalizeAddr(a.Address) == target {
			return true
		}
	}
	for _, a := range m.CC {
		if normalizeAddr(a.Address) == target {
			return true
		}
	}
	return false
}

func (a *AppServer) currentUser(r *http.Request) *User {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	u, err := a.store.GetSessionUser(c.Value)
	if err != nil {
		return nil
	}
	return u
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (a *AppServer) handleAuth(w http.ResponseWriter, r *http.Request, action string) {
	switch action {
	case "me":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		if !a.uatAuth {
			writeJSON(w, http.StatusOK, map[string]any{"authEnabled": false, "user": nil, "domain": uatDomain})
			return
		}
		u := a.currentUser(r)
		if u == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"authEnabled": true, "error": "Belum log masuk"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"authEnabled": true, "user": u, "domain": uatDomain})

	case "toggle":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		a.mu.Lock()
		if body.Enabled != nil {
			a.uatAuth = *body.Enabled
		} else {
			a.uatAuth = !a.uatAuth
		}
		enabled := a.uatAuth
		a.mu.Unlock()
		if !enabled {
			clearSessionCookie(w)
		}
		writeJSON(w, http.StatusOK, map[string]any{"authEnabled": enabled})

	case "project-login":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		var body struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak sah"})
			return
		}
		email := strings.TrimSpace(strings.ToLower(body.Email))
		if email == "" || !strings.Contains(email, "@") {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Sila masukkan emel yang sah"})
			return
		}
		// Ensure user row exists in local SQLite for session FK/join
		_, _ = a.store.db.Exec(
			`INSERT INTO users(email, password_hash, is_admin, created_at) VALUES(?, '', ?, ?)
			 ON CONFLICT(email) DO NOTHING`,
			email, boolToInt(email == uatAdminEmail), time.Now().Unix(),
		)
		token, err := a.store.CreateSession(email)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("Gagal cipta sesi: %v", err)})
			return
		}
		setSessionCookie(w, token)
		writeJSON(w, http.StatusOK, map[string]any{
			"authEnabled": true,
			"user": &User{
				Email:     email,
				IsAdmin:   email == uatAdminEmail,
				CreatedAt: time.Now().Unix(),
			},
		})

	case "register":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak sah"})
			return
		}
		email, err := normalizeUATEmail(body.Email)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		u, err := a.store.CreateUser(email, body.Password)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		token, err := a.store.CreateSession(u.Email)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("Gagal cipta sesi: %v", err)})
			return
		}
		setSessionCookie(w, token)
		writeJSON(w, http.StatusCreated, map[string]any{"user": u, "domain": uatDomain})

	case "login":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak sah"})
			return
		}
		email, err := normalizeUATEmail(body.Email)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		u, err := a.store.AuthenticateUser(email, body.Password)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
			return
		}
		token, err := a.store.CreateSession(u.Email)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("Gagal cipta sesi: %v", err)})
			return
		}
		setSessionCookie(w, token)
		writeJSON(w, http.StatusOK, map[string]any{"user": u, "domain": uatDomain})

	case "logout":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
			_ = a.store.DeleteSession(c.Value)
		}
		clearSessionCookie(w)
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})

	case "users":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			return
		}
		u := a.currentUser(r)
		if u == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Belum log masuk"})
			return
		}
		if !u.IsAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Akses admin sahaja"})
			return
		}
		users, err := a.store.ListUsers()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": users})

	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
	}
}
