package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

type HTMLWarning struct {
	Feature string `json:"feature"`
	Message string `json:"message"`
	Clients string `json:"clients"`
}

type HTMLCheckResult struct {
	Score    int           `json:"score"`
	Warnings []HTMLWarning `json:"warnings"`
}

func checkHTMLCompatibility(html string) HTMLCheckResult {
	res := HTMLCheckResult{Score: 100, Warnings: []HTMLWarning{}}
	if strings.TrimSpace(html) == "" {
		return res
	}
	lower := strings.ToLower(html)
	rules := []struct {
		pattern string
		feature string
		msg     string
		clients string
		penalty int
	}{
		{`display\s*:\s*grid`, "CSS Grid", "CSS Grid is poorly supported in email clients.", "Outlook, Gmail", 15},
		{`display\s*:\s*flex`, "Flexbox", "Flexbox has limited support in desktop email clients.", "Outlook (Windows)", 12},
		{`position\s*:\s*(fixed|absolute|sticky)`, "CSS Position", "CSS positioning is ignored by many email clients.", "Outlook, Gmail", 15},
		{`<script\b`, "<script> tag", "JavaScript is stripped by all major email clients.", "All", 25},
		{`<iframe\b`, "<iframe> tag", "Iframes are blocked by most email clients.", "All", 20},
		{`<form\b`, "<form> tag", "HTML forms have inconsistent support and security warnings.", "Outlook, Gmail", 10},
		{`<video\b`, "<video> tag", "Embedded video is unsupported in many clients.", "Outlook, Gmail", 10},
		{`border-radius`, "border-radius", "Rounded corners fall back to square corners in classic Outlook.", "Outlook (Windows)", 5},
		{`box-shadow`, "box-shadow", "Box shadows are not supported in classic Outlook.", "Outlook (Windows)", 5},
		{`@media\b`, "@media queries", "Some clients strip or ignore media queries.", "Gmail (some versions)", 5},
		{`background-image\s*:`, "background-image", "CSS background-image requires VML fallback in Outlook.", "Outlook (Windows)", 8},
	}

	for _, r := range rules {
		if matched, _ := regexp.MatchString(r.pattern, lower); matched {
			res.Score -= r.penalty
			res.Warnings = append(res.Warnings, HTMLWarning{
				Feature: r.feature,
				Message: r.msg,
				Clients: r.clients,
			})
		}
	}
	if res.Score < 0 {
		res.Score = 0
	}
	return res
}

type LinkStatus struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	OK     bool   `json:"ok"`
	Error  string `json:"error,omitempty"`
}

type LinkCheckResult struct {
	Total  int          `json:"total"`
	Broken int          `json:"broken"`
	Links  []LinkStatus `json:"links"`
}

var reExtractURL = regexp.MustCompile(`https?://[^\s"'<>]+`)

