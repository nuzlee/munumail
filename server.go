package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Address struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
	Content     []byte `json:"-"`
}

type Message struct {
	ID          string       `json:"id"`
	From        Address      `json:"from"`
	To          []Address    `json:"to"`
	CC          []Address    `json:"cc"`
	Rcpt        []string     `json:"rcpt"`
	Subject     string       `json:"subject"`
	Date        string       `json:"date"`
	Size        int          `json:"size"`
	HTML        string       `json:"html"`
	Text        string       `json:"text"`
	OTP         string       `json:"otp"`
	Snippet     string       `json:"snippet"`
	Headers     []string     `json:"headers"`
	Attachments []Attachment `json:"attachments"`
	Tags        []string     `json:"tags"`
	AuthOnly    bool         `json:"-"`
}

type MessageSummary struct {
	ID          string    `json:"id"`
	From        Address   `json:"from"`
	To          []Address `json:"to"`
	Subject     string    `json:"subject"`
	Date        string    `json:"date"`
	Size        int       `json:"size"`
	Attachments int       `json:"attachments"`
	Snippet     string    `json:"snippet"`
	OTP         string    `json:"otp"`
	Tags        []string  `json:"tags"`
}

func (m *Message) summary() MessageSummary {
	return MessageSummary{
		ID:          m.ID,
		From:        m.From,
		To:          m.To,
		Subject:     m.Subject,
		Date:        m.Date,
		Size:        m.Size,
		Attachments: len(m.Attachments),
		Snippet:     m.Snippet,
		OTP:         m.OTP,
		Tags:        m.Tags,
	}
}

var (
	reStyle   = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reScript  = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reTag     = regexp.MustCompile(`<[^>]+>`)
	reURL     = regexp.MustCompile(`(?i)https?://\S+`)
	rePort    = regexp.MustCompile(`:\d{2,5}\b`)
	reSpaces  = regexp.MustCompile(`\s+`)
	reOTPKey  = regexp.MustCompile(`(?i)\b(otp|one[- ]time|verification|verify|passcode|pin|access\s*code|login\s*code|security\s*code|auth(?:entication)?\s*code|kod\s*(?:pengesahan|otp|akses|keselamatan|log\s*masuk|laluan))\b`)
	reDirect  = regexp.MustCompile(`(?i)(?:otp|code|kod|passcode|pin)\s*(?:is|ialah|anda|:|-|\s){0,12}\b(\d{4,8})\b`)
	reSix     = regexp.MustCompile(`\b(\d{6})\b`)
	reSpaced  = regexp.MustCompile(`\b(\d(?:\s+\d){5})\b`)
	reAnyCode = regexp.MustCompile(`\b(\d{4,8})\b`)
)

func extractOTP(subject, text, html string) string {
	raw := text
	if raw == "" {
		raw = reTag.ReplaceAllString(reScript.ReplaceAllString(reStyle.ReplaceAllString(html, " "), " "), " ")
	}
	plain := strings.TrimSpace(reSpaces.ReplaceAllString(rePort.ReplaceAllString(reURL.ReplaceAllString(raw, " "), " "), " "))
	hay := subject + "\n" + plain
	if !reOTPKey.MatchString(hay) {
		return ""
	}
	if m := reDirect.FindStringSubmatch(plain); len(m) > 1 {
		return m[1]
	}
	if m := reSix.FindStringSubmatch(plain); len(m) > 1 {
		return m[1]
	}
	if m := reSpaced.FindStringSubmatch(plain); len(m) > 1 {
		return reSpaces.ReplaceAllString(m[1], "")
	}
	if m := reAnyCode.FindStringSubmatch(plain); len(m) > 1 {
		return m[1]
	}
	return ""
}

type AppServer struct {
	mu         sync.RWMutex
	messages   []*Message
	max        int
	persist    bool
	webhookURL string
	smtpRelay  string
	rspamdURL  string
	uatAuth    bool
	store      *Store

	sseMu   sync.Mutex
	clients map[chan string]*User

	smtp *smtpServer
	pop3 *pop3Server
	http *http.Server
}

