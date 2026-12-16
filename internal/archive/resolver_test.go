package archive

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestExtractIdentifier(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"his_girl_friday", "his_girl_friday", true},
		{"https://archive.org/details/his_girl_friday", "his_girl_friday", true},
		{"https://archive.org/details/his_girl_friday/", "his_girl_friday", true},
		{"https://archive.org/download/night_of_the_living_dead/file.mp4", "night_of_the_living_dead", true},
		{"archive://charlie_chaplin_film_fest", "charlie_chaplin_film_fest", true},
		{"https://example.com/details/his_girl_friday", "", false},
		{"../etc/passwd", "", false},
		{"", "", false},
	}

	for _, tc := range cases {
		got, ok := ExtractIdentifier(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ExtractIdentifier(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestIsArchiveReference(t *testing.T) {
	if !IsArchiveReference("https://archive.org/details/his_girl_friday") {
		t.Fatal("expected archive.org/details URL to be recognized")
	}
	if !IsArchiveReference("archive://his_girl_friday") {
		t.Fatal("expected archive:// URI to be recognized")
	}
	if IsArchiveReference("https://archive.org/download/his_girl_friday/his_girl_friday.mp4") {
		t.Fatal("direct download MP4 URL should not be treated as a details reference")
	}
	if IsArchiveReference("https://cdn.example.com/movie.mp4") {
		t.Fatal("unrelated URL should not be treated as archive reference")
	}
}

func TestResolveStreamPicksBestMP4AndCaches(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if r.URL.Path != "/metadata/his_girl_friday" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"metadata": {"title": "His Girl Friday"},
			"files": [
				{"name": "his_girl_friday_512kb.mp4", "format": "512Kb MPEG4", "size": "401207987"},
				{"name": "his_girl_friday.mp4", "format": "h.264", "size": "575274912"},
				{"name": "his_girl_friday.asr.srt", "format": "SubRip", "size": "131456"},
				{"name": "his_girl_friday.en.vtt", "format": "WebVTT", "size": "120000"}
			]
		}`))
	}))
	defer srv.Close()

	res := NewResolver()
	res.SetBaseURL(srv.URL)
	res.SetHTTPClient(srv.Client())

	info, err := res.ResolveStream(context.Background(), "https://archive.org/details/his_girl_friday")
	if err != nil {
		t.Fatalf("ResolveStream failed: %v", err)
	}
	wantURL := srv.URL + "/download/his_girl_friday/his_girl_friday.mp4"
	if info.URL != wantURL {
		t.Fatalf("URL = %q, want %q", info.URL, wantURL)
	}
	if len(info.Subtitles) != 1 || info.Subtitles[0].Src != srv.URL+"/download/his_girl_friday/his_girl_friday.en.vtt" {
		t.Fatalf("unexpected subtitles: %+v", info.Subtitles)
	}

	// Second call should hit cache without another HTTP request.
	info2, err := res.ResolveStream(context.Background(), "his_girl_friday")
	if err != nil {
		t.Fatalf("second ResolveStream failed: %v", err)
	}
	if info2.URL != wantURL {
		t.Fatalf("cached URL = %q, want %q", info2.URL, wantURL)
	}
	if gotHits := atomic.LoadInt32(&hits); gotHits != 1 {
		t.Fatalf("expected 1 upstream metadata request due to cache, got %d", gotHits)
	}
}

func TestResolveStreamReturnsErrorWhenNoMP4(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"metadata": {"title": "Audio Only"},
			"files": [{"name": "audio.mp3", "format": "MP3", "size": "12345"}]
		}`))
	}))
	defer srv.Close()

	res := NewResolver()
	res.SetBaseURL(srv.URL)
	res.SetHTTPClient(srv.Client())

	_, err := res.ResolveStream(context.Background(), "audio_only_item")
	if err == nil {
		t.Fatal("expected error when no MP4 stream is present")
	}
}

func TestConvertSRTToWebVTT(t *testing.T) {
	input := "\xef\xbb\xbf1\r\n00:00:01,500 --> 00:00:04,250\r\nHello, world!\r\nSecond line, still here.\r\n\r\n2\r\n00:01:02,000 --> 00:01:05,100\r\nNext cue\r\n"
	got := ConvertSRTToWebVTT(input)
	if !strings.HasPrefix(got, "WEBVTT\n\n") {
		t.Fatalf("missing WEBVTT header: %q", got)
	}
	if !strings.Contains(got, "00:00:01.500 --> 00:00:04.250") {
		t.Fatalf("timestamp comma not converted: %q", got)
	}
	if !strings.Contains(got, "Hello, world!") {
		t.Fatalf("dialogue comma was mangled: %q", got)
	}
}

func TestResolveStreamForSlugIncludesSRTAndFetchSubtitleVTT(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/his_girl_friday":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"metadata": {"title": "His Girl Friday"},
				"files": [
					{"name": "his_girl_friday.mp4", "format": "h.264", "size": "575274912"},
					{"name": "his_girl_friday.asr.srt", "format": "SubRip", "size": "131456"}
				]
			}`))
		case "/download/his_girl_friday/his_girl_friday.asr.srt":
			_, _ = w.Write([]byte("1\r\n00:00:01,200 --> 00:00:03,400\r\nHi, Walter!\r\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	res := NewResolver()
	res.SetBaseURL(srv.URL)
	res.SetHTTPClient(srv.Client())

	info, err := res.ResolveStreamForSlug(context.Background(), "his_girl_friday", "his-girl-friday")
	if err != nil {
		t.Fatalf("ResolveStreamForSlug failed: %v", err)
	}
	if len(info.Subtitles) != 1 || info.Subtitles[0].Src != "/api/films/his-girl-friday/subtitles?file=his_girl_friday.asr.srt" {
		t.Fatalf("unexpected subtitles: %+v", info.Subtitles)
	}

	vtt, err := res.FetchSubtitleVTT(context.Background(), "his_girl_friday", "his_girl_friday.asr.srt")
	if err != nil {
		t.Fatalf("FetchSubtitleVTT failed: %v", err)
	}
	if !strings.HasPrefix(vtt, "WEBVTT\n\n") || !strings.Contains(vtt, "00:00:01.200 --> 00:00:03.400") {
		t.Fatalf("unexpected VTT output: %q", vtt)
	}

	if _, err := res.FetchSubtitleVTT(context.Background(), "his_girl_friday", "../secret.srt"); !errors.Is(err, ErrSubtitleNotFound) {
		t.Fatalf("expected ErrSubtitleNotFound for traversal, got %v", err)
	}
}

func TestFetchSubtitleVTTRejectsOversized(t *testing.T) {
	oversized := strings.Repeat("a", (2<<20)+64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/big_sub_item":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"metadata": {"title": "Big Sub"},
				"files": [{"name": "huge.srt", "format": "SubRip", "size": "3000000"}]
			}`))
		case "/download/big_sub_item/huge.srt":
			_, _ = w.Write([]byte(oversized))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	res := NewResolver()
	res.SetBaseURL(srv.URL)
	res.SetHTTPClient(srv.Client())

	if _, err := res.FetchSubtitleVTT(context.Background(), "big_sub_item", "huge.srt"); err == nil {
		t.Fatal("expected error for oversized subtitle file")
	}
}