func checkLinks(html, text string) LinkCheckResult {
	seen := map[string]struct{}{}
	var urls []string
	for _, src := range []string{html, text} {
		for _, u := range reExtractURL.FindAllString(src, -1) {
			u = strings.TrimRight(u, ".,;:!?)]")
			if _, ok := seen[u]; !ok {
				seen[u] = struct{}{}
				urls = append(urls, u)
				if len(urls) >= 30 {
					break
				}
			}
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	res := LinkCheckResult{Total: len(urls), Links: make([]LinkStatus, 0, len(urls))}
	for _, u := range urls {
		req, err := http.NewRequest(http.MethodHead, u, nil)
		if err != nil {
			res.Broken++
			res.Links = append(res.Links, LinkStatus{URL: u, OK: false, Error: err.Error()})
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			res.Broken++
			res.Links = append(res.Links, LinkStatus{URL: u, OK: false, Error: err.Error()})
			continue
		}
		_ = resp.Body.Close()
		ok := resp.StatusCode >= 200 && resp.StatusCode < 400
		if !ok {
			res.Broken++
		}
		res.Links = append(res.Links, LinkStatus{URL: u, Status: resp.StatusCode, OK: ok})
	}
	return res
}

type SpamRule struct {
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Description string  `json:"description"`
}

type SpamCheckResult struct {
	Engine string     `json:"engine"`
	Score  float64    `json:"score"`
	IsSpam bool       `json:"isSpam"`
	Rules  []SpamRule `json:"rules"`
}

func checkSpam(m *Message, rspamdURL string) SpamCheckResult {
	if rspamdURL != "" {
		raw := buildRawMessage(m)
		client := &http.Client{Timeout: 5 * time.Second}
		url := strings.TrimRight(rspamdURL, "/") + "/checkv2"
		if resp, err := client.Post(url, "text/plain", bytes.NewReader(raw)); err == nil {
			defer resp.Body.Close()
			var r struct {
				Score   float64 `json:"score"`
				Action  string  `json:"action"`
				Symbols map[string]struct {
					Name        string  `json:"name"`
					Score       float64 `json:"score"`
					Description string  `json:"description"`
				} `json:"symbols"`
			}
			if json.NewDecoder(resp.Body).Decode(&r) == nil {
				out := SpamCheckResult{
					Engine: "rspamd",
					Score:  r.Score,
					IsSpam: r.Score >= 5.0 || r.Action == "reject" || r.Action == "add header",
					Rules:  []SpamRule{},
				}
				for _, s := range r.Symbols {
					out.Rules = append(out.Rules, SpamRule{Name: s.Name, Score: s.Score, Description: s.Description})
				}
				return out
			}
		}
	}

	// Built-in heuristic spam checker fallback
	res := SpamCheckResult{Engine: "builtin", Rules: []SpamRule{}}
	hay := strings.ToLower(m.Subject + "\n" + m.Text + "\n" + m.HTML)

	addRule := func(name string, score float64, desc string) {
		res.Score += score
		res.Rules = append(res.Rules, SpamRule{Name: name, Score: score, Description: desc})
	}

	if m.Subject == "" || m.Subject == "(no subject)" {
		addRule("MISSING_SUBJECT", 1.5, "Subject line is missing.")
	}
	if len(m.Subject) > 4 && m.Subject == strings.ToUpper(m.Subject) && regexp.MustCompile(`[A-Z]`).MatchString(m.Subject) {
		addRule("ALL_CAPS_SUBJECT", 1.8, "Subject line is in all uppercase letters.")
	}
	if m.Text == "" && m.HTML != "" {
		addRule("HTML_ONLY", 1.2, "Message has HTML body without a plain-text alternative.")
	}
	if strings.Count(m.Subject, "!") >= 2 {
		addRule("EXCLAMATION_SUBJECT", 1.0, "Multiple exclamation marks in subject.")
	}
	for _, kw := range []string{"act now", "limited time", "click here", "100% free", "winner", "congratulations", "urgent"} {
		if strings.Contains(hay, kw) {
			addRule("SPAM_PHRASE", 0.8, fmt.Sprintf("Contains common spam trigger phrase: %q", kw))
		}
	}
	res.IsSpam = res.Score >= 5.0
	return res
}

func buildRawMessage(m *Message) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", m.From.Address)
	toList := make([]string, 0, len(m.To))
	for _, t := range m.To {
		toList = append(toList, t.Address)
	}
	if len(toList) > 0 {
		fmt.Fprintf(&b, "To: %s\r\n", strings.Join(toList, ", "))
	}
	fmt.Fprintf(&b, "Subject: %s\r\n", m.Subject)
	fmt.Fprintf(&b, "Date: %s\r\n", m.Date)
	if m.HTML != "" {
		b.WriteString("MIME-Version: 1.0\r\n")
		b.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
		b.WriteString(m.HTML)
	} else {
		b.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
		b.WriteString(m.Text)
	}
	return b.Bytes()
}

func relayMessage(relayAddr string, m *Message) error {
	if relayAddr == "" {
		return fmt.Errorf("SMTP relay not configured")
	}
	rcpt := m.Rcpt
	if len(rcpt) == 0 {
		for _, t := range m.To {
			rcpt = append(rcpt, t.Address)
		}
	}
	if len(rcpt) == 0 {
		return fmt.Errorf("no recipients")
	}
	return smtp.SendMail(relayAddr, nil, m.From.Address, rcpt, buildRawMessage(m))
}
