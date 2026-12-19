package idlix

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const defaultCurlTimeout = 30 * time.Second

// CurlRoundTripper executes HTTP requests via the system curl binary so that
// upstream requests use curl's TLS/HTTP2 stack while preserving Go http.Client
// cookie jars, headers, and optional proxy routing.
type CurlRoundTripper struct {
	Binary         string
	ProxyURL       *url.URL
	DefaultTimeout time.Duration
	execFn         func(ctx context.Context, binary string, args []string, stdin io.Reader) ([]byte, []byte, error)
}

// NewCurlHTTPClient constructs an *http.Client backed by CurlRoundTripper.
// Returns an error if the curl binary is not found or rawProxyURL is invalid.
func NewCurlHTTPClient(rawProxyURL string) (*http.Client, error) {
	bin, err := exec.LookPath("curl")
	if err != nil {
		return nil, fmt.Errorf("curl binary not found: %w", err)
	}

	var parsedProxy *url.URL
	if trimmed := strings.TrimSpace(rawProxyURL); trimmed != "" {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid IDLIX proxy URL: %w", err)
		}
		if parsed.Scheme == "" || parsed.Host == "" {
			return nil, fmt.Errorf("invalid IDLIX proxy URL: scheme and host are required")
		}
		parsedProxy = parsed
	}

	return &http.Client{
		Timeout: 45 * time.Second,
		Transport: &CurlRoundTripper{
			Binary:         bin,
			ProxyURL:       parsedProxy,
			DefaultTimeout: defaultCurlTimeout,
		},
	}, nil
}

// RoundTrip implements http.RoundTripper using curl -sS -i -L.
// Sensitive headers (such as Cookie) and proxy credentials are passed via a
// 0600 temporary config file (-K) and never logged or placed in CLI arguments.
func (t *CurlRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, errors.New("curl roundtrip: nil request or URL")
	}

	binary := t.Binary
	if binary == "" {
		binary = "curl"
	}

	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("curl roundtrip: reading request body: %w", err)
		}
	}

	cfgContent := buildCurlConfig(req, t.ProxyURL)
	cfgFile, err := os.CreateTemp("", "maru-curl-*.cfg")
	if err != nil {
		return nil, fmt.Errorf("curl roundtrip: creating config file: %w", err)
	}
	cfgPath := cfgFile.Name()
	defer os.Remove(cfgPath)

	if err := cfgFile.Chmod(0o600); err != nil {
		_ = cfgFile.Close()
		return nil, fmt.Errorf("curl roundtrip: securing config file: %w", err)
	}
	if _, err := cfgFile.WriteString(cfgContent); err != nil {
		_ = cfgFile.Close()
		return nil, fmt.Errorf("curl roundtrip: writing config file: %w", err)
	}
	if err := cfgFile.Close(); err != nil {
		return nil, fmt.Errorf("curl roundtrip: closing config file: %w", err)
	}

	maxTimeSec := t.maxTimeSeconds(req.Context())
	args := []string{
		"-sS",
		"-i",
		"-L",
		"--compressed",
		"--max-time", strconv.Itoa(maxTimeSec),
		"-X", req.Method,
		"-K", cfgPath,
	}

	var stdin io.Reader
	if len(bodyBytes) > 0 {
		args = append(args, "--data-binary", "@-")
		stdin = bytes.NewReader(bodyBytes)
	}

	execRunner := t.execFn
	if execRunner == nil {
		execRunner = runCurlCommand
	}

	stdout, stderr, err := execRunner(req.Context(), binary, args, stdin)
	if err != nil {
		errMsg := strings.TrimSpace(string(stderr))
		if errMsg != "" {
			return nil, fmt.Errorf("curl %s %s failed: %s (%w)", req.Method, req.URL.Redacted(), errMsg, err)
		}
		return nil, fmt.Errorf("curl %s %s failed: %w", req.Method, req.URL.Redacted(), err)
	}

	return parseCurlHTTPResponse(stdout, req)
}

