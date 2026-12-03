// Package mailer sends HTML email through SMTP, matching the Java
// JavaMailSender configuration (SSL on 465, STARTTLS otherwise).
package mailer

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"bomaos-admin-api-go/internal/config"
)

type Mailer struct {
	Config config.MailConfig
}

func New(cfg config.MailConfig) *Mailer {
	return &Mailer{Config: cfg}
}

// SendHTML sends a UTF-8 HTML message.
func (m *Mailer) SendHTML(to []string, subject, html string) error {
	if m == nil || strings.TrimSpace(m.Config.Host) == "" {
		return fmt.Errorf("mail host is not configured")
	}
	host := m.Config.Host
	port := m.Config.Port
	if port == 0 {
		port = 465
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	var auth smtp.Auth
	if m.Config.Username != "" {
		auth = smtp.PlainAuth("", m.Config.Username, m.Config.Password, host)
	}
	message := buildMessage(m.Config.Username, to, subject, html)
	if port == 465 {
		return sendTLS(addr, host, auth, m.Config.Username, to, message)
	}
	client, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	return deliver(client, host, m.Config.Username, to, message)
}

func sendTLS(addr, host string, auth smtp.Auth, from string, to []string, message []byte) error {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", addr,
		&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	return deliver(client, host, from, to, message)
}

func deliver(client *smtp.Client, host, from string, to []string, message []byte) error {
	if from == "" {
		from = "noreply@" + host
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, recipient := range to {
		if strings.TrimSpace(recipient) == "" {
			continue
		}
		if err := client.Rcpt(strings.TrimSpace(recipient)); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(message); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func buildMessage(from string, to []string, subject, html string) []byte {
	if from == "" {
		from = "noreply@localhost"
	}
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + strings.Join(to, ",") + "\r\n")
	b.WriteString("Subject: " + encodeSubject(subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("\r\n")
	b.WriteString(html)
	return []byte(b.String())
}

func encodeSubject(subject string) string {
	// Encode non-ASCII subjects as RFC 2047 words, as JavaMail does.
	for _, r := range subject {
		if r > 127 {
			return mime.QEncoding.Encode("utf-8", subject)
		}
	}
	return subject
}
