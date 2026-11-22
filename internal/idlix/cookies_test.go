package idlix_test

import (
	"net/url"
	"testing"

	"github.com/abilliansyah/film-api/internal/idlix"
)

func TestParseCookieString(t *testing.T) {
	u, _ := url.Parse("https://z2.idlixku.com")

	tests := []struct {
		name        string
		cookieStr   string
		expectCount int
		checkName   string
		checkValue  string
	}{
		{
			name:        "multiple cookies parsed",
			cookieStr:   "session_id=abc123xyz; token=sec456",
			expectCount: 2,
			checkName:   "session_id",
			checkValue:  "abc123xyz",
		},
		{
			name:        "trailing and leading semicolons and spaces",
			cookieStr:   "  ; user=john ;  role=admin ; ",
			expectCount: 2,
			checkName:   "user",
			checkValue:  "john",
		},
		{
			name:        "empty string",
			cookieStr:   "",
			expectCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cookies := idlix.ParseCookieString(tt.cookieStr, u)
			if len(cookies) != tt.expectCount {
				t.Fatalf("expected %d cookies, got %d", tt.expectCount, len(cookies))
			}
			if tt.checkName != "" {
				var found bool
				for _, c := range cookies {
					if c.Name == tt.checkName && c.Value == tt.checkValue {
						found = true
						if c.Domain != "z2.idlixku.com" {
							t.Errorf("expected domain z2.idlixku.com, got %s", c.Domain)
						}
						break
					}
				}
				if !found {
					t.Errorf("cookie %s=%s not found in results", tt.checkName, tt.checkValue)
				}
			}
		})
	}
}
