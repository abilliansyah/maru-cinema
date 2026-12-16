package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubPlaybackSigner struct {
	info domain.PlaybackInfo
	err  error
}

func (s *stubPlaybackSigner) Sign(ctx context.Context, film domain.Film, ttl time.Duration) (domain.PlaybackInfo, error) {
	return s.info, s.err
}

func TestPlaybackHandler_ErrorCodesAndCacheControl(t *testing.T) {
	playableFilm := domain.Film{
		ID:          1,
		Slug:        "inception-2010",
		Title:       "Inception",
		Licensed:    true,
		PublishedAt: time.Now().Add(-24 * time.Hour),
	}
	unlicensedFilm := domain.Film{
		ID:          2,
		Slug:        "unlicensed-2026",
		Title:       "Unlicensed",
		Licensed:    false,
		PublishedAt: time.Now().Add(-24 * time.Hour),
	}

	t.Run("wrapped ErrUpstreamSessionExpired returns 502 with code idlix_session_expired and private no-store", func(t *testing.T) {
		repo := &stubFilmRepo{films: []domain.Film{playableFilm}}
		signer := &stubPlaybackSigner{
			err: fmt.Errorf("video stream not ready or upstream server busy: %w: play-info HTTP 401", domain.ErrUpstreamSessionExpired),
		}
		h := handler.NewPlaybackHandler(service.NewPlaybackService(repo, signer))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/inception-2010/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want 502; body = %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if body["code"] != "idlix_session_expired" {
			t.Errorf("code = %q, want %q", body["code"], "idlix_session_expired")
		}
		if strings.Contains(body["error"], "play-info HTTP 401") {
			t.Errorf("error leaked raw internal detail: %q", body["error"])
		}
	})

	t.Run("generic upstream error returns 502 with code upstream_unavailable without leaking raw details", func(t *testing.T) {
		repo := &stubFilmRepo{films: []domain.Film{playableFilm}}
		signer := &stubPlaybackSigner{
			err: errors.New("dial tcp 10.0.0.1:443: i/o timeout"),
		}
		h := handler.NewPlaybackHandler(service.NewPlaybackService(repo, signer))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/inception-2010/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want 502; body = %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if body["code"] != "upstream_unavailable" {
			t.Errorf("code = %q, want %q", body["code"], "upstream_unavailable")
		}
		if strings.Contains(body["error"], "10.0.0.1") {
			t.Errorf("error leaked internal IP: %q", body["error"])
		}
	})

	t.Run("not found returns 404 and unlicensed returns 403", func(t *testing.T) {
		repo := &stubFilmRepo{films: []domain.Film{unlicensedFilm}}
		signer := &stubPlaybackSigner{info: domain.PlaybackInfo{URL: "https://cdn.example/master.m3u8"}}
		h := handler.NewPlaybackHandler(service.NewPlaybackService(repo, signer))
		r := chi.NewRouter()
		h.Routes(r)

		req404 := httptest.NewRequest(http.MethodGet, "/films/missing/playback", nil)
		rec404 := httptest.NewRecorder()
		r.ServeHTTP(rec404, req404)
		if rec404.Code != http.StatusNotFound {
			t.Errorf("missing film status = %d, want 404", rec404.Code)
		}

		req403 := httptest.NewRequest(http.MethodGet, "/films/unlicensed-2026/playback", nil)
		rec403 := httptest.NewRecorder()
		r.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden {
			t.Errorf("unlicensed film status = %d, want 403", rec403.Code)
		}
	})
}

type stubSubtitleFetcher struct {
	vtt string
	err error
}

func (s *stubSubtitleFetcher) FetchSubtitle(_ context.Context, _ domain.Film, _ string) (string, error) {
	return s.vtt, s.err
}

func TestPlaybackHandler_Subtitles(t *testing.T) {
	playableFilm := domain.Film{
		ID:          1,
		Slug:        "his-girl-friday",
		Title:       "His Girl Friday",
		StreamURL:   "https://archive.org/details/his_girl_friday",
		Licensed:    true,
		PublishedAt: time.Now().Add(-24 * time.Hour),
	}
	unlicensedFilm := domain.Film{
		ID:          2,
		Slug:        "unlicensed-2026",
		Title:       "Unlicensed",
		Licensed:    false,
		PublishedAt: time.Now().Add(-24 * time.Hour),
	}

	t.Run("serves WebVTT with private cache header", func(t *testing.T) {
		repo := &stubFilmRepo{films: []domain.Film{playableFilm}}
		svc := service.NewPlaybackService(repo, &stubPlaybackSigner{})
		svc.SetSubtitleFetcher(&stubSubtitleFetcher{vtt: "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nHello\n"})
		h := handler.NewPlaybackHandler(svc)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/his-girl-friday/subtitles?file=his_girl_friday.asr.srt", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/vtt; charset=utf-8" {
			t.Errorf("Content-Type = %q, want %q", ct, "text/vtt; charset=utf-8")
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "private, max-age=3600" {
			t.Errorf("Cache-Control = %q, want %q", cc, "private, max-age=3600")
		}
		if !strings.HasPrefix(rec.Body.String(), "WEBVTT\n\n") {
			t.Errorf("unexpected VTT body: %q", rec.Body.String())
		}
	})

	t.Run("missing file returns 400, missing subtitle returns 404, unlicensed returns 403", func(t *testing.T) {
		repo := &stubFilmRepo{films: []domain.Film{playableFilm, unlicensedFilm}}
		svc := service.NewPlaybackService(repo, &stubPlaybackSigner{})
		svc.SetSubtitleFetcher(&stubSubtitleFetcher{err: service.ErrSubtitleNotFound})
		h := handler.NewPlaybackHandler(svc)
		r := chi.NewRouter()
		h.Routes(r)

		rec400 := httptest.NewRecorder()
		r.ServeHTTP(rec400, httptest.NewRequest(http.MethodGet, "/films/his-girl-friday/subtitles", nil))
		if rec400.Code != http.StatusBadRequest {
			t.Errorf("missing file status = %d, want 400", rec400.Code)
		}

		rec404 := httptest.NewRecorder()
		r.ServeHTTP(rec404, httptest.NewRequest(http.MethodGet, "/films/his-girl-friday/subtitles?file=bad.srt", nil))
		if rec404.Code != http.StatusNotFound {
			t.Errorf("missing subtitle status = %d, want 404", rec404.Code)
		}

		rec403 := httptest.NewRecorder()
		r.ServeHTTP(rec403, httptest.NewRequest(http.MethodGet, "/films/unlicensed-2026/subtitles?file=a.srt", nil))
		if rec403.Code != http.StatusForbidden {
			t.Errorf("unlicensed film subtitle status = %d, want 403", rec403.Code)
		}
	})
}
