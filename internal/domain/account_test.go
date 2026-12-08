package domain_test

import (
	"errors"
	"testing"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestValidatePassword(t *testing.T) {
	cases := map[string]error{
		"":            domain.ErrWeakPassword,
		"  1234567  ": domain.ErrWeakPassword,
		"12345678":    nil,
		"  abcdefgh ": nil,
	}
	for in, want := range cases {
		if got := domain.ValidatePassword(in); !errors.Is(got, want) && !(got == nil && want == nil) {
			t.Errorf("ValidatePassword(%q) = %v, want %v", in, got, want)
		}
	}
}
