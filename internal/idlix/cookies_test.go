package idlix_test

import (
	"net/http/cookiejar"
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

func TestParseCookieString_WorksWithCookieJarOnIPPortAndHostPrefix(t *testing.T) {
	ipURL, _ := url.Parse("http://127.0.0.1:54321")
	jar, _ := cookiejar.New(nil)
	jar.SetCookies(ipURL, idlix.ParseCookieString("cf_clearance=good; session=ok", ipURL))
	if got := len(jar.Cookies(ipURL)); got != 2 {
		t.Fatalf("cookiejar on IP:port stored %d cookies, want 2", got)
	}

	httpsURL, _ := url.Parse("https://z4.idlixku.com:8443")
	jar2, _ := cookiejar.New(nil)
	parsed := idlix.ParseCookieString("__Host-csrf=tok1; session=tok2", httpsURL)
	if parsed[0].Domain != "" || !parsed[0].Secure {
		t.Errorf("__Host- cookie should have empty Domain and Secure=true, got Domain=%q Secure=%v", parsed[0].Domain, parsed[0].Secure)
	}
	if parsed[1].Domain != "z4.idlixku.com" {
		t.Errorf("regular cookie Domain = %q, want z4.idlixku.com", parsed[1].Domain)
	}
	jar2.SetCookies(httpsURL, parsed)
	if got := len(jar2.Cookies(httpsURL)); got != 2 {
		t.Fatalf("cookiejar on https domain:port stored %d cookies, want 2", got)
	}
}
