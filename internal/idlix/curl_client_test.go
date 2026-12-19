package idlix

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestParseCurlHTTPResponse_ProxyAndRedirect(t *testing.T) {
	raw := strings.Join([]string{
		"HTTP/1.1 200 Connection established",
		"",
		"HTTP/1.1 301 Moved Permanently",
		"Location: https://z4.idlixku.com/api/movies?page=1",
		"",
		"HTTP/2 200 ",
		"Content-Type: application/json",
		"Content-Encoding: gzip",
		"CF-Ray: abc123-SIN",
		"Server: cloudflare",
		"",
		`{"movies":[{"id":"m1"}]}`,
	}, "\r\n")

	req, _ := http.NewRequest(http.MethodGet, "https://z4.idlixku.com/api/movies?page=1", nil)
	resp, err := parseCurlHTTPResponse([]byte(raw), req)
	if err != nil {
		t.Fatalf("parseCurlHTTPResponse error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("CF-Ray") != "abc123-SIN" {
		t.Errorf("CF-Ray = %q, want abc123-SIN", resp.Header.Get("CF-Ray"))
	}
	if resp.Header.Get("Content-Encoding") != "" {
		t.Errorf("expected Content-Encoding stripped after --compressed, got %q", resp.Header.Get("Content-Encoding"))
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != `{"movies":[{"id":"m1"}]}` {
		t.Errorf("body = %q", string(body))
	}
}

func TestBuildCurlConfig_ProxyAndCookieEscaping(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://z4.idlixku.com/api/movies?page=1", nil)
	req.Header.Set("User-Agent", `Mozilla/5.0 "Test"`)
	req.Header.Set("Cookie", "cf_clearance=abc=123; session=xyz")
	proxyURL, _ := url.Parse("http://user:pass@proxy.example.com:8080")

	cfg := buildCurlConfig(req, proxyURL)
	if !strings.Contains(cfg, `proxy = "http://user:pass@proxy.example.com:8080"`) {
		t.Errorf("expected proxy in config, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, `header = "Cookie: cf_clearance=abc=123; session=xyz"`) {
		t.Errorf("expected Cookie header in config, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, `header = "User-Agent: Mozilla/5.0 \"Test\""`) {
		t.Errorf("expected escaped User-Agent in config, got:\n%s", cfg)
	}

	localReq, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:8080/health", nil)
	localCfg := buildCurlConfig(localReq, proxyURL)
	if strings.Contains(localCfg, "proxy =") {
		t.Errorf("expected localhost to bypass proxy, got:\n%s", localCfg)
	}
}

func TestCurlRoundTripper_ExecPostAndErrorRedaction(t *testing.T) {
	var capturedArgs []string
	var capturedBody string

	rt := &CurlRoundTripper{
		Binary: "curl",
		execFn: func(_ context.Context, _ string, args []string, stdin io.Reader) ([]byte, []byte, error) {
			capturedArgs = args
			if stdin != nil {
				b, _ := io.ReadAll(stdin)
				capturedBody = string(b)
			}
			out := "HTTP/2 200 \r\nContent-Type: application/json\r\n\r\n{\"ok\":true}"
			return []byte(out), nil, nil
		},
	}

	req, _ := http.NewRequest(http.MethodPost, "https://z4.idlixku.com/api/watch/session/claim", strings.NewReader(`{"gateToken":"gt-1"}`))
	req.Header.Set("Cookie", "cf_clearance=secret-cookie-value")

	client := &http.Client{Transport: rt}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("client.Do error: %v", err)
	}
	defer resp.Body.Close()

	for _, arg := range capturedArgs {
		if strings.Contains(arg, "secret-cookie-value") {
			t.Fatalf("cookie value leaked into CLI arg: %q", arg)
		}
	}
	if capturedBody != `{"gateToken":"gt-1"}` {
		t.Errorf("stdin body = %q, want %q", capturedBody, `{"gateToken":"gt-1"}`)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}
