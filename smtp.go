package main

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"time"
)

const maxMessageSize = 25 * 1024 * 1024

type smtpServer struct {
	ln       net.Listener
	onMsg    func(*Message)
	tlsCfg   *tls.Config
	shutdown chan struct{}
}

func generateSelfSignedTLS() (*tls.Config, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "munumail"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost", "munumail"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	cert := tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  key,
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}, nil
}

func startSMTPServer(addr string, implicitTLS bool, onMsg func(*Message)) (*smtpServer, error) {
	var tlsCfg *tls.Config
	var ln net.Listener
	var err error
	if implicitTLS {
		tlsCfg, err = generateSelfSignedTLS()
		if err != nil {
			return nil, err
		}
		ln, err = tls.Listen("tcp", addr, tlsCfg)
	} else {
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		return nil, err
	}
	s := &smtpServer{
		ln:       ln,
		onMsg:    onMsg,
		tlsCfg:   tlsCfg,
		shutdown: make(chan struct{}),
	}
	go s.acceptLoop()
	return s, nil
}

func (s *smtpServer) Close() error {
	close(s.shutdown)
	return s.ln.Close()
}

func (s *smtpServer) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			select {
			case <-s.shutdown:
				return
			default:
				continue
			}
		}
		go s.handleConn(conn)
	}
}

func (s *smtpServer) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Minute))

	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	writeLine := func(line string) error {
		if _, err := w.WriteString(line + "\r\n"); err != nil {
			return err
		}
		return w.Flush()
	}

	if err := writeLine("220 munumail ESMTP ready"); err != nil {
		return
	}

	var mailFrom string
	var rcptTo []string

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(line)

		switch {
		case strings.HasPrefix(upper, "EHLO"):
			_ = writeLine("250-munumail")
			_ = writeLine(fmt.Sprintf("250-SIZE %d", maxMessageSize))
			_ = writeLine("250-AUTH PLAIN LOGIN")
			if s.tlsCfg != nil {
				if _, isTLS := conn.(*tls.Conn); !isTLS {
					_ = writeLine("250-STARTTLS")
				}
			}
			_ = writeLine("250 8BITMIME")

		case upper == "STARTTLS":
			if s.tlsCfg == nil {
				_ = writeLine("454 TLS not available")
				continue
			}
			if _, isTLS := conn.(*tls.Conn); isTLS {
				_ = writeLine("503 Already in TLS mode")
				continue
			}
			if err := writeLine("220 Ready to start TLS"); err != nil {
				return
			}
			tlsConn := tls.Server(conn, s.tlsCfg)
			if err := tlsConn.Handshake(); err != nil {
				return
			}
			conn = tlsConn
			r = bufio.NewReader(conn)
			w = bufio.NewWriter(conn)
			mailFrom = ""
			rcptTo = nil

		case strings.HasPrefix(upper, "HELO"):
			_ = writeLine("250 munumail")

		case strings.HasPrefix(upper, "AUTH LOGIN"):
			_ = writeLine("334 VXNlcm5hbWU6")
			_, _ = r.ReadString('\n')
			_ = writeLine("334 UGFzc3dvcmQ6")
			_, _ = r.ReadString('\n')
			_ = writeLine("235 Authentication successful")

		case strings.HasPrefix(upper, "AUTH"):
			parts := strings.Fields(line)
			if len(parts) < 3 {
				_ = writeLine("334 ")
				_, _ = r.ReadString('\n')
			}
			_ = writeLine("235 Authentication successful")

		case strings.HasPrefix(upper, "MAIL FROM:"):
			mailFrom = extractAngleAddr(line[len("MAIL FROM:"):])
			rcptTo = nil
			_ = writeLine("250 OK")

		case strings.HasPrefix(upper, "RCPT TO:"):
			rcptTo = append(rcptTo, extractAngleAddr(line[len("RCPT TO:"):]))
			_ = writeLine("250 OK")

		case upper == "DATA":
			if err := writeLine("354 Start mail input; end with <CRLF>.<CRLF>"); err != nil {
				return
			}
			raw, err := readSMTPData(r, maxMessageSize)
			if err != nil {
				_ = writeLine("552 Message too large or read error")
				return
			}
			msg := parseRawEmail(raw, mailFrom, rcptTo)
			if s.onMsg != nil {
				s.onMsg(msg)
			}
			mailFrom = ""
			rcptTo = nil
			_ = writeLine("250 OK: queued")

		case upper == "RSET":
			mailFrom = ""
			rcptTo = nil
			_ = writeLine("250 OK")

		case upper == "NOOP":
			_ = writeLine("250 OK")

		case upper == "QUIT":
			_ = writeLine("221 Bye")
			return

		default:
			_ = writeLine("250 OK")
		}
	}
}

func extractAngleAddr(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexByte(s, '<'); idx != -1 {
		if end := strings.IndexByte(s[idx+1:], '>'); end != -1 {
			return strings.TrimSpace(s[idx+1 : idx+1+end])
		}
	}
	if fields := strings.Fields(s); len(fields) > 0 {
		return strings.Trim(fields[0], "<>")
	}
	return ""
}

func readSMTPData(r *bufio.Reader, limit int) ([]byte, error) {
	var buf bytes.Buffer
	for {
		line, err := r.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, err
		}
		trimmed := bytes.TrimRight(line, "\r\n")
		if bytes.Equal(trimmed, []byte(".")) {
			return buf.Bytes(), nil
		}
		if bytes.HasPrefix(line, []byte("..")) {
			line = line[1:]
		}
		if buf.Len()+len(line) > limit {
			return nil, fmt.Errorf("message exceeds size limit")
		}
		buf.Write(line)
		if err == io.EOF {
			return buf.Bytes(), nil
		}
	}
}

