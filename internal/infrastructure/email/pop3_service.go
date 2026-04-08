package email

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strconv"
	"strings"
)

const pop3OKPrefix = "+OK"

type POP3Config struct {
	Host     string
	Port     string
	Username string
	Password string
	UseTLS   bool
}

type POP3Service struct {
	cfg POP3Config
}

func NewPOP3Service(cfg POP3Config) *POP3Service {
	return &POP3Service{cfg: cfg}
}

func (p *POP3Service) FetchRawMessages(limit int, deleteFromServer bool) ([][]byte, error) {
	conn, err := p.dial()
	if err != nil {
		return nil, err
	}

	tp := textproto.NewConn(conn)
	defer func() {
		_ = tp.Close()
	}()

	greeting, err := tp.ReadLine()
	if err != nil {
		return nil, err
	}

	if !strings.HasPrefix(greeting, pop3OKPrefix) {
		return nil, fmt.Errorf("pop3 greeting error: %s", greeting)
	}

	if err := p.expectOK(tp, "USER "+p.cfg.Username); err != nil {
		return nil, err
	}

	if err := p.expectOK(tp, "PASS "+p.cfg.Password); err != nil {
		return nil, err
	}

	count, err := readMessageCount(tp)
	if err != nil {
		return nil, err
	}

	if limit > 0 && limit < count {
		count = limit
	}

	messages := make([][]byte, 0, count)

	for i := 1; i <= count; i++ {
		data, err := readMessage(tp, i)
		if err != nil {
			return nil, err
		}

		messages = append(messages, bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n")))

		if deleteFromServer {
			if err := p.expectOK(tp, fmt.Sprintf("DELE %d", i)); err != nil {
				return nil, err
			}
		}
	}

	if err := p.expectOK(tp, "QUIT"); err != nil {
		return nil, err
	}

	return messages, nil
}

func (p *POP3Service) expectOK(tp *textproto.Conn, cmd string) error {
	if err := tp.PrintfLine("%s", cmd); err != nil {
		return err
	}

	line, err := tp.ReadLine()
	if err != nil {
		return err
	}

	if !strings.HasPrefix(line, pop3OKPrefix) {
		return fmt.Errorf("pop3 command failed: %s", line)
	}

	return nil
}

func readMessageCount(tp *textproto.Conn) (int, error) {
	if err := tp.PrintfLine("STAT"); err != nil {
		return 0, err
	}

	line, err := tp.ReadLine()
	if err != nil {
		return 0, err
	}

	if !strings.HasPrefix(line, pop3OKPrefix) {
		return 0, fmt.Errorf("pop3 stat error: %s", line)
	}

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0, nil
	}

	count, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("parse pop3 message count: %w", err)
	}

	return count, nil
}

func readMessage(tp *textproto.Conn, index int) ([]byte, error) {
	if err := tp.PrintfLine("RETR %d", index); err != nil {
		return nil, err
	}

	status, err := tp.ReadLine()
	if err != nil {
		return nil, err
	}

	if !strings.HasPrefix(status, pop3OKPrefix) {
		return nil, fmt.Errorf("pop3 retr error: %s", status)
	}

	data, err := io.ReadAll(tp.DotReader())
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (p *POP3Service) dial() (net.Conn, error) {
	addr := net.JoinHostPort(p.cfg.Host, p.cfg.Port)
	if p.cfg.UseTLS {
		return tls.Dial("tcp", addr, &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: p.cfg.Host,
		})
	}

	return net.Dial("tcp", addr)
}
