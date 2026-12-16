package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

func TestAdminHandler_CookiesLifecycle(t *testing.T) {
	mgr := idlix.NewMirrorManager([]string{"https://example.com"})
	defer mgr.Close()
	resolver := idlix.NewResolver(mgr)

	h := handler.NewAdminHandler(resolver, mgr)
	r := chi.NewRouter()
	h.Routes(r)

	// Initially unconfigured
	req := httptest.NewRequest(http.MethodGet, "/idlix-cookies", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /idlix-cookies status = %d, want 200", rec.Code)
	}
	var st struct {
		Configured bool `json:"configured"`
		Length     int  `json:"length"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if st.Configured || st.Length != 0 {
		t.Fatalf("expected unconfigured initially, got %+v", st)
	}

	// Set cookies
	body, _ := json.Marshal(map[string]string{"cookies": "session=abc123; cf_clearance=xyz"})
	setReq := httptest.NewRequest(http.MethodPost, "/idlix-cookies", bytes.NewReader(body))
	setReq.Header.Set("Content-Type", "application/json")
	setRec := httptest.NewRecorder()
	r.ServeHTTP(setRec, setReq)
	if setRec.Code != http.StatusOK {
		t.Fatalf("POST /idlix-cookies status = %d, want 200", setRec.Code)
	}

	// Verify configured (without leaking raw cookie string)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/idlix-cookies", nil))
	if err := json.Unmarshal(rec2.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !st.Configured || st.Length == 0 {
		t.Fatalf("expected configured=true, got %+v", st)
	}
	if bytes.Contains(rec2.Body.Bytes(), []byte("abc123")) {
		t.Fatalf("status response must not expose raw cookie values")
	}

	// Clear cookies
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, httptest.NewRequest(http.MethodDelete, "/idlix-cookies", nil))
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /idlix-cookies status = %d, want 200", delRec.Code)
	}

	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, httptest.NewRequest(http.MethodGet, "/idlix-cookies", nil))
	_ = json.Unmarshal(rec3.Body.Bytes(), &st)
	if st.Configured {
		t.Fatalf("expected configured=false after clear")
	}
}

type stubSyncManager struct {
	status       idlix.SyncStatus
	triggerErr   error
	lastSyncOpts idlix.SyncOptions

	searchResults []idlix.IDLIXSearchResult
	searchErr     error
	lastQuery     string

	importResult    idlix.ImportResult
	importErr       error
	lastImportType  string
	lastImportInput string
}

func (s *stubSyncManager) GetStatus(_ context.Context) idlix.SyncStatus {
	return s.status
}

func (s *stubSyncManager) TriggerSync(_ context.Context, opts idlix.SyncOptions) error {
	s.lastSyncOpts = opts
	return s.triggerErr
}

func (s *stubSyncManager) SearchIDLIX(_ context.Context, query string) ([]idlix.IDLIXSearchResult, error) {
	s.lastQuery = query
	return s.searchResults, s.searchErr
}

func (s *stubSyncManager) ImportItem(_ context.Context, mediaType, slugOrURL string) (idlix.ImportResult, error) {
	s.lastImportType = mediaType
	s.lastImportInput = slugOrURL
	return s.importResult, s.importErr
}

func setupAdminSyncRouter(syncer handler.SyncManager) http.Handler {
	h := handler.NewAdminHandler(nil, nil)
	if syncer != nil {
		h.SetSyncer(syncer)
	}
	r := chi.NewRouter()
	h.Routes(r)
	return r
}

func TestAdminHandler_SyncStatus(t *testing.T) {
	t.Run("returns 503 when syncer is not configured", func(t *testing.T) {
		r := setupAdminSyncRouter(nil)
		req := httptest.NewRequest(http.MethodGet, "/sync/status", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
		}
	})

	t.Run("returns 200 with sync status", func(t *testing.T) {
		stub := &stubSyncManager{
			status: idlix.SyncStatus{
				Running: true,
				Mode:    "incremental",
				Target:  "all",
				CatalogCounts: idlix.CatalogCounts{
					Films:  42,
					Series: 15,
				},
			},
		}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodGet, "/sync/status", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		var got idlix.SyncStatus
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if !got.Running || got.Mode != "incremental" || got.CatalogCounts.Films != 42 || got.CatalogCounts.Series != 15 {
			t.Fatalf("unexpected sync status: %+v", got)
		}
	})
}

func TestAdminHandler_RunSync(t *testing.T) {
	t.Run("returns 503 when syncer is not configured", func(t *testing.T) {
		r := setupAdminSyncRouter(nil)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
		}
	})

	t.Run("returns 202 with default options on empty JSON object", func(t *testing.T) {
		stub := &stubSyncManager{
			status: idlix.SyncStatus{Running: true, Mode: "incremental", Target: "all"},
		}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
		}
		if stub.lastSyncOpts.Target != "all" || stub.lastSyncOpts.Mode != "incremental" || stub.lastSyncOpts.StartPage != 1 || stub.lastSyncOpts.Pages != 5 {
			t.Fatalf("unexpected default opts: %+v", stub.lastSyncOpts)
		}

		var resp struct {
			Success bool             `json:"success"`
			Message string           `json:"message"`
			Status  idlix.SyncStatus `json:"status"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !resp.Success || resp.Message != "Sinkronisasi dimulai" || !resp.Status.Running {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("returns 409 when sync is already running", func(t *testing.T) {
		stub := &stubSyncManager{
			triggerErr: idlix.ErrSyncAlreadyRunning,
		}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{"target":"movies","mode":"backfill","start_page":2,"pages":10}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusConflict, rec.Body.String())
		}
	})

	t.Run("returns 400 on invalid mode", func(t *testing.T) {
		stub := &stubSyncManager{}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{"mode":"full"}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("returns 400 on invalid target", func(t *testing.T) {
		stub := &stubSyncManager{}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{"target":"anime"}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("returns 400 when pages > 50", func(t *testing.T) {
		stub := &stubSyncManager{}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(`{"pages":51}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("returns 400 when start_page < 1 or pages < 1", func(t *testing.T) {
		stub := &stubSyncManager{}
		r := setupAdminSyncRouter(stub)

		for _, payload := range []string{`{"start_page":0}`, `{"pages":0}`} {
			req := httptest.NewRequest(http.MethodPost, "/sync/run", bytes.NewBufferString(payload))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("payload %s: status = %d, want %d; body = %s", payload, rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		}
	})
}

func TestAdminHandler_SearchIDLIX(t *testing.T) {
	t.Run("returns 503 when syncer is not configured", func(t *testing.T) {
		r := setupAdminSyncRouter(nil)
		req := httptest.NewRequest(http.MethodGet, "/idlix/search?q=inception", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
		}
	})

	t.Run("returns 400 on empty query", func(t *testing.T) {
		r := setupAdminSyncRouter(&stubSyncManager{})
		req := httptest.NewRequest(http.MethodGet, "/idlix/search?q=%20%20", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("returns 502 on upstream error", func(t *testing.T) {
		stub := &stubSyncManager{searchErr: errors.New("upstream timeout")}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodGet, "/idlix/search?q=matrix", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadGateway, rec.Body.String())
		}
	})

	t.Run("returns 200 with empty JSON array instead of null", func(t *testing.T) {
		stub := &stubSyncManager{searchResults: nil}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodGet, "/idlix/search?q=nothing", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != "[]" {
			t.Fatalf("body = %q, want []", string(got))
		}
	})

	t.Run("returns 200 with search results", func(t *testing.T) {
		stub := &stubSyncManager{
			searchResults: []idlix.IDLIXSearchResult{
				{
					MediaType:   "film",
					Slug:        "inception-2010",
					Title:       "Inception",
					ReleaseYear: 2010,
					AlreadyInDB: true,
				},
			},
		}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodGet, "/idlix/search?q=inception", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if stub.lastQuery != "inception" {
			t.Fatalf("lastQuery = %q, want %q", stub.lastQuery, "inception")
		}

		var results []idlix.IDLIXSearchResult
		if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(results) != 1 || results[0].Slug != "inception-2010" || !results[0].AlreadyInDB {
			t.Fatalf("unexpected results: %+v", results)
		}
	})
}

func TestAdminHandler_ImportIDLIX(t *testing.T) {
	t.Run("returns 503 when syncer is not configured", func(t *testing.T) {
		r := setupAdminSyncRouter(nil)
		req := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(`{"media_type":"film","slug":"inception"}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
		}
	})

	t.Run("returns 400 on empty or invalid body", func(t *testing.T) {
		r := setupAdminSyncRouter(&stubSyncManager{})

		for _, body := range []string{`{invalid`, `{"media_type":"film"}`, `{}`} {
			req := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(body))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("body %s: status = %d, want %d; resp = %s", body, rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		}
	})

	t.Run("returns 400 on ErrInvalidImportInput", func(t *testing.T) {
		stub := &stubSyncManager{importErr: idlix.ErrInvalidImportInput}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(`{"media_type":"invalid","slug":"bad"}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("returns 502 on upstream error", func(t *testing.T) {
		stub := &stubSyncManager{importErr: errors.New("upstream 500")}
		r := setupAdminSyncRouter(stub)
		req := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(`{"media_type":"film","slug":"inception"}`))
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadGateway, rec.Body.String())
		}
	})

	t.Run("returns 200 on valid import using slug and prefers url when provided", func(t *testing.T) {
		stub := &stubSyncManager{
			importResult: idlix.ImportResult{
				MediaType: "film",
				Slug:      "inception-2010",
				Title:     "Inception",
				PosterURL: "https://image.tmdb.org/t/p/w500/poster.jpg",
			},
		}
		r := setupAdminSyncRouter(stub)

		// Slug-based import
		req := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(`{"media_type":"film","slug":"inception-2010"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if stub.lastImportType != "film" || stub.lastImportInput != "inception-2010" {
			t.Fatalf("unexpected import args: type=%q input=%q", stub.lastImportType, stub.lastImportInput)
		}

		var resp struct {
			Success bool               `json:"success"`
			Item    idlix.ImportResult `json:"item"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !resp.Success || resp.Item.Slug != "inception-2010" || resp.Item.Title != "Inception" {
			t.Fatalf("unexpected response: %+v", resp)
		}

		// URL takes precedence over slug
		req2 := httptest.NewRequest(http.MethodPost, "/idlix/import", bytes.NewBufferString(`{"media_type":"film","slug":"ignored","url":"https://idlix.example/movie/inception-2010"}`))
		rec2 := httptest.NewRecorder()
		r.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec2.Code, http.StatusOK, rec2.Body.String())
		}
		if stub.lastImportInput != "https://idlix.example/movie/inception-2010" {
			t.Fatalf("expected url target, got %q", stub.lastImportInput)
		}
	})
}

func TestAdminHandler_CookiesDiagnosticsAndProbe(t *testing.T) {
	var playInfoStatus = http.StatusOK
	var playInfoBody = `{"gateToken":"tok-abc","serverNow":1000,"unlockAt":2000}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/movies":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"movies":[{"id":"m1","slug":"inception-2010","hasVideo":true}]}`))
		case "/api/watch/play-info/movie/m1":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(playInfoStatus)
			_, _ = w.Write([]byte(playInfoBody))
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><title>IDLIX Official</title></head><body>ok</body></html>`))
		}
	}))
	defer srv.Close()

	mgr := idlix.NewMirrorManager([]string{srv.URL})
	t.Cleanup(mgr.Close)
	resolver := idlix.NewResolver(mgr)

	h := handler.NewAdminHandler(resolver, mgr)
	r := chi.NewRouter()
	h.Routes(r)

	// 1. Initial GET /idlix-cookies
	req1 := httptest.NewRequest(http.MethodGet, "/idlix-cookies", nil)
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("GET /idlix-cookies status = %d, want 200", rec1.Code)
	}
	if got := rec1.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", got)
	}
	var status1 idlix.CookieStatus
	if err := json.NewDecoder(rec1.Body).Decode(&status1); err != nil {
		t.Fatalf("decode status1: %v", err)
	}
	if status1.Configured || status1.HealthStatus != idlix.CookieHealthUnconfigured {
		t.Errorf("initial status = %+v, want unconfigured", status1)
	}

	// 2. POST /idlix-cookies sets untested
	req2 := httptest.NewRequest(http.MethodPost, "/idlix-cookies", bytes.NewBufferString(`{"cookies":"session=valid123"}`))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("POST /idlix-cookies status = %d, want 200", rec2.Code)
	}
	var setResp map[string]any
	_ = json.NewDecoder(rec2.Body).Decode(&setResp)
	if setResp["health_status"] != idlix.CookieHealthUntested {
		t.Errorf("setResp health_status = %v, want %q", setResp["health_status"], idlix.CookieHealthUntested)
	}

	// 3. POST /idlix-cookies/test with 200 OK -> valid
	req3 := httptest.NewRequest(http.MethodPost, "/idlix-cookies/test", nil)
	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("POST /idlix-cookies/test status = %d, want 200; body = %s", rec3.Code, rec3.Body.String())
	}
	if got := rec3.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", got)
	}
	var probe1 idlix.CookieTestResult
	if err := json.NewDecoder(rec3.Body).Decode(&probe1); err != nil {
		t.Fatalf("decode probe1: %v", err)
	}
	if !probe1.OK || probe1.HealthStatus != idlix.CookieHealthValid {
		t.Errorf("probe1 = %+v, want OK=true health=valid", probe1)
	}

	// 4. POST /idlix-cookies/test with 401 -> expired
	playInfoStatus = http.StatusUnauthorized
	playInfoBody = `{"error":"Unauthorized"}`
	req4 := httptest.NewRequest(http.MethodPost, "/idlix-cookies/test", nil)
	rec4 := httptest.NewRecorder()
	r.ServeHTTP(rec4, req4)
	var probe2 idlix.CookieTestResult
	_ = json.NewDecoder(rec4.Body).Decode(&probe2)
	if probe2.OK || probe2.HealthStatus != idlix.CookieHealthExpired || probe2.HTTPStatus != 401 {
		t.Errorf("probe2 = %+v, want OK=false health=expired status=401", probe2)
	}

	// 5. DELETE /idlix-cookies resets to unconfigured
	req5 := httptest.NewRequest(http.MethodDelete, "/idlix-cookies", nil)
	rec5 := httptest.NewRecorder()
	r.ServeHTTP(rec5, req5)
	var delResp map[string]any
	_ = json.NewDecoder(rec5.Body).Decode(&delResp)
	if delResp["health_status"] != idlix.CookieHealthUnconfigured {
		t.Errorf("delResp health_status = %v, want %q", delResp["health_status"], idlix.CookieHealthUnconfigured)
	}
}

func TestAdminHandler_RefreshCookies(t *testing.T) {
	// 1. Without SOLVER_URL configured -> 503
	mm := idlix.NewMirrorManager([]string{"https://example.com"})
	resolver := idlix.NewResolver(mm)
	h := handler.NewAdminHandler(resolver, mm)
	r := chi.NewRouter()
	h.Routes(r)

	reqUnconf := httptest.NewRequest(http.MethodPost, "/idlix-cookies/refresh", nil)
	recUnconf := httptest.NewRecorder()
	r.ServeHTTP(recUnconf, reqUnconf)
	if recUnconf.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST /idlix-cookies/refresh without solver status = %d, want 503; body = %s", recUnconf.Code, recUnconf.Body.String())
	}

	// 2. With mock session-solver -> 200 OK and cookies updated
	solverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          true,
			"url":         r.URL.Query().Get("url"),
			"status":      200,
			"userAgent":   "TestBrowser/1.0",
			"cookie":      "cf_clearance=abc123; session=xyz789",
			"cookieCount": 2,
		})
	}))
	defer solverSrv.Close()

	resolver.SetSolverURL(solverSrv.URL)

	reqOK := httptest.NewRequest(http.MethodPost, "/idlix-cookies/refresh", nil)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("POST /idlix-cookies/refresh status = %d, want 200; body = %s", recOK.Code, recOK.Body.String())
	}
	if got := recOK.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", got)
	}

	var resp map[string]any
	if err := json.NewDecoder(recOK.Body).Decode(&resp); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}
	if resp["success"] != true || resp["configured"] != true {
		t.Errorf("unexpected refresh response: %+v", resp)
	}
	if resp["health_status"] != idlix.CookieHealthUntested {
		t.Errorf("health_status = %v, want %q", resp["health_status"], idlix.CookieHealthUntested)
	}
}
