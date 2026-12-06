package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/idlix"
)

func setupAdminTestRouter(t *testing.T, initialMirrors []string) (*idlix.MirrorManager, http.Handler) {
	t.Helper()
	mgr := idlix.NewMirrorManager(initialMirrors)
	t.Cleanup(mgr.Close)

	h := handler.NewAdminHandler(nil, mgr)
	r := chi.NewRouter()
	h.Routes(r)
	return mgr, r
}

func TestAdminHandler_HandleAddMirror(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv2.Close()

	_, r := setupAdminTestRouter(t, []string{srv1.URL})

	t.Run("invalid URL returns 400", func(t *testing.T) {
		body := bytes.NewBufferString(`{"mirror":"not-a-valid-url","activate":false}`)
		req := httptest.NewRequest(http.MethodPost, "/idlix-mirrors/add", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("valid URL returns 200 with updated details", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]any{
			"mirror":   srv2.URL,
			"activate": true,
		})
		req := httptest.NewRequest(http.MethodPost, "/idlix-mirrors/add", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		var resp struct {
			Success bool               `json:"success"`
			Mirror  idlix.MirrorHealth `json:"mirror"`
			Details map[string]any     `json:"details"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if !resp.Success {
			t.Errorf("success = false, want true")
		}
		if resp.Mirror.URL != srv2.URL {
			t.Errorf("mirror.url = %q, want %q", resp.Mirror.URL, srv2.URL)
		}
		if resp.Details["active_mirror"] != srv2.URL {
			t.Errorf("details.active_mirror = %v, want %q", resp.Details["active_mirror"], srv2.URL)
		}
	})
}

func TestAdminHandler_HandleDeleteMirror(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv2.Close()

	srv3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv3.Close()

	_, r := setupAdminTestRouter(t, []string{srv1.URL, srv2.URL, srv3.URL})

	t.Run("deleting active mirror returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/idlix-mirrors?mirror="+url.QueryEscape(srv1.URL), nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("deleting inactive mirror via query param returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/idlix-mirrors?mirror="+url.QueryEscape(srv2.URL), nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		var resp struct {
			Success bool           `json:"success"`
			Details map[string]any `json:"details"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if !resp.Success {
			t.Errorf("success = false, want true")
		}
		if resp.Details == nil {
			t.Errorf("details is nil, want non-nil")
		}
	})

	t.Run("deleting inactive mirror via JSON body returns 200", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{"mirror": srv3.URL})
		req := httptest.NewRequest(http.MethodDelete, "/idlix-mirrors", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
	})

	t.Run("empty mirror parameter returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/idlix-mirrors", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})
}
