package email

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type SMTPService struct {
	cfg SMTPConfig
}

func NewSMTPService(cfg SMTPConfig) *SMTPService {
	return &SMTPService{cfg: cfg}
}

func (s *SMTPService) SendEnvelope(to string, subject string, attachmentName string, attachment []byte) error {
	boundary := fmt.Sprintf("mixed-%d", time.Now().UnixNano())

	var buf bytes.Buffer

	writeMailHeaders(&buf, s.cfg.From, to, subject, boundary)
	writeTextPart(&buf, boundary, "Attached encrypted signed envelope")
	writeAttachmentPart(&buf, boundary, attachmentName, attachment)
	buf.WriteString("--" + boundary + "--\r\n")

	addr := net.JoinHostPort(s.cfg.Host, s.cfg.Port)

	var auth smtp.Auth

	if strings.TrimSpace(s.cfg.Username) != "" {
		auth = smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	}

	return smtp.SendMail(addr, auth, s.cfg.From, []string{to}, buf.Bytes())
}

func writeMailHeaders(buf *bytes.Buffer, from string, to string, subject string, boundary string) {
	buf.WriteString("From: " + from + "\r\n")
	buf.WriteString("To: " + to + "\r\n")
	buf.WriteString("Subject: " + subject + "\r\n")
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: multipart/mixed; boundary=" + boundary + "\r\n\r\n")
}

func writeTextPart(buf *bytes.Buffer, boundary string, body string) {
	buf.WriteString("--" + boundary + "\r\n")
	buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
	buf.WriteString(body + "\r\n\r\n")
}

func writeAttachmentPart(buf *bytes.Buffer, boundary string, attachmentName string, attachment []byte) {
	buf.WriteString("--" + boundary + "\r\n")
	buf.WriteString("Content-Type: application/json\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n")
	buf.WriteString("Content-Disposition: attachment; filename=\"" + attachmentName + "\"\r\n\r\n")

	encoded := base64.StdEncoding.EncodeToString(attachment)
	for len(encoded) > 76 {
		buf.WriteString(encoded[:76] + "\r\n")
		encoded = encoded[76:]
	}

	if len(encoded) > 0 {
		buf.WriteString(encoded + "\r\n")
	}
}
