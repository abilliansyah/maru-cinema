package idlix

import (
	"net/http"
	"net/url"
	"strings"
)

// ParseCookieString parses cookie header string into []*http.Cookie.
// Format: "cookie1=value1; cookie2=value2; cookie3=value3"
func ParseCookieString(cookieStr string, targetURL *url.URL) []*http.Cookie {
	var cookies []*http.Cookie
	parts := strings.Split(cookieStr, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			cookies = append(cookies, &http.Cookie{
				Name:   strings.TrimSpace(kv[0]),
				Value:  strings.TrimSpace(kv[1]),
				Path:   "/",
				Domain: targetURL.Host,
			})
		}
	}
	return cookies
}
