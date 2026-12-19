package idlix

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

// ParseCookieString parses cookie header string into []*http.Cookie.
// Format: "cookie1=value1; cookie2=value2; cookie3=value3"
func ParseCookieString(cookieStr string, targetURL *url.URL) []*http.Cookie {
	var cookies []*http.Cookie
	host := ""
	isHTTPS := false
	if targetURL != nil {
		host = targetURL.Hostname()
		isHTTPS = strings.EqualFold(targetURL.Scheme, "https")
	}
	useDomainAttr := host != "" && net.ParseIP(host) == nil && strings.Contains(host, ".")

	parts := strings.Split(cookieStr, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			name := strings.TrimSpace(kv[0])
			if name == "" {
				continue
			}
			domain := ""
			if useDomainAttr && !strings.HasPrefix(name, "__Host-") {
				domain = host
			}
			cookies = append(cookies, &http.Cookie{
				Name:   name,
				Value:  strings.TrimSpace(kv[1]),
				Path:   "/",
				Domain: domain,
				Secure: isHTTPS && (strings.HasPrefix(name, "__Host-") || strings.HasPrefix(name, "__Secure-")),
			})
		}
	}
	return cookies
}

// extractCookieNames returns parsed cookie key names without exposing values.
func extractCookieNames(cookieStr string) []string {
	parsed := ParseCookieString(cookieStr, nil)
	names := make([]string, 0, len(parsed))
	for _, c := range parsed {
		names = append(names, c.Name)
	}
	return names
}