func (t *CurlRoundTripper) maxTimeSeconds(ctx context.Context) int {
	timeout := t.DefaultTimeout
	if timeout <= 0 {
		timeout = defaultCurlTimeout
	}
	if ctx != nil {
		if deadline, ok := ctx.Deadline(); ok {
			remaining := time.Until(deadline)
			if remaining > 0 && remaining < timeout {
				timeout = remaining
			} else if remaining <= 0 {
				return 1
			}
		}
	}
	sec := int(timeout.Seconds())
	if sec < 1 {
		return 1
	}
	return sec
}

func runCurlCommand(ctx context.Context, binary string, args []string, stdin io.Reader) ([]byte, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

func shouldBypassProxy(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "localhost" || h == "127.0.0.1" || h == "::1" || strings.HasSuffix(h, ".railway.internal")
}

func buildCurlConfig(req *http.Request, proxyURL *url.URL) string {
	var b strings.Builder
	b.WriteString("url = \"")
	b.WriteString(escapeCurlConfigValue(req.URL.String()))
	b.WriteString("\"\n")

	if proxyURL != nil && !shouldBypassProxy(req.URL.Hostname()) {
		b.WriteString("proxy = \"")
		b.WriteString(escapeCurlConfigValue(proxyURL.String()))
		b.WriteString("\"\n")
	}

	for name, vals := range req.Header {
		for _, v := range vals {
			b.WriteString("header = \"")
			b.WriteString(escapeCurlConfigValue(name + ": " + v))
			b.WriteString("\"\n")
		}
	}
	return b.String()
}

func escapeCurlConfigValue(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// parseCurlHTTPResponse parses one or more HTTP response header blocks produced by
// `curl -i -L` (including proxy CONNECT and 3xx redirects) and returns the final *http.Response.
func parseCurlHTTPResponse(raw []byte, req *http.Request) (*http.Response, error) {
	rest := raw
	var lastHeaderBlock []byte
	var found bool

	for bytes.HasPrefix(rest, []byte("HTTP/")) {
		idx, sepLen := findHeaderEnd(rest)
		if idx < 0 {
			break
		}
		lastHeaderBlock = rest[:idx]
		rest = rest[idx+sepLen:]
		found = true
	}

	if !found {
		return nil, errors.New("curl roundtrip: no HTTP response header found in output")
	}

	lines := splitHeaderLines(string(lastHeaderBlock))
	if len(lines) == 0 {
		return nil, errors.New("curl roundtrip: empty HTTP status line")
	}

	proto, statusCode, statusText, err := parseStatusLine(lines[0])
	if err != nil {
		return nil, err
	}

	hdr := make(http.Header)
	for _, line := range lines[1:] {
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:colon])
		val := strings.TrimSpace(line[colon+1:])
		if key != "" {
			hdr.Add(key, val)
		}
	}

	// curl --compressed already decoded the payload before writing to stdout.
	hdr.Del("Content-Encoding")
	hdr.Del("Content-Length")

	return &http.Response{
		Status:        fmt.Sprintf("%d %s", statusCode, statusText),
		StatusCode:    statusCode,
		Proto:         proto,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        hdr,
		Body:          io.NopCloser(bytes.NewReader(rest)),
		ContentLength: int64(len(rest)),
		Request:       req,
	}, nil
}

func findHeaderEnd(b []byte) (idx int, sepLen int) {
	crlf := bytes.Index(b, []byte("\r\n\r\n"))
	lf := bytes.Index(b, []byte("\n\n"))
	switch {
	case crlf >= 0 && (lf < 0 || crlf < lf):
		return crlf, 4
	case lf >= 0:
		return lf, 2
	default:
		return -1, 0
	}
}

func splitHeaderLines(block string) []string {
	block = strings.ReplaceAll(block, "\r\n", "\n")
	rawLines := strings.Split(block, "\n")
	out := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func parseStatusLine(line string) (proto string, code int, reason string, err error) {
	parts := strings.SplitN(strings.TrimSpace(line), " ", 3)
	if len(parts) < 2 {
		return "", 0, "", fmt.Errorf("curl roundtrip: malformed status line %q", line)
	}
	code, err = strconv.Atoi(parts[1])
	if err != nil {
		return "", 0, "", fmt.Errorf("curl roundtrip: invalid status code in %q: %w", line, err)
	}
	if len(parts) == 3 {
		reason = parts[2]
	}
	if reason == "" {
		reason = http.StatusText(code)
	}
	return parts[0], code, reason, nil
}
