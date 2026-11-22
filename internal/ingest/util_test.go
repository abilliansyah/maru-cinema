package ingest_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/ingest"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Inception (2010)", "inception-2010"},
		{"Spider-Man: Across the Spider-Verse", "spider-man-across-the-spider-verse"},
		{"  Hello   World!  ", "hello-world"},
		{"---multiple--hyphens---", "multiple-hyphens"},
		{"Special $#! Characters", "special-characters"},
	}

	for _, tt := range tests {
		got := ingest.Slugify(tt.input)
		if got != tt.expected {
			t.Errorf("Slugify(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestParseAnyInt(t *testing.T) {
	tests := []struct {
		input    any
		expected int
	}{
		{float64(142.0), 142},
		{int(90), 90},
		{"148 min", 148},
		{"runtime: 120", 120},
		{"invalid", 0},
		{nil, 0},
	}

	for _, tt := range tests {
		got := ingest.ParseAnyInt(tt.input)
		if got != tt.expected {
			t.Errorf("ParseAnyInt(%v) = %d; want %d", tt.input, got, tt.expected)
		}
	}
}

func TestFormatImagePath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/poster123.jpg", "https://image.tmdb.org/t/p/w500/poster123.jpg"},
		{"https://cdn.example.com/poster.jpg", "https://cdn.example.com/poster.jpg"},
		{"", ""},
		{"   ", ""},
	}

	for _, tt := range tests {
		got := ingest.FormatImagePath(tt.input)
		if got != tt.expected {
			t.Errorf("FormatImagePath(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestParseYear(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"2023-11-05", 2023},
		{"1999-03-31", 1999},
		{"2024", 2024},
		{"invalid", time.Now().Year()},
		{"", time.Now().Year()},
	}

	for _, tt := range tests {
		got := ingest.ParseYear(tt.input)
		if got != tt.expected {
			t.Errorf("ParseYear(%q) = %d; want %d", tt.input, got, tt.expected)
		}
	}
}

func TestSetBrowserHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	ingest.SetBrowserHeaders(req)

	if ua := req.Header.Get("User-Agent"); ua == "" {
		t.Error("expected User-Agent header to be set")
	}
	if dest := req.Header.Get("Sec-Fetch-Dest"); dest != "document" {
		t.Errorf("expected Sec-Fetch-Dest: document, got %q", dest)
	}
}
