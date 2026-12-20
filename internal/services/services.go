package services

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/example/gohoneypot/internal/model"
	"golang.org/x/crypto/ssh"
)

type Collector interface{ Emit(model.Event) }

type Manager struct {
	Address        string
	Collector      Collector
	Timeout        time.Duration
	MaxConnections int
	active         int64
}

func (m *Manager) allow() bool {
	n := atomic.AddInt64(&m.active, 1)
	if n > int64(m.MaxConnections) {
		atomic.AddInt64(&m.active, -1)
		return false
	}
	return true
}
func (m *Manager) done() { atomic.AddInt64(&m.active, -1) }

func (m *Manager) base(service string, conn net.Conn) model.Event {
	host, port, _ := net.SplitHostPort(conn.RemoteAddr().String())
	p, _ := strconv.Atoi(port)
	return model.Event{ID: newID(), SessionID: newID(), Service: service, SourceIP: host, SourcePort: p, Timestamp: time.Now().UTC()}
}
func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x%x%x%x%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (m *Manager) Start(ctx context.Context, port int, service string) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(m.Address, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("%s listen: %w", service, err)
	}
	go func() { <-ctx.Done(); ln.Close() }()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if !m.allow() {
				c.Close()
				continue
			}
			go func() { defer m.done(); m.handle(c, service) }()
		}
	}()
	return nil
}

func (m *Manager) handle(c net.Conn, service string) {
	c.SetDeadline(time.Now().Add(m.Timeout))
	e := m.base(service, c)
	e.Type = "connection_opened"
	e.Result = "accepted"
	m.Collector.Emit(e)
	defer func() {
		e.ID = newID()
		e.Type = "connection_closed"
		e.Result = "closed"
		m.Collector.Emit(e)
		c.Close()
	}()
	switch service {
	case "ssh":
		m.handleSSH(c, e)
	case "http":
		m.handleHTTP(c, e)
	case "ftp":
		m.handleFTP(c, e)
	case "telnet":
		m.handleTelnet(c, e)
	case "mysql":
		m.handleMySQL(c, e)
	}
}

func (m *Manager) handleSSH(c net.Conn, base model.Event) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		e := base
		e.ID = newID()
		e.Type = "authentication_attempt"
		e.Username = meta.User()
		e.Result = "rejected"
		e.Payload = "[redacted]"
		m.Collector.Emit(e)
		return nil, fmt.Errorf("authentication rejected")
	}}
	config.AddHostKey(&sshSigner{key})
	ssh.NewServerConn(c, config)
}

type sshSigner struct{ key *rsa.PrivateKey }

func (s *sshSigner) PublicKey() ssh.PublicKey {
	pk, _ := ssh.NewSignerFromKey(s.key)
	return pk.PublicKey()
}
func (s *sshSigner) Sign(random io.Reader, data []byte) (*ssh.Signature, error) {
	pk, _ := ssh.NewSignerFromKey(s.key)
	return pk.Sign(random, data)
}

func (m *Manager) handleHTTP(c net.Conn, base model.Event) {
	rw := &httpConn{Conn: c}
	req, err := http.ReadRequest(bufio.NewReader(rw))
	if err != nil {
		return
	}
	e := base
	e.ID = newID()
	e.Type = "http_request"
	e.Result = req.Method + " " + req.URL.Path
	e.Payload = req.URL.RequestURI()
	m.Collector.Emit(e)
	fmt.Fprint(c, "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nContent-Length: 38\r\nConnection: close\r\n\r\n<html><body>Not Found</body></html>\r\n")
}

type httpConn struct{ net.Conn }

func (m *Manager) handleFTP(c net.Conn, base model.Event) {
	fmt.Fprint(c, "220 GoHoneypot FTP ready\r\n")
	sc := bufio.NewScanner(c)
	var user string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		cmd := strings.ToUpper(fields[0])
		if cmd == "USER" && len(fields) > 1 {
			user = strings.Join(fields[1:], " ")
			fmt.Fprint(c, "331 Password required\r\n")
			continue
		}
		if cmd == "PASS" {
			e := base
			e.ID = newID()
			e.Type = "authentication_attempt"
			e.Username = user
			e.Result = "rejected"
			e.Payload = "[redacted]"
			m.Collector.Emit(e)
			fmt.Fprint(c, "530 Login incorrect\r\n")
			continue
		}
		e := base
		e.ID = newID()
		e.Type = "command_received"
		e.Result = line
		m.Collector.Emit(e)
		fmt.Fprint(c, "500 Unknown command\r\n")
	}
}
func (m *Manager) handleTelnet(c net.Conn, base model.Event) {
	fmt.Fprint(c, "Login: ")
	sc := bufio.NewScanner(c)
	var user string
	if sc.Scan() {
		user = sc.Text()
		fmt.Fprint(c, "Password: ")
	}
	if sc.Scan() {
		e := base
		e.ID = newID()
		e.Type = "authentication_attempt"
		e.Username = user
		e.Result = "rejected"
		e.Payload = "[redacted]"
		m.Collector.Emit(e)
		fmt.Fprint(c, "\r\nLogin incorrect\r\n")
	}
}
func (m *Manager) handleMySQL(c net.Conn, base model.Event) {
	// Simulated server greeting; no packet contents or host filesystem are exposed.
	greeting := []byte{0x4a, 0x00, 0x00, 0x0a, '8', '0', '.', '0'}
	c.Write(greeting)
	b := make([]byte, 1024)
	if n, err := c.Read(b); err == nil && n > 0 {
		e := base
		e.ID = newID()
		e.Type = "protocol_violation"
		e.Result = "mysql_handshake_received"
		m.Collector.Emit(e)
	}
}
