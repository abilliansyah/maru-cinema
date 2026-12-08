// Package mail implements transactional email delivery over SMTP.
package mail

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
)

const (
	subjectVerifyEmail           = "Verifikasi email akun MARU Anda"
	subjectPasswordReset         = "Atur ulang password MARU"
	subjectEmailChangeConfirm    = "Konfirmasi email baru akun MARU"
	subjectEmailChangedNotice    = "Email akun MARU Anda telah diubah"
	subjectPasswordChangedNotice = "Password akun MARU Anda telah diubah"
)

// Config configures the SMTP connection and default sender header.
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// SendFunc matches smtp.SendMail so tests can inject a fake transport.
type SendFunc func(addr string, a smtp.Auth, from string, to []string, msg []byte) error

// SMTPMailer sends transactional account emails via SMTP.
type SMTPMailer struct {
	cfg  Config
	send SendFunc
}

// NewSMTPMailer builds an SMTPMailer using net/smtp.SendMail.
func NewSMTPMailer(cfg Config) *SMTPMailer {
	return NewSMTPMailerWithSender(cfg, smtp.SendMail)
}

// NewSMTPMailerWithSender builds an SMTPMailer with a custom SendFunc.
func NewSMTPMailerWithSender(cfg Config, send SendFunc) *SMTPMailer {
	if send == nil {
		send = smtp.SendMail
	}
	return &SMTPMailer{cfg: cfg, send: send}
}

func (m *SMTPMailer) SendVerifyEmail(ctx context.Context, to, name, link string) error {
	textBody := fmt.Sprintf(
		"Halo %s,\n\nKlik tautan berikut untuk memverifikasi alamat email akun MARU Cinema Anda:\n%s\n\nJika Anda tidak mendaftar di MARU Cinema, abaikan email ini.\n",
		name, link,
	)
	htmlBody, err := renderHTML("verify_email.html", linkEmailData{Name: name, Link: link})
	if err != nil {
		return fmt.Errorf("render verify email template: %w", err)
	}
	return m.sendMultipart(ctx, to, subjectVerifyEmail, textBody, htmlBody)
}

func (m *SMTPMailer) SendPasswordReset(ctx context.Context, to, name, link string) error {
	textBody := fmt.Sprintf(
		"Halo %s,\n\nKlik tautan berikut untuk mengatur ulang password akun MARU Anda (berlaku selama 1 jam):\n%s\n\nJika Anda tidak meminta pengaturan ulang password, abaikan email ini.\n",
		name, link,
	)
	htmlBody, err := renderHTML("password_reset.html", linkEmailData{Name: name, Link: link})
	if err != nil {
		return fmt.Errorf("render password reset template: %w", err)
	}
	return m.sendMultipart(ctx, to, subjectPasswordReset, textBody, htmlBody)
}

func (m *SMTPMailer) SendEmailChangeConfirm(ctx context.Context, to, name, link string) error {
	textBody := fmt.Sprintf(
		"Halo %s,\n\nKlik tautan berikut untuk mengonfirmasi alamat email baru akun MARU Cinema Anda:\n%s\n\nJika Anda tidak meminta perubahan email, abaikan email ini.\n",
		name, link,
	)
	htmlBody, err := renderHTML("email_change_confirm.html", linkEmailData{Name: name, Link: link})
	if err != nil {
		return fmt.Errorf("render email change confirm template: %w", err)
	}
	return m.sendMultipart(ctx, to, subjectEmailChangeConfirm, textBody, htmlBody)
}

func (m *SMTPMailer) SendEmailChangedNotice(ctx context.Context, oldEmail, name, newEmail string) error {
	textBody := fmt.Sprintf(
		"Halo %s,\n\nAlamat email akun MARU Cinema Anda telah diubah menjadi %s.\nJika Anda tidak melakukan perubahan ini, segera amankan akun Anda.\n",
		name, newEmail,
	)
	htmlBody, err := renderHTML("email_changed_notice.html", emailChangedData{Name: name, NewEmail: newEmail})
	if err != nil {
		return fmt.Errorf("render email changed notice template: %w", err)
	}
	return m.sendMultipart(ctx, oldEmail, subjectEmailChangedNotice, textBody, htmlBody)
}

func (m *SMTPMailer) SendPasswordChangedNotice(ctx context.Context, to, name string) error {
	textBody := fmt.Sprintf(
		"Halo %s,\n\nPassword akun MARU Cinema Anda baru saja berhasil diubah.\nJika Anda tidak melakukan perubahan ini, segera atur ulang password Anda.\n",
		name,
	)
	htmlBody, err := renderHTML("password_changed_notice.html", noticeEmailData{Name: name})
	if err != nil {
		return fmt.Errorf("render password changed notice template: %w", err)
	}
	return m.sendMultipart(ctx, to, subjectPasswordChangedNotice, textBody, htmlBody)
}

func (m *SMTPMailer) sendMultipart(ctx context.Context, to, subject, textBody, htmlBody string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	msg, err := buildMultipartMessage(m.cfg.From, to, subject, textBody, htmlBody)
	if err != nil {
		return fmt.Errorf("build email message: %w", err)
	}

	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}

	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	envelopeFrom := extractEnvelopeAddress(m.cfg.From)
	return m.send(addr, auth, envelopeFrom, []string{sanitizeHeader(to)}, msg)
}

func buildMultipartMessage(from, to, subject, textBody, htmlBody string) ([]byte, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	boundary := mw.Boundary()

	textHeader := make(textproto.MIMEHeader)
	textHeader.Set("Content-Type", "text/plain; charset=UTF-8")
	textPart, err := mw.CreatePart(textHeader)
	if err != nil {
		return nil, err
	}
	if _, err := textPart.Write([]byte(textBody)); err != nil {
		return nil, err
	}

	htmlHeader := make(textproto.MIMEHeader)
	htmlHeader.Set("Content-Type", "text/html; charset=UTF-8")
	htmlPart, err := mw.CreatePart(htmlHeader)
	if err != nil {
		return nil, err
	}
	if _, err := htmlPart.Write([]byte(htmlBody)); err != nil {
		return nil, err
	}

	if err := mw.Close(); err != nil {
		return nil, err
	}

	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", sanitizeHeader(from))
	fmt.Fprintf(&msg, "To: %s\r\n", sanitizeHeader(to))
	fmt.Fprintf(&msg, "Subject: %s\r\n", sanitizeHeader(subject))
	fmt.Fprintf(&msg, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&msg, "Content-Type: multipart/alternative; boundary=%q\r\n", boundary)
	fmt.Fprintf(&msg, "\r\n")
	msg.Write(body.Bytes())

	return msg.Bytes(), nil
}

func extractEnvelopeAddress(from string) string {
	clean := sanitizeHeader(from)
	if parsed, err := netmail.ParseAddress(clean); err == nil && parsed.Address != "" {
		return parsed.Address
	}
	return clean
}

func sanitizeHeader(v string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(strings.TrimSpace(v))
}
