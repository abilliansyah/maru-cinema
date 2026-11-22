// Package ingest provides shared utilities, parsers, and normalization logic for media ingestion.
package ingest

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Slugify converts an arbitrary string into a URL-friendly lowercase slug.
func Slugify(s string) string {
	s = strings.ToLower(s)
	reg := regexp.MustCompile("[^a-z0-9]+")
	s = reg.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// ParseAnyInt extracts an integer from float64, int, or string representations.
func ParseAnyInt(v any) int {
	switch val := v.(type) {
	case float64:
		return int(val)
	case int:
		return val
	case string:
		re := regexp.MustCompile(`\d+`)
		match := re.FindString(val)
		if match != "" {
			n, _ := strconv.Atoi(match)
			return n
		}
	}
	return 0
}

// FormatImagePath ensures an image path is a full URL, prepending the TMDB CDN prefix if relative.
func FormatImagePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	return "https://image.tmdb.org/t/p/w500" + path
}

// ParseYear extracts a 4-digit release year from a date string (YYYY-MM-DD or YYYY).
func ParseYear(dateStr string) int {
	if dateStr == "" {
		return time.Now().Year()
	}
	parts := strings.Split(dateStr, "-")
	if len(parts) > 0 {
		if y, err := strconv.Atoi(parts[0]); err == nil && y > 1900 {
			return y
		}
	}
	return time.Now().Year()
}

// SetBrowserHeaders sets standard browser headers on an outgoing request to bypass basic anti-scraping filters.
func SetBrowserHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Sec-Ch-Ua", `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
}

// NewBrowserClient constructs an HTTP client configured with appropriate timeouts for web scraping.
func NewBrowserClient() *http.Client {
	return &http.Client{
		Timeout: 25 * time.Second,
	}
}
