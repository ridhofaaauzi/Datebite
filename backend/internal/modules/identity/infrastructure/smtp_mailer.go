package infrastructure

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"net/mail"
	"net/smtp"
)

// SMTPMailer sends real password reset emails via SMTP (multipart HTML + plain-text).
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
	boundary := "DATEBITE-MIME-BOUNDARY-982734"

	plainBody := fmt.Sprintf(
		"Halo %s,\r\n\r\nKami menerima permintaan untuk mereset password akun DateBite kamu.\r\nSilakan klik tautan berikut (berlaku 30 menit):\r\n%s\r\n\r\nJika kamu tidak meminta reset password, abaikan email ini.\r\n\r\nSalam hangat,\r\nTim DateBite — Less Thinking, More Eating.",
		fullName,
		resetURL,
	)

	safeName := html.EscapeString(fullName)
	safeURL := html.EscapeString(resetURL)

	htmlBody := fmt.Sprintf(`<!doctype html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Reset Password Akun DateBite</title>
</head>
<body style="margin:0;padding:0;background-color:#FFF8F2;font-family:'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#2B1F1B;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#FFF8F2;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:520px;background-color:#FFFFFF;border:1px solid #E8D7C8;border-radius:24px;overflow:hidden;box-shadow:0 6px 24px rgba(43,31,27,0.06);">
          <!-- Header -->
          <tr>
            <td style="background-color:#FF6B4A;padding:28px 32px;text-align:center;">
              <div style="display:inline-block;background-color:#FFFFFF;color:#FF6B4A;font-weight:800;font-size:18px;width:44px;height:44px;line-height:44px;border-radius:14px;margin-bottom:10px;">
                DB
              </div>
              <h1 style="margin:0;color:#FFFFFF;font-size:24px;font-weight:800;letter-spacing:-0.3px;">DateBite</h1>
              <p style="margin:4px 0 0;color:#FFE6DE;font-size:13px;font-weight:500;">Less Thinking, More Eating.</p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:32px;">
              <h2 style="margin:0 0 12px;font-size:20px;font-weight:800;color:#2B1F1B;">Reset Password Akunmu</h2>
              <p style="margin:0 0 16px;font-size:15px;line-height:1.6;color:#5C4B44;">
                Halo <strong>%s</strong>,
              </p>
              <p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#5C4B44;">
                Kami menerima permintaan untuk mengatur ulang password akun <strong>DateBite</strong> kamu. Klik tombol di bawah ini untuk membuat password baru:
              </p>

              <!-- CTA Button -->
              <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="margin:0 0 24px;">
                <tr>
                  <td align="center">
                    <a href="%s" style="display:inline-block;background-color:#FF6B4A;color:#FFFFFF;text-decoration:none;font-size:15px;font-weight:700;padding:14px 28px;border-radius:16px;">
                      Buat Password Baru
                    </a>
                  </td>
                </tr>
              </table>

              <!-- Notice Box -->
              <div style="background-color:#FFF0E8;border-radius:16px;padding:14px 16px;margin-bottom:24px;">
                <p style="margin:0;font-size:13px;line-height:1.5;color:#7C4A3B;">
                  <strong>Penting:</strong> Tautan ini hanya berlaku selama <strong>30 menit</strong> dan hanya dapat digunakan satu kali. Jika kamu tidak meminta reset password, kamu bisa mengabaikan email ini dengan aman.
                </p>
              </div>

              <!-- Fallback Link -->
              <p style="margin:0 0 6px;font-size:12px;color:#7C6A63;">
                Jika tombol di atas tidak berfungsi, salin dan tempel tautan berikut ke browser kamu:
              </p>
              <p style="margin:0;font-size:12px;line-height:1.5;word-break:break-all;background-color:#FFF8F2;border:1px solid #F0E2D6;border-radius:12px;padding:10px 12px;">
                <a href="%s" style="color:#FF6B4A;text-decoration:none;">%s</a>
              </p>
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="background-color:#FFF8F2;border-top:1px solid #F0E2D6;padding:18px 32px;text-align:center;">
              <p style="margin:0;font-size:12px;color:#7C6A63;">
                DateBite &middot; <em>Because every date deserves a delicious decision.</em>
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, safeName, safeURL, safeURL, safeURL)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: multipart/alternative; boundary=%q\r\n"+
			"\r\n"+
			"--%s\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"%s\r\n"+
			"\r\n"+
			"--%s\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n"+
			"\r\n"+
			"%s\r\n"+
			"\r\n"+
			"--%s--\r\n",
		m.from, toEmail, subject, boundary,
		boundary, plainBody,
		boundary, htmlBody,
		boundary,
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