func startServers(cfg Options) (*AppServer, error) {
	store, err := openStore(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("SQLite: %w", err)
	}

	app := &AppServer{
		max:        cfg.Max,
		persist:    store.GetPersist(),
		webhookURL: cfg.WebhookURL,
		smtpRelay:  cfg.SMTPRelay,
		rspamdURL:  cfg.RspamdURL,
		uatAuth:    cfg.UATAuth,
		store:      store,
		clients:    make(map[chan string]*User),
	}
	if app.persist {
		if loaded, err := store.LoadMessages(cfg.Max); err == nil {
			app.messages = loaded
		}
	}

	smtpAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.SMTPPort)
	smtpSrv, err := startSMTPServer(smtpAddr, cfg.SMTPTLS, app.addMessage)
	if err != nil {
		return nil, fmt.Errorf("SMTP port %d: %w", cfg.SMTPPort, err)
	}
	app.smtp = smtpSrv

	if cfg.POP3Port > 0 {
		pop3Addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.POP3Port)
		pop3Srv, err := startPOP3Server(pop3Addr, app)
		if err != nil {
			_ = smtpSrv.Close()
			return nil, fmt.Errorf("POP3 port %d: %w", cfg.POP3Port, err)
		}
		app.pop3 = pop3Srv
	}

	httpAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.HTTPPort)
	httpLn, err := net.Listen("tcp", httpAddr)
	if err != nil {
		_ = smtpSrv.Close()
		if app.pop3 != nil {
			_ = app.pop3.Close()
		}
		return nil, fmt.Errorf("HTTP port %d: %w", cfg.HTTPPort, err)
	}
	if cfg.UITLS {
		tlsCfg, err := generateSelfSignedTLS()
		if err != nil {
			_ = smtpSrv.Close()
			_ = httpLn.Close()
			return nil, fmt.Errorf("UI TLS: %w", err)
		}
		httpLn = tls.NewListener(httpLn, tlsCfg)
	}

	indexHTML, err := fs.ReadFile(publicFS, "public/index.html")
	if err != nil {
		_ = smtpSrv.Close()
		_ = httpLn.Close()
		return nil, err
	}

	mimeTypes := map[string]string{
		".js":    "application/javascript; charset=utf-8",
		".css":   "text/css; charset=utf-8",
		".woff2": "font/woff2",
		".svg":   "image/svg+xml",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		var parts []string
		if cleanPath != "" && cleanPath != "." {
			parts = strings.Split(cleanPath, "/")
		}

		if len(parts) > 0 && parts[0] == "assets" {
			assetPath := path.Join("public", cleanPath)
			data, err := fs.ReadFile(publicFS, assetPath)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			ct := mimeTypes[path.Ext(assetPath)]
			if ct == "" {
				ct = "application/octet-stream"
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Cache-Control", "public, max-age=86400")
			_, _ = w.Write(data)
			return
		}

		if len(parts) == 0 || parts[0] != "api" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(indexHTML)
			return
		}

		if len(parts) >= 2 && parts[1] == "auth" {
			action := ""
			if len(parts) >= 3 {
				action = parts[2]
			}
			app.handleAuth(w, r, action)
			return
		}

		if len(parts) >= 3 && parts[1] == "project" && parts[2] == "users" {
			app.handleProjectUsers(w, r)
			return
		}

		var user *User
		if app.uatAuth {
			user = app.currentUser(r)
			if user == nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
				return
			}
		} else {
			user = &User{Email: uatAdminEmail, IsAdmin: true}
		}

		if len(parts) >= 2 && parts[1] == "events" {
			app.handleSSE(w, r, user)
			return
		}

		if len(parts) >= 2 && parts[1] == "settings" {
			if r.Method == http.MethodPost && !user.IsAdmin {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "Akses admin sahaja"})
				return
			}
			app.handleSettings(w, r)
			return
		}

		if len(parts) < 2 || parts[1] != "messages" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
			return
		}

		if len(parts) == 2 {
			switch r.Method {
			case http.MethodGet:
				app.mu.RLock()
				out := make([]MessageSummary, 0, len(app.messages))
				if app.uatAuth {
					for _, m := range app.messages {
						if messageVisibleTo(m, user) {
							out = append(out, m.summary())
						}
					}
				}
				app.mu.RUnlock()
				writeJSON(w, http.StatusOK, out)
			case http.MethodDelete:
				app.mu.Lock()
				persist := app.persist
				var deletedIDs []string
				if user.IsAdmin {
					app.messages = nil
				} else {
					kept := make([]*Message, 0, len(app.messages))
					for _, m := range app.messages {
						if messageVisibleTo(m, user) {
							deletedIDs = append(deletedIDs, m.ID)
						} else {
							kept = append(kept, m)
						}
					}
					app.messages = kept
				}
				app.mu.Unlock()
				if persist {
					if user.IsAdmin {
						_ = app.store.ClearMessages()
					} else {
						for _, id := range deletedIDs {
							_ = app.store.DeleteMessage(id)
						}
					}
				}
				if user.IsAdmin {
					app.emit("clear", map[string]any{})
				} else {
					for _, id := range deletedIDs {
						app.emit("delete", map[string]string{"id": id})
					}
				}
				writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
			default:
				writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
			}
			return
		}

		id := parts[2]
		if len(parts) >= 4 {
			switch parts[3] {
			case "html-check":
				app.mu.RLock()
				m := app.findLocked(id)
				app.mu.RUnlock()
				if m == nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
					return
				}
				writeJSON(w, http.StatusOK, checkHTMLCompatibility(m.HTML))
				return
			case "link-check":
				app.mu.RLock()
				m := app.findLocked(id)
				app.mu.RUnlock()
				if m == nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
					return
				}
				writeJSON(w, http.StatusOK, checkLinks(m.HTML, m.Text))
				return
			case "spam-check":
				app.mu.RLock()
				m := app.findLocked(id)
				app.mu.RUnlock()
				if m == nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
					return
				}
				writeJSON(w, http.StatusOK, checkSpam(m, app.rspamdURL))
				return
			case "relay":
				if r.Method != http.MethodPost {
					writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
					return
				}
				var body struct {
					Relay string `json:"relay"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				target := body.Relay
				if target == "" {
					target = app.smtpRelay
				}
				app.mu.RLock()
				m := app.findLocked(id)
				app.mu.RUnlock()
				if m == nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
					return
				}
				if err := relayMessage(target, m); err != nil {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
					return
				}
				writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
				return
			case "tags":
				if r.Method == http.MethodPost {
					var body struct {
						Tag string `json:"tag"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Tag) == "" {
						writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tag is required"})
						return
					}
					tag := strings.TrimSpace(body.Tag)
					app.mu.Lock()
					m := app.findLocked(id)
					if m != nil {
						exists := false
						for _, t := range m.Tags {
							if strings.EqualFold(t, tag) {
								exists = true
								break
							}
						}
						if !exists {
							m.Tags = append(m.Tags, tag)
						}
					}
					app.mu.Unlock()
					if m == nil {
						writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
						return
					}
					app.emit("tags", map[string]any{"id": id, "tags": m.Tags})
					writeJSON(w, http.StatusOK, map[string]any{"tags": m.Tags})
					return
				}
				if r.Method == http.MethodDelete && len(parts) >= 5 {
					targetTag := parts[4]
					app.mu.Lock()
					m := app.findLocked(id)
					if m != nil {
						filtered := m.Tags[:0]
						for _, t := range m.Tags {
							if !strings.EqualFold(t, targetTag) {
								filtered = append(filtered, t)
							}
						}
						m.Tags = filtered
					}
					app.mu.Unlock()
					if m == nil {
						writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
						return
					}
					app.emit("tags", map[string]any{"id": id, "tags": m.Tags})
					writeJSON(w, http.StatusOK, map[string]any{"tags": m.Tags})
					return
				}
				writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
				return
			}
		}
		if len(parts) == 5 && parts[3] == "attachments" {
			idx, err := strconv.Atoi(parts[4])
			if err != nil || idx < 0 {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Attachment not found"})
				return
			}
			app.mu.RLock()
			m := app.findLocked(id)
			var att *Attachment
			if m != nil && idx < len(m.Attachments) {
				a := m.Attachments[idx]
				att = &a
			}
			app.mu.RUnlock()
			if att == nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Attachment not found"})
				return
			}
			w.Header().Set("Content-Type", att.ContentType)
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(att.Filename)))
			_, _ = w.Write(att.Content)
			return
		}

		switch r.Method {
		case http.MethodGet:
			app.mu.RLock()
			m := app.findLocked(id)
			app.mu.RUnlock()
			if m == nil || !messageVisibleTo(m, user) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
				return
			}
			writeJSON(w, http.StatusOK, m)
		case http.MethodDelete:
			app.mu.Lock()
			m := app.findLocked(id)
			if m == nil || !messageVisibleTo(m, user) {
				app.mu.Unlock()
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
				return
			}
			deleted := app.deleteLocked(id)
			persist := app.persist
			app.mu.Unlock()
			if !deleted {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Message not found"})
				return
			}
			if persist {
				_ = app.store.DeleteMessage(id)
			}
			app.emit("delete", map[string]string{"id": id})
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		}
	})

	var handler http.Handler = mux
	if cfg.UIAuth != "" {
		user, pass, ok := strings.Cut(cfg.UIAuth, ":")
		if ok {
			handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				u, p, hasAuth := r.BasicAuth()
				if !hasAuth || u != user || p != pass {
					w.Header().Set("WWW-Authenticate", `Basic realm="munumail"`)
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				mux.ServeHTTP(w, r)
			})
		}
	}

	app.http = &http.Server{Handler: handler}
	go func() {
		_ = app.http.Serve(httpLn)
	}()

	return app, nil
}

