package infrastructure

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"net/smtp"
)

// SMTPMailer sends real password reset emails via SMTP when configured.
type SMTPMailer struct {
	host string
	port int
	user string
	pass string
	from string
}

func NewSMTPMailer(host string, port int, user, pass, from string) *SMTPMailer {
	return &SMTPMailer{
		host: host,
		port: port,
		user: user,
		pass: pass,
		from: from,
	}
}

func (m *SMTPMailer) IsLiveSMTP() bool { return true }

func (m *SMTPMailer) SendPasswordReset(_ context.Context, toEmail, fullName, resetURL string) error {
	addr := fmt.Sprintf("%s:%d", m.host, m.port)
	var auth smtp.Auth
	if m.user != "" || m.pass != "" {
		auth = smtp.PlainAuth("", m.user, m.pass, m.host)
	}

	subject := "Reset Password Akun DateBite"
	body := fmt.Sprintf(
		"Halo %s,\r\n\r\nKami menerima permintaan untuk mereset password akun DateBite kamu.\r\nSilakan klik tautan berikut (berlaku 30 menit):\r\n%s\r\n\r\nJika kamu tidak meminta reset password, abaikan email ini.\r\n\r\nSalam hangat,\r\nTim DateBite",
		fullName,
		resetURL,
	)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		m.from, toEmail, subject, body,
	))

	envelopeFrom := m.from
	if parsed, err := mail.ParseAddress(m.from); err == nil && parsed.Address != "" {
		envelopeFrom = parsed.Address
	}

	if err := smtp.SendMail(addr, auth, envelopeFrom, []string{toEmail}, msg); err != nil {
		return fmt.Errorf("send smtp email: %w", err)
	}
	return nil
}

// LogMailer prints password reset links to server logs when SMTP is not configured (local development).
type LogMailer struct {
	log *slog.Logger
}

func NewLogMailer(log *slog.Logger) *LogMailer {
	return &LogMailer{log: log}
}

func (m *LogMailer) IsLiveSMTP() bool { return false }

func (m *LogMailer) SendPasswordReset(_ context.Context, toEmail, fullName, resetURL string) error {
	if m.log != nil {
		m.log.Info("password reset link (SMTP not configured)",
			"to", toEmail,
			"name", fullName,
			"reset_url", resetURL,
		)
	}
	return nil
}
