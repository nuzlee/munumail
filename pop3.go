package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type pop3Server struct {
	ln       net.Listener
	app      *AppServer
	shutdown chan struct{}
}

func startPOP3Server(addr string, app *AppServer) (*pop3Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	p := &pop3Server{
		ln:       ln,
		app:      app,
		shutdown: make(chan struct{}),
	}
	go p.acceptLoop()
	return p, nil
}

func (p *pop3Server) Close() error {
	close(p.shutdown)
	return p.ln.Close()
}

func (p *pop3Server) acceptLoop() {
	for {
		conn, err := p.ln.Accept()
		if err != nil {
			select {
			case <-p.shutdown:
				return
			default:
				continue
			}
		}
		go p.handleConn(conn)
	}
}

func (p *pop3Server) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Minute))

	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	writeLine := func(s string) error {
		if _, err := w.WriteString(s + "\r\n"); err != nil {
			return err
		}
		return w.Flush()
	}

	_ = writeLine("+OK munumail POP3 server ready")

	p.app.mu.RLock()
	snapshot := append([]*Message(nil), p.app.messages...)
	p.app.mu.RUnlock()
	deleted := map[int]bool{}

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 0 {
			continue
		}
		cmd := strings.ToUpper(fields[0])

		switch cmd {
		case "USER", "PASS", "NOOP":
			_ = writeLine("+OK")

		case "STAT":
			count, total := 0, 0
			for i, m := range snapshot {
				if !deleted[i] {
					count++
					total += m.Size
				}
			}
			_ = writeLine(fmt.Sprintf("+OK %d %d", count, total))

		case "LIST":
			if len(fields) > 1 {
				idx, err := strconv.Atoi(fields[1])
				if err != nil || idx < 1 || idx > len(snapshot) || deleted[idx-1] {
					_ = writeLine("-ERR no such message")
					continue
				}
				_ = writeLine(fmt.Sprintf("+OK %d %d", idx, snapshot[idx-1].Size))
				continue
			}
			_ = writeLine(fmt.Sprintf("+OK %d messages", len(snapshot)))
			for i, m := range snapshot {
				if !deleted[i] {
					_ = writeLine(fmt.Sprintf("%d %d", i+1, m.Size))
				}
			}
			_ = writeLine(".")

		case "RETR":
			if len(fields) < 2 {
				_ = writeLine("-ERR missing message number")
				continue
			}
			idx, err := strconv.Atoi(fields[1])
			if err != nil || idx < 1 || idx > len(snapshot) || deleted[idx-1] {
				_ = writeLine("-ERR no such message")
				continue
			}
			raw := buildRawMessage(snapshot[idx-1])
			_ = writeLine(fmt.Sprintf("+OK %d octets", len(raw)))
			_, _ = w.Write(raw)
			_ = writeLine("\r\n.")

		case "DELE":
			if len(fields) < 2 {
				_ = writeLine("-ERR missing message number")
				continue
			}
			idx, err := strconv.Atoi(fields[1])
			if err != nil || idx < 1 || idx > len(snapshot) {
				_ = writeLine("-ERR no such message")
				continue
			}
			deleted[idx-1] = true
			_ = writeLine("+OK marked for deletion")

		case "RSET":
			deleted = map[int]bool{}
			_ = writeLine("+OK")

		case "QUIT":
			for i, del := range deleted {
				if del && i >= 0 && i < len(snapshot) {
					id := snapshot[i].ID
					p.app.mu.Lock()
					p.app.deleteLocked(id)
					persist := p.app.persist
					p.app.mu.Unlock()
					if persist {
						_ = p.app.store.DeleteMessage(id)
					}
					p.app.emit("delete", map[string]string{"id": id})
				}
			}
			_ = writeLine("+OK bye")
			return

		default:
			_ = writeLine("-ERR unknown command")
		}
	}
}
