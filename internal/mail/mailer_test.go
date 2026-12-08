package mail_test

import (
	"context"
	"net/smtp"
	"strings"
	"testing"

	"github.com/abilliansyah/film-api/internal/mail"
	"github.com/abilliansyah/film-api/internal/service"
)

// Compile-time check that *mail.SMTPMailer implements service.AccountMailer.
var _ service.AccountMailer = (*mail.SMTPMailer)(nil)

type capturedSend struct {
	addr string
	auth smtp.Auth
	from string
	to   []string
	msg  string
}

func fakeSender(out *capturedSend) mail.SendFunc {
	return func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		out.addr = addr
		out.auth = a
		out.from = from
		out.to = append([]string(nil), to...)
		out.msg = string(msg)
		return nil
	}
}

func TestSMTPMailer_SendVerifyEmail(t *testing.T) {
	var got capturedSend
	m := mail.NewSMTPMailerWithSender(mail.Config{
		Host: "localhost",
		Port: 1025,
		From: "MARU Cinema <no-reply@maru.local>",
	}, fakeSender(&got))

	link := "http://localhost:3000/verifikasi-email?token=abc"
	err := m.SendVerifyEmail(context.Background(), "a@b.c", "Budi", link)
	if err != nil {
		t.Fatalf("SendVerifyEmail returned error: %v", err)
	}

	if got.addr != "localhost:1025" {
		t.Errorf("addr = %q, want %q", got.addr, "localhost:1025")
	}
	if got.auth != nil {
		t.Errorf("expected nil auth when Username is empty, got %#v", got.auth)
	}
	if got.from != "no-reply@maru.local" {
		t.Errorf("envelope from = %q, want %q", got.from, "no-reply@maru.local")
	}
	if len(got.to) != 1 || got.to[0] != "a@b.c" {
		t.Errorf("to = %v, want [a@b.c]", got.to)
	}

	checks := []string{
		"Subject: Verifikasi email akun MARU Anda",
		"multipart/alternative",
		link,
		"Budi",
		"text/plain",
		"text/html",
		"#0b0c0f",
		"#14181c",
		"#e11d48",
	}
	for _, want := range checks {
		if !strings.Contains(got.msg, want) {
			t.Errorf("message missing %q\nfull message:\n%s", want, got.msg)
		}
	}
}

func TestSMTPMailer_EscapesName(t *testing.T) {
	var got capturedSend
	m := mail.NewSMTPMailerWithSender(mail.Config{
		Host: "localhost",
		Port: 1025,
		From: "MARU Cinema <no-reply@maru.local>",
	}, fakeSender(&got))

	err := m.SendVerifyEmail(context.Background(), "a@b.c", "<script>alert(1)</script>", "http://localhost:3000/verifikasi-email?token=xyz")
	if err != nil {
		t.Fatalf("SendVerifyEmail returned error: %v", err)
	}

	htmlIdx := strings.Index(got.msg, "Content-Type: text/html")
	if htmlIdx == -1 {
		t.Fatalf("expected text/html part in message:\n%s", got.msg)
	}
	htmlPart := got.msg[htmlIdx:]
	if strings.Contains(htmlPart, "<script>") {
		t.Errorf("HTML part must not contain unescaped <script>:\n%s", htmlPart)
	}
	if !strings.Contains(htmlPart, "&lt;script&gt;") {
		t.Errorf("HTML part must contain HTML-escaped name &lt;script&gt;:\n%s", htmlPart)
	}
}

func TestSMTPMailer_AllTemplatesAndAuth(t *testing.T) {
	var got capturedSend
	m := mail.NewSMTPMailerWithSender(mail.Config{
		Host:     "smtp.example.com",
		Port:     587,
		Username: "mailer",
		Password: "secret",
		From:     "MARU Cinema <no-reply@maru.local>",
	}, fakeSender(&got))

	t.Run("SendPasswordReset", func(t *testing.T) {
		got = capturedSend{}
		link := "http://localhost:3000/atur-ulang-password?token=rst1"
		if err := m.SendPasswordReset(context.Background(), "u@example.com", "Siti", link); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.addr != "smtp.example.com:587" {
			t.Errorf("addr = %q, want smtp.example.com:587", got.addr)
		}
		if got.auth == nil {
			t.Error("expected non-nil smtp.Auth when Username is set")
		}
		for _, want := range []string{"Subject: Atur ulang password MARU", link, "Siti", "1 jam"} {
			if !strings.Contains(got.msg, want) {
				t.Errorf("message missing %q", want)
			}
		}
	})

	t.Run("SendEmailChangeConfirm", func(t *testing.T) {
		got = capturedSend{}
		link := "http://localhost:3000/konfirmasi-email?token=chg1"
		if err := m.SendEmailChangeConfirm(context.Background(), "new@example.com", "Siti", link); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{"Subject: Konfirmasi email baru akun MARU", link, "Siti"} {
			if !strings.Contains(got.msg, want) {
				t.Errorf("message missing %q", want)
			}
		}
	})

	t.Run("SendEmailChangedNotice", func(t *testing.T) {
		got = capturedSend{}
		if err := m.SendEmailChangedNotice(context.Background(), "old@example.com", "Siti", "new@example.com"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got.to) != 1 || got.to[0] != "old@example.com" {
			t.Errorf("to = %v, want [old@example.com]", got.to)
		}
		for _, want := range []string{"Subject: Email akun MARU Anda telah diubah", "Siti", "new@example.com"} {
			if !strings.Contains(got.msg, want) {
				t.Errorf("message missing %q", want)
			}
		}
	})

	t.Run("SendPasswordChangedNotice", func(t *testing.T) {
		got = capturedSend{}
		if err := m.SendPasswordChangedNotice(context.Background(), "u@example.com", "Siti"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{"Subject: Password akun MARU Anda telah diubah", "Siti"} {
			if !strings.Contains(got.msg, want) {
				t.Errorf("message missing %q", want)
			}
		}
	})
}