func randomID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func decodeHeaderValue(v string) string {
	dec := new(mime.WordDecoder)
	out, err := dec.DecodeHeader(v)
	if err != nil {
		return v
	}
	return out
}

func parseAddressList(h mail.Header, key string) []Address {
	raw := h.Get(key)
	if raw == "" {
		return []Address{}
	}
	list, err := mail.ParseAddressList(raw)
	if err != nil {
		return []Address{{Name: "", Address: strings.TrimSpace(raw)}}
	}
	res := make([]Address, 0, len(list))
	for _, a := range list {
		res = append(res, Address{Name: decodeHeaderValue(a.Name), Address: a.Address})
	}
	return res
}

func extractRawHeaderLines(raw []byte) []string {
	sep := bytes.Index(raw, []byte("\r\n\r\n"))
	if sep == -1 {
		sep = bytes.Index(raw, []byte("\n\n"))
	}
	headerBlock := raw
	if sep != -1 {
		headerBlock = raw[:sep]
	}
	lines := strings.Split(strings.ReplaceAll(string(headerBlock), "\r\n", "\n"), "\n")
	var out []string
	for _, l := range lines {
		if l == "" {
			continue
		}
		if (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && len(out) > 0 {
			out[len(out)-1] += " " + strings.TrimSpace(l)
		} else {
			out = append(out, l)
		}
	}
	return out
}

func parseRawEmail(raw []byte, envFrom string, envRcpt []string) *Message {
	m := &Message{
		ID:          randomID(),
		From:        Address{Address: envFrom},
		To:          []Address{},
		CC:          []Address{},
		Rcpt:        append([]string{}, envRcpt...),
		Subject:     "(no subject)",
		Date:        time.Now().UTC().Format(time.RFC3339Nano),
		Size:        len(raw),
		Headers:     extractRawHeaderLines(raw),
		Attachments: []Attachment{},
	}

	parsed, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		m.Text = string(raw)
		m.Snippet = makeSnippet(m.Text)
		return m
	}

	if froms := parseAddressList(parsed.Header, "From"); len(froms) > 0 {
		m.From = froms[0]
	}
	m.To = parseAddressList(parsed.Header, "To")
	m.CC = parseAddressList(parsed.Header, "Cc")

	if subj := decodeHeaderValue(parsed.Header.Get("Subject")); subj != "" {
		m.Subject = subj
	}
	if d, err := parsed.Header.Date(); err == nil {
		m.Date = d.UTC().Format(time.RFC3339Nano)
	}

	ct := parsed.Header.Get("Content-Type")
	if ct == "" {
		ct = "text/plain; charset=utf-8"
	}
	cte := parsed.Header.Get("Content-Transfer-Encoding")
	cd := parsed.Header.Get("Content-Disposition")
	parseEntity(ct, cte, cd, parsed.Body, m)

	m.OTP = extractOTP(m.Subject, m.Text, m.HTML)
	m.Snippet = makeSnippet(m.Text)
	return m
}

func decodeBody(r io.Reader, cte string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "quoted-printable":
		return io.ReadAll(quotedprintable.NewReader(r))
	case "base64":
		raw, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		cleaned := strings.Map(func(c rune) rune {
			if c == '\r' || c == '\n' || c == ' ' || c == '\t' {
				return -1
			}
			return c
		}, string(raw))
		dec, err := base64.StdEncoding.DecodeString(cleaned)
		if err != nil {
			return raw, nil
		}
		return dec, nil
	default:
		return io.ReadAll(r)
	}
}

func parseEntity(contentType, cte, disposition string, body io.Reader, m *Message) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		data, _ := decodeBody(body, cte)
		if m.Text == "" {
			m.Text = string(data)
		}
		return
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			return
		}
		mr := multipart.NewReader(body, boundary)
		for {
			part, err := mr.NextPart()
			if err != nil {
				break
			}
			pct := part.Header.Get("Content-Type")
			if pct == "" {
				pct = "text/plain; charset=utf-8"
			}
			parseEntity(pct, part.Header.Get("Content-Transfer-Encoding"), part.Header.Get("Content-Disposition"), part, m)
			_ = part.Close()
		}
		return
	}

	data, _ := decodeBody(body, cte)
	dispType, dispParams, _ := mime.ParseMediaType(disposition)
	filename := decodeHeaderValue(dispParams["filename"])
	if filename == "" {
		filename = decodeHeaderValue(params["name"])
	}

	isAttachment := dispType == "attachment" || (filename != "" && mediaType != "text/plain" && mediaType != "text/html")
	if isAttachment {
		if filename == "" {
			filename = "attachment"
		}
		m.Attachments = append(m.Attachments, Attachment{
			Filename:    filename,
			ContentType: mediaType,
			Size:        len(data),
			Content:     data,
		})
		return
	}

	switch mediaType {
	case "text/plain":
		if m.Text == "" {
			m.Text = string(data)
		} else {
			m.Text += "\n" + string(data)
		}
	case "text/html":
		if m.HTML == "" {
			m.HTML = string(data)
		} else {
			m.HTML += "\n" + string(data)
		}
	default:
		if filename == "" {
			filename = "attachment"
		}
		m.Attachments = append(m.Attachments, Attachment{
			Filename:    filename,
			ContentType: mediaType,
			Size:        len(data),
			Content:     data,
		})
	}
}

func makeSnippet(text string) string {
	s := strings.Join(strings.Fields(text), " ")
	runes := []rune(s)
	if len(runes) > 120 {
		return string(runes[:120])
	}
	return s
}
