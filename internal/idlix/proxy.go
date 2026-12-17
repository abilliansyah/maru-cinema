package idlix

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/abilliansyah/film-api/internal/ingest"
)

// NewProxiedHTTPClient returns a browser-like HTTP client routed through proxyURL
// for external hosts while bypassing local and Railway private networking hosts.
func NewProxiedHTTPClient(rawProxyURL string) (*http.Client, error) {
	base := ingest.NewBrowserClient()
	trimmed := strings.TrimSpace(rawProxyURL)
	if trimmed == "" {
		return base, nil
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid IDLIX proxy URL: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid IDLIX proxy URL: scheme and host are required")
	}

	var transport *http.Transport
	if t, ok := base.Transport.(*http.Transport); ok && t != nil {
		transport = t.Clone()
	} else {
		transport = http.DefaultTransport.(*http.Transport).Clone()
	}

	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		host := strings.ToLower(req.URL.Hostname())
		if host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".railway.internal") {
			return nil, nil
		}
		return parsed, nil
	}

	base.Transport = transport
	return base, nil
}