func (a *AppServer) addMessage(m *Message) {
	a.mu.Lock()
	m.AuthOnly = a.uatAuth
	a.messages = append([]*Message{m}, a.messages...)
	if len(a.messages) > a.max {
		a.messages = a.messages[:a.max]
	}
	persist := a.persist
	a.mu.Unlock()
	if persist {
		_ = a.store.SaveMessage(m, a.max)
	}
	a.emitForMessage("new", m, m.summary())
	if a.webhookURL != "" {
		go a.sendWebhook(m)
	}
	if a.smtpRelay != "" {
		go func() {
			_ = relayMessage(a.smtpRelay, m)
		}()
	}
}

func (a *AppServer) sendWebhook(m *Message) {
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(a.webhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

func (a *AppServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		persist := a.persist
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]bool{"persist": persist})
	case http.MethodPost:
		var body struct {
			Persist bool `json:"persist"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
			return
		}
		a.mu.Lock()
		a.persist = body.Persist
		snapshot := append([]*Message(nil), a.messages...)
		a.mu.Unlock()

		_ = a.store.SetPersist(body.Persist)
		if body.Persist {
			_ = a.store.SaveAll(snapshot, a.max)
		} else {
			_ = a.store.ClearMessages()
		}
		a.emit("settings", map[string]bool{"persist": body.Persist})
		writeJSON(w, http.StatusOK, map[string]bool{"persist": body.Persist})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}

func (a *AppServer) findLocked(id string) *Message {
	for _, m := range a.messages {
		if m.ID == id {
			return m
		}
	}
	return nil
}

func (a *AppServer) deleteLocked(id string) bool {
	for i, m := range a.messages {
		if m.ID == id {
			a.messages = append(a.messages[:i], a.messages[i+1:]...)
			return true
		}
	}
	return false
}

func (a *AppServer) emit(event string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	payload := fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(b))
	a.sseMu.Lock()
	for ch := range a.clients {
		select {
		case ch <- payload:
		default:
		}
	}
	a.sseMu.Unlock()
}

func (a *AppServer) emitForMessage(event string, m *Message, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	payload := fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(b))
	a.mu.RLock()
	authOn := a.uatAuth
	a.mu.RUnlock()
	a.sseMu.Lock()
	for ch, u := range a.clients {
		if !authOn || !messageVisibleTo(m, u) {
			continue
		}
		select {
		case ch <- payload:
		default:
		}
	}
	a.sseMu.Unlock()
}

func (a *AppServer) handleSSE(w http.ResponseWriter, r *http.Request, user *User) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	_, _ = fmt.Fprint(w, ": ok\n\n")
	flusher.Flush()

	ch := make(chan string, 16)
	a.sseMu.Lock()
	a.clients[ch] = user
	a.sseMu.Unlock()

	defer func() {
		a.sseMu.Lock()
		delete(a.clients, ch)
		a.sseMu.Unlock()
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprint(w, msg)
			flusher.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
