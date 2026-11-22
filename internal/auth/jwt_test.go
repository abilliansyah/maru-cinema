package auth_test

import (
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/auth"
)

func TestJWTIssuer_IssueAndVerify(t *testing.T) {
	secret := "test-secret-key-32-chars-long-123456"
	issuer := auth.NewJWTIssuer(secret, time.Hour)

	userID := int64(42)
	token, err := issuer.Issue(userID)
	if err != nil {
		t.Fatalf("Issue() failed: %v", err)
	}
	if token == "" {
		t.Fatal("Issue() returned empty token")
	}

	gotID, err := issuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify() failed: %v", err)
	}
	if gotID != userID {
		t.Errorf("Verify() = %d, want %d", gotID, userID)
	}
}

func TestJWTIssuer_ExpiredToken(t *testing.T) {
	secret := "test-secret-key-32-chars-long-123456"
	issuer := auth.NewJWTIssuer(secret, -time.Minute) // Already expired

	token, err := issuer.Issue(42)
	if err != nil {
		t.Fatalf("Issue() failed: %v", err)
	}

	_, err = issuer.Verify(token)
	if err == nil {
		t.Fatal("Verify() expected error for expired token, got nil")
	}
}

func TestJWTIssuer_InvalidToken(t *testing.T) {
	secret := "test-secret-key-32-chars-long-123456"
	issuer := auth.NewJWTIssuer(secret, time.Hour)

	tests := []struct {
		name  string
		token string
	}{
		{"empty token", ""},
		{"garbage string", "not.a.token"},
		{"tampered signature", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIn0.invalidsignature"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := issuer.Verify(tt.token)
			if err == nil {
				t.Errorf("Verify(%q) expected error, got nil", tt.token)
			}
		})
	}
}
